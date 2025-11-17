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

package controller

import (
	"context"
	"fmt"
	"math/rand"
	"time"

	"github.com/openimsdk/open-im-server/v3/pkg/common/storage/cache/redis"
	"github.com/openimsdk/open-im-server/v3/pkg/common/storage/database/mgo"
	"github.com/openimsdk/open-im-server/v3/pkg/common/storage/model"
	"github.com/openimsdk/tools/errs"
	"github.com/openimsdk/tools/utils/idutil"
)

type RedPacketDatabase interface {
	// 红包核心操作
	CreateRedPacket(ctx context.Context, redPacket *model.RedPacket) error
	ReceiveRedPacket(ctx context.Context, redPacketID, userID string) (*model.RedPacketRecord, error)
	GetRedPacketDetail(ctx context.Context, redPacketID string) (*model.RedPacket, []*model.RedPacketRecord, error)
	RefundRedPacket(ctx context.Context, redPacketID string, reason string) error
	
	// 查询操作
	GetUserSentRedPackets(ctx context.Context, userID string, offset, limit int64) ([]*model.RedPacket, int64, error)
	GetUserReceivedRecords(ctx context.Context, userID string, offset, limit int64) ([]*model.RedPacketRecord, int64, error)
	GetConversationRedPackets(ctx context.Context, conversationID string, offset, limit int64) ([]*model.RedPacket, int64, error)
	GetUserStatistics(ctx context.Context, userID string) (*model.RedPacketStatistics, error)
	
	// 过期红包处理
	ProcessExpiredRedPackets(ctx context.Context) error
}

type redPacketDatabase struct {
	cache *redis.RedPacketCache
	mgo   mgo.RedPacketMgo
}

func NewRedPacketDatabase(cache *redis.RedPacketCache, mgo mgo.RedPacketMgo) RedPacketDatabase {
	return &redPacketDatabase{
		cache: cache,
		mgo:   mgo,
	}
}

// CreateRedPacket 创建红包
func (r *redPacketDatabase) CreateRedPacket(ctx context.Context, redPacket *model.RedPacket) error {
	// 参数校验
	if err := r.validateRedPacket(redPacket); err != nil {
		return err
	}
	
	// 生成红包ID
	if redPacket.RedPacketID == "" {
		redPacket.RedPacketID = idutil.OperationIDGenerator()
	}
	
	now := time.Now()
	redPacket.CreateTime = now
	redPacket.UpdateTime = now
	redPacket.ExpireTime = now.Add(model.RedPacketExpireDuration)
	redPacket.RemainAmount = redPacket.TotalAmount
	redPacket.RemainCount = redPacket.TotalCount
	redPacket.Status = model.RedPacketStatusActive
	
	// 写入数据库
	if err := r.mgo.CreateRedPacket(ctx, redPacket); err != nil {
		return err
	}
	
	// 关键优化：预分配红包金额到 Redis List
	if err := r.cache.InitRedPacketAllocation(ctx, redPacket); err != nil {
		// Redis 失败不影响主流程，记录日志
		// 后续可以降级到分布式锁方案
		return err
	}
	
	return nil
}

// ReceiveRedPacket 领取红包（高并发核心逻辑）
// 优化方案：使用 Redis 预分配 + Lua 脚本，无需分布式锁
func (r *redPacketDatabase) ReceiveRedPacket(ctx context.Context, redPacketID, userID string) (*model.RedPacketRecord, error) {
	// 使用 Lua 脚本原子性领取红包（O(1) 复杂度）
	amount, remainCount, success, reason, err := r.cache.ClaimRedPacketLua(ctx, redPacketID, userID)
	
	if err != nil {
		return nil, err
	}
	
	if !success {
		// 领取失败，返回具体原因
		switch reason {
		case "ALREADY_CLAIMED":
			return nil, errs.ErrArgs.WrapMsg("you have already received this red packet")
		case "EMPTY":
			return nil, errs.ErrArgs.WrapMsg("red packet has been fully received")
		default:
			return nil, errs.ErrArgs.WrapMsg("receive failed: " + reason)
		}
	}
	
	// 领取成功，异步创建记录并更新数据库
	return r.createRecordAfterClaim(ctx, redPacketID, userID, amount, remainCount)
}

