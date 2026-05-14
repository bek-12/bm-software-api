package routes

import (
	"github.com/bek-12/bm-software-api/handlers"
	"github.com/bek-12/bm-software-api/middleware"
	"github.com/gin-gonic/gin"
)

func Register(r *gin.Engine) {
	api := r.Group("/api")

	// ── Auth ──────────────────────────────────────────────────────────────────
	auth := api.Group("/auth")
	{
		auth.POST("/login", handlers.Login)
		auth.POST("/change-password", middleware.RequireAuth(), handlers.ChangePassword)
		auth.GET("/profile", middleware.RequireAuth(), handlers.GetProfile)
		auth.PUT("/profile", middleware.RequireAuth(), handlers.UpdateProfile)
	}

	// ── Projects ──────────────────────────────────────────────────────────────
	projects := api.Group("/projects")
	{
		projects.GET("", handlers.GetProjects)
		projects.GET("/:id", handlers.GetProject)
		projects.POST("", middleware.RequireAuth(), handlers.CreateProject)
		projects.PUT("/:id", middleware.RequireAuth(), handlers.UpdateProject)
		projects.DELETE("/:id", middleware.RequireAuth(), handlers.DeleteProject)
	}

	// ── Demo Requests ─────────────────────────────────────────────────────────
	demo := api.Group("/demo-requests")
	{
		demo.POST("", handlers.CreateDemoRequest)
		demo.GET("", middleware.RequireAuth(), handlers.GetDemoRequests)
		demo.PUT("/:id", middleware.RequireAuth(), handlers.UpdateDemoRequestStatus)
		demo.DELETE("/:id", middleware.RequireAuth(), handlers.DeleteDemoRequest)
	}

	// Health check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})
}
