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

package redpacket

import (
	"context"
	"time"

	"github.com/openimsdk/open-im-server/v3/pkg/common/config"
	"github.com/openimsdk/open-im-server/v3/pkg/common/storage/cache/redis"
	"github.com/openimsdk/open-im-server/v3/pkg/common/storage/controller"
	"github.com/openimsdk/open-im-server/v3/pkg/common/storage/database/mgo"
	"github.com/openimsdk/open-im-server/v3/pkg/common/storage/model"
	"github.com/openimsdk/open-im-server/v3/pkg/common/webhook"
	"github.com/openimsdk/open-im-server/v3/pkg/rpcli"
	"github.com/openimsdk/tools/db/mongoutil"
	"github.com/openimsdk/tools/db/redisutil"
	"github.com/openimsdk/tools/discovery"
	"github.com/openimsdk/tools/errs"
	"github.com/openimsdk/tools/log"
	"github.com/openimsdk/tools/mcontext"
	"google.golang.org/grpc"
)

type redPacketServer struct {
	db                 controller.RedPacketDatabase
	config             *Config
	webhookClient      *webhook.Client
	userClient         *rpcli.UserClient
	msgClient          *rpcli.MsgClient
	groupClient        *rpcli.GroupClient
	conversationClient *rpcli.ConversationClient
	notificationSender *RedPacketNotificationSender
}

type Config struct {
	RpcConfig          config.RedPacket
	RedisConfig        config.Redis
	MongodbConfig      config.Mongo
	NotificationConfig config.Notification
	Share              config.Share
	WebhooksConfig     config.Webhooks
	LocalCacheConfig   config.LocalCache
	Discovery          config.Discovery
}

func Start(ctx context.Context, config *Config, client discovery.SvcDiscoveryRegistry, server *grpc.Server) error {
	// 初始化MongoDB
	mgocli, err := mongoutil.NewMongoDB(ctx, config.MongodbConfig.Build())
	if err != nil {
		return err
	}

	// 初始化Redis
	rdb, err := redisutil.NewRedisClient(ctx, config.RedisConfig.Build())
	if err != nil {
		return err
	}

	// 初始化红包MongoDB操作
	redPacketMgo, err := mgo.NewRedPacketMongo(mgocli.GetDB())
	if err != nil {
		return err
	}

	// 初始化红包缓存
	redPacketCache := redis.NewRedPacketCache(rdb, redPacketMgo)

	// 初始化红包数据库控制器
	redPacketDB := controller.NewRedPacketDatabase(redPacketCache, redPacketMgo)

	// 获取其他服务连接
	userConn, err := client.GetConn(ctx, config.Share.RpcRegisterName.User)
	if err != nil {
		return err
	}
	msgConn, err := client.GetConn(ctx, config.Share.RpcRegisterName.Msg)
	if err != nil {
		return err
	}
	groupConn, err := client.GetConn(ctx, config.Share.RpcRegisterName.Group)
	if err != nil {
		return err
	}
	conversationConn, err := client.GetConn(ctx, config.Share.RpcRegisterName.Conversation)
	if err != nil {
		return err
	}

	// 初始化服务
	s := &redPacketServer{
		db:                 redPacketDB,
		config:             config,
		webhookClient:      webhook.NewWebhookClient(config.WebhooksConfig.URL),
		userClient:         rpcli.NewUserClient(userConn),
		msgClient:          rpcli.NewMsgClient(msgConn),
		groupClient:        rpcli.NewGroupClient(groupConn),
		conversationClient: rpcli.NewConversationClient(conversationConn),
	}

	// 初始化通知发送器
	s.notificationSender = NewRedPacketNotificationSender(config, s.msgClient, s.userClient)

	// 注册服务（这里使用普通的grpc注册，实际应该使用protobuf生成的注册方法）
	// redpacket.RegisterRedPacketServer(server, s)

	log.CInfo(ctx, "Red Packet RPC server started successfully")
	return nil
}