// createRecordAfterClaim 领取成功后异步创建记录
func (r *redPacketDatabase) createRecordAfterClaim(ctx context.Context, redPacketID, userID string, amount int64, remainCount int64) (*model.RedPacketRecord, error) {
	// 获取红包信息
	redPacket, err := r.mgo.GetRedPacket(ctx, redPacketID)
	if err != nil {
		return nil, err
	}
	
	// 创建领取记录
	record := &model.RedPacketRecord{
		RecordID:     idutil.OperationIDGenerator(),
		RedPacketID:  redPacketID,
		ReceiverID:   userID,
		Amount:       amount,
		RecvTime:     time.Now(),
		RecvSequence: redPacket.TotalCount - int32(remainCount),
	}
	
	// 异步写入数据库（可以使用 MQ 进一步解耦）
	if err := r.mgo.CreateRedPacketRecord(ctx, record); err != nil {
		// 记录已经在 Redis 中了，数据库写入失败可以通过补偿机制处理
		// TODO: 发送到 MQ 进行异步重试
		return nil, err
	}
	
	// 更新红包剩余数量（从 Redis 同步到 DB）
	newRemainAmount := redPacket.RemainAmount - amount
	newRemainCount := redPacket.RemainCount - 1
	
	if err := r.mgo.UpdateRedPacketRemain(ctx, redPacketID, newRemainAmount, newRemainCount); err != nil {
		// 不影响主流程，记录日志即可
	}
	
	// 如果红包已领完，更新状态并计算手气最佳
	if remainCount == 0 {
		r.mgo.UpdateRedPacketStatus(ctx, redPacketID, model.RedPacketStatusFinished)
		r.calculateLuckiest(ctx, redPacketID)
	}
	
	// 更新用户统计
	r.updateReceiverStatistics(ctx, userID, amount)
	
	// 清除详情缓存
	r.cache.DeleteRedPacketCache(ctx, redPacketID)
	
	return record, nil
}

// calculateAmount 计算领取金额（拼手气红包算法）
func (r *redPacketDatabase) calculateAmount(redPacket *model.RedPacket) int64 {
	if redPacket.PacketType == model.PacketTypeNormal {
		// 普通红包：平均分配
		return redPacket.RemainAmount / int64(redPacket.RemainCount)
	}
	
	// 拼手气红包：二倍均值法
	if redPacket.RemainCount == 1 {
		return redPacket.RemainAmount
	}
	
	// 计算最大可领取金额（剩余金额的2倍均值）
	avg := redPacket.RemainAmount / int64(redPacket.RemainCount)
	maxAmount := avg * 2
	
	// 确保最后一个红包不为0
	if maxAmount > redPacket.RemainAmount - int64(redPacket.RemainCount-1) {
		maxAmount = redPacket.RemainAmount - int64(redPacket.RemainCount-1)
	}
	
	// 随机金额（1分 ~ maxAmount）
	rand.Seed(time.Now().UnixNano())
	amount := rand.Int63n(maxAmount-1) + 1
	
	return amount
}

// calculateLuckiest 计算手气最佳
func (r *redPacketDatabase) calculateLuckiest(ctx context.Context, redPacketID string) error {
	records, err := r.mgo.GetRedPacketRecords(ctx, redPacketID)
	if err != nil || len(records) == 0 {
		return err
	}
	
	// 找出金额最大的记录
	var luckiestRecord *model.RedPacketRecord
	maxAmount := int64(0)
	for _, record := range records {
		if record.Amount > maxAmount {
			maxAmount = record.Amount
			luckiestRecord = record
		}
	}
	
	if luckiestRecord != nil {
		return r.mgo.UpdateRecordLuckiest(ctx, redPacketID, luckiestRecord.RecordID)
	}
	
	return nil
}

// updateReceiverStatistics 更新领取者统计信息
func (r *redPacketDatabase) updateReceiverStatistics(ctx context.Context, userID string, amount int64) error {
	stats, err := r.mgo.GetUserStatistics(ctx, userID)
	if err != nil {
		stats = &model.RedPacketStatistics{UserID: userID}
	}
	
	stats.TotalReceived += amount
	stats.ReceivedCount++
	stats.LastReceivedTime = time.Now()
	
	if err := r.mgo.UpsertStatistics(ctx, stats); err != nil {
		return err
	}
	
	// 清除缓存
	r.cache.DeleteStatisticsCache(ctx, userID)
	return nil
}

// GetRedPacketDetail 获取红包详情
func (r *redPacketDatabase) GetRedPacketDetail(ctx context.Context, redPacketID string) (*model.RedPacket, []*model.RedPacketRecord, error) {
	redPacket, err := r.cache.GetRedPacket(ctx, redPacketID)
	if err != nil {
		return nil, nil, err
	}
	
	records, err := r.mgo.GetRedPacketRecords(ctx, redPacketID)
	if err != nil {
		return nil, nil, err
	}
	
	return redPacket, records, nil
}

