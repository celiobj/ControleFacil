package migrations

import (
	"context"
	"encoding/json"
	"math"
	"strconv"
	"testing"
	"time"

	"controle-facil/backend-go/internal/model"
	"controle-facil/backend-go/internal/repository"

	"github.com/jackc/pgx/v5/pgxpool"
)

func verifyDashboardPersistence(t *testing.T, ctx context.Context, pool *pgxpool.Pool) {
	t.Helper()
	properties := repository.NewPropertyRepository(pool)
	auctions := repository.NewAuctionRepository(pool)
	acquisitions := repository.NewAcquisitionRepository(pool)
	expenses := repository.NewExpenseRepository(pool)
	renovations := repository.NewRenovationRepository(pool)
	sales := repository.NewSaleRepository(pool)
	reports := repository.NewDashboardRepository(pool)

	before, err := reports.Summary(ctx)
	if err != nil {
		t.Fatalf("read dashboard before fixtures: %v", err)
	}
	beforeGroups, err := reports.ExpenseGroups(ctx)
	if err != nil {
		t.Fatalf("read expense report before fixtures: %v", err)
	}

	soldID := createDashboardProperty(t, ctx, properties, "Dashboard Sold Property", "VENDIDO", nil)
	noteID := createDashboardProperty(t, ctx, properties, "Dashboard Appraisal Notes Property", "ARREMATADO",
		stringPointer("Valor de avaliação: R$ 200.000,00"))
	fallbackID := createDashboardProperty(t, ctx, properties, "Dashboard Appraisal Fallback Property", "ARREMATADO", nil)
	cancelledID := createDashboardProperty(t, ctx, properties, "Dashboard Cancelled Property", "CANCELADO", nil)
	t.Cleanup(func() {
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		for _, id := range []string{soldID, noteID, fallbackID, cancelledID} {
			if _, err := pool.Exec(cleanupCtx, "DELETE FROM properties WHERE id = $1", id); err != nil {
				t.Errorf("remove dashboard integration property %s: %v", id, err)
			}
		}
	})

	createDashboardAuction(t, ctx, auctions, soldID, "80000", "90000")
	createDashboardAuction(t, ctx, auctions, noteID, "100000", "999000")
	createDashboardAuction(t, ctx, auctions, fallbackID, "100000", "250000")

	if _, err := acquisitions.Create(ctx, model.AcquisitionInput{
		PropertyID:    model.Optional[string]{Set: true, Value: soldID},
		PurchasePrice: model.DecimalInput{Set: true, Value: "100000"},
	}); err != nil {
		t.Fatalf("create dashboard acquisition fixture: %v", err)
	}
	createDashboardExpense(t, ctx, expenses, soldID, "ITBI", "PENDENTE", "1000")
	createDashboardExpense(t, ctx, expenses, noteID, "ITBI", "PENDENTE", "20000")
	createDashboardExpense(t, ctx, expenses, soldID, "IPTU", "EFETIVADA", "500")
	createDashboardExpense(t, ctx, expenses, fallbackID, "IPTU", "EFETIVADA", "10000")
	if _, err := renovations.Create(ctx, model.RenovationInput{
		PropertyID:    model.Optional[string]{Set: true, Value: soldID},
		Description:   model.Optional[string]{Set: true, Value: "Dashboard planned renovation"},
		Status:        model.Optional[string]{Set: true, Value: "PLANEJADA"},
		PlannedAmount: model.DecimalInput{Set: true, Value: "20000"},
		ActualAmount:  model.DecimalInput{Set: true, Value: "2000"},
	}); err != nil {
		t.Fatalf("create dashboard planned renovation: %v", err)
	}
	if _, err := renovations.Create(ctx, model.RenovationInput{
		PropertyID:    model.Optional[string]{Set: true, Value: soldID},
		Description:   model.Optional[string]{Set: true, Value: "Dashboard completed renovation"},
		Status:        model.Optional[string]{Set: true, Value: "CONCLUIDA"},
		PlannedAmount: model.DecimalInput{Set: true, Value: "12000"},
		ActualAmount:  model.DecimalInput{Set: true, Value: "8000"},
	}); err != nil {
		t.Fatalf("create dashboard completed renovation: %v", err)
	}
	if _, err := sales.Upsert(ctx, model.SaleInput{
		PropertyID: model.Optional[string]{Set: true, Value: soldID},
		Buyer:      model.Optional[string]{Set: true, Value: "Dashboard Test Buyer"},
		SaleAmount: model.DecimalInput{Set: true, Value: "150000"},
		SaleDate:   model.Optional[string]{Set: true, Value: "2026-02-01T00:00:00.000"},
		Brokerage:  model.DecimalInput{Set: true, Value: "7500"},
		Taxes:      model.DecimalInput{Set: true, Value: "2500"},
	}, ""); err != nil {
		t.Fatalf("create dashboard sale fixture: %v", err)
	}

	after, err := reports.Summary(ctx)
	if err != nil {
		t.Fatalf("read dashboard after fixtures: %v", err)
	}
	if after.PropertyCount-before.PropertyCount != 3 {
		t.Fatalf("dashboard included an incorrect number of active fixture properties: before=%d after=%d",
			before.PropertyCount, after.PropertyCount)
	}
	assertDashboardDelta(t, "totalInvested", after.TotalInvested-before.TotalInvested, 341500)
	assertDashboardDelta(t, "totalSold", after.TotalSold-before.TotalSold, 150000)
	assertDashboardDelta(t, "accumulatedProfit", after.AccumulatedProfit-before.AccumulatedProfit, 28500)
	assertDashboardDelta(t, "projectedProfit", after.ProjectedProfit-before.ProjectedProfit, 175000)
	if after.ByStatus["VENDIDO"]-before.ByStatus["VENDIDO"] != 1 ||
		after.ByStatus["ARREMATADO"]-before.ByStatus["ARREMATADO"] != 2 {
		t.Fatalf("dashboard status counts differ from fixture: before=%v after=%v", before.ByStatus, after.ByStatus)
	}

	operations := make(map[string]model.DashboardOperation, len(after.Operations))
	soldCountBefore := 0
	for _, operation := range before.Operations {
		if operation.Sale > 0 {
			soldCountBefore++
		}
	}
	soldCountAfter := 0
	for _, operation := range after.Operations {
		if operation.Sale > 0 {
			soldCountAfter++
		}
		operations[operation.PropertyID] = operation
	}
	sold := operations[soldID]
	assertDashboardDelta(t, "sold property cost", sold.CostTotal, 111500)
	assertDashboardDelta(t, "sold property net profit", sold.NetProfit, 28500)
	if sold.SaleDate == nil || *sold.SaleDate != "2026-02-01T00:00:00.000Z" {
		t.Fatalf("dashboard sale date differs from ISO contract: %v", sold.SaleDate)
	}
	if operations[noteID].ProjectedProfit != 60000 {
		t.Fatalf("dashboard did not parse appraisal value from notes: %+v", operations[noteID])
	}
	if operations[fallbackID].ProjectedProfit != 115000 {
		t.Fatalf("dashboard did not fall back to auction appraisal value: %+v", operations[fallbackID])
	}
	if _, included := operations[cancelledID]; included {
		t.Fatal("dashboard included a cancelled property")
	}
	expectedAverageROI := (before.AverageROI*float64(soldCountBefore) + sold.ROI) / float64(soldCountAfter)
	assertDashboardDelta(t, "averageRoi", after.AverageROI, expectedAverageROI)

	afterGroups, err := reports.ExpenseGroups(ctx)
	if err != nil {
		t.Fatalf("read expense report after fixtures: %v", err)
	}
	groups := make(map[string]model.ExpenseGroup, len(afterGroups))
	for _, group := range afterGroups {
		groups[group.Category+":"+group.Status] = group
	}
	beforeByKey := make(map[string]model.ExpenseGroup, len(beforeGroups))
	for _, group := range beforeGroups {
		beforeByKey[group.Category+":"+group.Status] = group
	}
	assertExpenseGroupDelta(t, groups, beforeByKey, "ITBI:PENDENTE", "21000.00", 2)
	assertExpenseGroupDelta(t, groups, beforeByKey, "IPTU:EFETIVADA", "10500.00", 2)
}

