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

type fakeAuctionStore struct {
	input  model.AuctionInput
	userID string
	err    error
}

func (s *fakeAuctionStore) List(context.Context) ([]json.RawMessage, error) {
	return []json.RawMessage{json.RawMessage(`{"id":"auction-1"}`)}, nil
}

func (s *fakeAuctionStore) Upsert(_ context.Context, input model.AuctionInput, userID string) (json.RawMessage, error) {
	s.input = input
	s.userID = userID
	if s.err != nil {
		return nil, s.err
	}
	return json.RawMessage(`{"id":"auction-1"}`), nil
}

type fakeAcquisitionStore struct {
	propertyID string
	input      model.AcquisitionInput
}

func (s *fakeAcquisitionStore) List(_ context.Context, propertyID string) ([]json.RawMessage, error) {
	s.propertyID = propertyID
	return []json.RawMessage{json.RawMessage(`{"id":"acquisition-1"}`)}, nil
}

func (*fakeAcquisitionStore) Find(context.Context, string) (json.RawMessage, error) {
	return json.RawMessage(`{"id":"acquisition-1"}`), nil
}

func (s *fakeAcquisitionStore) Create(_ context.Context, input model.AcquisitionInput) (json.RawMessage, error) {
	s.input = input
	return json.RawMessage(`{"id":"acquisition-1"}`), nil
}

func (s *fakeAcquisitionStore) Update(_ context.Context, _ string, input model.AcquisitionInput) (json.RawMessage, error) {
	s.input = input
	return json.RawMessage(`{"id":"acquisition-1"}`), nil
}

type fakePartnerStore struct {
	input   model.PartnerInput
	filters model.PartnerFilters
}

func (s *fakePartnerStore) List(_ context.Context, filters model.PartnerFilters) ([]json.RawMessage, error) {
	s.filters = filters
	return []json.RawMessage{json.RawMessage(`{"id":"partner-1"}`)}, nil
}

func (s *fakePartnerStore) Create(_ context.Context, input model.PartnerInput) (json.RawMessage, error) {
	s.input = input
	return json.RawMessage(`{"id":"partner-1"}`), nil
}

func (*fakePartnerStore) Update(context.Context, string, model.PartnerInput) (json.RawMessage, error) {
	return json.RawMessage(`{"id":"partner-1"}`), nil
}

func (*fakePartnerStore) Remove(context.Context, string) (json.RawMessage, error) {
	return json.RawMessage(`{"id":"partner-1"}`), nil
}

type fakeExpenseStore struct {
	propertyID string
	input      model.ExpenseInput
	status     string
	statusID   string
	deleteID   string
	createErr  error
	updates    int
}

func (s *fakeExpenseStore) List(_ context.Context, propertyID string) ([]json.RawMessage, error) {
	s.propertyID = propertyID
	return []json.RawMessage{json.RawMessage(`{"id":"expense-1"}`)}, nil
}

func (s *fakeExpenseStore) Create(_ context.Context, input model.ExpenseInput) (json.RawMessage, error) {
	s.input = input
	return json.RawMessage(`{"id":"expense-1"}`), s.createErr
}

func (s *fakeExpenseStore) UpdateStatus(_ context.Context, id, status string) (json.RawMessage, error) {
	s.statusID = id
	s.status = status
	s.updates++
	return json.RawMessage(`{"id":"expense-1","status":"EFETIVADA"}`), nil
}

func (s *fakeExpenseStore) Remove(_ context.Context, id string) (json.RawMessage, error) {
	s.deleteID = id
	return json.RawMessage(`{"id":"expense-1"}`), nil
}

type fakeRenovationStore struct {
	propertyID string
	input      model.RenovationInput
	creates    int
}

func (s *fakeRenovationStore) List(_ context.Context, propertyID string) ([]json.RawMessage, error) {
	s.propertyID = propertyID
	return []json.RawMessage{json.RawMessage(`{"id":"renovation-1"}`)}, nil
}

func (s *fakeRenovationStore) Create(_ context.Context, input model.RenovationInput) (json.RawMessage, error) {
	s.input = input
	s.creates++
	return json.RawMessage(`{"id":"renovation-1"}`), nil
}

type fakeSaleStore struct {
	input  model.SaleInput
	userID string
	err    error
}

func (s *fakeSaleStore) List(context.Context) ([]json.RawMessage, error) {
	return []json.RawMessage{json.RawMessage(`{"id":"sale-1","property":{"id":"property-1"}}`)}, nil
}

func (s *fakeSaleStore) Upsert(_ context.Context, input model.SaleInput, userID string) (json.RawMessage, error) {
	s.input = input
	s.userID = userID
	if s.err != nil {
		return nil, s.err
	}
	return json.RawMessage(`{"id":"sale-1"}`), nil
}

