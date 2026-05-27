package middleware

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

func Recovery() gin.HandlerFunc {

	return gin.CustomRecovery(func(c *gin.Context, recovered any) {

		log.Printf("panic: %+v", recovered)

		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "internal server error",
		})
	})
}
