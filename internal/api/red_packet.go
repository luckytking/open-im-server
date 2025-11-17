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

package api

import (
	"github.com/gin-gonic/gin"
	"github.com/openimsdk/open-im-server/v3/internal/rpc/redpacket"
	"github.com/openimsdk/open-im-server/v3/pkg/apistruct"
	"github.com/openimsdk/tools/apiresp"
	"github.com/openimsdk/tools/errs"
	"github.com/openimsdk/tools/mcontext"
)

type RedPacketApi struct {
	// TODO: 这里应该使用 RPC 客户端，暂时直接引用内部实现
	// redPacketClient redpacket.RedPacketClient
}

func NewRedPacketApi() *RedPacketApi {
	return &RedPacketApi{}
}

// SendRedPacket 发送红包
// @Summary 发送红包
// @Description 发送红包到单聊或群聊
// @Tags 红包模块
// @Accept json
// @Produce json
// @Param token header string true "用户token"
// @Param req body apistruct.SendRedPacketReq true "发送红包请求"
// @Success 200 {object} apistruct.SendRedPacketResp
// @Router /red_packet/send [post]
func (r *RedPacketApi) SendRedPacket(c *gin.Context) {
	var req apistruct.SendRedPacketReq
	if err := c.BindJSON(&req); err != nil {
		apiresp.GinError(c, errs.ErrArgs.WithDetail(err.Error()))
		return
	}

	// 参数校验
	if req.RecvID == "" {
		apiresp.GinError(c, errs.ErrArgs.WithDetail("recvID is required"))
		return
	}

	if req.TotalAmount <= 0 {
		apiresp.GinError(c, errs.ErrArgs.WithDetail("totalAmount must be greater than 0"))
		return
	}

	if req.TotalCount <= 0 {
		apiresp.GinError(c, errs.ErrArgs.WithDetail("totalCount must be greater than 0"))
		return
	}

	rpcReq := &redpacket.SendRedPacketReq{
		RecvID:         req.RecvID,
		SessionType:    req.SessionType,
		PacketType:     req.PacketType,
		TotalAmount:    req.TotalAmount,
		TotalCount:     req.TotalCount,
		Greeting:       req.Greeting,
		ClientMsgID:    req.ClientMsgID,
		ConversationID: req.ConversationID,
	}

	// TODO: 调用RPC服务
	// resp, err := r.redPacketClient.SendRedPacket(c, rpcReq)
	resp := &redpacket.SendRedPacketResp{
		RedPacketID: "mock_red_packet_id",
		CreateTime:  0,
		ExpireTime:  0,
	}

	apiresp.GinSuccess(c, apistruct.SendRedPacketResp{
		RedPacketID: resp.RedPacketID,
		CreateTime:  resp.CreateTime,
		ExpireTime:  resp.ExpireTime,
	})
}

// ReceiveRedPacket 领取红包
// @Summary 领取红包
// @Description 用户领取红包
// @Tags 红包模块
// @Accept json
// @Produce json
// @Param token header string true "用户token"
// @Param req body apistruct.ReceiveRedPacketReq true "领取红包请求"
// @Success 200 {object} apistruct.ReceiveRedPacketResp
// @Router /red_packet/receive [post]
func (r *RedPacketApi) ReceiveRedPacket(c *gin.Context) {
	var req apistruct.ReceiveRedPacketReq
	if err := c.BindJSON(&req); err != nil {
		apiresp.GinError(c, errs.ErrArgs.WithDetail(err.Error()))
		return
	}

	if req.RedPacketID == "" {
		apiresp.GinError(c, errs.ErrArgs.WithDetail("redPacketID is required"))
		return
	}

	rpcReq := &redpacket.ReceiveRedPacketReq{
		RedPacketID: req.RedPacketID,
	}

	// TODO: 调用RPC服务
	// resp, err := r.redPacketClient.ReceiveRedPacket(c, rpcReq)
	resp := &redpacket.ReceiveRedPacketResp{}

	apiresp.GinSuccess(c, apistruct.ReceiveRedPacketResp{
		RecordID:     resp.RecordID,
		Amount:       resp.Amount,
		RecvTime:     resp.RecvTime,
		IsLuckiest:   resp.IsLuckiest,
		RecvSequence: resp.RecvSequence,
	})
}

// GetRedPacketDetail 获取红包详情
// @Summary 获取红包详情
// @Description 获取红包详细信息及领取记录
// @Tags 红包模块
// @Accept json
// @Produce json
// @Param token header string true "用户token"
// @Param req body apistruct.GetRedPacketDetailReq true "获取红包详情请求"
// @Success 200 {object} apistruct.GetRedPacketDetailResp
// @Router /red_packet/detail [post]
func (r *RedPacketApi) GetRedPacketDetail(c *gin.Context) {
	var req apistruct.GetRedPacketDetailReq
	if err := c.BindJSON(&req); err != nil {
		apiresp.GinError(c, errs.ErrArgs.WithDetail(err.Error()))
		return
	}

	if req.RedPacketID == "" {
		apiresp.GinError(c, errs.ErrArgs.WithDetail("redPacketID is required"))
		return
	}

	rpcReq := &redpacket.GetRedPacketDetailReq{
		RedPacketID: req.RedPacketID,
	}

	// TODO: 调用RPC服务
	// resp, err := r.redPacketClient.GetRedPacketDetail(c, rpcReq)
	resp := &redpacket.GetRedPacketDetailResp{}

	apiresp.GinSuccess(c, resp)
}

