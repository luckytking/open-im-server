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

package mgo

import (
	"context"
	"time"

	"github.com/openimsdk/open-im-server/v3/pkg/common/storage/model"
	"github.com/openimsdk/tools/errs"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const (
	RedPacketCollection           = "red_packet"
	RedPacketRecordCollection     = "red_packet_record"
	RedPacketRefundCollection     = "red_packet_refund"
	RedPacketStatisticsCollection = "red_packet_statistics"
)

// RedPacketMgo 红包MongoDB操作接口
type RedPacketMgo interface {
	// 红包操作
	CreateRedPacket(ctx context.Context, redPacket *model.RedPacket) error
	GetRedPacket(ctx context.Context, redPacketID string) (*model.RedPacket, error)
	UpdateRedPacketRemain(ctx context.Context, redPacketID string, remainAmount int64, remainCount int32) error
	UpdateRedPacketStatus(ctx context.Context, redPacketID string, status int32) error
	GetUserSentRedPackets(ctx context.Context, userID string, offset, limit int64) ([]*model.RedPacket, int64, error)
	GetConversationRedPackets(ctx context.Context, conversationID string, offset, limit int64) ([]*model.RedPacket, int64, error)
	
	// 红包记录操作
	CreateRedPacketRecord(ctx context.Context, record *model.RedPacketRecord) error
	GetRedPacketRecords(ctx context.Context, redPacketID string) ([]*model.RedPacketRecord, error)
	GetUserRedPacketRecord(ctx context.Context, redPacketID, userID string) (*model.RedPacketRecord, error)
	GetUserReceivedRecords(ctx context.Context, userID string, offset, limit int64) ([]*model.RedPacketRecord, int64, error)
	UpdateRecordLuckiest(ctx context.Context, redPacketID, recordID string) error
	
	// 红包退款操作
	CreateRedPacketRefund(ctx context.Context, refund *model.RedPacketRefund) error
	GetRedPacketRefund(ctx context.Context, refundID string) (*model.RedPacketRefund, error)
	UpdateRefundStatus(ctx context.Context, refundID string, status int32) error
	
	// 红包统计操作
	UpsertStatistics(ctx context.Context, stats *model.RedPacketStatistics) error
	GetUserStatistics(ctx context.Context, userID string) (*model.RedPacketStatistics, error)
}

type redPacketMgo struct {
	db *mongo.Database
}

func NewRedPacketMongo(db *mongo.Database) (RedPacketMgo, error) {
	return &redPacketMgo{db: db}, nil
}

func (r *redPacketMgo) CreateRedPacket(ctx context.Context, redPacket *model.RedPacket) error {
	coll := r.db.Collection(RedPacketCollection)
	_, err := coll.InsertOne(ctx, redPacket)
	return errs.Wrap(err)
}

func (r *redPacketMgo) GetRedPacket(ctx context.Context, redPacketID string) (*model.RedPacket, error) {
	coll := r.db.Collection(RedPacketCollection)
	var redPacket model.RedPacket
	err := coll.FindOne(ctx, bson.M{"red_packet_id": redPacketID}).Decode(&redPacket)
	if err != nil {
		return nil, errs.Wrap(err)
	}
	return &redPacket, nil
}

func (r *redPacketMgo) UpdateRedPacketRemain(ctx context.Context, redPacketID string, remainAmount int64, remainCount int32) error {
	coll := r.db.Collection(RedPacketCollection)
	update := bson.M{
		"$set": bson.M{
			"remain_amount": remainAmount,
			"remain_count":  remainCount,
			"update_time":   time.Now(),
		},
	}
	_, err := coll.UpdateOne(ctx, bson.M{"red_packet_id": redPacketID}, update)
	return errs.Wrap(err)
}

func (r *redPacketMgo) UpdateRedPacketStatus(ctx context.Context, redPacketID string, status int32) error {
	coll := r.db.Collection(RedPacketCollection)
	update := bson.M{
		"$set": bson.M{
			"status":      status,
			"update_time": time.Now(),
		},
	}
	if status == model.RedPacketStatusRefunded {
		update["$set"].(bson.M)["refund_time"] = time.Now()
	}
	_, err := coll.UpdateOne(ctx, bson.M{"red_packet_id": redPacketID}, update)
	return errs.Wrap(err)
}

func (r *redPacketMgo) GetUserSentRedPackets(ctx context.Context, userID string, offset, limit int64) ([]*model.RedPacket, int64, error) {
	coll := r.db.Collection(RedPacketCollection)
	filter := bson.M{"sender_user_id": userID}
	
	count, err := coll.CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, errs.Wrap(err)
	}
	
	opts := options.Find().
		SetSkip(offset).
		SetLimit(limit).
		SetSort(bson.D{{Key: "create_time", Value: -1}})
	
	cursor, err := coll.Find(ctx, filter, opts)
	if err != nil {
		return nil, 0, errs.Wrap(err)
	}
	defer cursor.Close(ctx)
	
	var redPackets []*model.RedPacket
	if err := cursor.All(ctx, &redPackets); err != nil {
		return nil, 0, errs.Wrap(err)
	}
	
	return redPackets, count, nil
}

