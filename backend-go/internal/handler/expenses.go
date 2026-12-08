package handler

import (
	"errors"
	"net/http"

	"controle-facil/backend-go/internal/model"
	"controle-facil/backend-go/internal/repository"

	"github.com/gin-gonic/gin"
)

const expenseStatusMessage = "status must be one of the following values: PENDENTE, EFETIVADA"

type ExpensesHandler struct {
	expenses repository.ExpenseStore
}

func NewExpensesHandler(expenses repository.ExpenseStore) *ExpensesHandler {
	return &ExpensesHandler{expenses: expenses}
}

func (h *ExpensesHandler) List(c *gin.Context) {
	expenses, err := h.expenses.List(c.Request.Context(), c.Query("propertyId"))
	if err != nil {
		writeInternalError(c)
		return
	}
	c.JSON(http.StatusOK, expenses)
}

func (h *ExpensesHandler) Create(c *gin.Context) {
	input, err := readExpenseInput(c)
	if err != nil {
		writeValidationError(c, []string{"request body must be valid JSON"})
		return
	}
	expense, err := h.expenses.Create(c.Request.Context(), input)
	if isInvalidOperationPartner(err) {
		writeNestError(c, http.StatusBadRequest, "Parceiro inválido para esta operação", "Bad Request")
		return
	}
	if err != nil {
		writeInternalError(c)
		return
	}
	c.Data(http.StatusCreated, "application/json; charset=utf-8", expense)
}

func (h *ExpensesHandler) UpdateStatus(c *gin.Context) {
	fields, err := readJSONFields(c)
	if err != nil {
		writeValidationError(c, []string{expenseStatusMessage})
		return
	}
	var status model.Optional[string]
	if err := decodeOptionalString(fields, "status", &status); err != nil ||
		!status.Set || status.Null || !oneOf(status.Value, "PENDENTE", "EFETIVADA") {
		writeValidationError(c, []string{expenseStatusMessage})
		return
	}
	expense, err := h.expenses.UpdateStatus(c.Request.Context(), c.Param("id"), status.Value)
	if err != nil {
		writeInternalError(c)
		return
	}
	c.Data(http.StatusOK, "application/json; charset=utf-8", expense)
}

func (h *ExpensesHandler) Remove(c *gin.Context) {
	expense, err := h.expenses.Remove(c.Request.Context(), c.Param("id"))
	if err != nil {
		writeInternalError(c)
		return
	}
	c.Data(http.StatusOK, "application/json; charset=utf-8", expense)
}

func readExpenseInput(c *gin.Context) (model.ExpenseInput, error) {
	fields, err := readJSONFields(c)
	if err != nil {
		return model.ExpenseInput{}, err
	}
	input := model.ExpenseInput{}
	for _, field := range []struct {
		name string
		dest *model.Optional[string]
	}{
		{"propertyId", &input.PropertyID},
		{"category", &input.Category},
		{"status", &input.Status},
		{"financialCategory", &input.FinancialCategory},
		{"renovationId", &input.RenovationID},
		{"contractorPartnerId", &input.ContractorPartnerID},
		{"description", &input.Description},
		{"receiptPath", &input.ReceiptPath},
		{"contractor", &input.Contractor},
		{"notes", &input.Notes},
	} {
		_ = decodeOptionalString(fields, field.name, field.dest)
	}
	decodeLooseDecimal(fields, "amount", &input.Amount)
	input.Date = decodeAuctionDate(fields["date"], fields["date"] != nil, true)
	return input, nil
}

func isInvalidOperationPartner(err error) bool {
	return errors.Is(err, repository.ErrInvalidOperationPartner)
}
