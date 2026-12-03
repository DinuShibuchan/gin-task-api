package middleware

import (
	"log"

	"github.com/gin-gonic/gin"
)

// RequestLogger logs the HTTP method and URL of each incoming request.
func RequestLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		log.Printf("[REQUEST] %s %s", c.Request.Method, c.Request.URL.String())
		c.Next()
	}
}