// RefundRedPacket 退款红包
func (r *redPacketDatabase) RefundRedPacket(ctx context.Context, redPacketID string, reason string) error {
	redPacket, err := r.mgo.GetRedPacket(ctx, redPacketID)
	if err != nil {
		return err
	}
	
	// 只有过期或未领完的红包才能退款
	if redPacket.Status == model.RedPacketStatusRefunded {
		return errs.ErrArgs.WrapMsg("red packet has been refunded")
	}
	
	if redPacket.Status == model.RedPacketStatusFinished {
		return errs.ErrArgs.WrapMsg("red packet has been fully received, cannot refund")
	}
	
	// 创建退款记录
	refund := &model.RedPacketRefund{
		RefundID:     idutil.OperationIDGenerator(),
		RedPacketID:  redPacketID,
		SenderUserID: redPacket.SenderUserID,
		RefundAmount: redPacket.RemainAmount,
		RefundReason: reason,
		RefundTime:   time.Now(),
		Status:       model.RefundStatusSuccess,
	}
	
	if err := r.mgo.CreateRedPacketRefund(ctx, refund); err != nil {
		return err
	}
	
	// 更新红包状态
	if err := r.mgo.UpdateRedPacketStatus(ctx, redPacketID, model.RedPacketStatusRefunded); err != nil {
		return err
	}
	
	// 清除缓存
	r.cache.DeleteRedPacketCache(ctx, redPacketID)
	
	return nil
}

// GetUserSentRedPackets 获取用户发送的红包列表
func (r *redPacketDatabase) GetUserSentRedPackets(ctx context.Context, userID string, offset, limit int64) ([]*model.RedPacket, int64, error) {
	return r.mgo.GetUserSentRedPackets(ctx, userID, offset, limit)
}

// GetUserReceivedRecords 获取用户领取的红包列表
func (r *redPacketDatabase) GetUserReceivedRecords(ctx context.Context, userID string, offset, limit int64) ([]*model.RedPacketRecord, int64, error) {
	return r.mgo.GetUserReceivedRecords(ctx, userID, offset, limit)
}

// GetConversationRedPackets 获取会话中的红包列表
func (r *redPacketDatabase) GetConversationRedPackets(ctx context.Context, conversationID string, offset, limit int64) ([]*model.RedPacket, int64, error) {
	return r.mgo.GetConversationRedPackets(ctx, conversationID, offset, limit)
}

// GetUserStatistics 获取用户红包统计
func (r *redPacketDatabase) GetUserStatistics(ctx context.Context, userID string) (*model.RedPacketStatistics, error) {
	return r.cache.GetStatistics(ctx, userID)
}

// ProcessExpiredRedPackets 处理过期红包（定时任务调用）
func (r *redPacketDatabase) ProcessExpiredRedPackets(ctx context.Context) error {
	// TODO: 实现定时扫描过期红包并退款的逻辑
	// 这里可以通过查询所有status=1且expire_time < now的红包进行批量退款
	return nil
}

// validateRedPacket 校验红包参数
func (r *redPacketDatabase) validateRedPacket(redPacket *model.RedPacket) error {
	if redPacket.TotalAmount < model.MinRedPacketAmount {
		return errs.ErrArgs.WrapMsg("red packet amount is too small")
	}
	
	if redPacket.TotalAmount > model.MaxRedPacketAmount {
		return errs.ErrArgs.WrapMsg("red packet amount is too large")
	}
	
	if redPacket.TotalCount < model.MinRedPacketCount {
		return errs.ErrArgs.WrapMsg("red packet count is too small")
	}
	
	if redPacket.TotalCount > model.MaxRedPacketCount {
		return errs.ErrArgs.WrapMsg("red packet count is too large")
	}
	
	if redPacket.SessionType != model.SessionTypeSingle && redPacket.SessionType != model.SessionTypeGroup {
		return errs.ErrArgs.WrapMsg("invalid session type")
	}
	
	if redPacket.PacketType != model.PacketTypeNormal && redPacket.PacketType != model.PacketTypeLucky {
		return errs.ErrArgs.WrapMsg("invalid packet type")
	}
	
	// 单聊红包只能有1个
	if redPacket.SessionType == model.SessionTypeSingle && redPacket.TotalCount != 1 {
		return errs.ErrArgs.WrapMsg("single chat red packet count must be 1")
	}
	
	return nil
}
