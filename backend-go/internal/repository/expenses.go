package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"controle-facil/backend-go/internal/model"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrInvalidOperationPartner = errors.New("invalid partner for operation")

type ExpenseStore interface {
	List(context.Context, string) ([]json.RawMessage, error)
	Create(context.Context, model.ExpenseInput) (json.RawMessage, error)
	UpdateStatus(context.Context, string, string) (json.RawMessage, error)
	Remove(context.Context, string) (json.RawMessage, error)
}

type ExpenseRepository struct {
	pool *pgxpool.Pool
}

func NewExpenseRepository(pool *pgxpool.Pool) *ExpenseRepository {
	return &ExpenseRepository{pool: pool}
}

func (r *ExpenseRepository) List(ctx context.Context, propertyID string) ([]json.RawMessage, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT to_jsonb(e), jsonb_build_object('code', p.code, 'title', p.title)
		FROM expenses e
		JOIN properties p ON p.id = e.property_id
		WHERE ($1 = '' OR e.property_id = $1)
		ORDER BY e.date DESC
	`, propertyID)
	if err != nil {
		return nil, fmt.Errorf("list expenses: %w", err)
	}
	defer rows.Close()

	expenses := make([]json.RawMessage, 0)
	for rows.Next() {
		var expense, property []byte
		if err := rows.Scan(&expense, &property); err != nil {
			return nil, fmt.Errorf("scan expense: %w", err)
		}
		item, err := composeJSONWithRelations(expense, map[string][]byte{"property": property})
		if err != nil {
			return nil, fmt.Errorf("encode expense: %w", err)
		}
		expenses = append(expenses, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate expenses: %w", err)
	}
	return expenses, nil
}

func (r *ExpenseRepository) Create(ctx context.Context, input model.ExpenseInput) (json.RawMessage, error) {
	contractor, err := resolveOperationPartner(ctx, r.pool, input.ContractorPartnerID, "EMPREITEIRA")
	if err != nil {
		return nil, err
	}
	if contractor != "" && (!input.Contractor.Set || input.Contractor.Null) {
		input.Contractor = model.Optional[string]{Set: true, Value: contractor}
	}

	status := input.Status
	if !status.Set || status.Null {
		status = model.Optional[string]{Set: true, Value: "PENDENTE"}
	}
	var raw []byte
	err = r.pool.QueryRow(ctx, `
		INSERT INTO expenses (
			id, property_id, category, status, financial_category, renovation_id,
			contractor_partner_id, description, amount, date, receipt_path,
			contractor, notes
		) VALUES (
			$1, $2, $3::"ExpenseCategory", $4::"ExpenseStatus",
			$5::"FinancialCostCategory", $6, $7, $8, $9::numeric,
			$10::timestamp, $11, $12, $13
		)
		RETURNING to_jsonb(expenses)
	`, uuid.NewString(), optionalValue(input.PropertyID), optionalValue(input.Category),
		optionalValue(status), optionalValue(input.FinancialCategory), optionalValue(input.RenovationID),
		optionalValue(input.ContractorPartnerID), optionalValue(input.Description),
		optionalDecimalValue(input.Amount), optionalValue(input.Date), optionalValue(input.ReceiptPath),
		optionalValue(input.Contractor), optionalValue(input.Notes)).Scan(&raw)
	if err != nil {
		return nil, fmt.Errorf("create expense: %w", err)
	}
	normalized, err := normalizeDatabaseJSON(raw)
	if err != nil {
		return nil, fmt.Errorf("encode created expense: %w", err)
	}
	return normalized, nil
}

func (r *ExpenseRepository) UpdateStatus(ctx context.Context, id, status string) (json.RawMessage, error) {
	var raw []byte
	err := r.pool.QueryRow(ctx, `
		UPDATE expenses SET status = $2::"ExpenseStatus"
		WHERE id = $1
		RETURNING to_jsonb(expenses)
	`, id, status).Scan(&raw)
	if err != nil {
		return nil, fmt.Errorf("update expense status: %w", err)
	}
	normalized, err := normalizeDatabaseJSON(raw)
	if err != nil {
		return nil, fmt.Errorf("encode updated expense: %w", err)
	}
	return normalized, nil
}

func (r *ExpenseRepository) Remove(ctx context.Context, id string) (json.RawMessage, error) {
	var raw []byte
	err := r.pool.QueryRow(ctx, `
		DELETE FROM expenses WHERE id = $1 RETURNING to_jsonb(expenses)
	`, id).Scan(&raw)
	if err != nil {
		return nil, fmt.Errorf("delete expense: %w", err)
	}
	normalized, err := normalizeDatabaseJSON(raw)
	if err != nil {
		return nil, fmt.Errorf("encode deleted expense: %w", err)
	}
	return normalized, nil
}

type RenovationStore interface {
	List(context.Context, string) ([]json.RawMessage, error)
	Create(context.Context, model.RenovationInput) (json.RawMessage, error)
}

type RenovationRepository struct {
	pool *pgxpool.Pool
}

func NewRenovationRepository(pool *pgxpool.Pool) *RenovationRepository {
	return &RenovationRepository{pool: pool}
}

func (r *RenovationRepository) List(ctx context.Context, propertyID string) ([]json.RawMessage, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT to_jsonb(r)
		FROM renovations r
		WHERE ($1 = '' OR r.property_id = $1)
		ORDER BY r.start_date DESC
	`, propertyID)
	if err != nil {
		return nil, fmt.Errorf("list renovations: %w", err)
	}
	defer rows.Close()

	renovations := make([]json.RawMessage, 0)
	for rows.Next() {
		var raw []byte
		if err := rows.Scan(&raw); err != nil {
			return nil, fmt.Errorf("scan renovation: %w", err)
		}
		normalized, err := normalizeDatabaseJSON(raw)
		if err != nil {
			return nil, fmt.Errorf("encode renovation: %w", err)
		}
		renovations = append(renovations, normalized)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate renovations: %w", err)
	}
	return renovations, nil
}