func createDashboardProperty(t *testing.T, ctx context.Context, properties *repository.PropertyRepository, title, status string, notes *string) string {
	t.Helper()
	input := model.PropertyInput{
		Title:        model.Optional[string]{Set: true, Value: title},
		Type:         model.Optional[string]{Set: true, Value: "CASA"},
		Address:      model.Optional[string]{Set: true, Value: "Rua do Dashboard"},
		Neighborhood: model.Optional[string]{Set: true, Value: "Centro"},
		City:         model.Optional[string]{Set: true, Value: "Cidade de Teste"},
		State:        model.Optional[string]{Set: true, Value: "SP"},
		Status:       model.Optional[string]{Set: true, Value: status},
	}
	if notes != nil {
		input.Notes = model.Optional[string]{Set: true, Value: *notes}
	}
	raw, err := properties.Create(ctx, input)
	if err != nil {
		t.Fatalf("create dashboard property %q: %v", title, err)
	}
	var property struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(raw, &property); err != nil || property.ID == "" {
		t.Fatalf("decode dashboard property ID: %s err=%v", raw, err)
	}
	return property.ID
}

func createDashboardAuction(t *testing.T, ctx context.Context, auctions *repository.AuctionRepository, propertyID, value, appraisal string) {
	t.Helper()
	if _, err := auctions.Upsert(ctx, model.AuctionInput{
		PropertyID:     model.Optional[string]{Set: true, Value: propertyID},
		Auctioneer:     model.Optional[string]{Set: true, Value: "Dashboard Test Auctioneer"},
		AuctionValue:   model.DecimalInput{Set: true, Value: value},
		AppraisalValue: model.DecimalInput{Set: true, Value: appraisal},
		AuctionDate:    model.Optional[string]{Set: true, Value: "2026-01-01T00:00:00.000"},
	}, ""); err != nil {
		t.Fatalf("create dashboard auction fixture: %v", err)
	}
}

