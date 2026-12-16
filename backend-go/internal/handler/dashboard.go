package handler

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"net/http"

	"controle-facil/backend-go/internal/model"
	"controle-facil/backend-go/internal/repository"

	"github.com/gin-gonic/gin"
)

type DashboardHandler struct {
	reports repository.ReportStore
}

func NewDashboardHandler(reports repository.ReportStore) *DashboardHandler {
	return &DashboardHandler{reports: reports}
}

func (h *DashboardHandler) Summary(c *gin.Context) {
	summary, err := h.reports.Summary(c.Request.Context())
	if err != nil {
		writeInternalError(c)
		return
	}
	c.JSON(http.StatusOK, summary)
}

func (h *DashboardHandler) Expenses(c *gin.Context) {
	groups, err := h.reports.ExpenseGroups(c.Request.Context())
	if err != nil {
		writeInternalError(c)
		return
	}
	c.JSON(http.StatusOK, groups)
}

func (h *DashboardHandler) ProfitCSV(c *gin.Context) {
	summary, err := h.reports.Summary(c.Request.Context())
	if err != nil {
		writeInternalError(c)
		return
	}
	content, err := encodeProfitCSV(summary.Operations)
	if err != nil {
		writeInternalError(c)
		return
	}
	c.Header("Content-Disposition", `attachment; filename="relatorio-lucro.csv"`)
	c.Data(http.StatusOK, "text/csv; charset=utf-8", content)
}

func encodeProfitCSV(operations []model.DashboardOperation) ([]byte, error) {
	var content bytes.Buffer
	writer := csv.NewWriter(&content)
	writer.Comma = ';'
	if err := writer.Write([]string{
		"codigo", "imovel", "custo_total", "venda", "lucro_liquido", "roi",
	}); err != nil {
		return nil, fmt.Errorf("write profit report header: %w", err)
	}
	for _, operation := range operations {
		if err := writer.Write([]string{
			operation.Code,
			operation.Title,
			fmt.Sprintf("%.2f", operation.CostTotal),
			fmt.Sprintf("%.2f", operation.Sale),
			fmt.Sprintf("%.2f", operation.NetProfit),
			fmt.Sprintf("%.2f", operation.ROI),
		}); err != nil {
			return nil, fmt.Errorf("write profit report row: %w", err)
		}
	}
	writer.Flush()
	if err := writer.Error(); err != nil {
		return nil, fmt.Errorf("flush profit report CSV: %w", err)
	}
	return content.Bytes(), nil
}