func (r *redPacketMgo) GetConversationRedPackets(ctx context.Context, conversationID string, offset, limit int64) ([]*model.RedPacket, int64, error) {
	coll := r.db.Collection(RedPacketCollection)
	filter := bson.M{"conversation_id": conversationID}
	
	count, err := coll.CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, errs.Wrap(err)
	}
	
	opts := options.Find().
		SetSkip(offset).
		SetLimit(limit).
		SetSort(bson.D{{Key: "create_time", Value: -1}})
	
	cursor, err := coll.Find(ctx, filter, opts)
	if err != nil {
		return nil, 0, errs.Wrap(err)
	}
	defer cursor.Close(ctx)
	
	var redPackets []*model.RedPacket
	if err := cursor.All(ctx, &redPackets); err != nil {
		return nil, 0, errs.Wrap(err)
	}
	
	return redPackets, count, nil
}

func (r *redPacketMgo) CreateRedPacketRecord(ctx context.Context, record *model.RedPacketRecord) error {
	coll := r.db.Collection(RedPacketRecordCollection)
	_, err := coll.InsertOne(ctx, record)
	return errs.Wrap(err)
}

func (r *redPacketMgo) GetRedPacketRecords(ctx context.Context, redPacketID string) ([]*model.RedPacketRecord, error) {
	coll := r.db.Collection(RedPacketRecordCollection)
	filter := bson.M{"red_packet_id": redPacketID}
	opts := options.Find().SetSort(bson.D{{Key: "recv_time", Value: 1}})
	
	cursor, err := coll.Find(ctx, filter, opts)
	if err != nil {
		return nil, errs.Wrap(err)
	}
	defer cursor.Close(ctx)
	
	var records []*model.RedPacketRecord
	if err := cursor.All(ctx, &records); err != nil {
		return nil, errs.Wrap(err)
	}
	
	return records, nil
}

func (r *redPacketMgo) GetUserRedPacketRecord(ctx context.Context, redPacketID, userID string) (*model.RedPacketRecord, error) {
	coll := r.db.Collection(RedPacketRecordCollection)
	var record model.RedPacketRecord
	filter := bson.M{
		"red_packet_id": redPacketID,
		"receiver_id":   userID,
	}
	err := coll.FindOne(ctx, filter).Decode(&record)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil
		}
		return nil, errs.Wrap(err)
	}
	return &record, nil
}

