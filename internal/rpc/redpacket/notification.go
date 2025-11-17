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
	"encoding/json"
	"fmt"

	"github.com/openimsdk/open-im-server/v3/pkg/common/config"
	"github.com/openimsdk/open-im-server/v3/pkg/common/storage/model"
	"github.com/openimsdk/open-im-server/v3/pkg/notification"
	"github.com/openimsdk/open-im-server/v3/pkg/rpcli"
	"github.com/openimsdk/protocol/constant"
	"github.com/openimsdk/protocol/msg"
	"github.com/openimsdk/protocol/sdkws"
	"github.com/openimsdk/tools/log"
	"github.com/openimsdk/tools/utils/idutil"
)

// 红包消息自定义类型（需要在constant中添加）
const (
	RedPacketNotification        = 2001 // 红包消息通知
	ReceiveRedPacketNotification = 2002 // 领取红包通知
	RefundRedPacketNotification  = 2003 // 退款红包通知
)

type RedPacketNotificationSender struct {
	*rpcclient.NotificationSender
	msgClient  *rpcli.MsgClient
	userClient *rpcli.UserClient
}

func NewRedPacketNotificationSender(config *Config, msgClient *rpcli.MsgClient, userClient *rpcli.UserClient) *RedPacketNotificationSender {
	return &RedPacketNotificationSender{
		NotificationSender: rpcclient.NewNotificationSender(&config.NotificationConfig,
			rpcclient.WithRpcClient(func(ctx context.Context, req *msg.SendMsgReq) (*msg.SendMsgResp, error) {
				return msgClient.SendMsg(ctx, req)
			}),
		),
		msgClient:  msgClient,
		userClient: userClient,
	}
}

// SendRedPacketNotification 发送红包消息通知
func (s *RedPacketNotificationSender) SendRedPacketNotification(ctx context.Context, redPacket *model.RedPacket) error {
	// 构建红包消息内容
	redPacketContent := &RedPacketMessageContent{
		RedPacketID:  redPacket.RedPacketID,
		SenderUserID: redPacket.SenderUserID,
		PacketType:   redPacket.PacketType,
		TotalAmount:  redPacket.TotalAmount,
		TotalCount:   redPacket.TotalCount,
		Greeting:     redPacket.Greeting,
		ExpireTime:   redPacket.ExpireTime.Unix(),
	}

	contentBytes, err := json.Marshal(redPacketContent)
	if err != nil {
		log.ZError(ctx, "marshal red packet content failed", err)
		return err
	}

	// 构建消息体
	msgData := &sdkws.MsgData{
		SendID:         redPacket.SenderUserID,
		RecvID:         redPacket.RecvID,
		GroupID:        "",
		ClientMsgID:    redPacket.ClientMsgID,
		SessionType:    redPacket.SessionType,
		MsgFrom:        constant.UserMsgType,
		ContentType:    constant.Custom, // 使用自定义消息类型
		Content:        contentBytes,
		CreateTime:     redPacket.CreateTime.UnixMilli(),
		Options:        &sdkws.MsgOptions{},
		OfflinePushInfo: &sdkws.OfflinePushInfo{
			Title: "红包消息",
			Desc:  fmt.Sprintf("%s给你发了一个红包", redPacket.SenderUserID),
		},
	}

	if redPacket.SessionType == model.SessionTypeGroup {
		msgData.GroupID = redPacket.RecvID
	}

	// 发送消息
	req := &msg.SendMsgReq{MsgData: msgData}
	_, err = s.msgClient.SendMsg(ctx, req)
	if err != nil {
		log.ZError(ctx, "send red packet message failed", err)
		return err
	}

	return nil
}

// ReceiveRedPacketNotification 领取红包通知
func (s *RedPacketNotificationSender) ReceiveRedPacketNotification(ctx context.Context, redPacket *model.RedPacket, record *model.RedPacketRecord) error {
	// 构建领取通知内容
	receiveContent := &ReceiveRedPacketTips{
		RedPacketID:  redPacket.RedPacketID,
		ReceiverID:   record.ReceiverID,
		Amount:       record.Amount,
		RecvTime:     record.RecvTime.Unix(),
		RemainCount:  redPacket.RemainCount - 1,
		RemainAmount: redPacket.RemainAmount - record.Amount,
		IsLuckiest:   record.IsLuckiest,
	}

	contentBytes, err := json.Marshal(receiveContent)
	if err != nil {
		return err
	}

	// 发送系统通知给发送者
	notification := &sdkws.NotificationElem{
		Detail: string(contentBytes),
	}

	notificationBytes, _ := json.Marshal(notification)

	msgData := &sdkws.MsgData{
		SendID:      constant.SystemNotificationUserID,
		RecvID:      redPacket.SenderUserID,
		ClientMsgID: idutil.OperationIDGenerator(),
		SessionType: constant.SingleChatType,
		MsgFrom:     constant.SysMsgType,
		ContentType: constant.AdvancedText,
		Content:     notificationBytes,
		CreateTime:  record.RecvTime.UnixMilli(),
	}

	req := &msg.SendMsgReq{MsgData: msgData}
	_, err = s.msgClient.SendMsg(ctx, req)
	
	return err
}

// RefundRedPacketNotification 退款通知
func (s *RedPacketNotificationSender) RefundRedPacketNotification(ctx context.Context, redPacket *model.RedPacket, refundAmount int64) error {
	refundContent := &RefundRedPacketTips{
		RedPacketID:  redPacket.RedPacketID,
		RefundAmount: refundAmount,
		RefundReason: "红包已过期",
	}

	contentBytes, err := json.Marshal(refundContent)
	if err != nil {
		return err
	}

	notification := &sdkws.NotificationElem{
		Detail: string(contentBytes),
	}

	notificationBytes, _ := json.Marshal(notification)

	msgData := &sdkws.MsgData{
		SendID:      constant.SystemNotificationUserID,
		RecvID:      redPacket.SenderUserID,
		ClientMsgID: idutil.OperationIDGenerator(),
		SessionType: constant.SingleChatType,
		MsgFrom:     constant.SysMsgType,
		ContentType: constant.AdvancedText,
		Content:     notificationBytes,
		CreateTime:  redPacket.RefundTime.UnixMilli(),
	}

	req := &msg.SendMsgReq{MsgData: msgData}
	_, err = s.msgClient.SendMsg(ctx, req)

	return err
}

// 红包消息内容结构
type RedPacketMessageContent struct {
	RedPacketID  string `json:"redPacketID"`
	SenderUserID string `json:"senderUserID"`
	PacketType   int32  `json:"packetType"`
	TotalAmount  int64  `json:"totalAmount"`
	TotalCount   int32  `json:"totalCount"`
	Greeting     string `json:"greeting"`
	ExpireTime   int64  `json:"expireTime"`
}

// 领取红包通知结构
type ReceiveRedPacketTips struct {
	RedPacketID  string `json:"redPacketID"`
	ReceiverID   string `json:"receiverID"`
	Amount       int64  `json:"amount"`
	RecvTime     int64  `json:"recvTime"`
	RemainCount  int32  `json:"remainCount"`
	RemainAmount int64  `json:"remainAmount"`
	IsLuckiest   bool   `json:"isLuckiest"`
}

// 退款通知结构
type RefundRedPacketTips struct {
	RedPacketID  string `json:"redPacketID"`
	RefundAmount int64  `json:"refundAmount"`
	RefundReason string `json:"refundReason"`
}
