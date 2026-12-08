package handler

import (
	"encoding/json"
	"errors"
	"io"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf16"

	"controle-facil/backend-go/internal/model"
	propertyparser "controle-facil/backend-go/internal/properties"
	"controle-facil/backend-go/internal/repository"

	"github.com/gin-gonic/gin"
)

type PropertiesHandler struct {
	properties repository.PropertyStore
}

func NewPropertiesHandler(properties repository.PropertyStore) *PropertiesHandler {
	return &PropertiesHandler{properties: properties}
}

func (h *PropertiesHandler) List(c *gin.Context) {
	page, err := queryInteger(c, "page", 1)
	if err != nil {
		writeValidationError(c, []string{"page must be a number"})
		return
	}
	limit, err := queryInteger(c, "limit", 20)
	if err != nil {
		writeValidationError(c, []string{"limit must be a number"})
		return
	}
	status, statusProvided := c.GetQuery("status")
	propertyType, typeProvided := c.GetQuery("type")
	filters := model.PropertyFilters{
		City: c.Query("city"), Neighborhood: c.Query("neighborhood"),
		Status: status, StatusProvided: statusProvided,
		Type: propertyType, TypeProvided: typeProvided,
		Page: page, Limit: limit,
	}
	result, err := h.properties.List(c.Request.Context(), filters)
	if err != nil {
		writeInternalError(c)
		return
	}
	c.JSON(http.StatusOK, result)
}

func (h *PropertiesHandler) Find(c *gin.Context) {
	property, err := h.properties.Find(c.Request.Context(), c.Param("id"))
	if err != nil {
		h.writePropertyError(c, err)
		return
	}
	c.Data(http.StatusOK, "application/json; charset=utf-8", property)
}

func (h *PropertiesHandler) Create(c *gin.Context) {
	input, messages, ok := readPropertyInput(c, true)
	if !ok {
		writeValidationError(c, messages)
		return
	}
	property, err := h.properties.Create(c.Request.Context(), input)
	if err != nil {
		writeInternalError(c)
		return
	}
	c.Data(http.StatusCreated, "application/json; charset=utf-8", property)
}

func (h *PropertiesHandler) Update(c *gin.Context) {
	input, messages, ok := readPropertyInput(c, false)
	if !ok {
		writeValidationError(c, messages)
		return
	}
	userID, _ := c.Get("userID")
	id, _ := userID.(string)
	property, err := h.properties.Update(c.Request.Context(), c.Param("id"), input, id)
	if err != nil {
		h.writePropertyError(c, err)
		return
	}
	c.Data(http.StatusOK, "application/json; charset=utf-8", property)
}

func (h *PropertiesHandler) Remove(c *gin.Context) {
	property, err := h.properties.Remove(c.Request.Context(), c.Param("id"))
	if err != nil {
		h.writePropertyError(c, err)
		return
	}
	c.Data(http.StatusOK, "application/json; charset=utf-8", property)
}

func (h *PropertiesHandler) ImportCaixaText(c *gin.Context) {
	var body map[string]json.RawMessage
	if err := c.ShouldBindJSON(&body); err != nil {
		writeValidationError(c, []string{"request body must be valid JSON"})
		return
	}
	var text string
	if raw, exists := body["text"]; exists {
		if err := json.Unmarshal(raw, &text); err != nil {
			writeNestError(c, http.StatusBadRequest, "Cole o texto do anúncio da CAIXA.", "Bad Request")
			return
		}
	}
	result, err := propertyparser.ParseCaixaText(text)
	if err != nil {
		writeNestError(c, http.StatusBadRequest, err.Error(), "Bad Request")
		return
	}
	c.JSON(http.StatusCreated, result)
}

func (h *PropertiesHandler) writePropertyError(c *gin.Context, err error) {
	if errors.Is(err, repository.ErrPropertyNotFound) {
		writeNestError(c, http.StatusNotFound, "Imóvel não encontrado", "Not Found")
		return
	}
	writeInternalError(c)
}

func queryInteger(c *gin.Context, key string, fallback int) (int, error) {
	raw, exists := c.GetQuery(key)
	if !exists {
		return fallback, nil
	}
	if raw == "" {
		return 0, nil
	}
	value, err := strconv.ParseFloat(raw, 64)
	if err != nil || math.IsNaN(value) || math.IsInf(value, 0) || math.Trunc(value) != value {
		return 0, errors.New("invalid integer")
	}
	return int(value), nil
}

