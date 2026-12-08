package financial

import (
	"fmt"
	"math/big"
	"strconv"
	"strings"
)

type CalculationInput struct {
	AcquisitionPurchasePrice *float64
	AuctionValue             *float64
	Expenses                 []float64
	Renovations              []RenovationCost
	Sale                     *SaleValues
}

type RenovationCost struct {
	ActualAmount  float64
	PlannedAmount float64
	Status        string
}

type SaleValues struct {
	SaleAmount float64
	Brokerage  float64
	Taxes      float64
}

type Summary struct {
	PurchaseCost     float64 `json:"purchaseCost"`
	Expenses         float64 `json:"expenses"`
	Renovations      float64 `json:"renovations"`
	PendingExpenses  float64 `json:"pendingExpenses"`
	CostTotal        float64 `json:"costTotal"`
	PlannedCostTotal float64 `json:"plannedCostTotal"`
	Sale             float64 `json:"sale"`
	SaleCosts        float64 `json:"saleCosts"`
	NetProfit        float64 `json:"netProfit"`
	ROI              float64 `json:"roi"`
}

func Calculate(input CalculationInput) Summary {
	result := Summary{}
	if input.AcquisitionPurchasePrice != nil {
		result.PurchaseCost = *input.AcquisitionPurchasePrice
	} else if input.AuctionValue != nil {
		result.PurchaseCost = *input.AuctionValue
	}

	for _, expense := range input.Expenses {
		result.Expenses += expense
	}
	for _, renovation := range input.Renovations {
		result.Renovations += renovation.ActualAmount
		if renovation.Status == "PLANEJADA" {
			result.PendingExpenses += renovation.PlannedAmount
		}
	}

	result.CostTotal = result.PurchaseCost + result.Expenses + result.Renovations
	result.PlannedCostTotal = result.CostTotal + result.PendingExpenses
	if input.Sale != nil {
		result.Sale = input.Sale.SaleAmount
		result.SaleCosts = input.Sale.Brokerage + input.Sale.Taxes
	}
	result.NetProfit = result.Sale - result.CostTotal - result.SaleCosts
	if result.CostTotal > 0 {
		result.ROI = result.NetProfit / result.CostTotal * 100
	}
	return result
}

type ScenarioCalculationInput struct {
	SalePrice        string
	CostTotal        float64
	BrokeragePercent *string
	BrokerageAmount  *string
	Taxes            *string
	OtherSaleCosts   *string
}

type ScenarioCalculation struct {
	BrokerageAmount string
	NetProfit       string
	ROI             string
}

func CalculateScenario(input ScenarioCalculationInput) (ScenarioCalculation, error) {
	salePrice, err := parseDecimal(input.SalePrice)
	if err != nil {
		return ScenarioCalculation{}, fmt.Errorf("parse scenario sale price: %w", err)
	}
	costTotal, err := parseDecimal(strconv.FormatFloat(input.CostTotal, 'f', -1, 64))
	if err != nil {
		return ScenarioCalculation{}, fmt.Errorf("parse property cost total: %w", err)
	}

	brokerage := new(big.Rat)
	if input.BrokerageAmount != nil {
		brokerage, err = parseDecimal(*input.BrokerageAmount)
	} else if input.BrokeragePercent != nil {
		percentage, parseErr := parseDecimal(*input.BrokeragePercent)
		if parseErr != nil {
			return ScenarioCalculation{}, fmt.Errorf("parse brokerage percent: %w", parseErr)
		}
		brokerage.Mul(salePrice, percentage)
		brokerage.Quo(brokerage, big.NewRat(100, 1))
		brokerage = roundDecimal(brokerage, 2)
	}
	if err != nil {
		return ScenarioCalculation{}, fmt.Errorf("parse explicit brokerage amount: %w", err)
	}

	taxes, err := optionalDecimal(input.Taxes)
	if err != nil {
		return ScenarioCalculation{}, fmt.Errorf("parse scenario taxes: %w", err)
	}
	otherCosts, err := optionalDecimal(input.OtherSaleCosts)
	if err != nil {
		return ScenarioCalculation{}, fmt.Errorf("parse other scenario sale costs: %w", err)
	}

	netProfit := new(big.Rat).Sub(salePrice, costTotal)
	netProfit.Sub(netProfit, brokerage)
	netProfit.Sub(netProfit, taxes)
	netProfit.Sub(netProfit, otherCosts)

	roi := new(big.Rat)
	if costTotal.Sign() > 0 {
		roi.Quo(netProfit, costTotal)
		roi.Mul(roi, big.NewRat(100, 1))
		roi = roundDecimal(roi, 4)
	}

	return ScenarioCalculation{
		BrokerageAmount: formatDecimal(roundDecimal(brokerage, 2), 2),
		NetProfit:       formatDecimal(roundDecimal(netProfit, 2), 2),
		ROI:             formatDecimal(roi, 4),
	}, nil
}

func optionalDecimal(value *string) (*big.Rat, error) {
	if value == nil {
		return new(big.Rat), nil
	}
	return parseDecimal(*value)
}

func parseDecimal(value string) (*big.Rat, error) {
	number, ok := new(big.Rat).SetString(value)
	if !ok {
		return nil, fmt.Errorf("invalid decimal value %q", value)
	}
	return number, nil
}

func roundDecimal(value *big.Rat, scale int) *big.Rat {
	factor := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(scale)), nil)
	numerator := new(big.Int).Mul(value.Num(), factor)
	denominator := value.Denom()
	quotient, remainder := new(big.Int), new(big.Int)
	quotient.QuoRem(numerator, denominator, remainder)
	if new(big.Int).Lsh(new(big.Int).Abs(remainder), 1).Cmp(denominator) >= 0 {
		if numerator.Sign() < 0 {
			quotient.Sub(quotient, big.NewInt(1))
		} else {
			quotient.Add(quotient, big.NewInt(1))
		}
	}
	return new(big.Rat).SetFrac(quotient, factor)
}

func formatDecimal(value *big.Rat, scale int) string {
	factor := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(scale)), nil)
	scaled := new(big.Int).Quo(new(big.Int).Mul(value.Num(), factor), value.Denom())
	negative := scaled.Sign() < 0
	digits := new(big.Int).Abs(scaled).String()
	for len(digits) <= scale {
		digits = "0" + digits
	}

	formatted := digits
	if scale > 0 {
		formatted = digits[:len(digits)-scale] + "." + digits[len(digits)-scale:]
		formatted = strings.TrimRight(strings.TrimRight(formatted, "0"), ".")
	}
	if formatted == "" {
		formatted = "0"
	}
	if negative && formatted != "0" {
		return "-" + formatted
	}
	return formatted
}
