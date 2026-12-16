package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"controle-facil/backend-go/internal/financial"
	"controle-facil/backend-go/internal/model"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrScenarioNotFound = errors.New("scenario not found")

type ScenarioStore interface {
	ListForProperty(context.Context, string) ([]json.RawMessage, error)
	Create(context.Context, string, model.ScenarioInput) (json.RawMessage, error)
	Update(context.Context, string, model.ScenarioInput) (json.RawMessage, error)
	Remove(context.Context, string) (json.RawMessage, error)
}

type ScenarioRepository struct {
	pool      *pgxpool.Pool
	financial FinancialStore
}

func NewScenarioRepository(pool *pgxpool.Pool, financialStore FinancialStore) *ScenarioRepository {
	return &ScenarioRepository{pool: pool, financial: financialStore}
}

func (r *ScenarioRepository) ListForProperty(ctx context.Context, propertyID string) ([]json.RawMessage, error) {
	var exists bool
	if err := r.pool.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM properties WHERE id = $1)", propertyID).Scan(&exists); err != nil {
		return nil, fmt.Errorf("check scenario property: %w", err)
	}
	if !exists {
		return nil, ErrPropertyNotFound
	}

	rows, err := r.pool.Query(ctx, `
		SELECT to_jsonb(scenario)
		FROM sale_scenarios scenario
		WHERE scenario.property_id = $1
		ORDER BY scenario.created_at ASC
	`, propertyID)
	if err != nil {
		return nil, fmt.Errorf("list property sale scenarios: %w", err)
	}
	defer rows.Close()

	scenarios := make([]json.RawMessage, 0)
	for rows.Next() {
		var raw []byte
		if err := rows.Scan(&raw); err != nil {
			return nil, fmt.Errorf("scan sale scenario: %w", err)
		}
		normalized, err := normalizeDatabaseJSON(raw)
		if err != nil {
			return nil, fmt.Errorf("encode sale scenario: %w", err)
		}
		scenarios = append(scenarios, normalized)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate property sale scenarios: %w", err)
	}
	return scenarios, nil
}

func (r *ScenarioRepository) Create(ctx context.Context, propertyID string, input model.ScenarioInput) (json.RawMessage, error) {
	financialResult, err := r.financial.ForProperty(ctx, propertyID)
	if err != nil {
		return nil, err
	}
	calculationInput := scenarioCalculationInput(input, financialResult.CostTotal)
	calculation, err := financial.CalculateScenario(calculationInput)
	if err != nil {
		return nil, fmt.Errorf("calculate sale scenario: %w", err)
	}

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin sale scenario creation: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if input.Status.Set && !input.Status.Null && input.Status.Value == "SELECTED" {
		if _, err := tx.Exec(ctx, `
			UPDATE sale_scenarios SET status = 'ACTIVE', updated_at = now()
			WHERE property_id = $1 AND status = 'SELECTED'
		`, propertyID); err != nil {
			return nil, fmt.Errorf("demote previously selected sale scenarios: %w", err)
		}
	}

	columns := []string{"id", "property_id", "name", "projected_sale_price", "projected_brokerage", "projected_taxes", "other_sale_costs", "net_profit", "roi", "updated_at"}
	args := []any{
		uuid.NewString(), propertyID, input.Name.Value, input.SalePrice.Value,
		calculation.BrokerageAmount, optionalDecimalOrZero(input.Taxes),
		optionalDecimalOrZero(input.OtherSaleCosts), calculation.NetProfit, calculation.ROI,
	}
	values := []string{"$1", "$2", "$3", "$4::numeric", "$5::numeric", "$6::numeric", "$7::numeric", "$8::numeric", "$9::numeric", "now()"}
	if input.BrokeragePercent.Set {
		columns = append(columns, "brokerage_percent")
		args = append(args, optionalDecimalValue(input.BrokeragePercent))
		values = append(values, fmt.Sprintf("$%d::numeric", len(args)))
	}
	if input.Status.Set {
		columns = append(columns, "status")
		args = append(args, optionalValue(input.Status))
		values = append(values, fmt.Sprintf("$%d::\"SaleScenarioStatus\"", len(args)))
	}
	if input.Notes.Set {
		columns = append(columns, "notes")
		args = append(args, optionalValue(input.Notes))
		values = append(values, fmt.Sprintf("$%d::text", len(args)))
	}

	var raw []byte
	query := fmt.Sprintf(
		"INSERT INTO sale_scenarios (%s) VALUES (%s) RETURNING to_jsonb(sale_scenarios)",
		strings.Join(columns, ", "), strings.Join(values, ", "),
	)
	if err := tx.QueryRow(ctx, query, args...).Scan(&raw); err != nil {
		return nil, fmt.Errorf("create sale scenario: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit sale scenario creation: %w", err)
	}
	normalized, err := normalizeDatabaseJSON(raw)
	if err != nil {
		return nil, fmt.Errorf("encode created sale scenario: %w", err)
	}
	return normalized, nil
}

