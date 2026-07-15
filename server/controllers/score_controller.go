package controllers

import (
	"net/http"

	"em-server/database"
	"em-server/models"

	"github.com/gin-gonic/gin"
)

// CreateScore 评分 + 评论
// POST /items/:id/scores （需要登录 + CanRate 权限）
// 高级用户/管理员默认公开评论
func CreateScore(c *gin.Context) {
	itemID := c.Param("id")
	userID := c.GetUint("user_id")

	var req models.ScoreRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 检查 item 是否存在
	var item models.Item
	if err := database.ItemsDB.First(&item, itemID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "item not found"})
		return
	}

	// 检查是否已有评分记录
	var existing models.Score
	if err := database.ItemsDB.Where("item_id = ? AND user_id = ?", itemID, userID).First(&existing).Error; err == nil {
		c.JSON(http.StatusConflict, gin.H{"error": "already rated this item"})
		return
	}

	// 高级/管理员用户默认公开评论
	isPublic := req.IsPublic
	if role, exists := c.Get("role"); exists {
		if r, ok := role.(models.Role); ok {
			if r.CanPublishComment {
				isPublic = true
			}
		}
	}

	score := models.Score{
		ItemID:   item.ID,
		UserID:   userID,
		Score:    req.Score,
		Comment:  req.Comment,
		IsPublic: isPublic,
	}
	if err := database.ItemsDB.Create(&score).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var user models.User
	database.UsersDB.First(&user, userID)
	score.UserName = user.Name

	c.JSON(http.StatusCreated, gin.H{
		"message": "score submitted",
		"score":   score,
	})
}

// GetScores 获取某 item 的评分和评论
func GetScores(c *gin.Context) {
	itemID := c.Param("id")
	userID := c.GetUint("user_id")

	query := database.ItemsDB.Where("item_id = ?", itemID)
	if userID > 0 {
		query = query.Where("is_public = ? OR user_id = ?", true, userID)
	} else {
		query = query.Where("is_public = ?", true)
	}

	var scores []models.Score
	query.Order("created_at desc").Find(&scores)

	fillScoresUserNames(&scores)
	c.JSON(http.StatusOK, scores)
}

// UpdateScore 更新评分（作者本人）
// PUT /scores/:id
func UpdateScore(c *gin.Context) {
	scoreID := c.Param("id")
	userID := c.GetUint("user_id")

	var score models.Score
	if err := database.ItemsDB.First(&score, scoreID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "score not found"})
		return
	}

	if score.UserID != userID {
		if role, exists := c.Get("role"); exists {
			if r, ok := role.(models.Role); !ok || !r.CanManageUsers {
				c.JSON(http.StatusForbidden, gin.H{"error": "permission denied"})
				return
			}
		} else {
			c.JSON(http.StatusForbidden, gin.H{"error": "permission denied"})
			return
		}
	}

	var req models.ScoreRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	score.Score = req.Score
	score.Comment = req.Comment

	// 公开状态权限检查
	if req.IsPublic {
		if role, exists := c.Get("role"); exists {
			if r, ok := role.(models.Role); ok && !r.CanPublishComment {
				c.JSON(http.StatusForbidden, gin.H{"error": "no permission to publish comment"})
				return
			}
		}
	}
	score.IsPublic = req.IsPublic

	database.ItemsDB.Save(&score)

	var user models.User
	database.UsersDB.First(&user, userID)
	score.UserName = user.Name

	c.JSON(http.StatusOK, gin.H{"message": "updated", "score": score})
}

// UpdateScorePublic 更新评分的公开状态
// PUT /scores/:id/public （作者本人）
func UpdateScorePublic(c *gin.Context) {
	scoreID := c.Param("id")
	userID := c.GetUint("user_id")

	var score models.Score
	if err := database.ItemsDB.First(&score, scoreID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "score not found"})
		return
	}

	// 只能修改自己的
	if score.UserID != userID {
		// 管理员也可以改
		if role, exists := c.Get("role"); exists {
			if r, ok := role.(models.Role); !ok || !r.CanManageUsers {
				c.JSON(http.StatusForbidden, gin.H{"error": "permission denied"})
				return
			}
		} else {
			c.JSON(http.StatusForbidden, gin.H{"error": "permission denied"})
			return
		}
	}

	var req struct {
		IsPublic bool `json:"is_public"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 如果没有公开评论权限，不能设为公开
	if req.IsPublic {
		if role, exists := c.Get("role"); exists {
			if r, ok := role.(models.Role); ok && !r.CanPublishComment {
				c.JSON(http.StatusForbidden, gin.H{"error": "no permission to publish comment"})
				return
			}
		}
	}

	score.IsPublic = req.IsPublic
	database.ItemsDB.Save(&score)
	c.JSON(http.StatusOK, gin.H{"message": "updated", "score": score})
}

// DeleteScore 删除评分
// DELETE /scores/:id （作者本人或管理员）
func DeleteScore(c *gin.Context) {
	scoreID := c.Param("id")
	userID := c.GetUint("user_id")

	var score models.Score
	if err := database.ItemsDB.First(&score, scoreID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "score not found"})
		return
	}

	// 作者本人或管理员可删除
	if score.UserID != userID {
		if role, exists := c.Get("role"); exists {
			if r, ok := role.(models.Role); !ok || !r.CanManageUsers {
				c.JSON(http.StatusForbidden, gin.H{"error": "permission denied"})
				return
			}
		} else {
			c.JSON(http.StatusForbidden, gin.H{"error": "permission denied"})
			return
		}
	}

	database.ItemsDB.Delete(&score)
	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}

// GetMyScores 获取当前用户的所有评分
// GET /me/scores
func GetMyScores(c *gin.Context) {
	userID := c.GetUint("user_id")

	var scores []models.Score
	database.ItemsDB.Where("user_id = ?", userID).Order("created_at desc").Find(&scores)
	fillScoresUserNames(&scores)
	c.JSON(http.StatusOK, scores)
}

func fillScoresUserNames(scores *[]models.Score) {
	if len(*scores) == 0 {
		return
	}
	userIDs := make([]uint, len(*scores))
	for i, s := range *scores {
		userIDs[i] = s.UserID
	}
	var users []models.User
	database.UsersDB.Where("id IN ?", userIDs).Find(&users)
	userMap := make(map[uint]string)
	for _, u := range users {
		userMap[u.ID] = u.Name
	}
	for i := range *scores {
		(*scores)[i].UserName = userMap[(*scores)[i].UserID]
	}
}
