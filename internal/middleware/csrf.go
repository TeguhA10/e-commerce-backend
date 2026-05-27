package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func CSRF() gin.HandlerFunc {

	return func(c *gin.Context) {

		csrfCookie, err := c.Cookie("csrf_token")

		if err != nil {
			c.AbortWithStatusJSON(
				http.StatusForbidden,
				gin.H{
					"message": "missing csrf cookie",
				},
			)
			return
		}

		csrfHeader := c.GetHeader(
			"X-CSRF-Token",
		)

		if csrfHeader == "" || csrfHeader != csrfCookie {

			c.AbortWithStatusJSON(
				http.StatusForbidden,
				gin.H{
					"message": "invalid csrf token",
				},
			)

			return
		}

		c.Next()
	}
}
