package financial

import (
	"math"
	"testing"
)

func TestCalculateFinancialIncludesPendingExpensesAndPlannedRenovations(t *testing.T) {
	result := Calculate(CalculationInput{
		AcquisitionPurchasePrice: floatPointer(100000),
		AuctionValue:             floatPointer(125000),
		Expenses:                 []float64{1000, 500},
		Renovations: []RenovationCost{
			{ActualAmount: 2000, PlannedAmount: 20000, Status: "PLANEJADA"},
			{ActualAmount: 8000, PlannedAmount: 12000, Status: "CONCLUIDA"},
		},
		Sale: &SaleValues{SaleAmount: 150000, Brokerage: 7500, Taxes: 2500},
	})

	if result.PurchaseCost != 100000 || result.Expenses != 1500 ||
		result.Renovations != 10000 || result.PendingExpenses != 20000 ||
		result.CostTotal != 111500 || result.PlannedCostTotal != 131500 ||
		result.Sale != 150000 || result.SaleCosts != 10000 ||
		result.NetProfit != 28500 {
		t.Fatalf("unexpected financial summary: %+v", result)
	}
	if math.Abs(result.ROI-(28500.0/111500.0*100)) > 1e-12 {
		t.Fatalf("financial ROI should remain unrounded: %.12f", result.ROI)
	}
}

func TestCalculateFinancialFallsBackToAuctionAndHandlesZeroCost(t *testing.T) {
	t.Run("auction fallback without acquisition", func(t *testing.T) {
		result := Calculate(CalculationInput{AuctionValue: floatPointer(80000)})
		if result.PurchaseCost != 80000 || result.CostTotal != 80000 ||
			result.NetProfit != -80000 || result.ROI != -100 {
			t.Fatalf("unexpected auction fallback summary: %+v", result)
		}
	})

	t.Run("zero costs and sale", func(t *testing.T) {
		result := Calculate(CalculationInput{Sale: &SaleValues{SaleAmount: 0}})
		if result.CostTotal != 0 || result.NetProfit != 0 || result.ROI != 0 {
			t.Fatalf("zero invested capital must produce zero ROI: %+v", result)
		}
	})
}

func TestCalculateScenarioRoundsBrokerageAndROILikeNestJS(t *testing.T) {
	percentage := "5.5555"
	tax := "2.00"
	otherCosts := "1.00"
	result, err := CalculateScenario(ScenarioCalculationInput{
		SalePrice:        "100.05",
		CostTotal:        90,
		BrokeragePercent: &percentage,
		Taxes:            &tax,
		OtherSaleCosts:   &otherCosts,
	})
	if err != nil {
		t.Fatalf("calculate scenario: %v", err)
	}
	if result.BrokerageAmount != "5.56" || result.NetProfit != "1.49" ||
		result.ROI != "1.6556" {
		t.Fatalf("unexpected scenario calculations: %+v", result)
	}
}

func TestCalculateScenarioExplicitBrokerageAndZeroCapital(t *testing.T) {
	brokerage := "12.34"
	result, err := CalculateScenario(ScenarioCalculationInput{
		SalePrice:       "100",
		CostTotal:       0,
		BrokerageAmount: &brokerage,
	})
	if err != nil {
		t.Fatalf("calculate zero-capital scenario: %v", err)
	}
	if result.BrokerageAmount != "12.34" || result.NetProfit != "87.66" ||
		result.ROI != "0" {
		t.Fatalf("unexpected zero-capital scenario calculations: %+v", result)
	}
}

func floatPointer(value float64) *float64 {
	return &value
}
