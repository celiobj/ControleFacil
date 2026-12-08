package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"controle-facil/backend-go/internal/model"
	"controle-facil/backend-go/internal/repository"

	"github.com/gin-gonic/gin"
)

type AuctionsHandler struct {
	auctions repository.AuctionStore
}

func NewAuctionsHandler(auctions repository.AuctionStore) *AuctionsHandler {
	return &AuctionsHandler{auctions: auctions}
}

func (h *AuctionsHandler) List(c *gin.Context) {
	auctions, err := h.auctions.List(c.Request.Context())
	if err != nil {
		writeInternalError(c)
		return
	}
	c.JSON(http.StatusOK, auctions)
}

func (h *AuctionsHandler) Create(c *gin.Context) {
	input, err := readAuctionInput(c)
	if err != nil {
		writeValidationError(c, []string{"request body must be valid JSON"})
		return
	}
	userID, _ := c.Get("userID")
	actor, _ := userID.(string)
	auction, err := h.auctions.Upsert(c.Request.Context(), input, actor)
	if err != nil {
		if errors.Is(err, repository.ErrInvalidAuctionPartner) {
			writeNestError(c, http.StatusBadRequest, "Parceiro inválido para esta operação", "Bad Request")
			return
		}
		writeInternalError(c)
		return
	}
	c.Data(http.StatusCreated, "application/json; charset=utf-8", auction)
}

func readAuctionInput(c *gin.Context) (model.AuctionInput, error) {
	fields, err := readJSONFields(c)
	if err != nil {
		return model.AuctionInput{}, err
	}
	input := model.AuctionInput{}
	for _, field := range []struct {
		name string
		dest *model.Optional[string]
	}{
		{"propertyId", &input.PropertyID},
		{"auctioneerPartnerId", &input.AuctioneerPartnerID},
		{"brokerPartnerId", &input.BrokerPartnerID},
		{"auctioneer", &input.Auctioneer},
		{"broker", &input.Broker},
		{"portal", &input.Portal},
		{"processNumber", &input.ProcessNumber},
		{"notes", &input.Notes},
	} {
		_ = decodeOptionalString(fields, field.name, field.dest)
	}
	for _, field := range []struct {
		name string
		dest *model.DecimalInput
	}{
		{"appraisalValue", &input.AppraisalValue},
		{"minimumValue", &input.MinimumValue},
		{"auctionValue", &input.AuctionValue},
	} {
		decodeLooseDecimal(fields, field.name, field.dest)
	}
	input.AuctionDate = decodeAuctionDate(fields["auctionDate"], fields["auctionDate"] != nil, true)
	input.AcquisitionDate = decodeAuctionDate(fields["acquisitionDate"], fields["acquisitionDate"] != nil, false)
	return input, nil
}

func decodeLooseDecimal(fields map[string]json.RawMessage, name string, destination *model.DecimalInput) {
	raw, exists := fields[name]
	if !exists {
		return
	}
	destination.Set = true
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "null" {
		destination.Null = true
		return
	}
	if strings.HasPrefix(trimmed, `"`) {
		if err := json.Unmarshal(raw, &destination.Value); err != nil {
			destination.Value = trimmed
		}
		return
	}
	destination.Value = trimmed
}

func decodeAuctionDate(raw json.RawMessage, exists, nullAsEpoch bool) model.Optional[string] {
	if !exists {
		return model.Optional[string]{}
	}
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "null" {
		if nullAsEpoch {
			return model.Optional[string]{Set: true, Value: "1970-01-01T00:00:00.000"}
		}
		return model.Optional[string]{}
	}
	if strings.HasPrefix(trimmed, `"`) {
		var value string
		if err := json.Unmarshal(raw, &value); err != nil {
			return model.Optional[string]{Set: true, Value: trimmed}
		}
		if !nullAsEpoch && value == "" {
			return model.Optional[string]{}
		}
		return model.Optional[string]{Set: true, Value: normalizeLooseDate(value)}
	}
	if !nullAsEpoch && (trimmed == "0" || trimmed == "false") {
		return model.Optional[string]{}
	}
	if nullAsEpoch && trimmed == "false" {
		return model.Optional[string]{Set: true, Value: "1970-01-01T00:00:00.000"}
	}
	if trimmed == "true" {
		return model.Optional[string]{Set: true, Value: "1970-01-01T00:00:00.001"}
	}
	if milliseconds, err := strconv.ParseInt(trimmed, 10, 64); err == nil {
		return model.Optional[string]{Set: true, Value: time.UnixMilli(milliseconds).UTC().Format("2006-01-02T15:04:05.000")}
	}
	return model.Optional[string]{Set: true, Value: trimmed}
}

func normalizeLooseDate(value string) string {
	for _, layout := range []string{
		time.RFC3339Nano,
		"2006-01-02T15:04:05.999999999",
		"2006-01-02T15:04:05.999",
		"2006-01-02",
	} {
		if parsed, err := time.Parse(layout, value); err == nil {
			return parsed.UTC().Format("2006-01-02T15:04:05.000")
		}
	}
	return value
}
