package handler

import (
	"errors"
	"net/http"

	"controle-facil/backend-go/internal/repository"

	"github.com/gin-gonic/gin"
)

type FinancialHandler struct {
	financial repository.FinancialStore
}

func NewFinancialHandler(financial repository.FinancialStore) *FinancialHandler {
	return &FinancialHandler{financial: financial}
}

func (h *FinancialHandler) ForProperty(c *gin.Context) {
	result, err := h.financial.ForProperty(c.Request.Context(), c.Param("id"))
	if errors.Is(err, repository.ErrPropertyNotFound) {
		writeNestError(c, http.StatusNotFound, "Imóvel não encontrado", "Not Found")
		return
	}
	if err != nil {
		writeInternalError(c)
		return
	}
	c.JSON(http.StatusOK, result)
}
