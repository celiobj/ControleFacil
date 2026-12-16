package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"controle-facil/backend-go/internal/model"
	"controle-facil/backend-go/internal/repository"
	"controle-facil/backend-go/internal/security"

	"github.com/gin-gonic/gin"
)

type fakePropertyStore struct {
	filters  model.PropertyFilters
	input    model.PropertyInput
	userID   string
	property json.RawMessage
}

func (s *fakePropertyStore) List(_ context.Context, filters model.PropertyFilters) (model.PropertyPage, error) {
	s.filters = filters
	return model.PropertyPage{
		Data: []json.RawMessage{json.RawMessage(`{"id":"property-1"}`)},
		Meta: model.PropertyPageMeta{Page: 2, Limit: 5, Total: 6, Pages: 2},
	}, nil
}

func (s *fakePropertyStore) Find(context.Context, string) (json.RawMessage, error) {
	return s.property, nil
}

func (s *fakePropertyStore) Create(_ context.Context, input model.PropertyInput) (json.RawMessage, error) {
	s.input = input
	return json.RawMessage(`{"id":"property-1","code":"CF-0001"}`), nil
}

func (s *fakePropertyStore) Update(_ context.Context, _ string, input model.PropertyInput, userID string) (json.RawMessage, error) {
	s.input = input
	s.userID = userID
	return json.RawMessage(`{"id":"property-1","status":"ARREMATADO"}`), nil
}

func (s *fakePropertyStore) Remove(context.Context, string) (json.RawMessage, error) {
	return json.RawMessage(`{"id":"property-1","status":"CANCELADO"}`), nil
}

func (s *fakePropertyStore) CancelExpiredNegotiations(context.Context) (int64, error) {
	return 0, nil
}

func TestPropertiesRoutesRequireBearerAndListContract(t *testing.T) {
	gin.SetMode(gin.TestMode)
	store := &fakePropertyStore{}
	manager := security.NewJWTManager("test-secret")
	router := NewRouter(&fakeUserStore{}, manager, store)

	unauthenticated := httptest.NewRecorder()
	router.ServeHTTP(unauthenticated, httptest.NewRequest(http.MethodGet, "/properties", nil))
	if unauthenticated.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 without bearer token, got %d", unauthenticated.Code)
	}

	unauthenticatedUpdate := httptest.NewRecorder()
	router.ServeHTTP(unauthenticatedUpdate, httptest.NewRequest(
		http.MethodPatch, "/properties/property-1", strings.NewReader(`{"title":"Unauthorized"}`),
	))
	if unauthenticatedUpdate.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 when updating a property without authentication, got %d", unauthenticatedUpdate.Code)
	}

	invalidToken := httptest.NewRecorder()
	invalidTokenRequest := httptest.NewRequest(http.MethodGet, "/properties", nil)
	invalidTokenRequest.Header.Set("Authorization", "Bearer invalid-token")
	router.ServeHTTP(invalidToken, invalidTokenRequest)
	if invalidToken.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for invalid bearer token, got %d", invalidToken.Code)
	}

	response := servePropertiesRequest(t, router, manager, http.MethodGet,
		"/properties?city=Campinas&neighborhood=Centro&status=EM_ANALISE&type=CASA&page=2&limit=5", "")
	if response.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", response.Code, response.Body.String())
	}
	if store.filters.City != "Campinas" || store.filters.Neighborhood != "Centro" ||
		store.filters.Status != "EM_ANALISE" || store.filters.Type != "CASA" ||
		!store.filters.StatusProvided || !store.filters.TypeProvided ||
		store.filters.Page != 2 || store.filters.Limit != 5 {
		t.Fatalf("unexpected property filters: %+v", store.filters)
	}
	assertJSONFields(t, response.Body.Bytes(), "data", "meta")

	emptyEnumFilters := servePropertiesRequest(t, router, manager, http.MethodGet, "/properties?status=&type=", "")
	if emptyEnumFilters.Code != http.StatusOK || !store.filters.StatusProvided || !store.filters.TypeProvided {
		t.Fatalf("present empty enum filters were not preserved: status=%q type=%q", store.filters.Status, store.filters.Type)
	}
}

func TestCreatePropertyValidatesDTOAndReturnsNestStatus(t *testing.T) {
	gin.SetMode(gin.TestMode)
	store := &fakePropertyStore{}
	manager := security.NewJWTManager("test-secret")
	router := NewRouter(&fakeUserStore{}, manager, store)

	response := servePropertiesRequest(t, router, manager, http.MethodPost, "/properties",
		`{"code":"CLIENT-CODE","title":"Casa","type":"CASA","address":"Rua A","neighborhood":"Centro","city":"Campinas","state":"SP","totalArea":"72,50"}`)
	if response.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", response.Code, response.Body.String())
	}
	if !store.input.Code.Set || store.input.Code.Value != "CLIENT-CODE" ||
		store.input.TotalArea.Value != "72.5" || !store.input.TotalArea.Set {
		t.Fatalf("request was not transformed as expected: %+v", store.input)
	}
	if response.Body.String() != `{"id":"property-1","code":"CF-0001"}` {
		t.Fatalf("unexpected create response: %s", response.Body.String())
	}

	invalid := servePropertiesRequest(t, router, manager, http.MethodPost, "/properties",
		`{"title":"Casa","type":"INVALID","address":"Rua A","neighborhood":"Centro","city":"Campinas","state":"SP"}`)
	if invalid.Code != http.StatusBadRequest || !strings.Contains(invalid.Body.String(), "type must be one of the following values") {
		t.Fatalf("invalid property type should be rejected, got %d: %s", invalid.Code, invalid.Body.String())
	}
}

func TestPropertyStatusPatchPassesAuthenticatedActor(t *testing.T) {
	gin.SetMode(gin.TestMode)
	store := &fakePropertyStore{}
	manager := security.NewJWTManager("test-secret")
	router := NewRouter(&fakeUserStore{}, manager, store)

	response := servePropertiesRequest(t, router, manager, http.MethodPatch, "/properties/property-1",
		`{"status":"ARREMATADO"}`)
	if response.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", response.Code, response.Body.String())
	}
	if store.userID != "test-user" || store.input.Status.Value != "ARREMATADO" {
		t.Fatalf("actor/status not passed to property store: user=%q status=%+v", store.userID, store.input.Status)
	}
}

func TestCaixaImportRouteUsesCurrentResponseShape(t *testing.T) {
	gin.SetMode(gin.TestMode)
	manager := security.NewJWTManager("test-secret")
	router := NewRouter(&fakeUserStore{}, manager, &fakePropertyStore{})
	body := `{"text":"Anúncio\nEndereço: Rua A, N. 1, Centro - CEP: 12345-000, São Paulo - São Paulo\nDescrição: Casa."}`
	response := servePropertiesRequest(t, router, manager, http.MethodPost, "/properties/import/caixa/text", body)
	if response.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", response.Code, response.Body.String())
	}
	assertJSONFields(t, response.Body.Bytes(),
		"title", "type", "negotiationType", "negotiationDeadline", "address", "number",
		"complement", "neighborhood", "city", "state", "zipCode", "totalArea",
		"builtArea", "registryNumber", "description", "status", "notes",
	)
}

func servePropertiesRequest(t *testing.T, router http.Handler, manager *security.JWTManager, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	request := httptest.NewRequest(method, path, strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	token, err := manager.Issue("test-user", "user@example.test", "INVESTIDOR", 1)
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set("Authorization", "Bearer "+token)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	return response
}

var _ repository.PropertyStore = (*fakePropertyStore)(nil)
