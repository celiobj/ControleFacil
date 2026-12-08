package repository

import (
	"context"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"

	"controle-facil/backend-go/internal/financial"
	"controle-facil/backend-go/internal/model"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ReportStore interface {
	Summary(context.Context) (model.DashboardSummary, error)
	ExpenseGroups(context.Context) ([]model.ExpenseGroup, error)
}

type DashboardRepository struct {
	pool *pgxpool.Pool
}

func NewDashboardRepository(pool *pgxpool.Pool) *DashboardRepository {
	return &DashboardRepository{pool: pool}
}

var appraisalPattern = regexp.MustCompile(`(?i)Valor de avalia[çc][ãa]o:\s*R\$\s*([\d.]+(,\d+)?)`)

func (r *DashboardRepository) Summary(ctx context.Context) (model.DashboardSummary, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT property.id, property.code, property.title, property.status::text,
			property.notes, COALESCE(auction.auction_value, 0)::float8,
			COALESCE(auction.appraisal_value, 0)::float8,
			acquisition.purchase_price::float8,
			COALESCE(expense_totals.amount, 0)::float8,
			COALESCE(renovation_totals.actual_amount, 0)::float8,
			sale.id IS NOT NULL, COALESCE(sale.sale_amount, 0)::float8,
			COALESCE(sale.brokerage, 0)::float8, COALESCE(sale.taxes, 0)::float8,
			to_char(sale.sale_date, 'YYYY-MM-DD"T"HH24:MI:SS.MS"Z"')
		FROM properties property
		LEFT JOIN auctions auction ON auction.property_id = property.id
		LEFT JOIN acquisitions acquisition ON acquisition.property_id = property.id
		LEFT JOIN sales sale ON sale.property_id = property.id
		LEFT JOIN (
			SELECT property_id, SUM(amount) AS amount
			FROM expenses GROUP BY property_id
		) expense_totals ON expense_totals.property_id = property.id
		LEFT JOIN (
			SELECT property_id, SUM(actual_amount) AS actual_amount
			FROM renovations GROUP BY property_id
		) renovation_totals ON renovation_totals.property_id = property.id
		WHERE property.status <> 'CANCELADO'
	`)
	if err != nil {
		return model.DashboardSummary{}, fmt.Errorf("query dashboard properties: %w", err)
	}
	defer rows.Close()

	summary := model.DashboardSummary{
		ByStatus:   make(map[string]int),
		Operations: make([]model.DashboardOperation, 0),
	}
	var roiTotal float64
	var soldCount int
	for rows.Next() {
		var propertyID, code, title, status string
		var notes *string
		var auctionValue, appraisalValue, expenseTotal, actualRenovation float64
		var acquisitionPrice pgtype.Float8
		var hasSale bool
		var saleAmount, brokerage, taxes float64
		var saleDate *string
		if err := rows.Scan(
			&propertyID, &code, &title, &status, &notes, &auctionValue, &appraisalValue,
			&acquisitionPrice, &expenseTotal, &actualRenovation,
			&hasSale, &saleAmount, &brokerage, &taxes, &saleDate,
		); err != nil {
			return model.DashboardSummary{}, fmt.Errorf("scan dashboard property: %w", err)
		}

		input := financial.CalculationInput{
			AuctionValue: &auctionValue,
			Expenses:     []float64{expenseTotal},
			Renovations:  []financial.RenovationCost{{ActualAmount: actualRenovation}},
		}
		if acquisitionPrice.Valid {
			input.AcquisitionPurchasePrice = &acquisitionPrice.Float64
		}
		if hasSale {
			input.Sale = &financial.SaleValues{
				SaleAmount: saleAmount,
				Brokerage:  brokerage,
				Taxes:      taxes,
			}
		}
		finances := financial.Calculate(input)

		marketValue := appraisalFromNotes(notes)
		if marketValue == 0 {
			marketValue = appraisalValue
		}
		expensePercent := 0.0
		if auctionValue != 0 {
			expensePercent = math.Round(expenseTotal/auctionValue*100*100) / 100
		}
		simulationInvestment := auctionValue + auctionValue*expensePercent/100
		projectedProfit := 0.0
		if !hasSale {
			projectedProfit = marketValue*0.9 - simulationInvestment
		}

		operation := model.DashboardOperation{
			PropertyID:      propertyID,
			Code:            code,
			Title:           title,
			CostTotal:       finances.CostTotal,
			Sale:            finances.Sale,
			NetProfit:       finances.NetProfit,
			ROI:             finances.ROI,
			ProjectedProfit: projectedProfit,
			SaleDate:        saleDate,
		}
		summary.Operations = append(summary.Operations, operation)
		summary.TotalInvested += operation.CostTotal
		summary.ProjectedProfit += operation.ProjectedProfit
		summary.ByStatus[status]++
		if operation.Sale > 0 {
			summary.TotalSold += operation.Sale
			summary.AccumulatedProfit += operation.NetProfit
			roiTotal += operation.ROI
			soldCount++
		}
	}
	if err := rows.Err(); err != nil {
		return model.DashboardSummary{}, fmt.Errorf("iterate dashboard properties: %w", err)
	}
	summary.PropertyCount = len(summary.Operations)
	if soldCount > 0 {
		summary.AverageROI = roiTotal / float64(soldCount)
	}
	return summary, nil
}

func (r *DashboardRepository) ExpenseGroups(ctx context.Context) ([]model.ExpenseGroup, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT category::text, status::text, SUM(amount)::text, COUNT(id)
		FROM expenses
		GROUP BY category, status
	`)
	if err != nil {
		return nil, fmt.Errorf("query expense report groups: %w", err)
	}
	defer rows.Close()

	groups := make([]model.ExpenseGroup, 0)
	for rows.Next() {
		var group model.ExpenseGroup
		if err := rows.Scan(&group.Category, &group.Status, &group.Sum.Amount, &group.Count.ID); err != nil {
			return nil, fmt.Errorf("scan expense report group: %w", err)
		}
		group.Sum.Amount = normalizeDecimalText(group.Sum.Amount)
		groups = append(groups, group)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate expense report groups: %w", err)
	}
	return groups, nil
}

func normalizeDecimalText(value string) string {
	if !strings.Contains(value, ".") {
		return value
	}
	return strings.TrimRight(strings.TrimRight(value, "0"), ".")
}

func appraisalFromNotes(notes *string) float64 {
	if notes == nil {
		return 0
	}
	match := appraisalPattern.FindStringSubmatch(*notes)
	if len(match) < 2 {
		return 0
	}
	value := strings.ReplaceAll(match[1], ".", "")
	value = strings.Replace(value, ",", ".", 1)
	appraisal, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return 0
	}
	return appraisal
}
