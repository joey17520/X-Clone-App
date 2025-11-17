package middleware

import (
	"net/http"
	"strings"

	"github.com/clerk/clerk-sdk-go/v2"
	"github.com/clerk/clerk-sdk-go/v2/jwt"
	"github.com/clerk/clerk-sdk-go/v2/user"
	"github.com/gin-gonic/gin"
	"github.com/joey17520/x-clone-rn/config"
)

// ClerkAuth 中间件用于验证 Clerk JWT 令牌并获取用户ID
func ClerkAuth(env *config.Env) gin.HandlerFunc {
	// 初始化 Clerk SDK
	clerk.SetKey(env.CLERK_SECRET_KEY)

	return func(c *gin.Context) {
		// 从 Authorization 头获取令牌
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Authorization header is required",
			})
			c.Abort()
			return
		}

		// 检查 Bearer 前缀
		if !strings.HasPrefix(authHeader, "Bearer ") {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Invalid authorization format. Expected 'Bearer <token>'",
			})
			c.Abort()
			return
		}

		// 提取令牌
		tokenString := strings.TrimPrefix(authHeader, "Bearer ")

		claims, err := jwt.Verify(c.Request.Context(), &jwt.VerifyParams{
			Token: tokenString,
		})
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Invalid or expired token: " + err.Error(),
			})
			c.Abort()
			return
		}

		// 从 claims 中获取用户ID
		// Clerk JWT 的 subject 字段包含用户ID
		user, err := user.Get(c, claims.Subject)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Unable to extract user ID from token",
			})
			c.Abort()
			return
		}

		// 将用户ID存储到上下文中，供后续处理程序使用
		c.Set("userID", user.ID)

		c.Next()
	}
}

// GetUserIDFromContext 从 Gin 上下文中获取用户ID
func GetUserIDFromContext(c *gin.Context) (string, bool) {
	userID, exists := c.Get("userID")
	if !exists {
		return "", false
	}

	userIDStr, ok := userID.(string)
	if !ok {
		return "", false
	}

	return userIDStr, true
}