func TestAuctionCreatePreservesPayloadAndAuthenticatedActor(t *testing.T) {
	gin.SetMode(gin.TestMode)
	store := &fakeAuctionStore{}
	manager := security.NewJWTManager("test-secret")
	router := NewRouterWithStores(&fakeUserStore{}, manager, RouteStores{Auctions: store})

	response := servePropertiesRequest(t, router, manager, http.MethodPost, "/auctions",
		`{"propertyId":"8c8a9f50-3a1c-4c12-9a7f-d4f64773ea10","auctioneerPartnerId":"6bba9f50-3a1c-4c12-9a7f-d4f64773ea10","auctionValue":1234.5,"auctionDate":"2025-03-04","acquisitionDate":"","auctioneer":null}`)
	if response.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", response.Code, response.Body.String())
	}
	if store.userID != "test-user" || store.input.PropertyID.Value != "8c8a9f50-3a1c-4c12-9a7f-d4f64773ea10" {
		t.Fatalf("auction request did not preserve property/actor: user=%q input=%+v", store.userID, store.input)
	}
	if store.input.AuctionValue.Value != "1234.5" ||
		store.input.AuctionDate.Value != "2025-03-04T00:00:00.000" ||
		store.input.AcquisitionDate.Set || !store.input.Auctioneer.Null {
		t.Fatalf("auction request was not normalized as expected: %+v", store.input)
	}

	listed := servePropertiesRequest(t, router, manager, http.MethodGet, "/auctions", "")
	if listed.Code != http.StatusOK || !strings.Contains(listed.Body.String(), "auction-1") {
		t.Fatalf("auction list route failed: %d %s", listed.Code, listed.Body.String())
	}
	store.err = repository.ErrInvalidAuctionPartner
	invalidPartner := servePropertiesRequest(t, router, manager, http.MethodPost, "/auctions",
		`{"propertyId":"8c8a9f50-3a1c-4c12-9a7f-d4f64773ea10","auctioneer":"Test","auctionValue":1,"auctionDate":"2026-01-01"}`)
	if invalidPartner.Code != http.StatusBadRequest || !strings.Contains(invalidPartner.Body.String(), "Parceiro inválido para esta operação") {
		t.Fatalf("invalid auction partner should return the NestJS 400 response: %d %s", invalidPartner.Code, invalidPartner.Body.String())
	}
}

func TestAcquisitionRoutesValidateAndPreservePropertyFilter(t *testing.T) {
	gin.SetMode(gin.TestMode)
	store := &fakeAcquisitionStore{}
	manager := security.NewJWTManager("test-secret")
	router := NewRouterWithStores(&fakeUserStore{}, manager, RouteStores{Acquisitions: store})

	listed := servePropertiesRequest(t, router, manager, http.MethodGet, "/acquisitions?propertyId=property-1", "")
	if listed.Code != http.StatusOK || store.propertyID != "property-1" {
		t.Fatalf("acquisition list filter was not preserved: status=%d propertyId=%q", listed.Code, store.propertyID)
	}
	created := servePropertiesRequest(t, router, manager, http.MethodPost, "/acquisitions",
		`{"propertyId":"8c8a9f50-3a1c-4c12-9a7f-d4f64773ea10","purchasePrice":125000.5,"status":"COMPLETED"}`)
	if created.Code != http.StatusCreated || !store.input.PurchasePrice.Set ||
		store.input.PurchasePrice.Value != "125000.5" {
		t.Fatalf("valid acquisition was not accepted: status=%d input=%+v body=%s", created.Code, store.input, created.Body.String())
	}
	invalid := servePropertiesRequest(t, router, manager, http.MethodPost, "/acquisitions",
		`{"propertyId":"not-a-uuid","purchasePrice":-1}`)
	if invalid.Code != http.StatusBadRequest || !strings.Contains(invalid.Body.String(), "propertyId must be a UUID") ||
		!strings.Contains(invalid.Body.String(), "purchasePrice must not be less than 0") {
		t.Fatalf("invalid acquisition should return DTO validation errors: %d %s", invalid.Code, invalid.Body.String())
	}
	longNotes := `{"propertyId":"8c8a9f50-3a1c-4c12-9a7f-d4f64773ea10","notes":"` +
		strings.Repeat("😀", 1001) + `"}`
	invalidNotes := servePropertiesRequest(t, router, manager, http.MethodPost, "/acquisitions", longNotes)
	if invalidNotes.Code != http.StatusBadRequest ||
		!strings.Contains(invalidNotes.Body.String(), "notes must be shorter than or equal to 2000 characters") {
		t.Fatalf("acquisition notes should use the NestJS UTF-16 length limit: %d %s", invalidNotes.Code, invalidNotes.Body.String())
	}
}

