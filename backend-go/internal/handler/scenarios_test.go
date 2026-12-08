package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"controle-facil/backend-go/internal/financial"
	"controle-facil/backend-go/internal/model"
	"controle-facil/backend-go/internal/repository"
	"controle-facil/backend-go/internal/security"

	"github.com/gin-gonic/gin"
)

type fakeFinancialStore struct {
	result financial.Summary
	err    error
}

func (s *fakeFinancialStore) ForProperty(context.Context, string) (financial.Summary, error) {
	return s.result, s.err
}

type fakeScenarioStore struct {
	propertyID string
	id         string
	input      model.ScenarioInput
	created    int
	updated    int
	removed    int
	err        error
}

func (s *fakeScenarioStore) ListForProperty(_ context.Context, propertyID string) ([]json.RawMessage, error) {
	s.propertyID = propertyID
	return []json.RawMessage{json.RawMessage(`{"id":"scenario-1"}`)}, s.err
}

func (s *fakeScenarioStore) Create(_ context.Context, propertyID string, input model.ScenarioInput) (json.RawMessage, error) {
	s.propertyID = propertyID
	s.input = input
	s.created++
	return json.RawMessage(`{"id":"scenario-1"}`), s.err
}

func (s *fakeScenarioStore) Update(_ context.Context, id string, input model.ScenarioInput) (json.RawMessage, error) {
	s.id = id
	s.input = input
	s.updated++
	return json.RawMessage(`{"id":"scenario-1"}`), s.err
}

func (s *fakeScenarioStore) Remove(_ context.Context, id string) (json.RawMessage, error) {
	s.id = id
	s.removed++
	return json.RawMessage(`{"id":"scenario-1"}`), s.err
}

func TestFinancialAndScenarioRoutesRequireAuthenticationAndKeepContracts(t *testing.T) {
	gin.SetMode(gin.TestMode)
	manager := security.NewJWTManager("test-secret")
	financialStore := &fakeFinancialStore{result: financial.Summary{
		PurchaseCost: 100, Expenses: 10, Renovations: 20, PendingExpenses: 5,
		CostTotal: 130, PlannedCostTotal: 135, Sale: 200, SaleCosts: 15,
		NetProfit: 55, ROI: 42.30769230769231,
	}}
	scenarioStore := &fakeScenarioStore{}
	router := NewRouterWithStores(&fakeUserStore{}, manager, RouteStores{
		Properties: &fakePropertyStore{}, Financial: financialStore, Scenarios: scenarioStore,
	})

	for _, path := range []string{
		"/properties/property-1/financial",
		"/properties/property-1/scenarios",
	} {
		response := httptest.NewRecorder()
		router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))
		if response.Code != http.StatusUnauthorized {
			t.Errorf("GET %s without credentials: expected 401, got %d", path, response.Code)
		}
	}

	financialResponse := servePropertiesRequest(t, router, manager, http.MethodGet,
		"/properties/property-1/financial", "")
	if financialResponse.Code != http.StatusOK ||
		!strings.Contains(financialResponse.Body.String(), `"pendingExpenses":5`) ||
		!strings.Contains(financialResponse.Body.String(), `"roi":42.30769230769231`) {
		t.Fatalf("financial response contract mismatch: %d %s", financialResponse.Code, financialResponse.Body.String())
	}

	created := servePropertiesRequest(t, router, manager, http.MethodPost,
		"/properties/property-1/scenarios",
		`{"name":"Base","salePrice":100.05,"brokeragePercent":5.5555,"taxes":2,"otherSaleCosts":1,"status":"ACTIVE"}`)
	if created.Code != http.StatusCreated || scenarioStore.created != 1 ||
		scenarioStore.propertyID != "property-1" ||
		scenarioStore.input.SalePrice.Value != "100.05" ||
		scenarioStore.input.BrokeragePercent.Value != "5.5555" ||
		scenarioStore.input.Status.Value != "ACTIVE" {
		t.Fatalf("scenario create contract mismatch: status=%d input=%+v body=%s",
			created.Code, scenarioStore.input, created.Body.String())
	}

	listed := servePropertiesRequest(t, router, manager, http.MethodGet,
		"/properties/property-1/scenarios", "")
	if listed.Code != http.StatusOK || scenarioStore.propertyID != "property-1" {
		t.Fatalf("scenario list route failed: %d %s", listed.Code, listed.Body.String())
	}

	updated := servePropertiesRequest(t, router, manager, http.MethodPatch,
		"/scenarios/scenario-1", `{"status":"SELECTED"}`)
	if updated.Code != http.StatusOK || scenarioStore.updated != 1 ||
		scenarioStore.id != "scenario-1" || scenarioStore.input.Status.Value != "SELECTED" {
		t.Fatalf("scenario update route failed: %d input=%+v", updated.Code, scenarioStore.input)
	}

	deleted := servePropertiesRequest(t, router, manager, http.MethodDelete, "/scenarios/scenario-1", "")
	if deleted.Code != http.StatusOK || scenarioStore.removed != 1 || scenarioStore.id != "scenario-1" {
		t.Fatalf("scenario delete route failed: %d %s", deleted.Code, deleted.Body.String())
	}
}

