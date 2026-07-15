package routes

import (
	"em-server/controllers"
	"em-server/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
	r := gin.Default()

	// ========== 公开接口（无需登录）==========
	r.POST("/register", controllers.Register)
	r.POST("/login", controllers.Login)
	r.POST("/refresh", controllers.RefreshToken)

	r.GET("/items", controllers.GetItems)
	r.GET("/items/:id", controllers.GetItem)
	r.GET("/items/:id/scores", controllers.GetScores)

	r.GET("/oauth/github", controllers.GitHubLogin)
	r.POST("/oauth/github/exchange", controllers.GitHubExchange)
	r.POST("/oauth/github/bind", controllers.GitHubBind)

	// ========== 需要登录 ==========
	auth := r.Group("/")
	auth.Use(middleware.AuthRequired())
	{
		auth.GET("/me/github", controllers.GetMyGitHub)
		auth.DELETE("/me/github", controllers.UnbindGitHub)

		auth.GET("/me", controllers.GetMe)

		// 我的评分 & 我的作品
		auth.GET("/me/scores", controllers.GetMyScores)
		auth.GET("/me/items", controllers.GetMyItems)

		// 评分相关（需要 CanRate）
		auth.POST("/items/:id/scores",
			middleware.PermissionRequired("CanRate"),
			controllers.CreateScore)

		// 评分管理（作者本人或管理员）
		auth.PUT("/scores/:id", controllers.UpdateScore)
		auth.PUT("/scores/:id/public", controllers.UpdateScorePublic)
		auth.DELETE("/scores/:id", controllers.DeleteScore)

		// 新增作品（需要 CanCreateItem）
		auth.POST("/items",
			middleware.PermissionRequired("CanCreateItem"),
			controllers.CreateItem)

		// 修改作品（作者本人或管理员）
		auth.PUT("/items/:id", controllers.UpdateItem)

		// 删除作品
		auth.DELETE("/items/:id", controllers.DeleteItem)

		// 管理后台（需要 CanManageUsers）
		admin := auth.Group("/admin")
		admin.Use(middleware.PermissionRequired("CanManageUsers"))
		{
			admin.GET("/users", controllers.GetUsers)
			admin.GET("/roles", controllers.GetRoles)
			admin.PUT("/users/:id/role", controllers.UpdateUserRole)
		}
	}

	return r
}
