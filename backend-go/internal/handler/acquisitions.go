package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"controle-facil/backend-go/internal/model"
	"controle-facil/backend-go/internal/repository"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgconn"
)

var acquisitionUUIDPattern = regexp.MustCompile(`(?i)^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

type AcquisitionsHandler struct {
	acquisitions repository.AcquisitionStore
}

func NewAcquisitionsHandler(acquisitions repository.AcquisitionStore) *AcquisitionsHandler {
	return &AcquisitionsHandler{acquisitions: acquisitions}
}

func (h *AcquisitionsHandler) List(c *gin.Context) {
	acquisitions, err := h.acquisitions.List(c.Request.Context(), c.Query("propertyId"))
	if err != nil {
		writeInternalError(c)
		return
	}
	c.JSON(http.StatusOK, acquisitions)
}

func (h *AcquisitionsHandler) Find(c *gin.Context) {
	acquisition, err := h.acquisitions.Find(c.Request.Context(), c.Param("id"))
	if err != nil {
		if errors.Is(err, repository.ErrAcquisitionNotFound) {
			writeNestError(c, http.StatusNotFound, "Aquisição não encontrada", "Not Found")
			return
		}
		writeInternalError(c)
		return
	}
	c.Data(http.StatusOK, "application/json; charset=utf-8", acquisition)
}

func (h *AcquisitionsHandler) Create(c *gin.Context) {
	input, messages, ok := readAcquisitionInput(c, true)
	if !ok {
		writeValidationError(c, messages)
		return
	}
	acquisition, err := h.acquisitions.Create(c.Request.Context(), input)
	if err != nil {
		h.writeMutationError(c, err)
		return
	}
	c.Data(http.StatusCreated, "application/json; charset=utf-8", acquisition)
}

func (h *AcquisitionsHandler) Update(c *gin.Context) {
	input, messages, ok := readAcquisitionInput(c, false)
	if !ok {
		writeValidationError(c, messages)
		return
	}
	acquisition, err := h.acquisitions.Update(c.Request.Context(), c.Param("id"), input)
	if err != nil {
		h.writeMutationError(c, err)
		return
	}
	c.Data(http.StatusOK, "application/json; charset=utf-8", acquisition)
}

func (h *AcquisitionsHandler) writeMutationError(c *gin.Context, err error) {
	if errors.Is(err, repository.ErrAcquisitionNotFound) {
		writeNestError(c, http.StatusNotFound, "Aquisição não encontrada", "Not Found")
		return
	}
	var pgError *pgconn.PgError
	if errors.As(err, &pgError) {
		switch pgError.Code {
		case "23505":
			writeNestError(c, http.StatusConflict, "Já existe uma aquisição para este imóvel", "Conflict")
			return
		case "23503":
			writeNestError(c, http.StatusNotFound, "Imóvel não encontrado", "Not Found")
			return
		}
	}
	writeInternalError(c)
}

func readAcquisitionInput(c *gin.Context, create bool) (model.AcquisitionInput, []string, bool) {
	fields, err := readJSONFields(c)
	if err != nil {
		return model.AcquisitionInput{}, []string{"request body must be valid JSON"}, false
	}
	var input model.AcquisitionInput
	var messages []string
	stringFields := []struct {
		name string
		dest *model.Optional[string]
	}{
		{"propertyId", &input.PropertyID},
		{"purchaseDate", &input.PurchaseDate},
		{"acquisitionDate", &input.AcquisitionDate},
		{"paymentDate", &input.PaymentDate},
		{"paymentMethod", &input.PaymentMethod},
		{"status", &input.Status},
		{"source", &input.Source},
		{"notes", &input.Notes},
	}
	for _, field := range stringFields {
		if err := decodeOptionalString(fields, field.name, field.dest); err != nil {
			if field.name == "notes" {
				messages = append(messages, err.Error())
			}
		}
	}
	if create && (!input.PropertyID.Set || input.PropertyID.Null) {
		messages = append(messages, "propertyId must be a UUID")
	} else if input.PropertyID.Set && !input.PropertyID.Null &&
		!acquisitionUUIDPattern.MatchString(input.PropertyID.Value) {
		messages = append(messages, "propertyId must be a UUID")
	}

	for _, field := range []struct {
		name string
		dest *model.DecimalInput
	}{
		{"purchasePrice", &input.PurchasePrice},
		{"auctioneerCommission", &input.AuctioneerCommission},
		{"ownResourcesAmount", &input.OwnResourcesAmount},
		{"fgtsAmount", &input.FGTSAmount},
		{"financingAmount", &input.FinancingAmount},
		{"otherResourcesAmount", &input.OtherResourcesAmount},
	} {
		if message := decodeAcquisitionAmount(fields, field.name, field.dest); message != "" {
			messages = append(messages, message)
		}
	}
	for _, field := range []struct {
		name string
		dest *model.Optional[string]
	}{
		{"purchaseDate", &input.PurchaseDate},
		{"acquisitionDate", &input.AcquisitionDate},
		{"paymentDate", &input.PaymentDate},
	} {
		if field.dest.Set && !field.dest.Null {
			normalized, err := normalizeAcquisitionDate(field.dest.Value)
			if err != nil {
				messages = append(messages, field.name+" must be a Date instance")
			} else {
				field.dest.Value = normalized
			}
		}
	}

	enumFields := []struct {
		name       string
		value      model.Optional[string]
		candidates []string
	}{
		{"paymentMethod", input.PaymentMethod, []string{"OWN_RESOURCES", "FGTS", "FINANCING", "FGTS_AND_OWN_RESOURCES", "FINANCING_AND_OWN_RESOURCES", "FGTS_AND_FINANCING", "MIXED", "OTHER"}},
		{"status", input.Status, []string{"PLANNED", "COMPLETED", "CANCELLED"}},
		{"source", input.Source, []string{"AUCTION", "DIRECT", "PREFERENCE", "ONLINE", "OTHER"}},
	}
	for _, field := range enumFields {
		if field.value.Set && !field.value.Null && !oneOf(field.value.Value, field.candidates...) {
			messages = append(messages, fmt.Sprintf("%s must be one of the following values: %s", field.name, strings.Join(field.candidates, ", ")))
		}
	}
	if input.Notes.Set && !input.Notes.Null {
		if utf16Length(input.Notes.Value) > 2000 {
			messages = append(messages, "notes must be shorter than or equal to 2000 characters")
		}
	}
	if len(messages) > 0 {
		return model.AcquisitionInput{}, messages, false
	}
	return input, nil, true
}

func decodeAcquisitionAmount(fields map[string]json.RawMessage, name string, destination *model.DecimalInput) string {
	raw, exists := fields[name]
	if !exists {
		return ""
	}
	destination.Set = true
	if strings.TrimSpace(string(raw)) == "null" {
		destination.Null = true
		return ""
	}
	var value float64
	var parseErr error
	trimmed := strings.TrimSpace(string(raw))
	if len(trimmed) > 0 && trimmed[0] == '"' {
		var text string
		if err := json.Unmarshal([]byte(trimmed), &text); err != nil {
			parseErr = err
		} else if text == "" {
			parseErr = errors.New("empty numeric string")
		} else {
			value, parseErr = strconv.ParseFloat(strings.TrimSpace(text), 64)
		}
	} else if trimmed == "true" || trimmed == "false" {
		if trimmed == "true" {
			value = 1
		}
	} else {
		var number json.Number
		if err := json.Unmarshal(raw, &number); err != nil {
			parseErr = err
		} else {
			value, parseErr = strconv.ParseFloat(number.String(), 64)
		}
	}
	if parseErr != nil || math.IsNaN(value) || math.IsInf(value, 0) {
		return name + " must be a number conforming to the specified constraints"
	}
	formatted := strconv.FormatFloat(value, 'f', -1, 64)
	decimalPlaces := 0
	if point := strings.IndexByte(formatted, '.'); point >= 0 {
		decimalPlaces = len(formatted) - point - 1
	}
	if decimalPlaces > 2 {
		return name + " must be a number conforming to the specified constraints"
	}
	destination.Value = formatted
	if value < 0 {
		return name + " must not be less than 0"
	}
	return ""
}

func normalizeAcquisitionDate(value string) (string, error) {
	if parsed, err := time.Parse(time.RFC3339Nano, value); err == nil {
		return parsed.UTC().Format("2006-01-02T15:04:05.000"), nil
	}
	if parsed, err := time.Parse("2006-01-02", value); err == nil {
		return parsed.UTC().Format("2006-01-02T15:04:05.000"), nil
	}
	for _, layout := range []string{"2006-01-02T15:04:05.999999999", "2006-01-02T15:04:05.999"} {
		if parsed, err := time.ParseInLocation(layout, value, time.Local); err == nil {
			return parsed.UTC().Format("2006-01-02T15:04:05.000"), nil
		}
	}
	return "", errors.New("invalid date")
}

func decodeOptionalString(fields map[string]json.RawMessage, name string, destination *model.Optional[string]) error {
	raw, exists := fields[name]
	if !exists {
		return nil
	}
	destination.Set = true
	if strings.TrimSpace(string(raw)) == "null" {
		destination.Null = true
		return nil
	}
	if err := json.Unmarshal(raw, &destination.Value); err != nil {
		return fmt.Errorf("%s must be a string", name)
	}
	return nil
}

func readJSONFields(c *gin.Context) (map[string]json.RawMessage, error) {
	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		return nil, err
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(body, &fields); err != nil {
		return nil, err
	}
	return fields, nil
}
