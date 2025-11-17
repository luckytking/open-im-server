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

package model

import "time"

// RedPacket 红包主表
type RedPacket struct {
	RedPacketID    string    `bson:"red_packet_id" json:"redPacketID"`             // 红包ID
	SenderUserID   string    `bson:"sender_user_id" json:"senderUserID"`           // 发送者用户ID
	RecvID         string    `bson:"recv_id" json:"recvID"`                        // 接收者ID（单聊为用户ID，群聊为群ID）
	SessionType    int32     `bson:"session_type" json:"sessionType"`              // 会话类型：1-单聊，3-群聊
	PacketType     int32     `bson:"packet_type" json:"packetType"`                // 红包类型：1-普通红包，2-拼手气红包
	TotalAmount    int64     `bson:"total_amount" json:"totalAmount"`              // 红包总金额（分）
	TotalCount     int32     `bson:"total_count" json:"totalCount"`                // 红包总个数
	RemainAmount   int64     `bson:"remain_amount" json:"remainAmount"`            // 剩余金额（分）
	RemainCount    int32     `bson:"remain_count" json:"remainCount"`              // 剩余个数
	Greeting       string    `bson:"greeting" json:"greeting"`                     // 红包祝福语
	Status         int32     `bson:"status" json:"status"`                         // 状态：1-未领完，2-已领完，3-已过期，4-已退回
	ExpireTime     time.Time `bson:"expire_time" json:"expireTime"`                // 过期时间（24小时后）
	RefundTime     time.Time `bson:"refund_time,omitempty" json:"refundTime"`      // 退款时间
	CreateTime     time.Time `bson:"create_time" json:"createTime"`                // 创建时间
	UpdateTime     time.Time `bson:"update_time" json:"updateTime"`                // 更新时间
	ClientMsgID    string    `bson:"client_msg_id" json:"clientMsgID"`             // 客户端消息ID
	ServerMsgID    string    `bson:"server_msg_id,omitempty" json:"serverMsgID"`   // 服务端消息ID
	ConversationID string    `bson:"conversation_id" json:"conversationID"`        // 会话ID
}

// RedPacketRecord 红包领取记录表
type RedPacketRecord struct {
	RecordID     string    `bson:"record_id" json:"recordID"`             // 记录ID
	RedPacketID  string    `bson:"red_packet_id" json:"redPacketID"`      // 红包ID
	ReceiverID   string    `bson:"receiver_id" json:"receiverID"`         // 领取者用户ID
	Amount       int64     `bson:"amount" json:"amount"`                  // 领取金额（分）
	RecvTime     time.Time `bson:"recv_time" json:"recvTime"`             // 领取时间
	IsLuckiest   bool      `bson:"is_luckiest" json:"isLuckiest"`         // 是否为手气最佳
	RecvSequence int32     `bson:"recv_sequence" json:"recvSequence"`     // 领取序号
}

// RedPacketRefund 红包退款记录表
type RedPacketRefund struct {
	RefundID     string    `bson:"refund_id" json:"refundID"`             // 退款ID
	RedPacketID  string    `bson:"red_packet_id" json:"redPacketID"`      // 红包ID
	SenderUserID string    `bson:"sender_user_id" json:"senderUserID"`    // 发送者用户ID
	RefundAmount int64     `bson:"refund_amount" json:"refundAmount"`     // 退款金额（分）
	RefundReason string    `bson:"refund_reason" json:"refundReason"`     // 退款原因
	RefundTime   time.Time `bson:"refund_time" json:"refundTime"`         // 退款时间
	Status       int32     `bson:"status" json:"status"`                  // 状态：1-退款中，2-退款成功，3-退款失败
}

// RedPacketStatistics 红包统计信息
type RedPacketStatistics struct {
	UserID            string    `bson:"user_id" json:"userID"`                        // 用户ID
	TotalSent         int64     `bson:"total_sent" json:"totalSent"`                  // 总发送金额（分）
	TotalReceived     int64     `bson:"total_received" json:"totalReceived"`          // 总领取金额（分）
	SentCount         int32     `bson:"sent_count" json:"sentCount"`                  // 发送红包次数
	ReceivedCount     int32     `bson:"received_count" json:"receivedCount"`          // 领取红包次数
	LuckiestCount     int32     `bson:"luckiest_count" json:"luckiestCount"`          // 手气最佳次数
	LastSentTime      time.Time `bson:"last_sent_time,omitempty" json:"lastSentTime"` // 最后发送时间
	LastReceivedTime  time.Time `bson:"last_received_time,omitempty" json:"lastReceivedTime"` // 最后领取时间
	UpdateTime        time.Time `bson:"update_time" json:"updateTime"`                // 更新时间
}

// RedPacket 常量定义
const (
	// SessionType 会话类型
	SessionTypeSingle = 1 // 单聊
	SessionTypeGroup  = 3 // 群聊

	// PacketType 红包类型
	PacketTypeNormal = 1 // 普通红包（固定金额）
	PacketTypeLucky  = 2 // 拼手气红包（随机金额）

	// RedPacket Status 红包状态
	RedPacketStatusActive   = 1 // 未领完
	RedPacketStatusFinished = 2 // 已领完
	RedPacketStatusExpired  = 3 // 已过期
	RedPacketStatusRefunded = 4 // 已退回

	// RefundStatus 退款状态
	RefundStatusPending = 1 // 退款中
	RefundStatusSuccess = 2 // 退款成功
	RefundStatusFailed  = 3 // 退款失败

	// 红包有效期（24小时）
	RedPacketExpireDuration = 24 * time.Hour

	// 红包限制
	MinRedPacketAmount = 1      // 最小红包金额（分）
	MaxRedPacketAmount = 200000 // 最大红包金额（分，即2000元）
	MinRedPacketCount  = 1      // 最小红包个数
	MaxRedPacketCount  = 100    // 最大红包个数（群红包）
)