func (r *ScenarioRepository) Update(ctx context.Context, id string, input model.ScenarioInput) (json.RawMessage, error) {
	var current currentScenario
	err := r.pool.QueryRow(ctx, `
		SELECT property_id, name, projected_sale_price::text,
			COALESCE(brokerage_percent::text, ''),
			projected_brokerage::text, projected_taxes::text,
			other_sale_costs::text
		FROM sale_scenarios WHERE id = $1
	`, id).Scan(
		&current.propertyID, &current.name, &current.salePrice,
		&current.brokeragePercent, &current.brokerageAmount,
		&current.taxes, &current.otherSaleCosts,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrScenarioNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("load sale scenario: %w", err)
	}

	financialResult, err := r.financial.ForProperty(ctx, current.propertyID)
	if err != nil {
		return nil, err
	}
	calculationInput := updateScenarioCalculationInput(current, input, financialResult.CostTotal)
	calculation, err := financial.CalculateScenario(calculationInput)
	if err != nil {
		return nil, fmt.Errorf("calculate updated sale scenario: %w", err)
	}

	assignments := []string{
		"projected_sale_price = $2::numeric",
		"projected_brokerage = $3::numeric",
		"projected_taxes = $4::numeric",
		"other_sale_costs = $5::numeric",
		"net_profit = $6::numeric",
		"roi = $7::numeric",
		"updated_at = now()",
	}
	args := []any{
		id, calculationInput.SalePrice, calculation.BrokerageAmount,
		optionalStringOrZero(calculationInput.Taxes),
		optionalStringOrZero(calculationInput.OtherSaleCosts),
		calculation.NetProfit, calculation.ROI,
	}
	addField := func(column, cast string, field model.Optional[string]) {
		if !field.Set {
			return
		}
		args = append(args, optionalValue(field))
		placeholder := fmt.Sprintf("$%d", len(args))
		if cast != "" {
			placeholder += "::" + cast
		}
		assignments = append(assignments, column+" = "+placeholder)
	}
	if input.BrokeragePercent.Set {
		args = append(args, optionalDecimalValue(input.BrokeragePercent))
		assignments = append(assignments, fmt.Sprintf("brokerage_percent = $%d::numeric", len(args)))
	}
	addField("name", "text", input.Name)
	addField("status", `"SaleScenarioStatus"`, input.Status)
	addField("notes", "text", input.Notes)

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin sale scenario update: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if input.Status.Set && !input.Status.Null && input.Status.Value == "SELECTED" {
		if _, err := tx.Exec(ctx, `
			UPDATE sale_scenarios SET status = 'ACTIVE', updated_at = now()
			WHERE property_id = $1 AND id <> $2 AND status = 'SELECTED'
		`, current.propertyID, id); err != nil {
			return nil, fmt.Errorf("demote other selected sale scenarios: %w", err)
		}
	}

	var raw []byte
	if err := tx.QueryRow(ctx, `
		UPDATE sale_scenarios SET `+strings.Join(assignments, ", ")+`
		WHERE id = $1
		RETURNING to_jsonb(sale_scenarios)
	`, args...).Scan(&raw); err != nil {
		return nil, fmt.Errorf("update sale scenario: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit sale scenario update: %w", err)
	}
	normalized, err := normalizeDatabaseJSON(raw)
	if err != nil {
		return nil, fmt.Errorf("encode updated sale scenario: %w", err)
	}
	return normalized, nil
}