// GetUserSentRedPackets 获取用户发送的红包列表
// @Summary 获取用户发送的红包列表
// @Description 分页获取用户发送的红包列表
// @Tags 红包模块
// @Accept json
// @Produce json
// @Param token header string true "用户token"
// @Param req body apistruct.GetUserRedPacketsReq true "获取红包列表请求"
// @Success 200 {object} apistruct.GetUserRedPacketsResp
// @Router /red_packet/sent_list [post]
func (r *RedPacketApi) GetUserSentRedPackets(c *gin.Context) {
	var req apistruct.GetUserRedPacketsReq
	if err := c.BindJSON(&req); err != nil {
		apiresp.GinError(c, errs.ErrArgs.WithDetail(err.Error()))
		return
	}

	userID := mcontext.GetOpUserID(c)
	if req.UserID == "" {
		req.UserID = userID
	}

	rpcReq := &redpacket.GetUserRedPacketsReq{
		UserID: req.UserID,
		Offset: req.Offset,
		Limit:  req.Limit,
	}

	// TODO: 调用RPC服务
	// resp, err := r.redPacketClient.GetUserSentRedPackets(c, rpcReq)
	resp := &redpacket.GetUserRedPacketsResp{}

	apiresp.GinSuccess(c, resp)
}

// GetUserReceivedRecords 获取用户领取的红包记录
// @Summary 获取用户领取的红包记录
// @Description 分页获取用户领取的红包记录
// @Tags 红包模块
// @Accept json
// @Produce json
// @Param token header string true "用户token"
// @Param req body apistruct.GetUserReceivedRecordsReq true "获取领取记录请求"
// @Success 200 {object} apistruct.GetUserReceivedRecordsResp
// @Router /red_packet/received_list [post]
func (r *RedPacketApi) GetUserReceivedRecords(c *gin.Context) {
	var req apistruct.GetUserReceivedRecordsReq
	if err := c.BindJSON(&req); err != nil {
		apiresp.GinError(c, errs.ErrArgs.WithDetail(err.Error()))
		return
	}

	userID := mcontext.GetOpUserID(c)
	if req.UserID == "" {
		req.UserID = userID
	}

	rpcReq := &redpacket.GetUserReceivedRecordsReq{
		UserID: req.UserID,
		Offset: req.Offset,
		Limit:  req.Limit,
	}

	// TODO: 调用RPC服务
	// resp, err := r.redPacketClient.GetUserReceivedRecords(c, rpcReq)
	resp := &redpacket.GetUserReceivedRecordsResp{}

	apiresp.GinSuccess(c, resp)
}

// GetUserStatistics 获取用户红包统计
// @Summary 获取用户红包统计
// @Description 获取用户的红包收发统计信息
// @Tags 红包模块
// @Accept json
// @Produce json
// @Param token header string true "用户token"
// @Param req body apistruct.GetUserStatisticsReq true "获取统计请求"
// @Success 200 {object} apistruct.GetUserStatisticsResp
// @Router /red_packet/statistics [post]
func (r *RedPacketApi) GetUserStatistics(c *gin.Context) {
	var req apistruct.GetUserStatisticsReq
	if err := c.BindJSON(&req); err != nil {
		apiresp.GinError(c, errs.ErrArgs.WithDetail(err.Error()))
		return
	}

	userID := mcontext.GetOpUserID(c)
	if req.UserID == "" {
		req.UserID = userID
	}

	rpcReq := &redpacket.GetUserStatisticsReq{
		UserID: req.UserID,
	}

	// TODO: 调用RPC服务
	// resp, err := r.redPacketClient.GetUserStatistics(c, rpcReq)
	resp := &redpacket.GetUserStatisticsResp{}

	apiresp.GinSuccess(c, resp)
}

// RefundRedPacket 退款红包
// @Summary 退款红包
// @Description 退款过期或未领完的红包
// @Tags 红包模块
// @Accept json
// @Produce json
// @Param token header string true "用户token"
// @Param req body apistruct.RefundRedPacketReq true "退款请求"
// @Success 200 {object} apistruct.RefundRedPacketResp
// @Router /red_packet/refund [post]
func (r *RedPacketApi) RefundRedPacket(c *gin.Context) {
	var req apistruct.RefundRedPacketReq
	if err := c.BindJSON(&req); err != nil {
		apiresp.GinError(c, errs.ErrArgs.WithDetail(err.Error()))
		return
	}

	if req.RedPacketID == "" {
		apiresp.GinError(c, errs.ErrArgs.WithDetail("redPacketID is required"))
		return
	}

	rpcReq := &redpacket.RefundRedPacketReq{
		RedPacketID: req.RedPacketID,
		Reason:      req.Reason,
	}

	// TODO: 调用RPC服务
	// resp, err := r.redPacketClient.RefundRedPacket(c, rpcReq)
	resp := &redpacket.RefundRedPacketResp{}

	apiresp.GinSuccess(c, resp)
}
