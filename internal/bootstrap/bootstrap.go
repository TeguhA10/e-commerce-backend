package bootstrap

import (
	"github.com/gin-gonic/gin"

	"github.com/TeguhA10/e-commerce-backend/internal/config"
	"github.com/TeguhA10/e-commerce-backend/internal/database"
	redisclient "github.com/TeguhA10/e-commerce-backend/internal/redis"
)

func NewApp() *App {

	cfg := config.LoadConfig()

	db := database.NewPostgres(cfg)

	rdb := redisclient.NewRedis(cfg)

	router := gin.New()

	app := &App{
		Config: cfg,
		DB:     db,
		Redis:  rdb,
		Router: router,
	}

	return app
}
