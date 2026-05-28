package bootstrap

import (
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/TeguhA10/e-commerce-backend/internal/domain/auth"
	authHandlerPkg "github.com/TeguhA10/e-commerce-backend/internal/domain/auth/handler"
	authRepoPkg "github.com/TeguhA10/e-commerce-backend/internal/domain/auth/repository"
	authServicePkg "github.com/TeguhA10/e-commerce-backend/internal/domain/auth/service"

	"github.com/TeguhA10/e-commerce-backend/internal/middleware"
	"github.com/TeguhA10/e-commerce-backend/internal/shared"

	emailProviderPkg "github.com/TeguhA10/e-commerce-backend/internal/domain/notification/provider/email"
	notificationRenderer "github.com/TeguhA10/e-commerce-backend/internal/domain/notification/renderer"
	notificationRepoPkg "github.com/TeguhA10/e-commerce-backend/internal/domain/notification/repository"
	notificationServicePkg "github.com/TeguhA10/e-commerce-backend/internal/domain/notification/service"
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
		app.Config.OTPExpireMinutes,
		app.Config.OTPResendCooldownSeconds,
		app.Config.OTPMaxAttempts,
		app.Config.OTPMaxResendPerHour,
	)

	smtpPort, _ := strconv.Atoi(
		app.Config.SMTPPort,
	)

	notificationRepo := notificationRepoPkg.NewNotificationRepository(
		app.DB,
	)

	templateRepo := notificationRepoPkg.NewTemplateRepository(
		app.DB,
	)

	templateRenderer := notificationRenderer.NewTemplateRenderer()

	emailProvider := emailProviderPkg.NewSMTPProvider(
		app.Config.SMTPHost,
		smtpPort,
		app.Config.SMTPUsername,
		app.Config.SMTPPassword,
		app.Config.SMTPFrom,
	)

	notificationService := notificationServicePkg.NewNotificationService(
		notificationRepo,
		templateRepo,
		templateRenderer,
		emailProvider,
	)

	authService := authServicePkg.NewAuthService(
		authRepo,
		otpRepo,
		notificationService,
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
	protected.POST("/logout", authHandler.Logout)

	_ = time.Minute
}
