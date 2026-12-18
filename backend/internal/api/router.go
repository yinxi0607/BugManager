package api

import (
	"bugmanager/internal/config"
	"bugmanager/internal/middleware"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// RegisterRoutes 注册全部路由
func RegisterRoutes(r *gin.Engine, cfg *config.Config, h *Handler, db *gorm.DB) {
	r.Use(middleware.CORS())

	// 健康检查
	r.GET("/api/v1/health", func(c *gin.Context) {
		OK(c, gin.H{"status": "ok"})
	})

	v1 := r.Group("/api/v1")
	{
		// 认证
		v1.POST("/auth/login", h.User.Login)

		// 需要登录
		auth := v1.Group("", middleware.Auth(cfg.JWTSecret, db))
		{
			auth.GET("/users/me", h.User.GetMe)
			auth.GET("/users/options", h.User.ListUserOptions)
			auth.PUT("/users/me/password", h.User.ChangePassword)

			// 管理员:用户管理
			admin := auth.Group("", middleware.AdminOnly())
			{
				admin.GET("/admin/users", h.User.AdminListUsers)
				admin.POST("/admin/users", h.User.AdminCreateUser)
				admin.PUT("/admin/users/:id", h.User.AdminUpdateUser)
			}

			// 项目
			auth.GET("/projects", h.Project.List)
			auth.POST("/projects", middleware.AdminOnly(), h.Project.Create)
			auth.GET("/projects/:id", h.Project.Get)
			auth.PUT("/projects/:id", middleware.AdminOnly(), h.Project.Update)
			auth.GET("/projects/:id/members", h.Project.ListMembers)
			auth.POST("/projects/:id/members", middleware.AdminOnly(), h.Project.AddMember)
			auth.DELETE("/projects/:id/members", middleware.AdminOnly(), h.Project.RemoveMember)

			// Bug
			auth.GET("/bugs", h.Bug.List)
			auth.POST("/bugs", h.Bug.Create)
			auth.GET("/bugs/:id", h.Bug.Get)
			auth.PUT("/bugs/:id", h.Bug.Update)
			auth.DELETE("/bugs/:id", middleware.AdminOnly(), h.Bug.Delete)
			auth.GET("/bugs/:id/history", h.Bug.ListHistory)
			auth.GET("/dashboard", h.Bug.Dashboard)

			// 评论
			auth.GET("/bugs/:id/comments", h.Collab.ListComments)
			auth.POST("/bugs/:id/comments", h.Collab.CreateComment)

			// 附件
			auth.POST("/attachments", h.Collab.Upload)
			auth.GET("/attachments/:id", h.Collab.Download)
			auth.GET("/bugs/:id/attachments", h.Collab.ListAttachments)
			auth.DELETE("/attachments/:id", h.Collab.DeleteAttachment)

			// 通知
			auth.GET("/notifications", h.Collab.ListNotifications)
			auth.GET("/notifications/unread_count", h.Collab.UnreadCount)
			auth.PUT("/notifications/:id/read", h.Collab.MarkRead)
			auth.PUT("/notifications/read-all", h.Collab.MarkAllRead)

			// API 密钥(AK/SK)管理:仅网页登录可操作
			keys := auth.Group("", middleware.JWTOnly())
			{
				keys.GET("/apikeys", h.ApiKey.List)
				keys.POST("/apikeys", h.ApiKey.Create)
				keys.PUT("/apikeys/:id/status", h.ApiKey.SetStatus)
				keys.DELETE("/apikeys/:id", h.ApiKey.Delete)
			}
		}
	}
}