func TestScenarioRoutesRejectInvalidAmountsAndStatuses(t *testing.T) {
	gin.SetMode(gin.TestMode)
	manager := security.NewJWTManager("test-secret")
	store := &fakeScenarioStore{}
	router := NewRouterWithStores(&fakeUserStore{}, manager, RouteStores{Scenarios: store})

	for _, body := range []string{
		`{"name":"Base","salePrice":100.001}`,
		`{"name":"Base","salePrice":-1}`,
		`{"name":"Base","salePrice":100,"brokeragePercent":1.00001}`,
		`{"name":"Base","salePrice":100,"status":"INVALID"}`,
	} {
		response := servePropertiesRequest(t, router, manager, http.MethodPost,
			"/properties/property-1/scenarios", body)
		if response.Code != http.StatusBadRequest {
			t.Errorf("expected 400 for %s, got %d: %s", body, response.Code, response.Body.String())
		}
	}
	if store.created != 0 {
		t.Fatalf("invalid scenarios must not reach persistence, create calls=%d", store.created)
	}
}

func TestScenarioAndFinancialNotFoundErrorsMatchNestJS(t *testing.T) {
	gin.SetMode(gin.TestMode)
	manager := security.NewJWTManager("test-secret")
	financialStore := &fakeFinancialStore{err: repository.ErrPropertyNotFound}
	scenarioStore := &fakeScenarioStore{err: repository.ErrPropertyNotFound}
	router := NewRouterWithStores(&fakeUserStore{}, manager, RouteStores{
		Properties: &fakePropertyStore{}, Financial: financialStore, Scenarios: scenarioStore,
	})

	financialResponse := servePropertiesRequest(t, router, manager, http.MethodGet,
		"/properties/missing/financial", "")
	if financialResponse.Code != http.StatusNotFound ||
		!strings.Contains(financialResponse.Body.String(), "Imóvel não encontrado") {
		t.Fatalf("missing property financial response mismatch: %d %s", financialResponse.Code, financialResponse.Body.String())
	}
	scenarioResponse := servePropertiesRequest(t, router, manager, http.MethodGet,
		"/properties/missing/scenarios", "")
	if scenarioResponse.Code != http.StatusNotFound ||
		!strings.Contains(scenarioResponse.Body.String(), "Imóvel não encontrado") {
		t.Fatalf("missing property scenario response mismatch: %d %s", scenarioResponse.Code, scenarioResponse.Body.String())
	}

	scenarioStore.err = repository.ErrScenarioNotFound
	missing := servePropertiesRequest(t, router, manager, http.MethodPatch, "/scenarios/missing", `{}`)
	if missing.Code != http.StatusNotFound || !strings.Contains(missing.Body.String(), "Cenário não encontrado") {
		t.Fatalf("missing scenario response mismatch: %d %s", missing.Code, missing.Body.String())
	}
}

var (
	_ repository.FinancialStore = (*fakeFinancialStore)(nil)
	_ repository.ScenarioStore  = (*fakeScenarioStore)(nil)
)

func TestScenarioHandlerPropagatesUnexpectedFailureAsServerError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	manager := security.NewJWTManager("test-secret")
	store := &fakeScenarioStore{err: errors.New("database unavailable")}
	router := NewRouterWithStores(&fakeUserStore{}, manager, RouteStores{Scenarios: store})
	response := servePropertiesRequest(t, router, manager, http.MethodDelete, "/scenarios/scenario-1", "")
	if response.Code != http.StatusInternalServerError {
		t.Fatalf("unexpected store failure should return 500, got %d: %s", response.Code, response.Body.String())
	}
}
