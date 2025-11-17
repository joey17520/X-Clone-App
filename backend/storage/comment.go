package storage

import (
	"context"
	"time"

	"github.com/joey17520/x-clone-rn/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type CommentStorage struct {
	db *mongo.Database
}

func NewCommentStorage(db *mongo.Database) *CommentStorage {
	return &CommentStorage{db: db}
}

type PopulatedComment struct {
	ID        primitive.ObjectID   `bson:"_id,omitempty" json:"id,omitempty"`
	UserID    primitive.ObjectID   `bson:"userId" json:"userId"`
	PostID    primitive.ObjectID   `bson:"postId" json:"postId"`
	Content   string               `bson:"content" json:"content"`
	Likes     []primitive.ObjectID `bson:"likes,omitempty" json:"likes,omitempty"`
	CreatedAt time.Time            `bson:"createdAt" json:"createdAt"`
	UpdatedAt time.Time            `bson:"updatedAt" json:"updatedAt"`
	User      models.User          `bson:"user" json:"user"`
}

func (s *CommentStorage) GetCommentsByPostID(postID primitive.ObjectID) ([]PopulatedComment, error) {
	ctx := context.Background()
	collection := s.db.Collection("comment")

	// 构建聚合管道
	pipeline := mongo.Pipeline{
		// 匹配帖子的评论
		{{Key: "$match", Value: bson.M{"postId": postID}}},
		// 按创建时间降序排序
		{{Key: "$sort", Value: bson.M{"createdAt": -1}}},
		// 填充user字段（用户信息）
		{{Key: "$lookup", Value: bson.M{
			"from":         "users",
			"localField":   "userId",
			"foreignField": "_id",
			"as":           "user",
		}}},
		// 展开user数组（因为lookup返回的是数组）
		{{Key: "$unwind", Value: bson.M{
			"path":                       "$user",
			"preserveNullAndEmptyArrays": true,
		}}},
		// 投影字段，只返回需要的字段
		{{Key: "$project", Value: bson.M{
			"_id":       1,
			"userId":    1,
			"postId":    1,
			"content":   1,
			"likes":     1,
			"createdAt": 1,
			"updatedAt": 1,
			"user": bson.M{
				"username":       1,
				"firstName":      1,
				"lastName":       1,
				"profilePicture": 1,
			},
		}}},
	}

	cursor, err := collection.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var comments []PopulatedComment
	if err := cursor.All(ctx, &comments); err != nil {
		return nil, err
	}

	return comments, nil
}

// CreateComment 创建评论
func (s *CommentStorage) CreateComment(comment *models.Comment) (*models.Comment, error) {
	ctx := context.Background()
	collection := s.db.Collection("comment")

	// 设置创建和更新时间
	comment.CreatedAt = time.Now()
	comment.UpdatedAt = time.Now()

	// 插入评论
	result, err := collection.InsertOne(ctx, comment)
	if err != nil {
		return nil, err
	}

	// 设置生成的ID
	comment.ID = result.InsertedID.(primitive.ObjectID)

	return comment, nil
}

// AddCommentToPost 将评论添加到帖子的评论列表中
func (s *CommentStorage) AddCommentToPost(postID, commentID primitive.ObjectID) error {
	ctx := context.Background()
	collection := s.db.Collection("post")

	// 更新帖子，将评论ID添加到评论列表中
	filter := bson.M{"_id": postID}
	update := bson.M{"$push": bson.M{"comments": commentID}}

	result, err := collection.UpdateOne(ctx, filter, update)
	if err != nil {
		return err
	}

	if result.MatchedCount == 0 {
		return mongo.ErrNoDocuments
	}

	return nil
}

// RemoveCommentFromPost 从帖子的评论列表中移除评论
func (s *CommentStorage) RemoveCommentFromPost(postID, commentID primitive.ObjectID) error {
	ctx := context.Background()
	collection := s.db.Collection("post")

	// 更新帖子，将评论ID从评论列表中移除
	filter := bson.M{"_id": postID}
	update := bson.M{"$pull": bson.M{"comments": commentID}}

	result, err := collection.UpdateOne(ctx, filter, update)
	if err != nil {
		return err
	}

	if result.MatchedCount == 0 {
		return mongo.ErrNoDocuments
	}

	return nil
}

// GetCommentByID 根据评论ID获取评论
func (s *CommentStorage) GetCommentByID(commentID primitive.ObjectID) (*models.Comment, error) {
	ctx := context.Background()
	collection := s.db.Collection("comment")

	filter := bson.M{"_id": commentID}

	var comment models.Comment
	err := collection.FindOne(ctx, filter).Decode(&comment)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil
		}
		return nil, err
	}

	return &comment, nil
}

// DeleteCommentByID 根据评论ID删除评论
func (s *CommentStorage) DeleteCommentByID(commentID primitive.ObjectID) error {
	ctx := context.Background()
	collection := s.db.Collection("comment")

	filter := bson.M{"_id": commentID}

	result, err := collection.DeleteOne(ctx, filter)
	if err != nil {
		return err
	}

	if result.DeletedCount == 0 {
		return mongo.ErrNoDocuments
	}

	return nil
}
