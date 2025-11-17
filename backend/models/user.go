package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type User struct {
	ID             primitive.ObjectID   `bson:"_id,omitempty" json:"id,omitempty"`
	ClerkID        string               `bson:"clerkId" json:"clerkId" validate:"required,unique"`
	Email          string               `bson:"email" json:"email" validate:"required,email"`
	FirstName      string               `bson:"firstName" json:"firstName" validate:"required"`
	LastName       string               `bson:"lastName" json:"lastName" validate:"required"`
	Username       string               `bson:"userName" json:"userName" validate:"required"`
	ProfilePicture string               `bson:"profilePicture,omitempty" json:"profilePicture,omitempty"`
	BannerImage    string               `bson:"bannerImage,omitempty" json:"bannerImage,omitempty"`
	Bio            string               `bson:"bio,omitempty" json:"bio,omitempty" validate:"max=160"`
	Location       string               `bson:"location,omitempty" json:"location,omitempty"`
	Followers      []primitive.ObjectID `bson:"followers,omitempty" json:"followers,omitempty"`
	Following      []primitive.ObjectID `bson:"following,omitempty" json:"following,omitempty"`
	CreatedAt      time.Time            `bson:"createdAt" json:"createdAt"`
	UpdatedAt      time.Time            `bson:"updatedAt" json:"updatedAt"`
}
