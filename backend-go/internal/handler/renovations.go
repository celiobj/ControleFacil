package handler

import (
	"net/http"

	"controle-facil/backend-go/internal/model"
	"controle-facil/backend-go/internal/repository"

	"github.com/gin-gonic/gin"
)

type RenovationsHandler struct {
	renovations repository.RenovationStore
}

func NewRenovationsHandler(renovations repository.RenovationStore) *RenovationsHandler {
	return &RenovationsHandler{renovations: renovations}
}

func (h *RenovationsHandler) List(c *gin.Context) {
	renovations, err := h.renovations.List(c.Request.Context(), c.Query("propertyId"))
	if err != nil {
		writeInternalError(c)
		return
	}
	c.JSON(http.StatusOK, renovations)
}

func (h *RenovationsHandler) Create(c *gin.Context) {
	input, err := readRenovationInput(c)
	if err != nil {
		writeValidationError(c, []string{err.Error()})
		return
	}
	renovation, err := h.renovations.Create(c.Request.Context(), input)
	if isInvalidOperationPartner(err) {
		writeNestError(c, http.StatusBadRequest, "Parceiro inválido para esta operação", "Bad Request")
		return
	}
	if err != nil {
		writeInternalError(c)
		return
	}
	c.Data(http.StatusCreated, "application/json; charset=utf-8", renovation)
}

func readRenovationInput(c *gin.Context) (model.RenovationInput, error) {
	fields, err := readOperationFields(c, renovationFields)
	if err != nil {
		return model.RenovationInput{}, err
	}
	input := model.RenovationInput{}
	for _, field := range []struct {
		name string
		dest *model.Optional[string]
	}{
		{"propertyId", &input.PropertyID},
		{"description", &input.Description},
		{"supplier", &input.Supplier},
		{"supplierPartnerId", &input.SupplierPartnerID},
		{"status", &input.Status},
	} {
		_ = decodeOptionalString(fields, field.name, field.dest)
	}
	for _, field := range []struct {
		name string
		dest *model.DecimalInput
	}{
		{"plannedAmount", &input.PlannedAmount},
		{"contractedAmount", &input.ContractedAmount},
		{"actualAmount", &input.ActualAmount},
	} {
		decodeLooseDecimal(fields, field.name, field.dest)
	}
	input.StartDate = decodeAuctionDate(fields["startDate"], fields["startDate"] != nil, false)
	input.EndDate = decodeAuctionDate(fields["endDate"], fields["endDate"] != nil, false)
	return input, nil
}
