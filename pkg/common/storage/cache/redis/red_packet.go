// Copyright © 2023 OpenIM. All rights reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package redis

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand"
	"strconv"
	"time"

	"github.com/openimsdk/open-im-server/v3/pkg/common/storage/database/mgo"
	"github.com/openimsdk/open-im-server/v3/pkg/common/storage/model"
	"github.com/openimsdk/tools/errs"
	"github.com/redis/go-redis/v9"
)

const (
	redPacketCache           = "RED_PACKET:"
	redPacketLockKey         = "RED_PACKET_LOCK:"
	redPacketRecordCache     = "RED_PACKET_RECORD:"
	redPacketStatisticsCache = "RED_PACKET_STATS:"
	redPacketExpireTime      = 24 * time.Hour
	lockExpireTime           = 5 * time.Second
	
	// 预分配方案的 Key
	redPacketListKey         = "rp:%s:list"        // 红包金额列表（List）
	redPacketClaimsKey       = "rp:%s:claims"      // 已领取记录（Hash: userID -> amount）
	redPacketMetaKey         = "rp:%s:meta"        // 红包元信息（Hash）
)

type RedPacketCache struct {
	rdb     redis.UniversalClient
	mgo     mgo.RedPacketMgo
}

func NewRedPacketCache(rdb redis.UniversalClient, mgo mgo.RedPacketMgo) *RedPacketCache {
	return &RedPacketCache{
		rdb: rdb,
		mgo: mgo,
	}
}

// GetRedPacket 获取红包信息（带缓存）
func (r *RedPacketCache) GetRedPacket(ctx context.Context, redPacketID string) (*model.RedPacket, error) {
	key := redPacketCache + redPacketID
	
	// 先从缓存获取
	data, err := r.rdb.Get(ctx, key).Result()
	if err == nil {
		var redPacket model.RedPacket
		if err := json.Unmarshal([]byte(data), &redPacket); err == nil {
			return &redPacket, nil
		}
	}
	
	// 缓存未命中，从数据库获取
	redPacket, err := r.mgo.GetRedPacket(ctx, redPacketID)
	if err != nil {
		return nil, err
	}
	
	// 写入缓存
	data, _ = json.Marshal(redPacket)
	r.rdb.Set(ctx, key, data, redPacketExpireTime)
	
	return redPacket, nil
}

// DeleteRedPacketCache 删除红包缓存
func (r *RedPacketCache) DeleteRedPacketCache(ctx context.Context, redPacketID string) error {
	key := redPacketCache + redPacketID
	return r.rdb.Del(ctx, key).Err()
}

// AcquireLock 获取分布式锁（用于领取红包时防止并发）
// 优化：添加重试机制，提高锁获取成功率
func (r *RedPacketCache) AcquireLock(ctx context.Context, redPacketID string, maxRetries int) (bool, error) {
	key := redPacketLockKey + redPacketID
	
	for i := 0; i < maxRetries; i++ {
		result, err := r.rdb.SetNX(ctx, key, "1", lockExpireTime).Result()
		if err != nil {
			return false, errs.Wrap(err)
		}
		if result {
			return true, nil
		}
		
		// 短暂等待后重试（10-50ms随机延迟，避免惊群）
		if i < maxRetries-1 {
			time.Sleep(time.Duration(10+rand.Intn(40)) * time.Millisecond)
		}
	}
	
	return false, nil
}

// ReleaseLock 释放分布式锁
func (r *RedPacketCache) ReleaseLock(ctx context.Context, redPacketID string) error {
	key := redPacketLockKey + redPacketID
	return r.rdb.Del(ctx, key).Err()
}

// InitRedPacketAllocation 预分配红包金额（发红包时调用）
// 根据红包类型生成所有份额并存入 Redis List
func (r *RedPacketCache) InitRedPacketAllocation(ctx context.Context, redPacket *model.RedPacket) error {
	listKey := fmt.Sprintf(redPacketListKey, redPacket.RedPacketID)
	claimsKey := fmt.Sprintf(redPacketClaimsKey, redPacket.RedPacketID)
	metaKey := fmt.Sprintf(redPacketMetaKey, redPacket.RedPacketID)
	
	// 生成红包金额分配
	amounts := r.generateRedPacketAmounts(redPacket)
	
	// 使用 Pipeline 批量写入 Redis
	pipe := r.rdb.Pipeline()
	
	// 1. 将所有金额 RPUSH 到 List
	for _, amount := range amounts {
		pipe.RPush(ctx, listKey, amount)
	}
	
	// 2. 初始化已领取记录 Hash（空）
	// HSET 一个占位值，避免 key 不存在
	pipe.HSet(ctx, claimsKey, "_init", "1")
	pipe.HDel(ctx, claimsKey, "_init")
	
	// 3. 存储红包元信息
	pipe.HSet(ctx, metaKey, map[string]interface{}{
		"packet_id":    redPacket.RedPacketID,
		"sender_id":    redPacket.SenderUserID,
		"total_amount": redPacket.TotalAmount,
		"total_count":  redPacket.TotalCount,
		"packet_type":  redPacket.PacketType,
		"create_time":  redPacket.CreateTime.Unix(),
		"expire_time":  redPacket.ExpireTime.Unix(),
	})
	
	// 4. 设置过期时间（24小时）
	pipe.Expire(ctx, listKey, redPacketExpireTime)
	pipe.Expire(ctx, claimsKey, redPacketExpireTime)
	pipe.Expire(ctx, metaKey, redPacketExpireTime)
	
	_, err := pipe.Exec(ctx)
	return errs.Wrap(err)
}

