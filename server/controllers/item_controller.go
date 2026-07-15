package controllers

import (
	"net/http"

	"em-server/database"
	"em-server/models"

	"github.com/gin-gonic/gin"
)

// fillItemStats 从 Score 表计算每个 item 的平均分和评分数
func fillItemStats(items *[]models.Item) {
	if len(*items) == 0 {
		return
	}
	itemIDs := make([]uint, len(*items))
	for i, item := range *items {
		itemIDs[i] = item.ID
	}

	type statsResult struct {
		ItemID   uint
		Count    int
		AvgScore float64
	}
	var stats []statsResult
	database.ItemsDB.Model(&models.Score{}).
		Select("item_id, COUNT(*) as count, COALESCE(AVG(score), 0) as avg_score").
		Where("item_id IN ?", itemIDs).
		Group("item_id").
		Find(&stats)

	statsMap := make(map[uint]statsResult)
	for _, s := range stats {
		statsMap[s.ItemID] = s
	}
	for i := range *items {
		if s, ok := statsMap[(*items)[i].ID]; ok {
			(*items)[i].RatingCount = s.Count
			(*items)[i].Rating = s.AvgScore
		}
	}
}

func GetItems(c *gin.Context) {
	var items []models.Item
	if err := database.ItemsDB.Order("id desc").Find(&items).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	fillItemStats(&items)
	c.JSON(http.StatusOK, items)
}

func GetItem(c *gin.Context) {
	id := c.Param("id")
	var item models.Item
	if err := database.ItemsDB.First(&item, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "item not found"})
		return
	}

	var stats struct {
		Count    int
		AvgScore float64
	}
	database.ItemsDB.Model(&models.Score{}).
		Select("COUNT(*) as count, COALESCE(AVG(score), 0) as avg_score").
		Where("item_id = ?", item.ID).
		Find(&stats)

	item.RatingCount = stats.Count
	item.Rating = stats.AvgScore

	c.JSON(http.StatusOK, item)
}

// CreateItem 创建作品（需要 CanCreateItem 权限）
// 自动设置 user_id 为当前登录用户
func CreateItem(c *gin.Context) {
	var item models.Item
	if err := c.ShouldBindJSON(&item); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := c.GetUint("user_id")
	item.UserID = userID

	if err := database.ItemsDB.Create(&item).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, item)
}

// UpdateItem 修改作品（作者本人或管理员）
func UpdateItem(c *gin.Context) {
	id := c.Param("id")
	userID := c.GetUint("user_id")

	var item models.Item
	if err := database.ItemsDB.First(&item, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "item not found"})
		return
	}

	if item.UserID != userID {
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

	var updateData struct {
		Title       string `json:"title"`
		Description string `json:"description"`
		Category    string `json:"category"`
		Cover       string `json:"cover"`
		Media       string `json:"media"`
	}

	if err := c.ShouldBindJSON(&updateData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	database.ItemsDB.Model(&item).Updates(updateData)
	c.JSON(http.StatusOK, item)
}

// DeleteItem 删除作品（作者本人或管理员）
func DeleteItem(c *gin.Context) {
	id := c.Param("id")
	userID := c.GetUint("user_id")

	var item models.Item
	if err := database.ItemsDB.First(&item, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "item not found"})
		return
	}

	// 作者本人或管理员可删除
	if item.UserID != userID {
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

	// 同时删除关联的评分
	database.ItemsDB.Where("item_id = ?", item.ID).Delete(&models.Score{})
	database.ItemsDB.Delete(&item)

	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}

// GetMyItems 获取当前用户创建的作品
func GetMyItems(c *gin.Context) {
	userID := c.GetUint("user_id")

	var items []models.Item
	database.ItemsDB.Where("user_id = ?", userID).Order("id desc").Find(&items)
	fillItemStats(&items)
	c.JSON(http.StatusOK, items)
}
