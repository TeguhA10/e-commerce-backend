package bootstrap

import (
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	goredis "github.com/redis/go-redis/v9"

	"github.com/TeguhA10/e-commerce-backend/internal/config"
)

type App struct {
	Config *config.Config
	DB     *pgxpool.Pool
	Redis  *goredis.Client
	Router *gin.Engine
}
