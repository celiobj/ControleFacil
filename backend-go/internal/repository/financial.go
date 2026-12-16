package repository

import (
	"context"
	"errors"
	"fmt"

	"controle-facil/backend-go/internal/financial"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type FinancialStore interface {
	ForProperty(context.Context, string) (financial.Summary, error)
}

type FinancialRepository struct {
	pool *pgxpool.Pool
}

func NewFinancialRepository(pool *pgxpool.Pool) *FinancialRepository {
	return &FinancialRepository{pool: pool}
}

func (r *FinancialRepository) ForProperty(ctx context.Context, propertyID string) (financial.Summary, error) {
	var acquisitionPrice, auctionValue pgtype.Float8
	var saleAmount, brokerage, taxes pgtype.Float8
	err := r.pool.QueryRow(ctx, `
		SELECT acquisition.purchase_price::float8, auction.auction_value::float8,
			sale.sale_amount::float8, sale.brokerage::float8, sale.taxes::float8
		FROM properties property
		LEFT JOIN acquisitions acquisition ON acquisition.property_id = property.id
		LEFT JOIN auctions auction ON auction.property_id = property.id
		LEFT JOIN sales sale ON sale.property_id = property.id
		WHERE property.id = $1
	`, propertyID).Scan(&acquisitionPrice, &auctionValue, &saleAmount, &brokerage, &taxes)
	if errors.Is(err, pgx.ErrNoRows) {
		return financial.Summary{}, ErrPropertyNotFound
	}
	if err != nil {
		return financial.Summary{}, fmt.Errorf("load property financial records: %w", err)
	}

	input := financial.CalculationInput{}
	if acquisitionPrice.Valid {
		input.AcquisitionPurchasePrice = &acquisitionPrice.Float64
	}
	if auctionValue.Valid {
		input.AuctionValue = &auctionValue.Float64
	}
	if saleAmount.Valid {
		input.Sale = &financial.SaleValues{
			SaleAmount: saleAmount.Float64,
			Brokerage:  brokerage.Float64,
			Taxes:      taxes.Float64,
		}
	}

	expenseRows, err := r.pool.Query(ctx, `
		SELECT amount::float8 FROM expenses WHERE property_id = $1
	`, propertyID)
	if err != nil {
		return financial.Summary{}, fmt.Errorf("load property expenses for financial summary: %w", err)
	}
	for expenseRows.Next() {
		var amount float64
		if err := expenseRows.Scan(&amount); err != nil {
			expenseRows.Close()
			return financial.Summary{}, fmt.Errorf("scan property expense amount: %w", err)
		}
		input.Expenses = append(input.Expenses, amount)
	}
	if err := expenseRows.Err(); err != nil {
		expenseRows.Close()
		return financial.Summary{}, fmt.Errorf("iterate property expenses: %w", err)
	}
	expenseRows.Close()

	renovationRows, err := r.pool.Query(ctx, `
		SELECT COALESCE(actual_amount, 0)::float8,
			COALESCE(planned_amount, 0)::float8, status::text
		FROM renovations WHERE property_id = $1
	`, propertyID)
	if err != nil {
		return financial.Summary{}, fmt.Errorf("load property renovations for financial summary: %w", err)
	}
	for renovationRows.Next() {
		var renovation financial.RenovationCost
		if err := renovationRows.Scan(&renovation.ActualAmount, &renovation.PlannedAmount, &renovation.Status); err != nil {
			renovationRows.Close()
			return financial.Summary{}, fmt.Errorf("scan property renovation amounts: %w", err)
		}
		input.Renovations = append(input.Renovations, renovation)
	}
	if err := renovationRows.Err(); err != nil {
		renovationRows.Close()
		return financial.Summary{}, fmt.Errorf("iterate property renovations: %w", err)
	}
	renovationRows.Close()

	return financial.Calculate(input), nil
}
