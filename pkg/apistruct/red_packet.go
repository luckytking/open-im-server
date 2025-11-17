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

package apistruct

// SendRedPacketReq 发送红包请求
type SendRedPacketReq struct {
	RecvID         string `json:"recvID" binding:"required"`         // 接收者ID（单聊为用户ID，群聊为群ID）
	SessionType    int32  `json:"sessionType" binding:"required"`    // 会话类型：1-单聊，3-群聊
	PacketType     int32  `json:"packetType" binding:"required"`     // 红包类型：1-普通红包，2-拼手气红包
	TotalAmount    int64  `json:"totalAmount" binding:"required"`    // 红包总金额（分）
	TotalCount     int32  `json:"totalCount" binding:"required"`     // 红包个数
	Greeting       string `json:"greeting"`                          // 祝福语
	ClientMsgID    string `json:"clientMsgID"`                       // 客户端消息ID
	ConversationID string `json:"conversationID"`                    // 会话ID
}

// SendRedPacketResp 发送红包响应
type SendRedPacketResp struct {
	RedPacketID string `json:"redPacketID"` // 红包ID
	CreateTime  int64  `json:"createTime"`  // 创建时间
	ExpireTime  int64  `json:"expireTime"`  // 过期时间
}

// ReceiveRedPacketReq 领取红包请求
type ReceiveRedPacketReq struct {
	RedPacketID string `json:"redPacketID" binding:"required"` // 红包ID
}

// ReceiveRedPacketResp 领取红包响应
type ReceiveRedPacketResp struct {
	RecordID     string `json:"recordID"`     // 领取记录ID
	Amount       int64  `json:"amount"`       // 领取金额（分）
	RecvTime     int64  `json:"recvTime"`     // 领取时间
	IsLuckiest   bool   `json:"isLuckiest"`   // 是否为手气最佳
	RecvSequence int32  `json:"recvSequence"` // 领取序号
}

// GetRedPacketDetailReq 获取红包详情请求
type GetRedPacketDetailReq struct {
	RedPacketID string `json:"redPacketID" binding:"required"` // 红包ID
}

// GetRedPacketDetailResp 获取红包详情响应
type GetRedPacketDetailResp struct {
	RedPacket *RedPacketInfo        `json:"redPacket"` // 红包信息
	Records   []*RedPacketRecordInfo `json:"records"`   // 领取记录列表
}

// GetUserRedPacketsReq 获取用户红包列表请求
type GetUserRedPacketsReq struct {
	UserID string `json:"userID"` // 用户ID（为空则查询当前用户）
	Offset int64  `json:"offset"` // 偏移量
	Limit  int64  `json:"limit"`  // 数量限制
}

// GetUserRedPacketsResp 获取用户红包列表响应
type GetUserRedPacketsResp struct {
	Total      int64            `json:"total"`      // 总数
	RedPackets []*RedPacketInfo `json:"redPackets"` // 红包列表
}

// GetUserReceivedRecordsReq 获取用户领取记录请求
type GetUserReceivedRecordsReq struct {
	UserID string `json:"userID"` // 用户ID（为空则查询当前用户）
	Offset int64  `json:"offset"` // 偏移量
	Limit  int64  `json:"limit"`  // 数量限制
}

// GetUserReceivedRecordsResp 获取用户领取记录响应
type GetUserReceivedRecordsResp struct {
	Total   int64                   `json:"total"`   // 总数
	Records []*RedPacketRecordInfo `json:"records"` // 领取记录列表
}

// GetUserStatisticsReq 获取用户统计请求
type GetUserStatisticsReq struct {
	UserID string `json:"userID"` // 用户ID（为空则查询当前用户）
}

// GetUserStatisticsResp 获取用户统计响应
type GetUserStatisticsResp struct {
	UserID        string `json:"userID"`        // 用户ID
	TotalSent     int64  `json:"totalSent"`     // 总发送金额（分）
	TotalReceived int64  `json:"totalReceived"` // 总领取金额（分）
	SentCount     int32  `json:"sentCount"`     // 发送红包次数
	ReceivedCount int32  `json:"receivedCount"` // 领取红包次数
	LuckiestCount int32  `json:"luckiestCount"` // 手气最佳次数
}

// RefundRedPacketReq 退款红包请求
type RefundRedPacketReq struct {
	RedPacketID string `json:"redPacketID" binding:"required"` // 红包ID
	Reason      string `json:"reason"`                         // 退款原因
}

// RefundRedPacketResp 退款红包响应
type RefundRedPacketResp struct {
	Success bool `json:"success"` // 是否成功
}

// RedPacketInfo 红包信息
type RedPacketInfo struct {
	RedPacketID    string `json:"redPacketID"`    // 红包ID
	SenderUserID   string `json:"senderUserID"`   // 发送者用户ID
	RecvID         string `json:"recvID"`         // 接收者ID
	SessionType    int32  `json:"sessionType"`    // 会话类型
	PacketType     int32  `json:"packetType"`     // 红包类型
	TotalAmount    int64  `json:"totalAmount"`    // 红包总金额（分）
	TotalCount     int32  `json:"totalCount"`     // 红包总个数
	RemainAmount   int64  `json:"remainAmount"`   // 剩余金额（分）
	RemainCount    int32  `json:"remainCount"`    // 剩余个数
	Greeting       string `json:"greeting"`       // 祝福语
	Status         int32  `json:"status"`         // 状态
	ExpireTime     int64  `json:"expireTime"`     // 过期时间
	CreateTime     int64  `json:"createTime"`     // 创建时间
	ConversationID string `json:"conversationID"` // 会话ID
}

// RedPacketRecordInfo 红包领取记录信息
type RedPacketRecordInfo struct {
	RecordID     string `json:"recordID"`     // 记录ID
	RedPacketID  string `json:"redPacketID"`  // 红包ID
	ReceiverID   string `json:"receiverID"`   // 领取者用户ID
	Amount       int64  `json:"amount"`       // 领取金额（分）
	RecvTime     int64  `json:"recvTime"`     // 领取时间
	IsLuckiest   bool   `json:"isLuckiest"`   // 是否为手气最佳
	RecvSequence int32  `json:"recvSequence"` // 领取序号
}
