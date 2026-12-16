package handler

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"controle-facil/backend-go/internal/security"
	"github.com/gin-gonic/gin"
)

func TestOperationInputRejectsInvalidAndSensitiveFields(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := NewRouterWithStores(&fakeUserStore{}, security.NewJWTManager("test-secret"), RouteStores{
		Expenses: &fakeExpenseStore{}, Renovations: &fakeRenovationStore{},
		Auctions: &fakeAuctionStore{}, Sales: &fakeSaleStore{},
	})
	manager := security.NewJWTManager("test-secret")
	tests := []struct{ path, body string }{
		{"/expenses", `{"propertyId":"' OR 1=1 --","category":"OUTROS","description":"Test","amount":2,"date":"2026-01-01"}`},
		{"/expenses", `{"propertyId":"8c8a9f50-3a1c-4c12-9a7f-d4f64773ea10","category":"OUTROS","description":"Test","amount":-2,"date":"2026-01-01"}`},
		{"/expenses", `{"propertyId":"8c8a9f50-3a1c-4c12-9a7f-d4f64773ea10","category":"OUTROS","description":"Test","amount":true,"date":"2026-01-01"}`},
		{"/expenses", `{"propertyId":"8c8a9f50-3a1c-4c12-9a7f-d4f64773ea10","category":"OUTROS","description":"Test","amount":2,"date":"2026-02-31"}`},
		{"/expenses", `{"propertyId":"8c8a9f50-3a1c-4c12-9a7f-d4f64773ea10","category":"OUTROS","description":"Test","amount":2,"date":"2026-01-01","id":"injected"}`},
		{"/renovations", `{"propertyId":"8c8a9f50-3a1c-4c12-9a7f-d4f64773ea10","plannedAmount":1}`},
		{"/auctions", `{"propertyId":"8c8a9f50-3a1c-4c12-9a7f-d4f64773ea10","auctioneer":"Test","auctionValue":5,"auctionDate":null}`},
		{"/sales", `{"propertyId":"8c8a9f50-3a1c-4c12-9a7f-d4f64773ea10","buyer":"Test","saleAmount":1.234,"saleDate":"2026-01-01"}`},
	}
	for _, test := range tests {
		response := servePropertiesRequest(t, router, manager, http.MethodPost, test.path, test.body)
		if response.Code != http.StatusBadRequest {
			t.Errorf("%s: expected 400, got %d: %s", test.path, response.Code, response.Body.String())
		}
	}
}

func TestRequestBodyLimitAndPasswordValidation(t *testing.T) {
	gin.SetMode(gin.TestMode)
	manager := security.NewJWTManager("test-secret")
	router := NewRouter(&fakeUserStore{}, manager)
	request := httptest.NewRequest(http.MethodPost, "/auth/login", strings.NewReader(strings.Repeat("x", 1024*1024+1)))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("oversized request returned %d", response.Code)
	}

	for _, password := range []string{"short", strings.Repeat("a", 73)} {
		if validPassword(password) {
			t.Fatal("invalid password was accepted")
		}
	}
}

func TestRequestLoggerOmitsQueryStrings(t *testing.T) {
	gin.SetMode(gin.TestMode)
	var log bytes.Buffer
	previous := gin.DefaultWriter
	gin.DefaultWriter = &log
	defer func() { gin.DefaultWriter = previous }()
	router := NewRouter(&fakeUserStore{}, security.NewJWTManager("test-secret"))
	response := httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/missing?token=example-private-value", nil))
	if strings.Contains(log.String(), "example-private-value") {
		t.Fatal("request logger included the query string")
	}
}
