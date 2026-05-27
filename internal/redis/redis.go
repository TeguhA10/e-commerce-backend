package redis

import (
	"context"
	"log"

	goredis "github.com/redis/go-redis/v9"

	"github.com/TeguhA10/e-commerce-backend/internal/config"
)

func NewRedis(cfg *config.Config) *goredis.Client {

	rdb := goredis.NewClient(&goredis.Options{
		Addr:     cfg.RedisAddr,
		Password: cfg.RedisPassword,
		DB:       0,
	})

	_, err := rdb.Ping(context.Background()).Result()

	if err != nil {
		log.Fatal(err)
	}

	log.Println("redis connected")

	return rdb
}
