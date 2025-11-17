package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/joey17520/x-clone-rn/config"
	"github.com/joey17520/x-clone-rn/middleware"
	"github.com/joey17520/x-clone-rn/models"
	"github.com/joey17520/x-clone-rn/storage"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type CommentHandler struct {
	db  *mongo.Database
	env *config.Env
}

func InitCommentHandler(router *gin.RouterGroup, db *mongo.Database, env *config.Env) {
	handler := CommentHandler{
		db:  db,
		env: env,
	}

	router.GET("/post/:postId", handler.getComments)

	router.POST("/post/:postId", middleware.ClerkAuth(env), handler.createComment)
	router.DELETE("/:commentId", middleware.ClerkAuth(env), handler.deleteComment)
}

func (h *CommentHandler) getComments(c *gin.Context) {
	// 获取帖子ID参数
	postIDStr := c.Param("postId")
	postID, err := primitive.ObjectIDFromHex(postIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的帖子ID"})
		return
	}

	// 使用存储层获取评论
	commentStorage := storage.NewCommentStorage(h.db)
	comments, err := commentStorage.GetCommentsByPostID(postID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取评论失败"})
		return
	}

	// 返回JSON响应
	c.JSON(http.StatusOK, gin.H{"comments": comments})
}

func (h *CommentHandler) createComment(c *gin.Context) {
	// 从认证中间件获取用户ID
	userIDStr, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "用户未认证"})
		return
	}

	// 获取帖子ID参数
	postIDStr := c.Param("postId")
	postID, err := primitive.ObjectIDFromHex(postIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的帖子ID"})
		return
	}

	// 解析请求体
	var requestBody struct {
		Content string `json:"content" binding:"required"`
	}

	if err := c.ShouldBindJSON(&requestBody); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求参数无效"})
		return
	}

	// 验证评论内容
	if requestBody.Content == "" || len(requestBody.Content) > 280 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "评论内容不能为空且不能超过280个字符"})
		return
	}

	// 获取用户信息
	userStorage := storage.NewUserStorage(h.db)
	user, err := userStorage.GetUserByClerkID(userIDStr.(string))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取用户信息失败"})
		return
	}
	if user == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "用户未找到"})
		return
	}

	// 获取帖子信息
	postStorage := storage.NewPostStorage(h.db)
	post, err := postStorage.GetPostByID(postID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取帖子信息失败"})
		return
	}
	if post == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "帖子未找到"})
		return
	}

	// 创建评论
	commentStorage := storage.NewCommentStorage(h.db)
	comment := &models.Comment{
		UserID:  user.ID,
		PostID:  postID,
		Content: requestBody.Content,
	}

	createdComment, err := commentStorage.CreateComment(comment)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建评论失败"})
		return
	}

	// 将评论添加到帖子的评论列表中
	err = commentStorage.AddCommentToPost(postID, createdComment.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "更新帖子评论列表失败"})
		return
	}

	// 如果不是评论自己的帖子，创建通知
	if post.UserID != user.ID {
		notificationStorage := storage.NewNotificationStorage(h.db)
		notification := &models.Notification{
			From:    user.ID,
			To:      post.UserID,
			Type:    models.NotificationTypeComment,
			Post:    &postID,
			Comment: &createdComment.ID,
		}

		_, err = notificationStorage.CreateNotification(notification)
		if err != nil {
			// 通知创建失败不影响评论创建，只记录错误
			// 在实际应用中应该记录日志
		}
	}

	// 返回成功响应
	c.JSON(http.StatusCreated, gin.H{"comment": createdComment})
}

func (h *CommentHandler) deleteComment(c *gin.Context) {
	// 从认证中间件获取用户ID
	userIDStr, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "用户未认证"})
		return
	}

	// 获取评论ID参数
	commentIDStr := c.Param("commentId")
	commentID, err := primitive.ObjectIDFromHex(commentIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的评论ID"})
		return
	}

	// 获取用户信息
	userStorage := storage.NewUserStorage(h.db)
	user, err := userStorage.GetUserByClerkID(userIDStr.(string))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取用户信息失败"})
		return
	}
	if user == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "用户未找到"})
		return
	}

	// 获取评论信息
	commentStorage := storage.NewCommentStorage(h.db)
	comment, err := commentStorage.GetCommentByID(commentID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取评论信息失败"})
		return
	}
	if comment == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "评论未找到"})
		return
	}

	// 检查用户是否有权限删除评论（只能删除自己的评论）
	if comment.UserID != user.ID {
		c.JSON(http.StatusForbidden, gin.H{"error": "您只能删除自己的评论"})
		return
	}

	// 从帖子的评论列表中移除评论
	err = commentStorage.RemoveCommentFromPost(comment.PostID, commentID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "从帖子中移除评论失败"})
		return
	}

	// 删除评论
	err = commentStorage.DeleteCommentByID(commentID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "删除评论失败"})
		return
	}

	// 返回成功响应
	c.JSON(http.StatusOK, gin.H{"message": "评论删除成功"})
}