func createDashboardExpense(t *testing.T, ctx context.Context, expenses *repository.ExpenseRepository, propertyID, category, status, amount string) {
	t.Helper()
	if _, err := expenses.Create(ctx, model.ExpenseInput{
		PropertyID:  model.Optional[string]{Set: true, Value: propertyID},
		Category:    model.Optional[string]{Set: true, Value: category},
		Status:      model.Optional[string]{Set: true, Value: status},
		Description: model.Optional[string]{Set: true, Value: "Dashboard test expense"},
		Amount:      model.DecimalInput{Set: true, Value: amount},
		Date:        model.Optional[string]{Set: true, Value: "2026-01-02T00:00:00.000"},
	}); err != nil {
		t.Fatalf("create dashboard expense fixture: %v", err)
	}
}

func assertExpenseGroupDelta(t *testing.T, after, before map[string]model.ExpenseGroup, key, amount string, count int64) {
	t.Helper()
	current := after[key]
	prior := before[key]
	currentAmount, err := strconv.ParseFloat(current.Sum.Amount, 64)
	if err != nil {
		t.Fatalf("parse current %s expense group amount %q: %v", key, current.Sum.Amount, err)
	}
	priorAmount := 0.0
	if prior.Sum.Amount != "" {
		priorAmount, err = strconv.ParseFloat(prior.Sum.Amount, 64)
		if err != nil {
			t.Fatalf("parse prior %s expense group amount %q: %v", key, prior.Sum.Amount, err)
		}
	}
	expectedAmount, err := strconv.ParseFloat(amount, 64)
	if err != nil {
		t.Fatalf("parse expected %s expense group amount: %v", key, err)
	}
	if math.Abs(currentAmount-priorAmount-expectedAmount) > 1e-9 ||
		current.Count.ID-prior.Count.ID != count {
		t.Fatalf("unexpected %s expense group delta: before=%+v after=%+v", key, prior, current)
	}
}

func assertDashboardDelta(t *testing.T, field string, actual, expected float64) {
	t.Helper()
	if math.Abs(actual-expected) > 1e-9 {
		t.Fatalf("dashboard %s mismatch: got %.12f, want %.12f", field, actual, expected)
	}
}

func stringPointer(value string) *string {
	return &value
}
