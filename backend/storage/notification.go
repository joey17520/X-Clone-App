package storage

import (
	"context"
	"time"

	"github.com/joey17520/x-clone-rn/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type NotificationStorage struct {
	db *mongo.Database
}

func NewNotificationStorage(db *mongo.Database) *NotificationStorage {
	return &NotificationStorage{db: db}
}

type PopulatedNotification struct {
	ID        string                 `bson:"_id,omitempty" json:"id,omitempty"`
	From      map[string]interface{} `bson:"from" json:"from"`
	To        string                 `bson:"to" json:"to"`
	Type      string                 `bson:"type" json:"type"`
	Post      map[string]interface{} `bson:"post,omitempty" json:"post,omitempty"`
	Comment   map[string]interface{} `bson:"comment,omitempty" json:"comment,omitempty"`
	CreatedAt time.Time              `bson:"createdAt" json:"createdAt"`
	UpdatedAt time.Time              `bson:"updatedAt" json:"updatedAt"`
}

func (s *NotificationStorage) GetNotificationsByUserID(userID primitive.ObjectID) ([]PopulatedNotification, error) {
	ctx := context.Background()
	collection := s.db.Collection("notification")

	// 构建聚合管道
	pipeline := mongo.Pipeline{
		// 匹配用户的通知
		{{Key: "$match", Value: bson.M{"to": userID}}},
		// 按创建时间降序排序
		{{Key: "$sort", Value: bson.M{"createdAt": -1}}},
		// 填充from字段（用户信息）- 使用简单的lookup
		{{Key: "$lookup", Value: bson.M{
			"from":         "user",
			"localField":   "from",
			"foreignField": "_id",
			"as":           "from",
		}}},
		// 展开from数组（因为lookup返回的是数组）
		{{Key: "$unwind", Value: bson.M{
			"path":                       "$from",
			"preserveNullAndEmptyArrays": true,
		}}},
		// 填充post字段（帖子信息）
		{{Key: "$lookup", Value: bson.M{
			"from":         "post",
			"localField":   "post",
			"foreignField": "_id",
			"as":           "post",
		}}},
		// 展开post数组
		{{Key: "$unwind", Value: bson.M{
			"path":                       "$post",
			"preserveNullAndEmptyArrays": true,
		}}},
		// 填充comment字段（评论信息）- 使用pipeline避免空对象
		{{Key: "$lookup", Value: bson.M{
			"from": "comment",
			"let":  bson.M{"commentId": "$comment"},
			"pipeline": mongo.Pipeline{
				{{Key: "$match", Value: bson.M{"$expr": bson.M{"$eq": bson.A{"$_id", "$$commentId"}}}}},
				{{Key: "$project", Value: bson.M{
					"id":      bson.M{"$toString": "$_id"},
					"content": 1,
				}}},
			},
			"as": "comment",
		}}},
		// 展开comment数组
		{{Key: "$unwind", Value: bson.M{
			"path":                       "$comment",
			"preserveNullAndEmptyArrays": true,
		}}},
		// 投影字段，确保返回格式与前端接口匹配
		{{Key: "$project", Value: bson.M{
			"_id": bson.M{"$toString": "$_id"},
			"from": bson.M{
				"username":       "$from.userName",
				"firstName":      "$from.firstName",
				"lastName":       "$from.lastName",
				"profilePicture": "$from.profilePicture",
			},
			"to":   bson.M{"$toString": "$to"},
			"type": "$type",
			"post": bson.M{
				"$cond": bson.M{
					"if":   bson.M{"$eq": bson.A{"$post", nil}},
					"then": "$$REMOVE",
					"else": bson.M{
						"id":      bson.M{"$toString": "$post._id"},
						"content": "$post.content",
						"image":   "$post.image",
					},
				},
			},
			"comment": bson.M{
				"$cond": bson.M{
					"if":   bson.M{"$ne": bson.A{"$comment", nil}},
					"then": "$comment",
					"else": "$$REMOVE",
				},
			},
			"createdAt": 1,
			"updatedAt": 1,
		}}},
	}

	cursor, err := collection.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var notifications []PopulatedNotification
	if err := cursor.All(ctx, &notifications); err != nil {
		return nil, err
	}

	return notifications, nil
}

// DeleteNotificationByID 根据通知ID和用户ID删除通知
func (s *NotificationStorage) DeleteNotificationByID(notificationID, userID primitive.ObjectID) error {
	ctx := context.Background()
	collection := s.db.Collection("notification")

	// 构建查询条件：通知ID和接收者用户ID必须匹配
	filter := bson.M{
		"_id": notificationID,
		"to":  userID,
	}

	result, err := collection.DeleteOne(ctx, filter)
	if err != nil {
		return err
	}

	// 如果没有删除任何文档，说明通知不存在或用户无权删除
	if result.DeletedCount == 0 {
		return mongo.ErrNoDocuments
	}

	return nil
}

// CreateNotification 创建通知
func (s *NotificationStorage) CreateNotification(notification *models.Notification) (*models.Notification, error) {
	ctx := context.Background()
	collection := s.db.Collection("notification")

	// 设置创建和更新时间
	notification.CreatedAt = time.Now()
	notification.UpdatedAt = time.Now()

	// 插入通知
	result, err := collection.InsertOne(ctx, notification)
	if err != nil {
		return nil, err
	}

	// 设置生成的ID
	notification.ID = result.InsertedID.(primitive.ObjectID)

	return notification, nil
}
