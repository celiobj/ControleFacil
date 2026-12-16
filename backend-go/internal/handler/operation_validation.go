package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

type operationFields struct {
	required []string
	ids      []string
	text     []string
	amounts  []string
	dates    []string
	oneOf    []string
	enums    map[string][]string
}

var moneyPattern = regexp.MustCompile(`^\d+(\.\d{1,2})?$`)

func readOperationFields(c *gin.Context, spec operationFields) (map[string]json.RawMessage, error) {
	fields, err := readJSONFields(c)
	if err != nil || fields == nil {
		return nil, errors.New("request body must be a valid JSON object")
	}
	allowed := make(map[string]bool)
	for _, list := range [][]string{spec.ids, spec.text, spec.amounts, spec.dates} {
		for _, name := range list {
			allowed[name] = true
		}
	}
	for name := range spec.enums {
		allowed[name] = true
	}
	for name := range fields {
		if !allowed[name] {
			return nil, errors.New("request contains an unknown field")
		}
	}
	for _, name := range spec.required {
		raw, ok := fields[name]
		if !ok || string(raw) == "null" || string(raw) == `""` {
			return nil, fmt.Errorf("%s is required", name)
		}
	}
	for _, name := range spec.ids {
		raw, ok := fields[name]
		if !ok || string(raw) == "null" {
			continue
		}
		var value string
		if json.Unmarshal(raw, &value) != nil || (value != "" && !acquisitionUUIDPattern.MatchString(value)) {
			return nil, fmt.Errorf("%s must be a UUID", name)
		}
	}
	for _, name := range spec.text {
		raw, ok := fields[name]
		if !ok || string(raw) == "null" {
			continue
		}
		var value string
		if json.Unmarshal(raw, &value) != nil || utf16Length(value) > 2000 {
			return nil, fmt.Errorf("%s must be a string of at most 2000 characters", name)
		}
		for _, required := range spec.required {
			if name == required && strings.TrimSpace(value) == "" {
				return nil, fmt.Errorf("%s is required", name)
			}
		}
	}
	for _, name := range spec.amounts {
		raw, ok := fields[name]
		if !ok || string(raw) == "null" {
			continue
		}
		value := strings.TrimSpace(string(raw))
		if strings.HasPrefix(value, `"`) {
			if json.Unmarshal(raw, &value) != nil {
				return nil, fmt.Errorf("%s must be a monetary amount", name)
			}
		}
		number, parseErr := strconv.ParseFloat(value, 64)
		if !moneyPattern.MatchString(value) || parseErr != nil || number > 999999999999.99 {
			return nil, fmt.Errorf("%s must be a non-negative monetary amount with at most two decimals", name)
		}
	}
	for _, name := range spec.dates {
		raw, ok := fields[name]
		if !ok || string(raw) == "null" {
			continue
		}
		var value string
		if json.Unmarshal(raw, &value) != nil {
			return nil, fmt.Errorf("%s must be a valid date", name)
		}
		if value != "" {
			if _, err := normalizeAcquisitionDate(value); err != nil {
				return nil, fmt.Errorf("%s must be a valid date", name)
			}
		}
	}
	for name, values := range spec.enums {
		raw, ok := fields[name]
		if !ok || string(raw) == "null" {
			continue
		}
		var value string
		if json.Unmarshal(raw, &value) != nil || !oneOf(value, values...) {
			return nil, fmt.Errorf("%s must be a valid value", name)
		}
	}
	if len(spec.oneOf) > 0 {
		found := false
		for _, name := range spec.oneOf {
			var value string
			if raw, ok := fields[name]; ok && json.Unmarshal(raw, &value) == nil && strings.TrimSpace(value) != "" {
				found = true
			}
		}
		if !found {
			return nil, errors.New("a participant is required")
		}
	}
	return fields, nil
}

var expenseFields = operationFields{
	required: []string{"propertyId", "category", "description", "amount", "date"},
	ids:      []string{"propertyId", "renovationId", "contractorPartnerId"},
	text:     []string{"description", "receiptPath", "contractor", "notes"},
	amounts:  []string{"amount"},
	dates:    []string{"date"},
	enums: map[string][]string{
		"category":          {"ITBI", "CARTORIO", "ADVOGADO", "CONDOMINIO", "IPTU", "REFORMA", "LIMPEZA", "ENERGIA", "AGUA", "FINANCIAMENTO", "TAXAS", "OUTROS"},
		"status":            {"PENDENTE", "EFETIVADA"},
		"financialCategory": {"ACQUISITION", "REGULARIZATION", "POSSESSION", "RENOVATION", "OPERATIONAL", "FINANCING", "SALE", "OTHER"},
	},
}

var renovationFields = operationFields{
	required: []string{"propertyId", "description"},
	ids:      []string{"propertyId", "supplierPartnerId"},
	text:     []string{"description", "supplier"},
	amounts:  []string{"plannedAmount", "contractedAmount", "actualAmount"},
	dates:    []string{"startDate", "endDate"},
	enums:    map[string][]string{"status": {"PLANEJADA", "EM_ANDAMENTO", "CONCLUIDA"}},
}

var auctionFields = operationFields{
	required: []string{"propertyId", "auctionValue", "auctionDate"},
	ids:      []string{"propertyId", "auctioneerPartnerId", "brokerPartnerId"},
	text:     []string{"auctioneer", "broker", "portal", "processNumber", "notes"},
	amounts:  []string{"appraisalValue", "minimumValue", "auctionValue"},
	dates:    []string{"auctionDate", "acquisitionDate"},
	oneOf:    []string{"auctioneer", "auctioneerPartnerId"},
}

var saleFields = operationFields{
	required: []string{"propertyId", "saleAmount", "saleDate"},
	ids:      []string{"propertyId", "buyerPartnerId"},
	text:     []string{"buyer", "notes"},
	amounts:  []string{"saleAmount", "brokerage", "taxes"},
	dates:    []string{"saleDate"},
	oneOf:    []string{"buyer", "buyerPartnerId"},
}
