package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"controle-facil/backend-go/internal/model"
	"controle-facil/backend-go/internal/repository"
	"controle-facil/backend-go/internal/security"

	"github.com/gin-gonic/gin"
)

type fakeReportStore struct {
	summary model.DashboardSummary
	groups  []model.ExpenseGroup
	err     error
}

func (s *fakeReportStore) Summary(context.Context) (model.DashboardSummary, error) {
	return s.summary, s.err
}

func (s *fakeReportStore) ExpenseGroups(context.Context) ([]model.ExpenseGroup, error) {
	return s.groups, s.err
}

func TestDashboardAndReportRoutesPreserveContracts(t *testing.T) {
	gin.SetMode(gin.TestMode)
	store := &fakeReportStore{
		summary: model.DashboardSummary{
			PropertyCount: 1,
			ByStatus:      map[string]int{"VENDIDO": 1},
			Operations: []model.DashboardOperation{{
				PropertyID: "property-1", Code: "CF-0001", Title: "Casa",
				CostTotal: 100, Sale: 150, NetProfit: 40, ROI: 40,
			}},
		},
		groups: []model.ExpenseGroup{{
			Category: "ITBI", Status: "EFETIVADA",
			Sum:   model.ExpenseGroupSum{Amount: "12.50"},
			Count: model.ExpenseGroupCount{ID: 2},
		}},
	}
	manager := security.NewJWTManager("test-secret")
	router := NewRouterWithStores(&fakeUserStore{}, manager, RouteStores{Reports: store})

	for _, path := range []string{"/dashboard", "/reports/profit"} {
		response := servePropertiesRequest(t, router, manager, http.MethodGet, path, "")
		if response.Code != http.StatusOK {
			t.Fatalf("%s returned %d: %s", path, response.Code, response.Body.String())
		}
		var summary model.DashboardSummary
		if err := json.Unmarshal(response.Body.Bytes(), &summary); err != nil {
			t.Fatalf("%s returned invalid JSON: %v", path, err)
		}
		if summary.PropertyCount != 1 || summary.Operations[0].NetProfit != 40 {
			t.Fatalf("%s did not return the dashboard summary: %+v", path, summary)
		}
	}

	expenses := servePropertiesRequest(t, router, manager, http.MethodGet, "/reports/expenses", "")
	if expenses.Code != http.StatusOK ||
		!strings.Contains(expenses.Body.String(), `"_sum":{"amount":"12.50"}`) ||
		!strings.Contains(expenses.Body.String(), `"_count":{"id":2}`) {
		t.Fatalf("expense report did not preserve Prisma group-by shape: %d %s", expenses.Code, expenses.Body.String())
	}

	csvResponse := servePropertiesRequest(t, router, manager, http.MethodGet, "/reports/profit.csv", "")
	if csvResponse.Code != http.StatusOK ||
		csvResponse.Header().Get("Content-Type") != "text/csv; charset=utf-8" ||
		csvResponse.Header().Get("Content-Disposition") != `attachment; filename="relatorio-lucro.csv"` ||
		csvResponse.Body.String() != "codigo;imovel;custo_total;venda;lucro_liquido;roi\nCF-0001;Casa;100.00;150.00;40.00;40.00\n" {
		t.Fatalf("profit CSV response differs from the NestJS contract: %d headers=%v body=%q",
			csvResponse.Code, csvResponse.Header(), csvResponse.Body.String())
	}
}

func TestReportRoutesRequireAuthenticationAndSurfaceStoreErrors(t *testing.T) {
	gin.SetMode(gin.TestMode)
	manager := security.NewJWTManager("test-secret")
	router := NewRouterWithStores(&fakeUserStore{}, manager, RouteStores{Reports: &fakeReportStore{}})
	for _, path := range []string{
		"/dashboard", "/reports/profit", "/reports/expenses", "/reports/profit.csv",
	} {
		request := httptest.NewRequest(http.MethodGet, path, nil)
		response := httptest.NewRecorder()
		router.ServeHTTP(response, request)
		if response.Code != http.StatusUnauthorized {
			t.Fatalf("%s without bearer token returned %d: %s", path, response.Code, response.Body.String())
		}
	}

	store := &fakeReportStore{err: errors.New("database unavailable")}
	router = NewRouterWithStores(&fakeUserStore{}, manager, RouteStores{Reports: store})
	failed := servePropertiesRequest(t, router, manager, http.MethodGet, "/reports/expenses", "")
	if failed.Code != http.StatusInternalServerError ||
		!strings.Contains(failed.Body.String(), `"statusCode":500`) {
		t.Fatalf("report store error was not returned as a server error: %d %s", failed.Code, failed.Body.String())
	}
}

func TestProfitCSVQuotesSemicolonInTextFields(t *testing.T) {
	content, err := encodeProfitCSV([]model.DashboardOperation{{
		Code: "CF-0002", Title: "Casa; Centro", CostTotal: 100,
	}})
	if err != nil {
		t.Fatalf("encode profit CSV: %v", err)
	}
	if !strings.Contains(string(content), `CF-0002;"Casa; Centro";100.00;0.00;0.00;0.00`) {
		t.Fatalf("CSV did not correctly quote a semicolon in a text field: %q", content)
	}
}

var _ repository.ReportStore = (*fakeReportStore)(nil)
