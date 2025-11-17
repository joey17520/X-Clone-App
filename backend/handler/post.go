package handler

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joey17520/x-clone-rn/config"
	"github.com/joey17520/x-clone-rn/middleware"
	"github.com/joey17520/x-clone-rn/models"
	"github.com/joey17520/x-clone-rn/utils"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type PostHandler struct {
	db  *mongo.Database
	env *config.Env
}

func InitPostHandler(router *gin.RouterGroup, db *mongo.Database, env *config.Env) {
	handler := &PostHandler{
		db:  db,
		env: env,
	}

	router.GET("", handler.getPosts)
	router.GET("/:postId", handler.getPost)
	router.GET("/user/:username", handler.getUserPosts)

	// protected
	router.POST("", middleware.ClerkAuth(env), handler.createPost)
	router.POST("/:postId/like", middleware.ClerkAuth(env), handler.likePost)
	router.DELETE("/:postId", middleware.ClerkAuth(env), handler.deletePost)
}

// getPosts 获取所有帖子，按创建时间倒序排列，并填充用户信息和评论信息
func (h *PostHandler) getPosts(ctx *gin.Context) {
	context, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// 查询帖子，按创建时间倒序排列
	findOptions := options.Find().SetSort(bson.D{{Key: "createdAt", Value: -1}})
	cursor, err := h.db.Collection("post").Find(context, bson.M{}, findOptions)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch posts: " + err.Error()})
		return
	}
	defer cursor.Close(context)

	var posts []models.Post
	if err := cursor.All(context, &posts); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to decode posts: " + err.Error()})
		return
	}

	// 填充用户信息和评论信息
	populatedPosts, err := h.populatePostsWithUserAndComments(context, posts)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to populate posts: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, populatedPosts)
}

// populatePostsWithUserAndComments 填充帖子的用户信息和评论信息
func (h *PostHandler) populatePostsWithUserAndComments(ctx context.Context, posts []models.Post) ([]map[string]interface{}, error) {
	var populatedPosts []map[string]interface{}

	for _, post := range posts {
		// 填充用户信息
		var user models.User
		err := h.db.Collection("user").FindOne(ctx, bson.M{"_id": post.UserID}).Decode(&user)
		if err != nil {
			return nil, err
		}

		// 填充评论信息
		var comments []map[string]interface{}
		for _, commentID := range post.Comments {
			var comment models.Comment
			err := h.db.Collection("comment").FindOne(ctx, bson.M{"_id": commentID}).Decode(&comment)
			if err != nil {
				continue // 跳过找不到的评论
			}

			// 填充评论的用户信息
			var commentUser models.User
			err = h.db.Collection("user").FindOne(ctx, bson.M{"_id": comment.UserID}).Decode(&commentUser)
			if err != nil {
				continue // 跳过找不到的用户
			}

			comments = append(comments, map[string]interface{}{
				"id":        comment.ID,
				"userId":    comment.UserID,
				"postId":    comment.PostID,
				"content":   comment.Content,
				"likes":     comment.Likes,
				"createdAt": comment.CreatedAt,
				"updatedAt": comment.UpdatedAt,
				"user": map[string]interface{}{
					"username":       commentUser.Username,
					"firstName":      commentUser.FirstName,
					"lastName":       commentUser.LastName,
					"profilePicture": commentUser.ProfilePicture,
				},
			})
		}

		// 构建完整的帖子对象
		populatedPost := map[string]interface{}{
			"id":        post.ID,
			"userId":    post.UserID,
			"content":   post.Content,
			"image":     post.Image,
			"likes":     post.Likes,
			"comments":  comments,
			"createdAt": post.CreatedAt,
			"updatedAt": post.UpdatedAt,
			"user": map[string]interface{}{
				"id":             user.ID,
				"username":       user.Username,
				"firstName":      user.FirstName,
				"lastName":       user.LastName,
				"profilePicture": user.ProfilePicture,
			},
		}

		populatedPosts = append(populatedPosts, populatedPost)
	}

	return populatedPosts, nil
}

