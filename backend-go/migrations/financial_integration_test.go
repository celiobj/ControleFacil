package migrations

import (
	"context"
	"encoding/json"
	"math"
	"testing"
	"time"

	"controle-facil/backend-go/internal/financial"
	"controle-facil/backend-go/internal/model"
	"controle-facil/backend-go/internal/repository"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

func verifyFinancialScenarioPersistence(t *testing.T, ctx context.Context, pool *pgxpool.Pool) {
	t.Helper()
	properties := repository.NewPropertyRepository(pool)
	createProperty := func(title string) string {
		t.Helper()
		raw, err := properties.Create(ctx, model.PropertyInput{
			Title:        model.Optional[string]{Set: true, Value: title},
			Type:         model.Optional[string]{Set: true, Value: "CASA"},
			Address:      model.Optional[string]{Set: true, Value: "Rua Financeira"},
			Neighborhood: model.Optional[string]{Set: true, Value: "Centro"},
			City:         model.Optional[string]{Set: true, Value: "Cidade de Teste"},
			State:        model.Optional[string]{Set: true, Value: "SP"},
		})
		if err != nil {
			t.Fatalf("create financial integration property: %v", err)
		}
		var fields map[string]json.RawMessage
		if err := json.Unmarshal(raw, &fields); err != nil {
			t.Fatalf("decode financial property: %v", err)
		}
		var propertyID string
		if err := json.Unmarshal(fields["id"], &propertyID); err != nil || propertyID == "" {
			t.Fatalf("financial property is missing its ID: %s err=%v", raw, err)
		}
		t.Cleanup(func() {
			cleanupCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			if _, err := pool.Exec(cleanupCtx, "DELETE FROM properties WHERE id = $1", propertyID); err != nil {
				t.Errorf("remove financial integration property: %v", err)
			}
		})
		return propertyID
	}

	financialRepo := repository.NewFinancialRepository(pool)
	scenarioRepo := repository.NewScenarioRepository(pool, financialRepo)
	primaryPropertyID := createProperty("Financial Scenario Integration Property")

	acquisitions := repository.NewAcquisitionRepository(pool)
	if _, err := acquisitions.Create(ctx, model.AcquisitionInput{
		PropertyID:    model.Optional[string]{Set: true, Value: primaryPropertyID},
		PurchasePrice: model.DecimalInput{Set: true, Value: "100000"},
	}); err != nil {
		t.Fatalf("create financial acquisition: %v", err)
	}

	expenses := repository.NewExpenseRepository(pool)
	for _, expense := range []struct {
		status string
		amount string
	}{
		{status: "PENDENTE", amount: "1000"},
		{status: "EFETIVADA", amount: "500"},
	} {
		if _, err := expenses.Create(ctx, model.ExpenseInput{
			PropertyID:  model.Optional[string]{Set: true, Value: primaryPropertyID},
			Category:    model.Optional[string]{Set: true, Value: "OUTROS"},
			Status:      model.Optional[string]{Set: true, Value: expense.status},
			Description: model.Optional[string]{Set: true, Value: "Financial test expense"},
			Amount:      model.DecimalInput{Set: true, Value: expense.amount},
			Date:        model.Optional[string]{Set: true, Value: "2026-01-02T00:00:00.000"},
		}); err != nil {
			t.Fatalf("create %s expense: %v", expense.status, err)
		}
	}

	renovations := repository.NewRenovationRepository(pool)
	for _, renovation := range []model.RenovationInput{
		{
			PropertyID:    model.Optional[string]{Set: true, Value: primaryPropertyID},
			Description:   model.Optional[string]{Set: true, Value: "Planned renovation"},
			Status:        model.Optional[string]{Set: true, Value: "PLANEJADA"},
			PlannedAmount: model.DecimalInput{Set: true, Value: "20000"},
			ActualAmount:  model.DecimalInput{Set: true, Value: "2000"},
		},
		{
			PropertyID:    model.Optional[string]{Set: true, Value: primaryPropertyID},
			Description:   model.Optional[string]{Set: true, Value: "Completed renovation"},
			Status:        model.Optional[string]{Set: true, Value: "CONCLUIDA"},
			PlannedAmount: model.DecimalInput{Set: true, Value: "12000"},
			ActualAmount:  model.DecimalInput{Set: true, Value: "8000"},
		},
	} {
		if _, err := renovations.Create(ctx, renovation); err != nil {
			t.Fatalf("create renovation fixture: %v", err)
		}
	}

	sales := repository.NewSaleRepository(pool)
	if _, err := sales.Upsert(ctx, model.SaleInput{
		PropertyID: model.Optional[string]{Set: true, Value: primaryPropertyID},
		Buyer:      model.Optional[string]{Set: true, Value: "Financial Test Buyer"},
		SaleAmount: model.DecimalInput{Set: true, Value: "150000"},
		SaleDate:   model.Optional[string]{Set: true, Value: "2026-02-01T00:00:00.000"},
		Brokerage:  model.DecimalInput{Set: true, Value: "7500"},
		Taxes:      model.DecimalInput{Set: true, Value: "2500"},
	}, ""); err != nil {
		t.Fatalf("create recorded financial sale: %v", err)
	}

	summary, err := financialRepo.ForProperty(ctx, primaryPropertyID)
	if err != nil {
		t.Fatalf("calculate persisted property financials: %v", err)
	}
	assertFinancialSummary(t, summary, 100000, 1500, 10000, 20000, 111500, 131500, 150000, 10000, 28500)
	if math.Abs(summary.ROI-(28500.0/111500.0*100)) > 1e-12 {
		t.Fatalf("recorded-sale ROI mismatch: got %.12f", summary.ROI)
	}
	var pendingExpenseCount int64
	if err := pool.QueryRow(ctx, `
		SELECT count(*) FROM expenses WHERE property_id = $1 AND status = 'PENDENTE'
	`, primaryPropertyID).Scan(&pendingExpenseCount); err != nil || pendingExpenseCount != 1 {
		t.Fatalf("verify pending expense fixture: count=%d err=%v", pendingExpenseCount, err)
	}

	firstScenario, err := scenarioRepo.Create(ctx, primaryPropertyID, model.ScenarioInput{
		Name:             model.Optional[string]{Set: true, Value: "Base"},
		SalePrice:        model.DecimalInput{Set: true, Value: "150000"},
		BrokeragePercent: model.DecimalInput{Set: true, Value: "5"},
		Taxes:            model.DecimalInput{Set: true, Value: "2500"},
		OtherSaleCosts:   model.DecimalInput{Set: true, Value: "1000"},
		Status:           model.Optional[string]{Set: true, Value: "SELECTED"},
	})
	if err != nil {
		t.Fatalf("create selected sale scenario: %v", err)
	}
	firstID := scenarioID(t, firstScenario)
	assertScenarioDecimal(t, firstScenario, "projectedBrokerage", "7500")
	assertScenarioDecimal(t, firstScenario, "projectedTaxes", "2500")
	assertScenarioDecimal(t, firstScenario, "otherSaleCosts", "1000")
	assertScenarioDecimal(t, firstScenario, "netProfit", "27500")
	assertScenarioDecimal(t, firstScenario, "roi", "24.6637")

	secondScenario, err := scenarioRepo.Create(ctx, primaryPropertyID, model.ScenarioInput{
		Name:      model.Optional[string]{Set: true, Value: "Conservador"},
		SalePrice: model.DecimalInput{Set: true, Value: "140000"},
		Status:    model.Optional[string]{Set: true, Value: "SELECTED"},
	})
	if err != nil {
		t.Fatalf("create replacement selected scenario: %v", err)
	}
	secondID := scenarioID(t, secondScenario)
	assertScenarioStatus(t, pool, firstID, "ACTIVE")
	assertScenarioStatus(t, pool, secondID, "SELECTED")

	updated, err := scenarioRepo.Update(ctx, firstID, model.ScenarioInput{
		Status: model.Optional[string]{Set: true, Value: "SELECTED"},
	})
	if err != nil {
		t.Fatalf("reselect existing scenario: %v", err)
	}
	assertScenarioStatus(t, pool, firstID, "SELECTED")
	assertScenarioStatus(t, pool, secondID, "ACTIVE")
	assertScenarioDecimal(t, updated, "projectedBrokerage", "7500")

	listed, err := scenarioRepo.ListForProperty(ctx, primaryPropertyID)
	if err != nil || len(listed) != 2 {
		t.Fatalf("list scenarios in creation order: count=%d err=%v", len(listed), err)
	}
	if scenarioID(t, listed[0]) != firstID || scenarioID(t, listed[1]) != secondID {
		t.Fatalf("scenarios were not ordered oldest first: %s", listed)
	}
	if _, err := scenarioRepo.Remove(ctx, secondID); err != nil {
		t.Fatalf("delete sale scenario: %v", err)
	}
	if _, err := scenarioRepo.Remove(ctx, secondID); err != repository.ErrScenarioNotFound {
		t.Fatalf("deleting missing scenario should return not found, got %v", err)
	}

	auctionPropertyID := createProperty("Financial Auction Fallback Property")
	auctions := repository.NewAuctionRepository(pool)
	if _, err := auctions.Upsert(ctx, model.AuctionInput{
		PropertyID:   model.Optional[string]{Set: true, Value: auctionPropertyID},
		Auctioneer:   model.Optional[string]{Set: true, Value: "Financial Test Auctioneer"},
		AuctionValue: model.DecimalInput{Set: true, Value: "80000"},
		AuctionDate:  model.Optional[string]{Set: true, Value: "2026-01-01T00:00:00.000"},
	}, ""); err != nil {
		t.Fatalf("create auction fallback fixture: %v", err)
	}
	fallback, err := financialRepo.ForProperty(ctx, auctionPropertyID)
	if err != nil {
		t.Fatalf("calculate auction fallback financials: %v", err)
	}
	assertFinancialSummary(t, fallback, 80000, 0, 0, 0, 80000, 80000, 0, 0, -80000)
	if fallback.ROI != -100 {
		t.Fatalf("property without acquisition should use auction value and have -100%% ROI, got %v", fallback.ROI)
	}

	zeroPropertyID := createProperty("Financial Zero Values Property")
	zeroSummary, err := financialRepo.ForProperty(ctx, zeroPropertyID)
	if err != nil {
		t.Fatalf("calculate zero-value property financials: %v", err)
	}
	assertFinancialSummary(t, zeroSummary, 0, 0, 0, 0, 0, 0, 0, 0, 0)
	if zeroSummary.ROI != 0 {
		t.Fatalf("zero invested capital must have zero ROI, got %v", zeroSummary.ROI)
	}
	zeroScenario, err := scenarioRepo.Create(ctx, zeroPropertyID, model.ScenarioInput{
		Name:      model.Optional[string]{Set: true, Value: "Zero"},
		SalePrice: model.DecimalInput{Set: true, Value: "0"},
	})
	if err != nil {
		t.Fatalf("create zero-value sale scenario: %v", err)
	}
	assertScenarioDecimal(t, zeroScenario, "projectedBrokerage", "0")
	assertScenarioDecimal(t, zeroScenario, "netProfit", "0")
	assertScenarioDecimal(t, zeroScenario, "roi", "0")
	assertScenarioStatusRaw(t, zeroScenario, "DRAFT")

	if _, err := financialRepo.ForProperty(ctx, uuid.NewString()); err != repository.ErrPropertyNotFound {
		t.Fatalf("missing property financial summary should return not found, got %v", err)
	}
}

func assertFinancialSummary(t *testing.T, summary financial.Summary, purchaseCost, expenses, renovations, pendingExpenses, costTotal, plannedCostTotal, sale, saleCosts, netProfit float64) {
	t.Helper()
	raw, err := json.Marshal(summary)
	if err != nil {
		t.Fatalf("encode financial summary: %v", err)
	}
	var actual map[string]float64
	if err := json.Unmarshal(raw, &actual); err != nil {
		t.Fatalf("decode financial summary: %v", err)
	}
	expected := map[string]float64{
		"purchaseCost": purchaseCost, "expenses": expenses, "renovations": renovations,
		"pendingExpenses": pendingExpenses, "costTotal": costTotal,
		"plannedCostTotal": plannedCostTotal, "sale": sale, "saleCosts": saleCosts,
		"netProfit": netProfit,
	}
	for field, value := range expected {
		if actual[field] != value {
			t.Errorf("financial %s = %v, want %v (full summary: %s)", field, actual[field], value, raw)
		}
	}
}

func scenarioID(t *testing.T, raw json.RawMessage) string {
	t.Helper()
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		t.Fatalf("decode scenario: %v", err)
	}
	var id string
	if err := json.Unmarshal(fields["id"], &id); err != nil || id == "" {
		t.Fatalf("scenario response has no ID: %s err=%v", raw, err)
	}
	return id
}

func assertScenarioDecimal(t *testing.T, raw json.RawMessage, field, expected string) {
	t.Helper()
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		t.Fatalf("decode scenario decimal: %v", err)
	}
	var actual string
	if err := json.Unmarshal(fields[field], &actual); err != nil || actual != expected {
		t.Errorf("scenario %s = %q, want %q (response=%s err=%v)", field, actual, expected, raw, err)
	}
}

func assertScenarioStatus(t *testing.T, pool *pgxpool.Pool, id, expected string) {
	t.Helper()
	var actual string
	if err := pool.QueryRow(context.Background(), `
		SELECT status::text FROM sale_scenarios WHERE id = $1
	`, id).Scan(&actual); err != nil || actual != expected {
		t.Errorf("scenario %s status = %q, want %q (err=%v)", id, actual, expected, err)
	}
}

func assertScenarioStatusRaw(t *testing.T, raw json.RawMessage, expected string) {
	t.Helper()
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		t.Fatalf("decode scenario status: %v", err)
	}
	var actual string
	if err := json.Unmarshal(fields["status"], &actual); err != nil || actual != expected {
		t.Errorf("scenario status = %q, want %q (response=%s err=%v)", actual, expected, raw, err)
	}
}
