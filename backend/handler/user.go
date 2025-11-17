package handler

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/clerk/clerk-sdk-go/v2"
	"github.com/clerk/clerk-sdk-go/v2/user"
	"github.com/gin-gonic/gin"
	"github.com/joey17520/x-clone-rn/config"
	"github.com/joey17520/x-clone-rn/middleware"
	"github.com/joey17520/x-clone-rn/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type UserHandler struct {
	db  *mongo.Database
	env *config.Env
}

func InitUserHandler(router *gin.RouterGroup, db *mongo.Database, env *config.Env) {
	handler := &UserHandler{
		db:  db,
		env: env,
	}
	// 初始化 Clerk SDK
	clerk.SetKey(env.CLERK_SECRET_KEY)

	router.GET("/profile/:username", handler.getUserProfile)

	router.POST("/sync", middleware.ClerkAuth(env), handler.syncUser)
	router.GET("/me", middleware.ClerkAuth(env), handler.getCurrentUser)
	router.PUT("/profile", middleware.ClerkAuth(env), handler.updateProfile)
	router.POST("/follow/:targetUserId", middleware.ClerkAuth(env), handler.followUser)
}

func (h *UserHandler) getUserProfile(ctx *gin.Context) {
	context, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	username := ctx.Param("username")

	// 构建查询过滤器
	filter := bson.M{"userName": username}

	// 查询数据库
	var user models.User
	err := h.db.Collection("user").FindOne(context, filter).Decode(&user)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			ctx.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get user profile: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, user)
}

func (h *UserHandler) syncUser(ctx *gin.Context) {
	context, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// 从中间件获取用户ID
	userID, exists := middleware.GetUserIDFromContext(ctx)
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"error": "User ID not found in context",
		})
		return
	}

	// 检查数据库中是否已经存在相同 userID 的用户
	filter := bson.M{"clerkId": userID}
	var existingUser models.User
	err := h.db.Collection("user").FindOne(context, filter).Decode(&existingUser)

	if err == nil {
		// 用户已存在，返回现有用户信息
		ctx.JSON(http.StatusOK, gin.H{
			"message": "User already exists",
			"user":    existingUser,
		})
		return
	}

	// 如果用户不存在，从 Clerk 获取用户信息
	clerkUser, err := user.Get(ctx.Request.Context(), userID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to get user info from Clerk: " + err.Error(),
		})
		return
	}

	// 构建用户对象
	newUser := models.User{
		ClerkID:   userID,
		Email:     clerkUser.EmailAddresses[0].EmailAddress,
		Username:  strings.Split(clerkUser.EmailAddresses[0].EmailAddress, "@")[0],
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	// 处理可能为 nil 的指针字段
	if clerkUser.FirstName != nil {
		newUser.FirstName = *clerkUser.FirstName
	}
	if clerkUser.LastName != nil {
		newUser.LastName = *clerkUser.LastName
	}
	if clerkUser.ImageURL != nil {
		newUser.ProfilePicture = *clerkUser.ImageURL
	}

	// 插入用户到数据库
	result, err := h.db.Collection("user").InsertOne(context, &newUser)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to create user: " + err.Error(),
		})
		return
	}

	// 获取插入后的用户ID
	if oid, ok := result.InsertedID.(primitive.ObjectID); ok {
		newUser.ID = oid
	}

	ctx.JSON(http.StatusCreated, newUser)
}

func (h *UserHandler) getCurrentUser(ctx *gin.Context) {
	context, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// 从中间件获取用户ID
	userID, exists := middleware.GetUserIDFromContext(ctx)
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"error": "User ID not found in context",
		})
		return
	}

	var currentUser models.User
	err := h.db.Collection("user").FindOne(context, bson.M{"clerkId": userID}).Decode(&currentUser)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "user not found"})
		return
	}

	ctx.JSON(http.StatusOK, currentUser)
}

