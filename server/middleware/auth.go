package middleware

import (
	"net/http"
	"strings"

	"em-server/utils"

	"github.com/gin-gonic/gin"
)

// AuthRequired 验证 Authorization: Bearer <token> 头
// 验证通过后把 user_id 和 username 存入 gin.Context
func AuthRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 1. 从请求头取出 Authorization
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "missing authorization header"})
			c.Abort()
			return
		}

		// 2. 检查格式：Bearer <token>
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid authorization format"})
			c.Abort()
			return
		}

		// 3. 解析并验证 token
		claims, err := utils.ParseToken(parts[1])
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid or expired token"})
			c.Abort()
			return
		}

		// 4. 把用户信息存入 context，后续 handler 可通过 c.Get 取出
		c.Set("user_id", claims.UserID)
		c.Set("username", claims.Username)

		c.Next()
	}
}
