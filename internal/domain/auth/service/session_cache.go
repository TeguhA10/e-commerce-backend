package service

import (
	"context"
	"time"

	goredis "github.com/redis/go-redis/v9"
)

type SessionCache struct {
	Redis *goredis.Client
}

func NewSessionCache(
	rdb *goredis.Client,
) *SessionCache {

	return &SessionCache{
		Redis: rdb,
	}
}

func (s *SessionCache) Set(
	userID string,
	token string,
) error {

	return s.Redis.Set(
		context.Background(),
		"auth:"+token,
		userID,
		time.Minute*15,
	).Err()
}

func (s *SessionCache) Get(
	token string,
) (string, error) {

	return s.Redis.Get(
		context.Background(),
		"auth:"+token,
	).Result()
}