// generateRedPacketAmounts 生成红包金额分配
func (r *RedPacketCache) generateRedPacketAmounts(redPacket *model.RedPacket) []int64 {
	amounts := make([]int64, redPacket.TotalCount)
	
	if redPacket.PacketType == model.PacketTypeNormal {
		// 普通红包：平均分配
		avg := redPacket.TotalAmount / int64(redPacket.TotalCount)
		remain := redPacket.TotalAmount % int64(redPacket.TotalCount)
		
		for i := int32(0); i < redPacket.TotalCount; i++ {
			amounts[i] = avg
			if i < remain {
				amounts[i]++ // 剩余金额分配给前几个
			}
		}
	} else {
		// 拼手气红包：二倍均值法
		remainAmount := redPacket.TotalAmount
		remainCount := redPacket.TotalCount
		
		rand.Seed(time.Now().UnixNano())
		
		for i := int32(0); i < redPacket.TotalCount; i++ {
			if remainCount == 1 {
				// 最后一个红包
				amounts[i] = remainAmount
			} else {
				// 二倍均值法
				avg := remainAmount / int64(remainCount)
				maxAmount := avg * 2
				
				// 确保最后一人有红包
				if maxAmount > remainAmount-int64(remainCount-1) {
					maxAmount = remainAmount - int64(remainCount-1)
				}
				
				// 随机金额（1 到 maxAmount）
				amount := rand.Int63n(maxAmount-1) + 1
				amounts[i] = amount
				
				remainAmount -= amount
				remainCount--
			}
		}
	}
	
	return amounts
}

// ClaimRedPacketLua 使用 Lua 脚本领取红包（核心方法）
// 返回：amount, remainCount, success, reason
func (r *RedPacketCache) ClaimRedPacketLua(ctx context.Context, redPacketID, userID string) (amount int64, remainCount int64, success bool, reason string, err error) {
	listKey := fmt.Sprintf(redPacketListKey, redPacketID)
	claimsKey := fmt.Sprintf(redPacketClaimsKey, redPacketID)
	
	// Lua 脚本：原子性检查 + 领取 + 记录
	script := `
		local listKey = KEYS[1]
		local claimsKey = KEYS[2]
		local userID = ARGV[1]
		
		-- 1. 检查用户是否已领取
		local claimed = redis.call('HEXISTS', claimsKey, userID)
		if claimed == 1 then
			return {0, 0, 0, 'ALREADY_CLAIMED'}
		end
		
		-- 2. 从 List 中弹出一个釘额（LPOP）
		local amount = redis.call('LPOP', listKey)
		if not amount then
			return {0, 0, 0, 'EMPTY'}
		end
		
		-- 3. 记录领取信息
		redis.call('HSET', claimsKey, userID, amount)
		
		-- 4. 获取剩余数量
		local remainCount = redis.call('LLEN', listKey)
		
		return {tonumber(amount), remainCount, 1, 'SUCCESS'}
	`
	
	result, err := r.rdb.Eval(ctx, script, []string{listKey, claimsKey}, userID).Result()
	if err != nil {
		return 0, 0, false, "", errs.Wrap(err)
	}
	
	// 解析结果
	resultArray := result.([]interface{})
	amount = resultArray[0].(int64)
	remainCount = resultArray[1].(int64)
	success = resultArray[2].(int64) == 1
	reason = resultArray[3].(string)
	
	return amount, remainCount, success, reason, nil
}

// GetRedPacketClaimRecords 获取红包领取记录
func (r *RedPacketCache) GetRedPacketClaimRecords(ctx context.Context, redPacketID string) (map[string]int64, error) {
	claimsKey := fmt.Sprintf(redPacketClaimsKey, redPacketID)
	
	result, err := r.rdb.HGetAll(ctx, claimsKey).Result()
	if err != nil {
		return nil, errs.Wrap(err)
	}
	
	records := make(map[string]int64)
	for userID, amountStr := range result {
		amount, _ := strconv.ParseInt(amountStr, 10, 64)
		records[userID] = amount
	}
	
	return records, nil
}