// SendRedPacket 发送红包
func (s *redPacketServer) SendRedPacket(ctx context.Context, req *SendRedPacketReq) (*SendRedPacketResp, error) {
	opUserID := mcontext.GetOpUserID(ctx)

	// 构建红包对象
	redPacket := &model.RedPacket{
		SenderUserID:   opUserID,
		RecvID:         req.RecvID,
		SessionType:    req.SessionType,
		PacketType:     req.PacketType,
		TotalAmount:    req.TotalAmount,
		TotalCount:     req.TotalCount,
		Greeting:       req.Greeting,
		ClientMsgID:    req.ClientMsgID,
		ConversationID: req.ConversationID,
	}

	// 创建红包
	if err := s.db.CreateRedPacket(ctx, redPacket); err != nil {
		log.ZError(ctx, "create red packet failed", err)
		return nil, err
	}

	// 发送红包消息通知
	if err := s.notificationSender.SendRedPacketNotification(ctx, redPacket); err != nil {
		log.ZWarn(ctx, "send red packet notification failed", err)
	}

	return &SendRedPacketResp{
		RedPacketID: redPacket.RedPacketID,
		CreateTime:  redPacket.CreateTime.Unix(),
		ExpireTime:  redPacket.ExpireTime.Unix(),
	}, nil
}

// ReceiveRedPacket 领取红包
func (s *redPacketServer) ReceiveRedPacket(ctx context.Context, req *ReceiveRedPacketReq) (*ReceiveRedPacketResp, error) {
	opUserID := mcontext.GetOpUserID(ctx)

	// 领取红包
	record, err := s.db.ReceiveRedPacket(ctx, req.RedPacketID, opUserID)
	if err != nil {
		log.ZError(ctx, "receive red packet failed", err, "redPacketID", req.RedPacketID, "userID", opUserID)
		return nil, err
	}

	// 获取红包信息
	redPacket, _, err := s.db.GetRedPacketDetail(ctx, req.RedPacketID)
	if err != nil {
		log.ZWarn(ctx, "get red packet detail failed", err)
	}

	// 发送领取通知
	if redPacket != nil {
		if err := s.notificationSender.ReceiveRedPacketNotification(ctx, redPacket, record); err != nil {
			log.ZWarn(ctx, "send receive notification failed", err)
		}
	}

	return &ReceiveRedPacketResp{
		RecordID:     record.RecordID,
		Amount:       record.Amount,
		RecvTime:     record.RecvTime.Unix(),
		IsLuckiest:   record.IsLuckiest,
		RecvSequence: record.RecvSequence,
	}, nil
}

// GetRedPacketDetail 获取红包详情
func (s *redPacketServer) GetRedPacketDetail(ctx context.Context, req *GetRedPacketDetailReq) (*GetRedPacketDetailResp, error) {
	redPacket, records, err := s.db.GetRedPacketDetail(ctx, req.RedPacketID)
	if err != nil {
		return nil, err
	}

	resp := &GetRedPacketDetailResp{
		RedPacket: convertRedPacketToProto(redPacket),
		Records:   make([]*RedPacketRecordInfo, 0, len(records)),
	}

	for _, record := range records {
		resp.Records = append(resp.Records, convertRecordToProto(record))
	}

	return resp, nil
}

// GetUserSentRedPackets 获取用户发送的红包列表
func (s *redPacketServer) GetUserSentRedPackets(ctx context.Context, req *GetUserRedPacketsReq) (*GetUserRedPacketsResp, error) {
	opUserID := mcontext.GetOpUserID(ctx)
	userID := req.UserID
	if userID == "" {
		userID = opUserID
	}

	redPackets, total, err := s.db.GetUserSentRedPackets(ctx, userID, req.Offset, req.Limit)
	if err != nil {
		return nil, err
	}

	resp := &GetUserRedPacketsResp{
		Total:      total,
		RedPackets: make([]*RedPacketInfo, 0, len(redPackets)),
	}

	for _, rp := range redPackets {
		resp.RedPackets = append(resp.RedPackets, convertRedPacketToProto(rp))
	}

	return resp, nil
}

// GetUserReceivedRecords 获取用户领取的红包列表
func (s *redPacketServer) GetUserReceivedRecords(ctx context.Context, req *GetUserReceivedRecordsReq) (*GetUserReceivedRecordsResp, error) {
	opUserID := mcontext.GetOpUserID(ctx)
	userID := req.UserID
	if userID == "" {
		userID = opUserID
	}

	records, total, err := s.db.GetUserReceivedRecords(ctx, userID, req.Offset, req.Limit)
	if err != nil {
		return nil, err
	}

	resp := &GetUserReceivedRecordsResp{
		Total:   total,
		Records: make([]*RedPacketRecordInfo, 0, len(records)),
	}

	for _, record := range records {
		resp.Records = append(resp.Records, convertRecordToProto(record))
	}

	return resp, nil
}