func (r *RenovationRepository) Create(ctx context.Context, input model.RenovationInput) (json.RawMessage, error) {
	supplier, err := resolveOperationPartner(ctx, r.pool, input.SupplierPartnerID, "EMPREITEIRA")
	if err != nil {
		return nil, err
	}
	if supplier != "" && (!input.Supplier.Set || input.Supplier.Null) {
		input.Supplier = model.Optional[string]{Set: true, Value: supplier}
	}

	columns := []string{"id", "property_id", "description"}
	values := []string{"$1", "$2", "$3"}
	args := []any{uuid.NewString(), optionalValue(input.PropertyID), optionalValue(input.Description)}
	addField := func(column, cast string, field model.Optional[string]) {
		if !field.Set {
			return
		}
		args = append(args, optionalValue(field))
		placeholder := fmt.Sprintf("$%d", len(args))
		if cast != "" {
			placeholder += "::" + cast
		}
		columns = append(columns, column)
		values = append(values, placeholder)
	}
	addDecimal := func(column string, field model.DecimalInput) {
		if !field.Set {
			return
		}
		args = append(args, optionalDecimalValue(field))
		columns = append(columns, column)
		values = append(values, fmt.Sprintf("$%d::numeric", len(args)))
	}
	addField("supplier", "text", input.Supplier)
	addDecimal("planned_amount", input.PlannedAmount)
	addDecimal("contracted_amount", input.ContractedAmount)
	addDecimal("actual_amount", input.ActualAmount)
	addField("supplier_partner_id", "text", input.SupplierPartnerID)
	addField("start_date", "timestamp", input.StartDate)
	addField("end_date", "timestamp", input.EndDate)
	addField("status", `"RenovationStatus"`, input.Status)

	query := fmt.Sprintf(
		"INSERT INTO renovations (%s) VALUES (%s) RETURNING to_jsonb(renovations)",
		strings.Join(columns, ", "), strings.Join(values, ", "),
	)
	var raw []byte
	if err := r.pool.QueryRow(ctx, query, args...).Scan(&raw); err != nil {
		return nil, fmt.Errorf("create renovation: %w", err)
	}
	normalized, err := normalizeDatabaseJSON(raw)
	if err != nil {
		return nil, fmt.Errorf("encode created renovation: %w", err)
	}
	return normalized, nil
}

func resolveOperationPartner(ctx context.Context, pool *pgxpool.Pool, partnerID model.Optional[string], expectedType string) (string, error) {
	if !partnerID.Set || partnerID.Null || partnerID.Value == "" {
		return "", nil
	}
	var name, partnerType string
	err := pool.QueryRow(ctx, `
		SELECT name, type FROM partners WHERE id = $1
	`, partnerID.Value).Scan(&name, &partnerType)
	if errors.Is(err, pgx.ErrNoRows) || err == nil && partnerType != expectedType {
		return "", ErrInvalidOperationPartner
	}
	if err != nil {
		return "", fmt.Errorf("load operation partner: %w", err)
	}
	return name, nil
}
