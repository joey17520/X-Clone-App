package storage

import (
	"context"

	"github.com/joey17520/x-clone-rn/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type PostStorage struct {
	db *mongo.Database
}

func NewPostStorage(db *mongo.Database) *PostStorage {
	return &PostStorage{db: db}
}

// GetPostByID 根据帖子ID获取帖子
func (s *PostStorage) GetPostByID(postID primitive.ObjectID) (*models.Post, error) {
	ctx := context.Background()
	collection := s.db.Collection("post")

	filter := bson.M{"_id": postID}

	var post models.Post
	err := collection.FindOne(ctx, filter).Decode(&post)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil
		}
		return nil, err
	}

	return &post, nil
}
