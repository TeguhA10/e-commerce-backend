package middleware

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	goredis "github.com/redis/go-redis/v9"
)

func RateLimit(
	rdb *goredis.Client,
	maxRequest int,
	duration time.Duration,
) gin.HandlerFunc {

	return func(c *gin.Context) {

		ip := c.ClientIP()

		key := "rate_limit:" + ip

		count, _ := rdb.Incr(
			context.Background(),
			key,
		).Result()

		if count == 1 {
			rdb.Expire(
				context.Background(),
				key,
				duration,
			)
		}

		if count > int64(maxRequest) {

			c.Header(
				"Retry-After",
				strconv.Itoa(
					int(duration.Seconds()),
				),
			)

			c.AbortWithStatusJSON(
				http.StatusTooManyRequests,
				gin.H{
					"message": "too many requests",
				},
			)

			return
		}

		c.Next()
	}
}
