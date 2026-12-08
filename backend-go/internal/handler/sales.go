package handler

import (
	"net/http"

	"controle-facil/backend-go/internal/model"
	"controle-facil/backend-go/internal/repository"

	"github.com/gin-gonic/gin"
)

type SalesHandler struct {
	sales repository.SaleStore
}

func NewSalesHandler(sales repository.SaleStore) *SalesHandler {
	return &SalesHandler{sales: sales}
}

func (h *SalesHandler) List(c *gin.Context) {
	sales, err := h.sales.List(c.Request.Context())
	if err != nil {
		writeInternalError(c)
		return
	}
	c.JSON(http.StatusOK, sales)
}

func (h *SalesHandler) Create(c *gin.Context) {
	input, err := readSaleInput(c)
	if err != nil {
		writeValidationError(c, []string{"request body must be valid JSON"})
		return
	}
	userID, _ := c.Get("userID")
	actor, _ := userID.(string)
	sale, err := h.sales.Upsert(c.Request.Context(), input, actor)
	if isInvalidOperationPartner(err) {
		writeNestError(c, http.StatusBadRequest, "Parceiro inválido para esta operação", "Bad Request")
		return
	}
	if err != nil {
		writeInternalError(c)
		return
	}
	c.Data(http.StatusCreated, "application/json; charset=utf-8", sale)
}

func readSaleInput(c *gin.Context) (model.SaleInput, error) {
	fields, err := readJSONFields(c)
	if err != nil {
		return model.SaleInput{}, err
	}
	input := model.SaleInput{}
	for _, field := range []struct {
		name string
		dest *model.Optional[string]
	}{
		{"propertyId", &input.PropertyID},
		{"buyerPartnerId", &input.BuyerPartnerID},
		{"buyer", &input.Buyer},
		{"notes", &input.Notes},
	} {
		_ = decodeOptionalString(fields, field.name, field.dest)
	}
	for _, field := range []struct {
		name string
		dest *model.DecimalInput
	}{
		{"saleAmount", &input.SaleAmount},
		{"brokerage", &input.Brokerage},
		{"taxes", &input.Taxes},
	} {
		decodeLooseDecimal(fields, field.name, field.dest)
	}
	input.SaleDate = decodeAuctionDate(fields["saleDate"], fields["saleDate"] != nil, true)
	return input, nil
}
