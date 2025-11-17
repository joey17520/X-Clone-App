package storage

import (
	"context"

	"github.com/joey17520/x-clone-rn/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type UserStorage struct {
	db *mongo.Database
}

func NewUserStorage(db *mongo.Database) *UserStorage {
	return &UserStorage{db: db}
}

// GetUserByClerkID 根据Clerk ID获取用户
func (s *UserStorage) GetUserByClerkID(clerkID string) (*models.User, error) {
	ctx := context.Background()
	collection := s.db.Collection("user")

	filter := bson.M{"clerkId": clerkID}

	var user models.User
	err := collection.FindOne(ctx, filter).Decode(&user)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil
		}
		return nil, err
	}

	return &user, nil
}

// GetUserByID 根据用户ID获取用户
func (s *UserStorage) GetUserByID(userID primitive.ObjectID) (*models.User, error) {
	ctx := context.Background()
	collection := s.db.Collection("user")

	filter := bson.M{"_id": userID}

	var user models.User
	err := collection.FindOne(ctx, filter).Decode(&user)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil
		}
		return nil, err
	}

	return &user, nil
}
