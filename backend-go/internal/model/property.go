package model

import (
	"bytes"
	"encoding/json"
	"fmt"
)

type Optional[T any] struct {
	Set   bool
	Null  bool
	Value T
}

func (value *Optional[T]) UnmarshalJSON(data []byte) error {
	value.Set = true
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		value.Null = true
		return nil
	}
	return json.Unmarshal(data, &value.Value)
}

type DecimalInput struct {
	Set   bool
	Null  bool
	Value string
}

func (value *DecimalInput) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if bytes.Equal(trimmed, []byte("null")) {
		return nil
	}
	if len(trimmed) == 0 {
		return fmt.Errorf("decimal input is empty")
	}

	if trimmed[0] == '"' {
		if err := json.Unmarshal(trimmed, &value.Value); err != nil {
			return err
		}
		if value.Value == "" {
			return nil
		}
		value.Set = true
		return nil
	}
	var number json.Number
	if err := json.Unmarshal(trimmed, &number); err != nil {
		return err
	}
	value.Value = number.String()
	value.Set = true
	return nil
}

type PropertyInput struct {
	Code                Optional[string] `json:"code"`
	Title               Optional[string] `json:"title"`
	Type                Optional[string] `json:"type"`
	NegotiationType     Optional[string] `json:"negotiationType"`
	NegotiationDeadline Optional[string] `json:"negotiationDeadline"`
	Address             Optional[string] `json:"address"`
	Number              Optional[string] `json:"number"`
	Complement          Optional[string] `json:"complement"`
	Neighborhood        Optional[string] `json:"neighborhood"`
	City                Optional[string] `json:"city"`
	State               Optional[string] `json:"state"`
	ZipCode             Optional[string] `json:"zipCode"`
	TotalArea           DecimalInput     `json:"totalArea"`
	BuiltArea           DecimalInput     `json:"builtArea"`
	RegistryNumber      Optional[string] `json:"registryNumber"`
	Description         Optional[string] `json:"description"`
	Status              Optional[string] `json:"status"`
	Notes               Optional[string] `json:"notes"`
}

type PropertyFilters struct {
	City           string
	Neighborhood   string
	Status         string
	StatusProvided bool
	Type           string
	TypeProvided   bool
	Page           int
	Limit          int
}

type PropertyPage struct {
	Data []json.RawMessage `json:"data"`
	Meta PropertyPageMeta  `json:"meta"`
}

type PropertyPageMeta struct {
	Page  int   `json:"page"`
	Limit int   `json:"limit"`
	Total int64 `json:"total"`
	Pages int64 `json:"pages"`
}

type CaixaPropertyImport struct {
	Title               string `json:"title"`
	Type                string `json:"type"`
	NegotiationType     string `json:"negotiationType"`
	NegotiationDeadline string `json:"negotiationDeadline"`
	Address             string `json:"address"`
	Number              string `json:"number"`
	Complement          string `json:"complement"`
	Neighborhood        string `json:"neighborhood"`
	City                string `json:"city"`
	State               string `json:"state"`
	ZipCode             string `json:"zipCode"`
	TotalArea           string `json:"totalArea"`
	BuiltArea           string `json:"builtArea"`
	RegistryNumber      string `json:"registryNumber"`
	Description         string `json:"description"`
	Status              string `json:"status"`
	Notes               string `json:"notes"`
}
