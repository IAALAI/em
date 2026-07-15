package middleware

import (
	"net/http"

	"em-server/database"
	"em-server/models"

	"github.com/gin-gonic/gin"
)

// PermissionRequired 权限校验中间件
// 使用方式: router.Use(middleware.PermissionRequired("CanCreateItem"))
// permission 参数对应 Role 结构体中的字段名
func PermissionRequired(permission string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 1. 从 context 取出 user_id（由 AuthRequired 中间件设置）
		userID, exists := c.Get("user_id")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "not authenticated"})
			c.Abort()
			return
		}

		// 2. 查用户，拿到 RoleID
		var user models.User
		if err := database.UsersDB.First(&user, userID).Error; err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "user not found"})
			c.Abort()
			return
		}

		// 3. 查角色权限
		var role models.Role
		if err := database.UsersDB.First(&role, user.RoleID).Error; err != nil {
			c.JSON(http.StatusForbidden, gin.H{"error": "role not found"})
			c.Abort()
			return
		}

		// 4. 根据传入的 permission 字段名检查对应权限
		allowed := false
		switch permission {
		case "CanRate":
			allowed = role.CanRate
		case "CanCreateItem":
			allowed = role.CanCreateItem
		case "CanPublishComment":
			allowed = role.CanPublishComment
		case "CanManageUsers":
			allowed = role.CanManageUsers
		}

		if !allowed {
			c.JSON(http.StatusForbidden, gin.H{"error": "permission denied: " + permission})
			c.Abort()
			return
		}

		// 5. 把角色信息存入 context，后续 handler 可用
		c.Set("role", role)
		c.Next()
	}
}
