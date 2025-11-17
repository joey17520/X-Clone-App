package handler

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joey17520/x-clone-rn/config"
	"github.com/joey17520/x-clone-rn/middleware"
	"github.com/joey17520/x-clone-rn/models"
	"github.com/joey17520/x-clone-rn/storage"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type NotificationHandler struct {
	db  *mongo.Database
	env *config.Env
}

func InitNotificationHandler(router *gin.RouterGroup, db *mongo.Database, env *config.Env) {
	handler := NotificationHandler{
		db:  db,
		env: env,
	}

	router.GET("", middleware.ClerkAuth(env), handler.getNotifications)
	router.DELETE("/:notificationId", middleware.ClerkAuth(env), handler.deleteNotification)
}

func (h *NotificationHandler) getNotifications(c *gin.Context) {
	context, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// 从认证中间件获取用户ID
	userIDStr, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "用户未认证"})
		return
	}

	var currentUser models.User
	err := h.db.Collection("user").FindOne(context, bson.M{"clerkId": userIDStr}).Decode(&currentUser)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的用户ID"})
		return
	}

	// 使用存储层获取通知
	notificationStorage := storage.NewNotificationStorage(h.db)
	notifications, err := notificationStorage.GetNotificationsByUserID(currentUser.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取通知失败"})
		return
	}

	// 返回JSON响应
	c.JSON(http.StatusOK, notifications)
}

func (h *NotificationHandler) deleteNotification(c *gin.Context) {
	// 从认证中间件获取用户ID
	userIDStr, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "用户未认证"})
		return
	}

	userID, err := primitive.ObjectIDFromHex(userIDStr.(string))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的用户ID"})
		return
	}

	// 获取通知ID参数
	notificationIDStr := c.Param("notificationId")
	notificationID, err := primitive.ObjectIDFromHex(notificationIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的通知ID"})
		return
	}

	// 使用存储层删除通知
	notificationStorage := storage.NewNotificationStorage(h.db)
	err = notificationStorage.DeleteNotificationByID(notificationID, userID)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			c.JSON(http.StatusNotFound, gin.H{"error": "通知未找到"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "删除通知失败"})
		return
	}

	// 返回成功响应
	c.JSON(http.StatusOK, gin.H{"message": "通知删除成功"})
}