// getPost 获取单个帖子详情，并填充用户信息和评论信息
func (h *PostHandler) getPost(ctx *gin.Context) {
	context, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	postId := ctx.Param("postId")

	// 将字符串ID转换为ObjectID
	objectID, err := primitive.ObjectIDFromHex(postId)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid post ID"})
		return
	}

	// 查询帖子
	var post models.Post
	err = h.db.Collection("post").FindOne(context, bson.M{"_id": objectID}).Decode(&post)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			ctx.JSON(http.StatusNotFound, gin.H{"error": "Post not found"})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch post: " + err.Error()})
		return
	}

	// 填充用户信息
	var user models.User
	err = h.db.Collection("user").FindOne(context, bson.M{"_id": post.UserID}).Decode(&user)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch user info: " + err.Error()})
		return
	}

	// 填充评论信息
	var comments []map[string]interface{}
	for _, commentID := range post.Comments {
		var comment models.Comment
		err := h.db.Collection("comment").FindOne(context, bson.M{"_id": commentID}).Decode(&comment)
		if err != nil {
			continue // 跳过找不到的评论
		}

		// 填充评论的用户信息
		var commentUser models.User
		err = h.db.Collection("user").FindOne(context, bson.M{"_id": comment.UserID}).Decode(&commentUser)
		if err != nil {
			continue // 跳过找不到的用户
		}

		comments = append(comments, map[string]interface{}{
			"id":        comment.ID,
			"userId":    comment.UserID,
			"postId":    comment.PostID,
			"content":   comment.Content,
			"likes":     comment.Likes,
			"createdAt": comment.CreatedAt,
			"updatedAt": comment.UpdatedAt,
			"user": map[string]interface{}{
				"username":       commentUser.Username,
				"firstName":      commentUser.FirstName,
				"lastName":       commentUser.LastName,
				"profilePicture": commentUser.ProfilePicture,
			},
		})
	}

	// 构建完整的帖子对象
	populatedPost := map[string]interface{}{
		"id":        post.ID,
		"userId":    post.UserID,
		"content":   post.Content,
		"image":     post.Image,
		"likes":     post.Likes,
		"comments":  comments,
		"createdAt": post.CreatedAt,
		"updatedAt": post.UpdatedAt,
		"user": map[string]interface{}{
			"username":       user.Username,
			"firstName":      user.FirstName,
			"lastName":       user.LastName,
			"profilePicture": user.ProfilePicture,
		},
	}

	ctx.JSON(http.StatusOK, gin.H{"post": populatedPost})
}

// getUserPosts 获取指定用户的帖子，按创建时间倒序排列，并填充用户信息和评论信息
func (h *PostHandler) getUserPosts(ctx *gin.Context) {
	context, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	username := ctx.Param("username")

	// 查找用户
	var user models.User
	err := h.db.Collection("user").FindOne(context, bson.M{"userName": username}).Decode(&user)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			ctx.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch user: " + err.Error()})
		return
	}

	// 查询该用户的帖子，按创建时间倒序排列
	findOptions := options.Find().SetSort(bson.D{{Key: "createdAt", Value: -1}})
	cursor, err := h.db.Collection("post").Find(context, bson.M{"userId": user.ID}, findOptions)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch posts: " + err.Error()})
		return
	}
	defer cursor.Close(context)

	var posts []models.Post
	if err := cursor.All(context, &posts); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to decode posts: " + err.Error()})
		return
	}

	// 填充用户信息和评论信息
	populatedPosts, err := h.populatePostsWithUserAndComments(context, posts)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to populate posts: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"posts": populatedPosts})
}

// createPost 创建新帖子
func (h *PostHandler) createPost(ctx *gin.Context) {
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

	// 解析表单数据
	content := ctx.PostForm("content")
	imageFile, err := ctx.FormFile("image")
	if err != nil && err != http.ErrMissingFile {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid image file: " + err.Error()})
		return
	}

	// 验证帖子内容
	if content == "" && imageFile == nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Post must contain either text or image"})
		return
	}

	// 查找用户
	var user models.User
	err = h.db.Collection("user").FindOne(context, bson.M{"clerkId": userID}).Decode(&user)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			ctx.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch user: " + err.Error()})
		return
	}

	var imageURL string

	// 上传图片到阿里云 OSS（如果提供了图片）
	if imageFile != nil {
		// 获取 OSS 客户端
		ossClient := utils.GetOSSClient()
		if ossClient == nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "OSS client not initialized"})
			return
		}

		// 上传图片
		imageURL, err = ossClient.UploadFile(imageFile, "social_media_posts")
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to upload image: " + err.Error()})
			return
		}
	}

	// 创建帖子
	post := models.Post{
		UserID:    user.ID,
		Content:   content,
		Image:     imageURL,
		Likes:     []primitive.ObjectID{},
		Comments:  []primitive.ObjectID{},
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	// 插入帖子到数据库
	result, err := h.db.Collection("post").InsertOne(context, &post)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create post: " + err.Error()})
		return
	}

	// 获取插入后的帖子ID
	if oid, ok := result.InsertedID.(primitive.ObjectID); ok {
		post.ID = oid
	}

	// 填充用户信息以返回完整的帖子数据
	var populatedPost map[string]interface{}
	posts := []models.Post{post}
	populatedPosts, err := h.populatePostsWithUserAndComments(context, posts)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to populate post: " + err.Error()})
		return
	}

	if len(populatedPosts) > 0 {
		populatedPost = populatedPosts[0]
	} else {
		populatedPost = map[string]interface{}{
			"id":        post.ID,
			"userId":    post.UserID,
			"content":   post.Content,
			"image":     post.Image,
			"likes":     post.Likes,
			"comments":  []map[string]interface{}{},
			"createdAt": post.CreatedAt,
			"updatedAt": post.UpdatedAt,
			"user": map[string]interface{}{
				"username":       user.Username,
				"firstName":      user.FirstName,
				"lastName":       user.LastName,
				"profilePicture": user.ProfilePicture,
			},
		}
	}

	ctx.JSON(http.StatusCreated, gin.H{"post": populatedPost})
}

