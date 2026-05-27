package auth

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"

	"github.com/TeguhA10/e-commerce-backend/internal/domain/auth/handler"
	"github.com/TeguhA10/e-commerce-backend/internal/middleware"
)

func RegisterRoutes(
	v1 *gin.RouterGroup,
	authHandler *handler.AuthHandler,
	redis *redis.Client,
) {

	auth := v1.Group("/auth")

	// RATE LIMIT
	auth.Use(
		middleware.RateLimit(
			redis,
			10,
			time.Minute,
		),
	)

	auth.POST("/register", authHandler.Register)
	auth.POST("/login", authHandler.Login)
	auth.POST("/refresh", authHandler.Refresh)
	auth.POST("/google", authHandler.GoogleLogin)
	auth.POST("/verify-email", authHandler.VerifyEmail)
	auth.POST("/request-password-reset", authHandler.RequestPasswordReset)
	auth.POST("/reset-password", authHandler.ResetPassword)
}
