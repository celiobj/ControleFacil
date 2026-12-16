package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func writeNestError(c *gin.Context, status int, message any, name string) {
	c.JSON(status, gin.H{
		"statusCode": status,
		"message":    message,
		"error":      name,
	})
}

func writeInternalError(c *gin.Context) {
	writeNestError(c, http.StatusInternalServerError, "Internal server error", "Internal Server Error")
}

func writeValidationError(c *gin.Context, messages []string) {
	writeNestError(c, http.StatusBadRequest, messages, "Bad Request")
}
