package handler

import (
	"encoding/json"
	"testing"

	"controle-facil/backend-go/internal/model"
)

func TestScenarioRejectsBooleanAndEmptyMonetaryValues(t *testing.T) {
	for _, raw := range []string{"true", "false", `""`} {
		input := map[string]json.RawMessage{"salePrice": json.RawMessage(raw)}
		var amount model.DecimalInput
		if len(decodeScenarioAmount(input, "salePrice", &amount, true, 2)) == 0 {
			t.Errorf("salePrice accepted %s", raw)
		}
	}
}
