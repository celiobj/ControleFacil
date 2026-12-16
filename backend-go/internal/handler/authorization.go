package handler

import (
	"errors"
	"net/http"

	"controle-facil/backend-go/internal/repository"

	"github.com/gin-gonic/gin"
)

func requireCurrentUserRole(users repository.UserStore, requiredRole string) gin.HandlerFunc {
	return func(c *gin.Context) {
		user, err := users.ByID(c.Request.Context(), c.GetString("userID"))
		if errors.Is(err, repository.ErrUserNotFound) {
			writeNestError(c, http.StatusUnauthorized, "Token inválido", "Unauthorized")
			c.Abort()
			return
		}
		if err != nil {
			writeInternalError(c)
			c.Abort()
			return
		}
		if !user.Active {
			writeNestError(c, http.StatusUnauthorized, "Token inválido", "Unauthorized")
			c.Abort()
			return
		}
		sessionVersion, ok := c.Get("sessionVersion")
		version, versionOK := sessionVersion.(int64)
		if !ok || !versionOK || version != user.SessionVersion {
			writeNestError(c, http.StatusUnauthorized, "Token inválido", "Unauthorized")
			c.Abort()
			return
		}
		if requiredRole != "" && user.Role != requiredRole {
			writeNestError(c, http.StatusForbidden, "Acesso negado", "Forbidden")
			c.Abort()
			return
		}
		if user.Role == "CONSULTA" && c.Request.Method != http.MethodGet {
			writeNestError(c, http.StatusForbidden, "Acesso negado", "Forbidden")
			c.Abort()
			return
		}
		c.Set("currentUserRole", user.Role)
		c.Next()
	}
}