// RefundRedPacket 退款红包
func (s *redPacketServer) RefundRedPacket(ctx context.Context, req *RefundRedPacketReq) (*RefundRedPacketResp, error) {
	if err := s.db.RefundRedPacket(ctx, req.RedPacketID, req.Reason); err != nil {
		return nil, err
	}

	return &RefundRedPacketResp{Success: true}, nil
}

// GetUserStatistics 获取用户红包统计
func (s *redPacketServer) GetUserStatistics(ctx context.Context, req *GetUserStatisticsReq) (*GetUserStatisticsResp, error) {
	opUserID := mcontext.GetOpUserID(ctx)
	userID := req.UserID
	if userID == "" {
		userID = opUserID
	}

	stats, err := s.db.GetUserStatistics(ctx, userID)
	if err != nil {
		return nil, err
	}

	return &GetUserStatisticsResp{
		UserID:        stats.UserID,
		TotalSent:     stats.TotalSent,
		TotalReceived: stats.TotalReceived,
		SentCount:     stats.SentCount,
		ReceivedCount: stats.ReceivedCount,
		LuckiestCount: stats.LuckiestCount,
	}, nil
}

// 辅助转换函数
func convertRedPacketToProto(rp *model.RedPacket) *RedPacketInfo {
	return &RedPacketInfo{
		RedPacketID:    rp.RedPacketID,
		SenderUserID:   rp.SenderUserID,
		RecvID:         rp.RecvID,
		SessionType:    rp.SessionType,
		PacketType:     rp.PacketType,
		TotalAmount:    rp.TotalAmount,
		TotalCount:     rp.TotalCount,
		RemainAmount:   rp.RemainAmount,
		RemainCount:    rp.RemainCount,
		Greeting:       rp.Greeting,
		Status:         rp.Status,
		ExpireTime:     rp.ExpireTime.Unix(),
		CreateTime:     rp.CreateTime.Unix(),
		ConversationID: rp.ConversationID,
	}
}

func convertRecordToProto(record *model.RedPacketRecord) *RedPacketRecordInfo {
	return &RedPacketRecordInfo{
		RecordID:     record.RecordID,
		RedPacketID:  record.RedPacketID,
		ReceiverID:   record.ReceiverID,
		Amount:       record.Amount,
		RecvTime:     record.RecvTime.Unix(),
		IsLuckiest:   record.IsLuckiest,
		RecvSequence: record.RecvSequence,
	}
}

// Request/Response 结构体定义（实际应该由protobuf生成）

type SendRedPacketReq struct {
	RecvID         string
	SessionType    int32
	PacketType     int32
	TotalAmount    int64
	TotalCount     int32
	Greeting       string
	ClientMsgID    string
	ConversationID string
}

type SendRedPacketResp struct {
	RedPacketID string
	CreateTime  int64
	ExpireTime  int64
}

type ReceiveRedPacketReq struct {
	RedPacketID string
}

type ReceiveRedPacketResp struct {
	RecordID     string
	Amount       int64
	RecvTime     int64
	IsLuckiest   bool
	RecvSequence int32
}

type GetRedPacketDetailReq struct {
	RedPacketID string
}

type GetRedPacketDetailResp struct {
	RedPacket *RedPacketInfo
	Records   []*RedPacketRecordInfo
}

type GetUserRedPacketsReq struct {
	UserID string
	Offset int64
	Limit  int64
}

type GetUserRedPacketsResp struct {
	Total      int64
	RedPackets []*RedPacketInfo
}

type GetUserReceivedRecordsReq struct {
	UserID string
	Offset int64
	Limit  int64
}

type GetUserReceivedRecordsResp struct {
	Total   int64
	Records []*RedPacketRecordInfo
}

type RefundRedPacketReq struct {
	RedPacketID string
	Reason      string
}

type RefundRedPacketResp struct {
	Success bool
}

type GetUserStatisticsReq struct {
	UserID string
}

type GetUserStatisticsResp struct {
	UserID        string
	TotalSent     int64
	TotalReceived int64
	SentCount     int32
	ReceivedCount int32
	LuckiestCount int32
}

type RedPacketInfo struct {
	RedPacketID    string
	SenderUserID   string
	RecvID         string
	SessionType    int32
	PacketType     int32
	TotalAmount    int64
	TotalCount     int32
	RemainAmount   int64
	RemainCount    int32
	Greeting       string
	Status         int32
	ExpireTime     int64
	CreateTime     int64
	ConversationID string
}

type RedPacketRecordInfo struct {
	RecordID     string
	RedPacketID  string
	ReceiverID   string
	Amount       int64
	RecvTime     int64
	IsLuckiest   bool
	RecvSequence int32
}