func (h *UserHandler) updateProfile(ctx *gin.Context) {
	context, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// 从中间件获取用户ID
	userID, exists := middleware.GetUserIDFromContext(ctx)
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"error": "User ID not found in context",
		})
		return
	}

	// 解析请求体中的更新数据
	var updateData struct {
		FirstName      string `json:"firstName,omitempty"`
		LastName       string `json:"lastName,omitempty"`
		Username       string `json:"userName,omitempty"`
		Bio            string `json:"bio,omitempty"`
		Location       string `json:"location,omitempty"`
		ProfilePicture string `json:"profilePicture,omitempty"`
		BannerImage    string `json:"bannerImage,omitempty"`
	}

	if err := ctx.ShouldBindJSON(&updateData); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request body: " + err.Error(),
		})
		return
	}

	// 构建更新操作
	updateFields := bson.M{
		"updatedAt": time.Now(),
	}
	// 只更新提供的字段
	if updateData.FirstName != "" {
		updateFields["firstName"] = updateData.FirstName
	}
	if updateData.LastName != "" {
		updateFields["lastName"] = updateData.LastName
	}
	if updateData.Username != "" {
		updateFields["userName"] = updateData.Username
	}
	if updateData.Bio != "" {
		updateFields["bio"] = updateData.Bio
	}
	if updateData.Location != "" {
		updateFields["location"] = updateData.Location
	}
	if updateData.ProfilePicture != "" {
		updateFields["profilePicture"] = updateData.ProfilePicture
	}
	if updateData.BannerImage != "" {
		updateFields["bannerImage"] = updateData.BannerImage
	}

	// 使用 FindOneAndUpdate 更新用户数据并返回更新后的文档
	filter := bson.M{"clerkId": userID}
	update := bson.M{"$set": updateFields}
	opts := options.FindOneAndUpdate().SetReturnDocument(options.After)

	var updatedUser models.User
	err := h.db.Collection("user").FindOneAndUpdate(context, filter, update, opts).Decode(&updatedUser)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			ctx.JSON(http.StatusNotFound, gin.H{
				"error": "User not found",
			})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to update user profile: " + err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, updatedUser)
}

func (h *UserHandler) followUser(ctx *gin.Context) {
	context, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	targetUserId := ctx.Param("targetUserId")

	// 从中间件获取用户ID
	userID, exists := middleware.GetUserIDFromContext(ctx)
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"error": "User ID not found in context",
		})
		return
	}

	if userID == targetUserId {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "You cannot follow yourself"})
		return
	}

	// 获取当前用户
	var currentUser models.User
	err := h.db.Collection("user").FindOne(context, bson.M{"clerkId": userID}).Decode(&currentUser)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Current user not found"})
		return
	}

	// 获取目标用户
	var targetUser models.User
	err = h.db.Collection("user").FindOne(context, bson.M{"clerkId": targetUserId}).Decode(&targetUser)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Target user not found"})
		return
	}

	// 判断 currentUser 的 following 是否包含 targetUserId
	isFollowing := false
	for _, followingID := range currentUser.Following {
		if followingID == targetUser.ID {
			isFollowing = true
			break
		}
	}

	// 根据是否已关注执行不同的操作
	if isFollowing {
		// 取消关注：从当前用户的 following 中移除目标用户ID
		// 从目标用户的 followers 中移除当前用户ID
		_, err = h.db.Collection("user").UpdateOne(
			context,
			bson.M{"clerkId": userID},
			bson.M{"$pull": bson.M{"following": targetUser.ID}},
		)
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to unfollow user"})
			return
		}

		_, err = h.db.Collection("user").UpdateOne(
			context,
			bson.M{"clerkId": targetUserId},
			bson.M{"$pull": bson.M{"followers": currentUser.ID}},
		)
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to remove follower"})
			return
		}

		ctx.JSON(http.StatusOK, gin.H{
			"message": "Unfollowed successfully",
			"action":  "unfollow",
		})
	} else {
		// 关注：将目标用户ID添加到当前用户的 following 中
		// 将当前用户ID添加到目标用户的 followers 中
		_, err = h.db.Collection("user").UpdateOne(
			context,
			bson.M{"clerkId": userID},
			bson.M{"$addToSet": bson.M{"following": targetUser.ID}},
		)
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to follow user"})
			return
		}

		_, err = h.db.Collection("user").UpdateOne(
			context,
			bson.M{"clerkId": targetUserId},
			bson.M{"$addToSet": bson.M{"followers": currentUser.ID}},
		)
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to add follower"})
			return
		}

		ctx.JSON(http.StatusOK, gin.H{
			"message": "Followed successfully",
			"action":  "follow",
		})
	}
}