func readPropertyInput(c *gin.Context, required bool) (model.PropertyInput, []string, bool) {
	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		return model.PropertyInput{}, []string{"request body must be valid JSON"}, false
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(body, &fields); err != nil {
		return model.PropertyInput{}, []string{"request body must be valid JSON"}, false
	}

	var input model.PropertyInput
	var messages []string
	stringFields := []struct {
		name string
		dest *model.Optional[string]
	}{
		{"code", &input.Code}, {"title", &input.Title}, {"type", &input.Type},
		{"negotiationType", &input.NegotiationType}, {"negotiationDeadline", &input.NegotiationDeadline},
		{"address", &input.Address}, {"number", &input.Number}, {"complement", &input.Complement},
		{"neighborhood", &input.Neighborhood}, {"city", &input.City}, {"state", &input.State},
		{"zipCode", &input.ZipCode}, {"registryNumber", &input.RegistryNumber},
		{"description", &input.Description}, {"status", &input.Status}, {"notes", &input.Notes},
	}
	for _, field := range stringFields {
		raw, exists := fields[field.name]
		if !exists {
			continue
		}
		field.dest.Set = true
		if strings.TrimSpace(string(raw)) == "null" {
			field.dest.Null = true
			continue
		}
		if err := json.Unmarshal(raw, &field.dest.Value); err != nil {
			messages = append(messages, field.name+" must be a string")
		}
	}

	for _, field := range []struct {
		name string
		dest *model.DecimalInput
	}{
		{"totalArea", &input.TotalArea}, {"builtArea", &input.BuiltArea},
	} {
		raw, exists := fields[field.name]
		if !exists || strings.TrimSpace(string(raw)) == "null" {
			continue
		}
		var number float64
		var rawValue string
		if err := json.Unmarshal(raw, &rawValue); err == nil {
			if rawValue == "" {
				continue
			}
			rawValue = strings.ReplaceAll(rawValue, ",", ".")
			number, err = strconv.ParseFloat(rawValue, 64)
		} else {
			var numeric json.Number
			if numberErr := json.Unmarshal(raw, &numeric); numberErr != nil {
				err = numberErr
			} else {
				rawValue = numeric.String()
				number, err = strconv.ParseFloat(rawValue, 64)
			}
		}
		if err != nil || math.IsNaN(number) || math.IsInf(number, 0) {
			message := field.name + " must be a number conforming to the specified constraints"
			if !required {
				message = field.name + " deve ser um número válido"
			}
			messages = append(messages, message)
			continue
		}
		field.dest.Set = true
		field.dest.Value = strconv.FormatFloat(number, 'f', -1, 64)
	}

	for _, field := range stringFields {
		if field.dest.Null || !field.dest.Set {
			continue
		}
		switch field.name {
		case "code":
			if len(utf16.Encode([]rune(field.dest.Value))) > 30 {
				messages = append(messages, "code must be shorter than or equal to 30 characters")
			}
		case "type":
			if !oneOf(field.dest.Value, "CASA", "APARTAMENTO", "TERRENO", "COMERCIAL", "RURAL", "OUTRO") {
				messages = append(messages, "type must be one of the following values: CASA, APARTAMENTO, TERRENO, COMERCIAL, RURAL, OUTRO")
			}
		case "negotiationType":
			if !oneOf(field.dest.Value, "LEILAO_SFI", "EXERCICIO_DIREITO_PREFERENCIA", "LICITACAO_ABERTA", "VENDA_ONLINE", "COMPRA_DIRETA") {
				messages = append(messages, "negotiationType must be one of the following values: LEILAO_SFI, EXERCICIO_DIREITO_PREFERENCIA, LICITACAO_ABERTA, VENDA_ONLINE, COMPRA_DIRETA")
			}
		case "status":
			if !oneOf(field.dest.Value, "EM_ANALISE", "ARREMATADO", "REGULARIZACAO", "REFORMA", "PRONTO_PARA_VENDA", "VENDIDO", "CANCELADO") {
				messages = append(messages, "status must be one of the following values: EM_ANALISE, ARREMATADO, REGULARIZACAO, REFORMA, PRONTO_PARA_VENDA, VENDIDO, CANCELADO")
			}
		}
	}

	for _, name := range []string{"title", "type", "address", "neighborhood", "city", "state"} {
		raw, exists := fields[name]
		if required && (!exists || strings.TrimSpace(string(raw)) == "null") {
			message := name + " must be a string"
			if name == "type" && exists {
				message = "type must be one of the following values: CASA, APARTAMENTO, TERRENO, COMERCIAL, RURAL, OUTRO"
			}
			messages = append(messages, message)
		}
	}
	if input.NegotiationDeadline.Set && !input.NegotiationDeadline.Null {
		if input.NegotiationDeadline.Value == "" {
			input.NegotiationDeadline.Null = true
		} else if _, err := time.Parse("2006-01-02", input.NegotiationDeadline.Value); err != nil {
			messages = append(messages, "negotiationDeadline must be a Date instance")
		}
	}
	if len(messages) > 0 {
		return model.PropertyInput{}, messages, false
	}
	return input, nil, true
}

func oneOf(value string, candidates ...string) bool {
	for _, candidate := range candidates {
		if value == candidate {
			return true
		}
	}
	return false
}