func TestPartnerCreateTransformsEmptyOptionalFieldsAndValidatesEmail(t *testing.T) {
	gin.SetMode(gin.TestMode)
	store := &fakePartnerStore{}
	manager := security.NewJWTManager("test-secret")
	router := NewRouterWithStores(&fakeUserStore{}, manager, RouteStores{Partners: store})

	response := servePropertiesRequest(t, router, manager, http.MethodPost, "/partners",
		`{"type":"CORRETOR","name":"Ana","document":"","email":"","phone":"","company":"","notes":""}`)
	if response.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", response.Code, response.Body.String())
	}
	for name, field := range map[string]model.Optional[string]{
		"document": store.input.Document,
		"email":    store.input.Email,
		"phone":    store.input.Phone,
		"company":  store.input.Company,
		"notes":    store.input.Notes,
	} {
		if !field.Set || !field.Null {
			t.Errorf("%s empty value should transform to null: %+v", name, field)
		}
	}

	invalid := servePropertiesRequest(t, router, manager, http.MethodPost, "/partners",
		`{"type":"CORRETOR","name":"Ana","email":"not-an-email"}`)
	if invalid.Code != http.StatusBadRequest || !strings.Contains(invalid.Body.String(), "email must be an email") {
		t.Fatalf("invalid email should be rejected, got %d: %s", invalid.Code, invalid.Body.String())
	}

	_ = servePropertiesRequest(t, router, manager, http.MethodGet, "/partners?type=CORRETOR&search=ana", "")
	if store.filters.Type != "CORRETOR" || !store.filters.TypeProvided || store.filters.Search != "ana" {
		t.Fatalf("partner filters were not passed to storage: %+v", store.filters)
	}
}

func TestExpenseRoutesFilterAndValidateStatus(t *testing.T) {
	gin.SetMode(gin.TestMode)
	store := &fakeExpenseStore{}
	manager := security.NewJWTManager("test-secret")
	router := NewRouterWithStores(&fakeUserStore{}, manager, RouteStores{Expenses: store})

	listed := servePropertiesRequest(t, router, manager, http.MethodGet, "/expenses?propertyId=property-1", "")
	if listed.Code != http.StatusOK || store.propertyID != "property-1" {
		t.Fatalf("expense property filter was not preserved: status=%d propertyId=%q", listed.Code, store.propertyID)
	}

	created := servePropertiesRequest(t, router, manager, http.MethodPost, "/expenses",
		`{"propertyId":"8c8a9f50-3a1c-4c12-9a7f-d4f64773ea10","category":"REFORMA","description":"Material","amount":42.75,"date":"2026-10-06","contractorPartnerId":"6bba9f50-3a1c-4c12-9a7f-d4f64773ea10"}`)
	if created.Code != http.StatusCreated || store.input.Category.Value != "REFORMA" ||
		store.input.Amount.Value != "42.75" || store.input.Date.Value != "2026-10-06T00:00:00.000" ||
		store.input.ContractorPartnerID.Value != "6bba9f50-3a1c-4c12-9a7f-d4f64773ea10" {
		t.Fatalf("expense request was not preserved: status=%d input=%+v body=%s", created.Code, store.input, created.Body.String())
	}

	updated := servePropertiesRequest(t, router, manager, http.MethodPatch, "/expenses/expense-1/status",
		`{"status":"EFETIVADA"}`)
	if updated.Code != http.StatusOK || store.statusID != "expense-1" || store.status != "EFETIVADA" {
		t.Fatalf("expense status update failed: status=%d id=%q expenseStatus=%q", updated.Code, store.statusID, store.status)
	}
	invalid := servePropertiesRequest(t, router, manager, http.MethodPatch, "/expenses/expense-1/status",
		`{"status":"INVALID"}`)
	if invalid.Code != http.StatusBadRequest || store.updates != 1 {
		t.Fatalf("invalid expense status should be rejected before persistence: status=%d updates=%d", invalid.Code, store.updates)
	}

	deleted := servePropertiesRequest(t, router, manager, http.MethodDelete, "/expenses/expense-1", "")
	if deleted.Code != http.StatusOK || store.deleteID != "expense-1" {
		t.Fatalf("expense delete route failed: status=%d id=%q", deleted.Code, store.deleteID)
	}
}

