package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type NotificationType string

const (
	NotificationTypeFollow  NotificationType = "follow"
	NotificationTypeLike    NotificationType = "like"
	NotificationTypeComment NotificationType = "comment"
)

type Notification struct {
	ID        primitive.ObjectID  `bson:"_id,omitempty" json:"id,omitempty"`
	From      primitive.ObjectID  `bson:"from" json:"from" validate:"required"`
	To        primitive.ObjectID  `bson:"to" json:"to" validate:"required"`
	Type      NotificationType    `bson:"type" json:"type" validate:"required,oneof=follow like comment"`
	Post      *primitive.ObjectID `bson:"post,omitempty" json:"post,omitempty"`
	Comment   *primitive.ObjectID `bson:"comment,omitempty" json:"comment,omitempty"`
	CreatedAt time.Time           `bson:"createdAt" json:"createdAt"`
	UpdatedAt time.Time           `bson:"updatedAt" json:"updatedAt"`
}