func (r *redPacketMgo) GetUserReceivedRecords(ctx context.Context, userID string, offset, limit int64) ([]*model.RedPacketRecord, int64, error) {
	coll := r.db.Collection(RedPacketRecordCollection)
	filter := bson.M{"receiver_id": userID}
	
	count, err := coll.CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, errs.Wrap(err)
	}
	
	opts := options.Find().
		SetSkip(offset).
		SetLimit(limit).
		SetSort(bson.D{{Key: "recv_time", Value: -1}})
	
	cursor, err := coll.Find(ctx, filter, opts)
	if err != nil {
		return nil, 0, errs.Wrap(err)
	}
	defer cursor.Close(ctx)
	
	var records []*model.RedPacketRecord
	if err := cursor.All(ctx, &records); err != nil {
		return nil, 0, errs.Wrap(err)
	}
	
	return records, count, nil
}

func (r *redPacketMgo) UpdateRecordLuckiest(ctx context.Context, redPacketID, recordID string) error {
	coll := r.db.Collection(RedPacketRecordCollection)
	
	// 先将该红包所有记录的is_luckiest设为false
	_, err := coll.UpdateMany(ctx, 
		bson.M{"red_packet_id": redPacketID}, 
		bson.M{"$set": bson.M{"is_luckiest": false}},
	)
	if err != nil {
		return errs.Wrap(err)
	}
	
	// 将指定记录的is_luckiest设为true
	_, err = coll.UpdateOne(ctx,
		bson.M{"record_id": recordID},
		bson.M{"$set": bson.M{"is_luckiest": true}},
	)
	return errs.Wrap(err)
}

func (r *redPacketMgo) CreateRedPacketRefund(ctx context.Context, refund *model.RedPacketRefund) error {
	coll := r.db.Collection(RedPacketRefundCollection)
	_, err := coll.InsertOne(ctx, refund)
	return errs.Wrap(err)
}

func (r *redPacketMgo) GetRedPacketRefund(ctx context.Context, refundID string) (*model.RedPacketRefund, error) {
	coll := r.db.Collection(RedPacketRefundCollection)
	var refund model.RedPacketRefund
	err := coll.FindOne(ctx, bson.M{"refund_id": refundID}).Decode(&refund)
	if err != nil {
		return nil, errs.Wrap(err)
	}
	return &refund, nil
}

func (r *redPacketMgo) UpdateRefundStatus(ctx context.Context, refundID string, status int32) error {
	coll := r.db.Collection(RedPacketRefundCollection)
	update := bson.M{
		"$set": bson.M{
			"status": status,
		},
	}
	_, err := coll.UpdateOne(ctx, bson.M{"refund_id": refundID}, update)
	return errs.Wrap(err)
}

func (r *redPacketMgo) UpsertStatistics(ctx context.Context, stats *model.RedPacketStatistics) error {
	coll := r.db.Collection(RedPacketStatisticsCollection)
	filter := bson.M{"user_id": stats.UserID}
	update := bson.M{
		"$set": bson.M{
			"total_sent":         stats.TotalSent,
			"total_received":     stats.TotalReceived,
			"sent_count":         stats.SentCount,
			"received_count":     stats.ReceivedCount,
			"luckiest_count":     stats.LuckiestCount,
			"last_sent_time":     stats.LastSentTime,
			"last_received_time": stats.LastReceivedTime,
			"update_time":        time.Now(),
		},
	}
	opts := options.Update().SetUpsert(true)
	_, err := coll.UpdateOne(ctx, filter, update, opts)
	return errs.Wrap(err)
}

func (r *redPacketMgo) GetUserStatistics(ctx context.Context, userID string) (*model.RedPacketStatistics, error) {
	coll := r.db.Collection(RedPacketStatisticsCollection)
	var stats model.RedPacketStatistics
	err := coll.FindOne(ctx, bson.M{"user_id": userID}).Decode(&stats)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			// 返回空统计
			return &model.RedPacketStatistics{
				UserID:     userID,
				UpdateTime: time.Now(),
			}, nil
		}
		return nil, errs.Wrap(err)
	}
	return &stats, nil
}
