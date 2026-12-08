package handler

import (
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"strconv"
	"strings"

	"controle-facil/backend-go/internal/model"
	"controle-facil/backend-go/internal/repository"

	"github.com/gin-gonic/gin"
)

var scenarioStatuses = []string{"DRAFT", "ACTIVE", "SELECTED", "ARCHIVED"}

const scenarioStatusMessage = "status must be one of the following values: DRAFT, ACTIVE, SELECTED, ARCHIVED"

type ScenariosHandler struct {
	scenarios repository.ScenarioStore
}

func NewScenariosHandler(scenarios repository.ScenarioStore) *ScenariosHandler {
	return &ScenariosHandler{scenarios: scenarios}
}

func (h *ScenariosHandler) ListForProperty(c *gin.Context) {
	scenarios, err := h.scenarios.ListForProperty(c.Request.Context(), c.Param("id"))
	if errors.Is(err, repository.ErrPropertyNotFound) {
		writeNestError(c, http.StatusNotFound, "Imóvel não encontrado", "Not Found")
		return
	}
	if err != nil {
		writeInternalError(c)
		return
	}
	c.JSON(http.StatusOK, scenarios)
}

func (h *ScenariosHandler) Create(c *gin.Context) {
	input, messages, ok := readScenarioInput(c, true)
	if !ok {
		writeValidationError(c, messages)
		return
	}
	scenario, err := h.scenarios.Create(c.Request.Context(), c.Param("id"), input)
	if errors.Is(err, repository.ErrPropertyNotFound) {
		writeNestError(c, http.StatusNotFound, "Imóvel não encontrado", "Not Found")
		return
	}
	if err != nil {
		writeInternalError(c)
		return
	}
	c.Data(http.StatusCreated, "application/json; charset=utf-8", scenario)
}

func (h *ScenariosHandler) Update(c *gin.Context) {
	input, messages, ok := readScenarioInput(c, false)
	if !ok {
		writeValidationError(c, messages)
		return
	}
	scenario, err := h.scenarios.Update(c.Request.Context(), c.Param("id"), input)
	if errors.Is(err, repository.ErrScenarioNotFound) {
		writeNestError(c, http.StatusNotFound, "Cenário não encontrado", "Not Found")
		return
	}
	if err != nil {
		writeInternalError(c)
		return
	}
	c.Data(http.StatusOK, "application/json; charset=utf-8", scenario)
}

func (h *ScenariosHandler) Remove(c *gin.Context) {
	scenario, err := h.scenarios.Remove(c.Request.Context(), c.Param("id"))
	if errors.Is(err, repository.ErrScenarioNotFound) {
		writeNestError(c, http.StatusNotFound, "Cenário não encontrado", "Not Found")
		return
	}
	if err != nil {
		writeInternalError(c)
		return
	}
	c.Data(http.StatusOK, "application/json; charset=utf-8", scenario)
}

func readScenarioInput(c *gin.Context, create bool) (model.ScenarioInput, []string, bool) {
	fields, err := readJSONFields(c)
	if err != nil {
		return model.ScenarioInput{}, []string{"request body must be valid JSON"}, false
	}
	input := model.ScenarioInput{}
	var messages []string
	for _, field := range []struct {
		name string
		dest *model.Optional[string]
	}{
		{"name", &input.Name},
		{"status", &input.Status},
		{"notes", &input.Notes},
	} {
		if err := decodeOptionalString(fields, field.name, field.dest); err != nil {
			messages = append(messages, field.name+" must be a string")
		}
	}

	if create && (!input.Name.Set || input.Name.Null) {
		messages = append(messages, "name must be a string")
	}
	if input.Name.Set && !input.Name.Null && utf16Length(input.Name.Value) > 120 {
		messages = append(messages, "name must be shorter than or equal to 120 characters")
	}
	if input.Notes.Set && !input.Notes.Null && utf16Length(input.Notes.Value) > 2000 {
		messages = append(messages, "notes must be shorter than or equal to 2000 characters")
	}

	for _, field := range []struct {
		name             string
		dest             *model.DecimalInput
		required         bool
		maxDecimalPlaces int
	}{
		{"salePrice", &input.SalePrice, create, 2},
		{"brokeragePercent", &input.BrokeragePercent, false, 4},
		{"brokerageAmount", &input.BrokerageAmount, false, 2},
		{"taxes", &input.Taxes, false, 2},
		{"otherSaleCosts", &input.OtherSaleCosts, false, 2},
	} {
		messages = append(messages, decodeScenarioAmount(fields, field.name, field.dest, field.required, field.maxDecimalPlaces)...)
	}
	if input.Status.Set && !input.Status.Null && !oneOf(input.Status.Value, scenarioStatuses...) {
		messages = append(messages, scenarioStatusMessage)
	}
	if len(messages) > 0 {
		return model.ScenarioInput{}, messages, false
	}
	return input, nil, true
}

func decodeScenarioAmount(fields map[string]json.RawMessage, name string, destination *model.DecimalInput, required bool, maxDecimalPlaces int) []string {
	raw, exists := fields[name]
	if !exists {
		if required {
			return []string{name + " must be a number conforming to the specified constraints"}
		}
		return nil
	}
	destination.Set = true
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "null" {
		destination.Null = true
		if required {
			return []string{name + " must be a number conforming to the specified constraints"}
		}
		return nil
	}

	value := 0.0
	if len(trimmed) > 0 && trimmed[0] == '"' {
		var text string
		if err := json.Unmarshal(raw, &text); err != nil {
			return []string{name + " must be a number conforming to the specified constraints"}
		}
		if text != "" {
			parsed, err := strconv.ParseFloat(strings.TrimSpace(text), 64)
			if err != nil {
				return []string{name + " must be a number conforming to the specified constraints"}
			}
			value = parsed
		}
	} else if trimmed == "true" {
		value = 1
	} else if trimmed != "false" {
		var number json.Number
		if err := json.Unmarshal(raw, &number); err != nil {
			return []string{name + " must be a number conforming to the specified constraints"}
		}
		parsed, err := strconv.ParseFloat(number.String(), 64)
		if err != nil {
			return []string{name + " must be a number conforming to the specified constraints"}
		}
		value = parsed
	}
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return []string{name + " must be a number conforming to the specified constraints"}
	}
	formatted := strconv.FormatFloat(value, 'f', -1, 64)
	if decimalPlaces(formatted) > maxDecimalPlaces {
		return []string{name + " must be a number conforming to the specified constraints"}
	}
	destination.Value = formatted
	if value < 0 {
		return []string{name + " must not be less than 0"}
	}
	return nil
}

func decimalPlaces(value string) int {
	point := strings.IndexByte(value, '.')
	if point < 0 {
		return 0
	}
	return len(value) - point - 1
}