func TestRenovationCanonicalAndCompatibilityRoutesShareHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)
	store := &fakeRenovationStore{}
	manager := security.NewJWTManager("test-secret")
	router := NewRouterWithStores(&fakeUserStore{}, manager, RouteStores{Renovations: store})
	body := `{"propertyId":"8c8a9f50-3a1c-4c12-9a7f-d4f64773ea10","description":"Telhado","supplierPartnerId":"6bba9f50-3a1c-4c12-9a7f-d4f64773ea10","plannedAmount":12500.5,"startDate":"2026-10-07"}`

	unauthenticated := httptest.NewRecorder()
	router.ServeHTTP(unauthenticated, httptest.NewRequest(http.MethodPost, "/operations/renovations", strings.NewReader(body)))
	if unauthenticated.Code != http.StatusUnauthorized {
		t.Fatalf("compatibility renovation route should require authentication, got %d", unauthenticated.Code)
	}

	var canonicalResponse string
	for index, path := range []string{"/renovations", "/operations/renovations"} {
		response := servePropertiesRequest(t, router, manager, http.MethodPost, path, body)
		if response.Code != http.StatusCreated {
			t.Fatalf("POST %s should create a renovation, got %d: %s", path, response.Code, response.Body.String())
		}
		if index == 0 {
			canonicalResponse = response.Body.String()
		} else if response.Body.String() != canonicalResponse {
			t.Fatalf("canonical and compatibility routes returned different response shapes: canonical=%s compatibility=%s", canonicalResponse, response.Body.String())
		}
	}
	if store.creates != 2 || store.input.PropertyID.Value != "8c8a9f50-3a1c-4c12-9a7f-d4f64773ea10" ||
		store.input.PlannedAmount.Value != "12500.5" ||
		store.input.StartDate.Value != "2026-10-07T00:00:00.000" ||
		store.input.SupplierPartnerID.Value != "6bba9f50-3a1c-4c12-9a7f-d4f64773ea10" {
		t.Fatalf("renovation routes did not share the same request handling: creates=%d input=%+v", store.creates, store.input)
	}

	listed := servePropertiesRequest(t, router, manager, http.MethodGet, "/renovations?propertyId=property-1", "")
	if listed.Code != http.StatusOK || store.propertyID != "property-1" {
		t.Fatalf("renovation property filter was not preserved: status=%d propertyId=%q", listed.Code, store.propertyID)
	}
}

func TestSalesRoutesPassActorAndMapInvalidBuyer(t *testing.T) {
	gin.SetMode(gin.TestMode)
	store := &fakeSaleStore{}
	manager := security.NewJWTManager("test-secret")
	router := NewRouterWithStores(&fakeUserStore{}, manager, RouteStores{Sales: store})
	created := servePropertiesRequest(t, router, manager, http.MethodPost, "/sales",
		`{"propertyId":"8c8a9f50-3a1c-4c12-9a7f-d4f64773ea10","buyerPartnerId":"6bba9f50-3a1c-4c12-9a7f-d4f64773ea10","saleAmount":150000,"saleDate":"2026-10-08","brokerage":5000,"taxes":1500}`)
	if created.Code != http.StatusCreated || store.userID != "test-user" ||
		store.input.PropertyID.Value != "8c8a9f50-3a1c-4c12-9a7f-d4f64773ea10" || store.input.SaleAmount.Value != "150000" ||
		store.input.SaleDate.Value != "2026-10-08T00:00:00.000" {
		t.Fatalf("sale request or actor was not preserved: status=%d input=%+v actor=%q", created.Code, store.input, store.userID)
	}

	listed := servePropertiesRequest(t, router, manager, http.MethodGet, "/sales", "")
	if listed.Code != http.StatusOK || !strings.Contains(listed.Body.String(), `"property"`) {
		t.Fatalf("sale list should include its property: %d %s", listed.Code, listed.Body.String())
	}

	store.err = repository.ErrInvalidOperationPartner
	invalidBuyer := servePropertiesRequest(t, router, manager, http.MethodPost, "/sales",
		`{"propertyId":"8c8a9f50-3a1c-4c12-9a7f-d4f64773ea10","buyer":"Test","saleAmount":1,"saleDate":"2026-01-01"}`)
	if invalidBuyer.Code != http.StatusBadRequest ||
		!strings.Contains(invalidBuyer.Body.String(), "Parceiro inválido para esta operação") {
		t.Fatalf("invalid buyer should map to NestJS 400: %d %s", invalidBuyer.Code, invalidBuyer.Body.String())
	}
}

var (
	_ repository.AuctionStore     = (*fakeAuctionStore)(nil)
	_ repository.AcquisitionStore = (*fakeAcquisitionStore)(nil)
	_ repository.PartnerStore     = (*fakePartnerStore)(nil)
	_ repository.ExpenseStore     = (*fakeExpenseStore)(nil)
	_ repository.RenovationStore  = (*fakeRenovationStore)(nil)
	_ repository.SaleStore        = (*fakeSaleStore)(nil)
)
