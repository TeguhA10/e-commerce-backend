package bootstrap

import (
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/TeguhA10/e-commerce-backend/internal/domain/auth"
	authHandlerPkg "github.com/TeguhA10/e-commerce-backend/internal/domain/auth/handler"
	authRepoPkg "github.com/TeguhA10/e-commerce-backend/internal/domain/auth/repository"
	authServicePkg "github.com/TeguhA10/e-commerce-backend/internal/domain/auth/service"
	"github.com/TeguhA10/e-commerce-backend/internal/infrastructure/mail"

	"github.com/TeguhA10/e-commerce-backend/internal/middleware"
	"github.com/TeguhA10/e-commerce-backend/internal/shared"
)

func RegisterRoutes(app *App) {

	api := app.Router.Group("/api")

	v1 := api.Group("/v1")

	v1.GET("/health", func(c *gin.Context) {

		shared.Success(c, gin.H{
			"message": "server running",
		})
	})

	// AUTH DEPENDENCY

	authRepo := authRepoPkg.NewAuthRepository(
		app.DB,
	)

	otpRepo := authRepoPkg.NewOTPRepository(
		app.DB,
	)

	smtpPort, _ := strconv.Atoi(
		app.Config.SMTPPort,
	)

	mailService := mail.NewMailService(
		app.Config.SMTPHost,
		smtpPort,
		app.Config.SMTPUsername,
		app.Config.SMTPPassword,
		app.Config.SMTPFrom,
	)

	authService := authServicePkg.NewAuthService(
		authRepo,
		otpRepo,
		mailService,
		app.Config.JWTAccessSecret,
		app.Config.JWTRefreshSecret,
		app.Config.GoogleClientID,
	)

	authHandler := authHandlerPkg.NewAuthHandler(
		authService,
	)

	auth.RegisterRoutes(
		v1,
		authHandler,
		app.Redis,
	)

	// PROTECTED DEPEDENCY

	protected := api.Group("")

	protected.Use(
		middleware.Auth(app.Config.JWTAccessSecret),
	)

	protected.GET("/me", authHandler.Me)

	_ = time.Minute
}