// likePost 点赞/取消点赞帖子
func (h *PostHandler) likePost(ctx *gin.Context) {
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

	postId := ctx.Param("postId")

	// 将字符串ID转换为ObjectID
	objectID, err := primitive.ObjectIDFromHex(postId)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid post ID"})
		return
	}

	// 查找用户
	var user models.User
	err = h.db.Collection("user").FindOne(context, bson.M{"clerkId": userID}).Decode(&user)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			ctx.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch user: " + err.Error()})
		return
	}

	// 查找帖子
	var post models.Post
	err = h.db.Collection("post").FindOne(context, bson.M{"_id": objectID}).Decode(&post)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			ctx.JSON(http.StatusNotFound, gin.H{"error": "Post not found"})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch post: " + err.Error()})
		return
	}

	// 检查用户是否已经点赞
	isLiked := false
	for _, likeID := range post.Likes {
		if likeID == user.ID {
			isLiked = true
			break
		}
	}

	if isLiked {
		// 取消点赞：从帖子的 likes 中移除用户ID
		_, err = h.db.Collection("post").UpdateOne(
			context,
			bson.M{"_id": objectID},
			bson.M{"$pull": bson.M{"likes": user.ID}},
		)
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to unlike post: " + err.Error()})
			return
		}
	} else {
		// 点赞：将用户ID添加到帖子的 likes 中
		_, err = h.db.Collection("post").UpdateOne(
			context,
			bson.M{"_id": objectID},
			bson.M{"$push": bson.M{"likes": user.ID}},
		)
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to like post: " + err.Error()})
			return
		}

		// 如果不是给自己的帖子点赞，创建通知
		if post.UserID != user.ID {
			notification := models.Notification{
				From:      user.ID,
				To:        post.UserID,
				Type:      models.NotificationTypeLike,
				Post:      &objectID,
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			}

			_, err = h.db.Collection("notification").InsertOne(context, &notification)
			if err != nil {
				// 通知创建失败不影响点赞操作，只记录错误
				// 在实际应用中可能需要记录到日志系统
				ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create notification: " + err.Error()})
				return
			}
		}
	}

	message := "Post unliked successfully"
	if !isLiked {
		message = "Post liked successfully"
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": message,
	})
}

// deletePost 删除帖子
func (h *PostHandler) deletePost(ctx *gin.Context) {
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

	postId := ctx.Param("postId")

	// 将字符串ID转换为ObjectID
	objectID, err := primitive.ObjectIDFromHex(postId)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid post ID"})
		return
	}

	// 查找用户
	var user models.User
	err = h.db.Collection("user").FindOne(context, bson.M{"clerkId": userID}).Decode(&user)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			ctx.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch user: " + err.Error()})
		return
	}

	// 查找帖子
	var post models.Post
	err = h.db.Collection("post").FindOne(context, bson.M{"_id": objectID}).Decode(&post)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			ctx.JSON(http.StatusNotFound, gin.H{"error": "Post not found"})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch post: " + err.Error()})
		return
	}

	// 检查用户是否有权限删除帖子（只能删除自己的帖子）
	if post.UserID != user.ID {
		ctx.JSON(http.StatusForbidden, gin.H{"error": "You can only delete your own posts"})
		return
	}

	// 删除该帖子的所有评论
	_, err = h.db.Collection("comment").DeleteMany(context, bson.M{"postId": objectID})
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete comments: " + err.Error()})
		return
	}

	// 删除帖子
	_, err = h.db.Collection("post").DeleteOne(context, bson.M{"_id": objectID})
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete post: " + err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Post deleted successfully"})
}
