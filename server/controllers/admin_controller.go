package controllers

import (
	"net/http"

	"em-server/database"
	"em-server/models"

	"github.com/gin-gonic/gin"
)

// GetUsers 获取所有用户及其角色信息
// GET /admin/users （需要 CanManageUsers 权限）
func GetUsers(c *gin.Context) {
	var users []models.User
	if err := database.UsersDB.Find(&users).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// 查所有角色，建立映射
	var roles []models.Role
	database.UsersDB.Find(&roles)
	roleMap := make(map[uint]models.Role)
	for _, r := range roles {
		roleMap[r.ID] = r
	}

	// 组装返回
	result := make([]gin.H, len(users))
	for i, u := range users {
		role := roleMap[u.RoleID]
		result[i] = gin.H{
			"id":         u.ID,
			"name":       u.Name,
			"role_id":    u.RoleID,
			"role_name":  role.Name,
			"last_login": u.LastLogin,
		}
	}

	c.JSON(http.StatusOK, result)
}

// UpdateUserRole 修改用户角色
// PUT /admin/users/:id/role （需要 CanManageUsers 权限）
func UpdateUserRole(c *gin.Context) {
	userID := c.Param("id")

	var req models.UpdateRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 检查目标角色是否存在
	var role models.Role
	if err := database.UsersDB.First(&role, req.RoleID).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "role not found"})
		return
	}

	// 更新用户角色
	var user models.User
	if err := database.UsersDB.First(&user, userID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}

	if err := database.UsersDB.Model(&user).Update("role_id", req.RoleID).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":   "role updated",
		"user_id":   user.ID,
		"user_name": user.Name,
		"role_id":   user.RoleID,
		"role_name": role.Name,
	})
}

// GetRoles 获取所有角色
// GET /admin/roles （需要 CanManageUsers 权限）
func GetRoles(c *gin.Context) {
	var roles []models.Role
	if err := database.UsersDB.Find(&roles).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, roles)
}
