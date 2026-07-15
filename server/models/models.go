package models

import "time"

// ===== users 数据库 =====

// Role 权限组，定义某角色允许的行为
type Role struct {
	ID                uint   `json:"id" gorm:"primaryKey"`
	Name              string `json:"name" gorm:"unique"`
	Description       string `json:"description"`
	CanRate           bool   `json:"can_rate" gorm:"default:true"`             // 评分
	CanCreateItem     bool   `json:"can_create_item" gorm:"default:false"`     // 新增作品
	CanPublishComment bool   `json:"can_publish_comment" gorm:"default:false"` // 公开评论
	CanManageUsers    bool   `json:"can_manage_users" gorm:"default:false"`    // 管理用户权限
}

type User struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	Name      string    `json:"name" gorm:"unique"`
	Passwd    string    `json:"passwd"`
	RoleID    uint      `json:"role_id"`
	LastLogin time.Time `json:"last_login"`
}

type OAuthGitHub struct {
	ID         uint   `json:"id" gorm:"primaryKey"`
	UserID     uint   `json:"user_id"`
	GitHubID   int64  `json:"github_id" gorm:"unique"`
	GitHubName string `json:"github_name"`
}

// ===== items 数据库 =====

type Item struct {
	ID          uint    `json:"id" gorm:"primaryKey"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Category    string  `json:"category"`
	Cover       string  `json:"cover"`   // 封面 URL
	Media       string  `json:"media"`   // 媒体 URL，多个用 ; 分隔
	UserID      uint    `json:"user_id"` // 创建者 ID
	Rating      float64 `json:"rating" gorm:"-"`
	RatingCount int     `json:"rating_count" gorm:"-"`
}

// Score 评分记录 + 评论
type Score struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	ItemID    uint      `json:"item_id"`
	UserID    uint      `json:"user_id"`
	UserName  string    `json:"user_name" gorm:"-"` // 从 users 库关联查，不建列
	Score     float64   `json:"score"`
	Comment   string    `json:"comment"`
	IsPublic  bool      `json:"is_public" gorm:"default:false"`
	CreatedAt time.Time `json:"created_at"`
}

// ===== 请求结构 =====

type LoginRequest struct {
	Name   string `json:"name"`
	Passwd string `json:"passwd"`
}

type RegisterRequest struct {
	Name         string `json:"name"`
	Passwd       string `json:"passwd"`
	RegisterCode string `json:"register_code"`
}

type ScoreRequest struct {
	Score    float64 `json:"score"`
	Comment  string  `json:"comment"`
	IsPublic bool    `json:"is_public"`
}

type UpdateRoleRequest struct {
	RoleID uint `json:"role_id"`
}
