package security

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

func AuthMiddleware(manager *JWTManager) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if header == "" {
			writeUnauthorized(c, "Token ausente")
			return
		}
		if !strings.HasPrefix(header, "Bearer ") {
			writeUnauthorized(c, "Token inválido")
			return
		}
		value := strings.Replace(header, "Bearer ", "", 1)
		claims, err := manager.Verify(value)
		if err != nil {
			writeUnauthorized(c, "Token inválido")
			return
		}
		c.Set("userID", claims.Subject)
		c.Set("sessionVersion", *claims.SessionVersion)
		c.Next()
	}
}

func writeUnauthorized(c *gin.Context, message string) {
	c.JSON(http.StatusUnauthorized, gin.H{
		"statusCode": http.StatusUnauthorized,
		"message":    message,
		"error":      "Unauthorized",
	})
	c.Abort()
}
