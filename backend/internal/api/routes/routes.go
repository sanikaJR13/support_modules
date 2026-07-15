package routes

import (
	"time"

	"backend/internal/api/handlers"
	"backend/internal/api/middleware"
	"backend/internal/config"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine, handler *handlers.AuthHandler, cfg *config.Config) {
	// Apply CORS globally to all routes (including preflights and unmatched routes)
	r.Use(middleware.CORSMiddleware())

	// Handle preflights for unmatched paths (like OPTIONS)
	r.NoRoute(middleware.CORSMiddleware(), func(c *gin.Context) {
		c.JSON(404, gin.H{
			"success": false,
			"message": "Route not found.",
		})
	})

	// Base router group
	api := r.Group("/api")
	auth := api.Group("/auth")
	{
		// Public routes with specific rate limits
		auth.POST("/register", middleware.RateLimiter(5, 1*time.Minute), handler.Register)
		auth.POST("/login", middleware.RateLimiter(10, 1*time.Minute), handler.Login)
		auth.POST("/forgot-password", middleware.RateLimiter(5, 1*time.Minute), handler.ForgotPassword)
		auth.POST("/verify-otp", middleware.RateLimiter(10, 1*time.Minute), handler.VerifyOTP)
		auth.POST("/reset-password", middleware.RateLimiter(5, 1*time.Minute), handler.ResetPassword)
		auth.POST("/refresh-token", handler.RefreshToken)
		auth.POST("/logout", handler.Logout)

		// Protected routes
		protected := auth.Group("")
		protected.Use(middleware.AuthMiddleware(cfg))
		{
			protected.GET("/profile", handler.GetProfile)
		}
	}
}