func (r *ScenarioRepository) Remove(ctx context.Context, id string) (json.RawMessage, error) {
	var raw []byte
	err := r.pool.QueryRow(ctx, `
		DELETE FROM sale_scenarios WHERE id = $1
		RETURNING to_jsonb(sale_scenarios)
	`, id).Scan(&raw)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrScenarioNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("delete sale scenario: %w", err)
	}
	normalized, err := normalizeDatabaseJSON(raw)
	if err != nil {
		return nil, fmt.Errorf("encode deleted sale scenario: %w", err)
	}
	return normalized, nil
}

type currentScenario struct {
	propertyID       string
	name             string
	salePrice        string
	brokeragePercent string
	brokerageAmount  string
	taxes            string
	otherSaleCosts   string
}

func scenarioCalculationInput(input model.ScenarioInput, costTotal float64) financial.ScenarioCalculationInput {
	percentage := decimalPointer(input.BrokeragePercent)
	brokerage := decimalPointer(input.BrokerageAmount)
	taxes := decimalPointer(input.Taxes)
	otherCosts := decimalPointer(input.OtherSaleCosts)
	return financial.ScenarioCalculationInput{
		SalePrice:        input.SalePrice.Value,
		CostTotal:        costTotal,
		BrokeragePercent: percentage,
		BrokerageAmount:  brokerage,
		Taxes:            taxes,
		OtherSaleCosts:   otherCosts,
	}
}

func updateScenarioCalculationInput(current currentScenario, input model.ScenarioInput, costTotal float64) financial.ScenarioCalculationInput {
	salePrice := current.salePrice
	if input.SalePrice.Set && !input.SalePrice.Null {
		salePrice = input.SalePrice.Value
	}

	percentageValue := current.brokeragePercent
	if input.BrokeragePercent.Set && !input.BrokeragePercent.Null {
		percentageValue = input.BrokeragePercent.Value
	}
	percentage := stringPointer(percentageValue)

	var brokerage *string
	if input.BrokerageAmount.Set && !input.BrokerageAmount.Null {
		brokerage = stringPointer(input.BrokerageAmount.Value)
	} else if !input.BrokeragePercent.Set {
		brokerage = stringPointer(current.brokerageAmount)
	}

	taxes := current.taxes
	if input.Taxes.Set && !input.Taxes.Null {
		taxes = input.Taxes.Value
	}
	otherCosts := current.otherSaleCosts
	if input.OtherSaleCosts.Set && !input.OtherSaleCosts.Null {
		otherCosts = input.OtherSaleCosts.Value
	}

	return financial.ScenarioCalculationInput{
		SalePrice:        salePrice,
		CostTotal:        costTotal,
		BrokeragePercent: percentage,
		BrokerageAmount:  brokerage,
		Taxes:            stringPointer(taxes),
		OtherSaleCosts:   stringPointer(otherCosts),
	}
}

func decimalPointer(value model.DecimalInput) *string {
	if !value.Set || value.Null {
		return nil
	}
	return stringPointer(value.Value)
}

func optionalDecimalOrZero(value model.DecimalInput) any {
	if !value.Set || value.Null {
		return "0"
	}
	return value.Value
}

func optionalStringOrZero(value *string) string {
	if value == nil {
		return "0"
	}
	return *value
}