// GetRedPacketRemainCount 获取红包剩余数量
func (r *RedPacketCache) GetRedPacketRemainCount(ctx context.Context, redPacketID string) (int64, error) {
	listKey := fmt.Sprintf(redPacketListKey, redPacketID)
	return r.rdb.LLen(ctx, listKey).Result()
}

// GetRedPacketMeta 获取红包元信息
func (r *RedPacketCache) GetRedPacketMeta(ctx context.Context, redPacketID string) (map[string]string, error) {
	metaKey := fmt.Sprintf(redPacketMetaKey, redPacketID)
	return r.rdb.HGetAll(ctx, metaKey).Result()
}

// CheckUserReceived 检查用户是否已领取红包（Redis Set实现）
func (r *RedPacketCache) CheckUserReceived(ctx context.Context, redPacketID, userID string) (bool, error) {
	key := fmt.Sprintf("%s%s:users", redPacketRecordCache, redPacketID)
	result, err := r.rdb.SIsMember(ctx, key, userID).Result()
	if err != nil {
		return false, errs.Wrap(err)
	}
	return result, nil
}

// AddUserReceived 添加用户领取记录到缓存
func (r *RedPacketCache) AddUserReceived(ctx context.Context, redPacketID, userID string) error {
	key := fmt.Sprintf("%s%s:users", redPacketRecordCache, redPacketID)
	err := r.rdb.SAdd(ctx, key, userID).Err()
	if err != nil {
		return errs.Wrap(err)
	}
	// 设置过期时间
	r.rdb.Expire(ctx, key, redPacketExpireTime)
	return nil
}

// GetRedPacketRemain 从Redis获取红包剩余信息
func (r *RedPacketCache) GetRedPacketRemain(ctx context.Context, redPacketID string) (remainAmount int64, remainCount int32, err error) {
	amountKey := fmt.Sprintf("%s%s:remain_amount", redPacketCache, redPacketID)
	countKey := fmt.Sprintf("%s%s:remain_count", redPacketCache, redPacketID)
	
	pipe := r.rdb.Pipeline()
	amountCmd := pipe.Get(ctx, amountKey)
	countCmd := pipe.Get(ctx, countKey)
	_, err = pipe.Exec(ctx)
	
	if err != nil && err != redis.Nil {
		return 0, 0, errs.Wrap(err)
	}
	
	if err == redis.Nil {
		// 缓存不存在，从数据库加载
		redPacket, err := r.mgo.GetRedPacket(ctx, redPacketID)
		if err != nil {
			return 0, 0, err
		}
		
		// 写入缓存
		pipe = r.rdb.Pipeline()
		pipe.Set(ctx, amountKey, redPacket.RemainAmount, redPacketExpireTime)
		pipe.Set(ctx, countKey, redPacket.RemainCount, redPacketExpireTime)
		pipe.Exec(ctx)
		
		return redPacket.RemainAmount, redPacket.RemainCount, nil
	}
	
	amount, _ := amountCmd.Int64()
	count, _ := countCmd.Int64()
	
	return amount, int32(count), nil
}

// DecrRedPacketRemain 原子性减少红包剩余数量
func (r *RedPacketCache) DecrRedPacketRemain(ctx context.Context, redPacketID string, amount int64) error {
	amountKey := fmt.Sprintf("%s%s:remain_amount", redPacketCache, redPacketID)
	countKey := fmt.Sprintf("%s%s:remain_count", redPacketCache, redPacketID)
	
	pipe := r.rdb.Pipeline()
	pipe.DecrBy(ctx, amountKey, amount)
	pipe.Decr(ctx, countKey)
	_, err := pipe.Exec(ctx)
	
	return errs.Wrap(err)
}

// GetStatistics 获取用户红包统计（带缓存）
func (r *RedPacketCache) GetStatistics(ctx context.Context, userID string) (*model.RedPacketStatistics, error) {
	key := redPacketStatisticsCache + userID
	
	data, err := r.rdb.Get(ctx, key).Result()
	if err == nil {
		var stats model.RedPacketStatistics
		if err := json.Unmarshal([]byte(data), &stats); err == nil {
			return &stats, nil
		}
	}
	
	// 从数据库获取
	stats, err := r.mgo.GetUserStatistics(ctx, userID)
	if err != nil {
		return nil, err
	}
	
	// 写入缓存（1小时过期）
	data, _ = json.Marshal(stats)
	r.rdb.Set(ctx, key, data, time.Hour)
	
	return stats, nil
}

// DeleteStatisticsCache 删除统计缓存
func (r *RedPacketCache) DeleteStatisticsCache(ctx context.Context, userID string) error {
	key := redPacketStatisticsCache + userID
	return r.rdb.Del(ctx, key).Err()
}
