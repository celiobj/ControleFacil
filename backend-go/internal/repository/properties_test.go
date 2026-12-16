package repository

import (
	"encoding/json"
	"testing"
)

func TestNormalizeDatabaseJSONMatchesPrismaPropertyShape(t *testing.T) {
	raw := []byte(`{
		"total_area": 72.50,
		"created_at": "2026-03-08T11:22:33.123",
		"negotiation_deadline": "2026-03-10",
		"status_history": [{"changed_at": "2026-03-08T11:22:33"}]
	}`)
	normalized, err := normalizeDatabaseJSON(raw)
	if err != nil {
		t.Fatalf("normalizeDatabaseJSON returned error: %v", err)
	}

	var result map[string]any
	if err := json.Unmarshal(normalized, &result); err != nil {
		t.Fatalf("decode normalized JSON: %v", err)
	}
	if result["totalArea"] != "72.5" {
		t.Errorf("totalArea = %#v", result["totalArea"])
	}
	if result["createdAt"] != "2026-03-08T11:22:33.123Z" {
		t.Errorf("createdAt = %#v", result["createdAt"])
	}
	if result["negotiationDeadline"] != "2026-03-10T00:00:00.000Z" {
		t.Errorf("negotiationDeadline = %#v", result["negotiationDeadline"])
	}
	history, ok := result["statusHistory"].([]any)
	if !ok || history[0].(map[string]any)["changedAt"] != "2026-03-08T11:22:33.000Z" {
		t.Errorf("statusHistory = %#v", result["statusHistory"])
	}
}

func TestNormalizeDatabaseJSONFormatsAcquisitionDecimalsAsStrings(t *testing.T) {
	raw := []byte(`{
		"purchase_price": 123456.78,
		"auctioneer_commission": 1200.50,
		"own_resources_amount": 40000,
		"fgts_amount": 10000,
		"financing_amount": 55000,
		"other_resources_amount": 0
	}`)
	normalized, err := normalizeDatabaseJSON(raw)
	if err != nil {
		t.Fatalf("normalizeDatabaseJSON returned error: %v", err)
	}
	var result map[string]any
	if err := json.Unmarshal(normalized, &result); err != nil {
		t.Fatalf("decode normalized JSON: %v", err)
	}
	for name, expected := range map[string]string{
		"purchasePrice":        "123456.78",
		"auctioneerCommission": "1200.5",
		"ownResourcesAmount":   "40000",
		"fgtsAmount":           "10000",
		"financingAmount":      "55000",
		"otherResourcesAmount": "0",
	} {
		value, ok := result[name].(string)
		if !ok || value != expected {
			t.Errorf("%s = %#v; want string %q", name, result[name], expected)
		}
	}
}
