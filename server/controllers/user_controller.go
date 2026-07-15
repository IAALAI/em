package controllers

import (
	"net/http"
	"time"

	"em-server/database"
	"em-server/models"
	"em-server/utils"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

// RegisterCodes 注册码与角色 ID 的映射
var RegisterCodes = map[string]uint{
	"esclient": 1, // 普通用户
	"esserver": 2, // 高级用户
	"esadmin":  3, // 管理员
}

// Register 用户注册
// POST /register
// 请求体: { name, passwd, register_code }
func Register(c *gin.Context) {
	var req models.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 1. 校验注册码，并确定角色
	roleID, ok := RegisterCodes[req.RegisterCode]
	if !ok {
		c.JSON(http.StatusForbidden, gin.H{"error": "invalid register code"})
		return
	}

	// 2. 检查用户名是否已存在
	var existingUser models.User
	if err := database.UsersDB.Where("name = ?", req.Name).First(&existingUser).Error; err == nil {
		c.JSON(http.StatusConflict, gin.H{"error": "name already exists"})
		return
	}

	// 3. 密码哈希（bcrypt），数据库里只存哈希值，不存明文
	hashedPasswd, err := bcrypt.GenerateFromPassword([]byte(req.Passwd), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to hash password"})
		return
	}

	// 4. 创建用户，根据注册码赋予对应角色
	now := time.Now()
	user := models.User{Name: req.Name, Passwd: string(hashedPasswd), RoleID: roleID, LastLogin: now}
	if err := database.UsersDB.Create(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "user created",
		"user": gin.H{
			"id":         user.ID,
			"name":       user.Name,
			"last_login": user.LastLogin,
		},
	})
}

// Login 用户登录
// POST /login
// 请求体: { name, passwd }
// 返回: access_token + refresh_token
func Login(c *gin.Context) {
	var req models.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 1. 根据用户名查库
	var user models.User
	if err := database.UsersDB.Where("name = ?", req.Name).First(&user).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid name or password"})
		return
	}

	// 2. 用 bcrypt 比对密码哈希
	if err := bcrypt.CompareHashAndPassword([]byte(user.Passwd), []byte(req.Passwd)); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid name or password"})
		return
	}

	// 3. 更新最后登录时间（只更新这一个字段，避免覆盖其他字段）
	database.UsersDB.Model(&user).Update("last_login", time.Now())

	// 4. 生成 access token（15分钟有效）和 refresh token（7天有效）
	accessToken, err := utils.GenerateAccessToken(user.ID, user.Name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate token"})
		return
	}

	refreshToken, err := utils.GenerateRefreshToken(user.ID, user.Name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate token"})
		return
	}

	// 5. 查用户角色
	var role models.Role
	database.UsersDB.First(&role, user.RoleID)

	c.JSON(http.StatusOK, gin.H{
		"message":       "login successful",
		"access_token":  accessToken,
		"refresh_token": refreshToken,
		"token_type":    "Bearer",
		"expires_in":    900, // 15分钟 = 900秒
		"user": gin.H{
			"id":         user.ID,
			"name":       user.Name,
			"role_id":    user.RoleID,
			"role_name":  role.Name,
			"last_login": user.LastLogin,
		},
	})
}

// RefreshToken 用 refresh token 换取新的 access token
// POST /refresh
// 请求体: { refresh_token }
func RefreshToken(c *gin.Context) {
	var req struct {
		RefreshToken string `json:"refresh_token"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 1. 解析 refresh token
	claims, err := utils.ParseToken(req.RefreshToken)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid or expired refresh token"})
		return
	}

	// 2. 生成新的 access token
	accessToken, err := utils.GenerateAccessToken(claims.UserID, claims.Username)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate token"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"access_token": accessToken,
		"token_type":   "Bearer",
		"expires_in":   900,
	})
}

// GetMe 获取当前登录用户信息
// GET /me  （需要 AuthRequired 中间件）
func GetMe(c *gin.Context) {
	// 中间件已把 user_id 存入 context
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "not authenticated"})
		return
	}

	var user models.User
	if err := database.UsersDB.First(&user, userID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}

	var role models.Role
	database.UsersDB.First(&role, user.RoleID)

	c.JSON(http.StatusOK, gin.H{
		"id":         user.ID,
		"name":       user.Name,
		"role_id":    user.RoleID,
		"role_name":  role.Name,
		"last_login": user.LastLogin,
	})
}
