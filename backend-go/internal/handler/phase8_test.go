package handler

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestReadEventInputValidatesEnumAndUTF16TitleLength(t *testing.T) {
	title := strings.Repeat("a", 200)
	input, messages := readEventInput(map[string]json.RawMessage{
		"type":  json.RawMessage(`"NOTE"`),
		"title": json.RawMessage(`"` + title + `"`),
	})
	if len(messages) != 0 {
		t.Fatalf("valid event input returned validation errors: %v", messages)
	}
	if input.Type.Value != "NOTE" || input.Title.Value != title {
		t.Fatalf("event input was not decoded: %+v", input)
	}

	_, messages = readEventInput(map[string]json.RawMessage{
		"type":  json.RawMessage(`"INVALID"`),
		"title": json.RawMessage(`"` + strings.Repeat("a", 201) + `"`),
	})
	if len(messages) != 2 {
		t.Fatalf("expected enum and title length validation errors, got %v", messages)
	}
}

func TestReadChecklistItemRequiresNonEmptyFieldsAndUUIDAssignee(t *testing.T) {
	_, messages := readChecklistItemCreateInput(map[string]json.RawMessage{
		"phase":             json.RawMessage(`""`),
		"stage":             json.RawMessage(`"stage"`),
		"task":              json.RawMessage(`"task"`),
		"responsibleUserId": json.RawMessage(`"not-a-uuid"`),
	})
	if len(messages) != 2 {
		t.Fatalf("expected empty phase and invalid UUID errors, got %v", messages)
	}
}

func TestReadRegularizationTaskCostAcceptsTwoDecimalsOnly(t *testing.T) {
	input, messages := readRegularizationTaskCreateInput(map[string]json.RawMessage{
		"title": json.RawMessage(`"Certidão"`),
		"cost":  json.RawMessage(`12.50`),
	})
	if len(messages) != 0 || input.Cost.Value != "12.50" {
		t.Fatalf("valid cost was rejected or changed: value=%q errors=%v", input.Cost.Value, messages)
	}

	_, messages = readRegularizationTaskCreateInput(map[string]json.RawMessage{
		"title": json.RawMessage(`"Certidão"`),
		"cost":  json.RawMessage(`-1.234`),
	})
	if len(messages) == 0 {
		t.Fatal("negative cost with excess decimal places was accepted")
	}
}

func TestReadPossessionInputAllowsNullableDatesAndIgnoresUnknownFields(t *testing.T) {
	input, messages := readPossessionInput(map[string]json.RawMessage{
		"occupationStatus": json.RawMessage(`"OCCUPIED"`),
		"possessionDate":   json.RawMessage(`null`),
		"occupant":         json.RawMessage(`"ignored by Nest whitelist"`),
	})
	if len(messages) != 0 {
		t.Fatalf("valid nullable possession input returned errors: %v", messages)
	}
	if input.OccupationStatus.Value != "OCCUPIED" || !input.PossessionDate.Null {
		t.Fatalf("possession input was not decoded: %+v", input)
	}
}
