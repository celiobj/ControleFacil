package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"controle-facil/backend-go/internal/model"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type SaleStore interface {
	List(context.Context) ([]json.RawMessage, error)
	Upsert(context.Context, model.SaleInput, string) (json.RawMessage, error)
}

type SaleRepository struct {
	pool *pgxpool.Pool
}

func NewSaleRepository(pool *pgxpool.Pool) *SaleRepository {
	return &SaleRepository{pool: pool}
}

func (r *SaleRepository) List(ctx context.Context) ([]json.RawMessage, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT to_jsonb(s), to_jsonb(p)
		FROM sales s
		JOIN properties p ON p.id = s.property_id
		ORDER BY s.sale_date DESC
	`)
	if err != nil {
		return nil, fmt.Errorf("list sales: %w", err)
	}
	defer rows.Close()

	sales := make([]json.RawMessage, 0)
	for rows.Next() {
		var sale, property []byte
		if err := rows.Scan(&sale, &property); err != nil {
			return nil, fmt.Errorf("scan sale: %w", err)
		}
		item, err := composeJSONWithRelations(sale, map[string][]byte{"property": property})
		if err != nil {
			return nil, fmt.Errorf("encode sale: %w", err)
		}
		sales = append(sales, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate sales: %w", err)
	}
	return sales, nil
}

func (r *SaleRepository) Upsert(ctx context.Context, input model.SaleInput, userID string) (json.RawMessage, error) {
	buyerName, err := resolveOperationPartner(ctx, r.pool, input.BuyerPartnerID, "COMPRADOR")
	if err != nil {
		return nil, err
	}
	if buyerName != "" && (!input.Buyer.Set || input.Buyer.Null) {
		input.Buyer = model.Optional[string]{Set: true, Value: buyerName}
	}
	saleDate := input.SaleDate
	if !saleDate.Set {
		saleDate = model.Optional[string]{Set: true, Null: true}
	}

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin sale upsert: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	columns := []string{"id", "property_id"}
	values := []string{"$1", "$2"}
	args := []any{uuid.NewString(), optionalValue(input.PropertyID)}
	assignments := make([]string, 0, 7)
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
		assignments = append(assignments, column+" = EXCLUDED."+column)
	}
	addDecimal := func(column string, field model.DecimalInput) {
		if !field.Set {
			return
		}
		args = append(args, optionalDecimalValue(field))
		columns = append(columns, column)
		values = append(values, fmt.Sprintf("$%d::numeric", len(args)))
		assignments = append(assignments, column+" = EXCLUDED."+column)
	}
	addField("buyer_partner_id", "text", input.BuyerPartnerID)
	addField("buyer", "text", input.Buyer)
	addDecimal("sale_amount", input.SaleAmount)
	addField("sale_date", "timestamp", saleDate)
	addDecimal("brokerage", input.Brokerage)
	addDecimal("taxes", input.Taxes)
	addField("notes", "text", input.Notes)

	query := fmt.Sprintf(`
		INSERT INTO sales (%s)
		VALUES (%s)
		ON CONFLICT (property_id) DO UPDATE SET %s
		RETURNING to_jsonb(sales)
	`, strings.Join(columns, ", "), strings.Join(values, ", "), strings.Join(assignments, ", "))
	var saleRaw []byte
	if err := tx.QueryRow(ctx, query, args...).Scan(&saleRaw); err != nil {
		return nil, fmt.Errorf("upsert sale: %w", err)
	}

	var currentStatus string
	if err := tx.QueryRow(ctx, `
		SELECT status FROM properties WHERE id = $1 FOR UPDATE
	`, optionalValue(input.PropertyID)).Scan(&currentStatus); err != nil {
		return nil, fmt.Errorf("load sale property status: %w", err)
	}
	if _, err := tx.Exec(ctx, `
		UPDATE properties SET status = 'VENDIDO', updated_at = now()
		WHERE id = $1
	`, optionalValue(input.PropertyID)); err != nil {
		return nil, fmt.Errorf("mark property as sold: %w", err)
	}
	if currentStatus != "VENDIDO" {
		if err := insertPropertyStatusHistory(ctx, tx, input.PropertyID.Value, &currentStatus, "VENDIDO"); err != nil {
			return nil, err
		}
	}
	if err := insertSaleEvent(ctx, tx, input.PropertyID.Value, userID, saleDate.Value); err != nil {
		return nil, err
	}
	normalized, err := normalizeDatabaseJSON(saleRaw)
	if err != nil {
		return nil, fmt.Errorf("encode upserted sale: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit sale upsert: %w", err)
	}
	return normalized, nil
}

func insertSaleEvent(ctx context.Context, tx pgx.Tx, propertyID, userID, saleDate string) error {
	var actor any
	if userID != "" {
		actor = userID
	}
	_, err := tx.Exec(ctx, `
		INSERT INTO property_events (
			id, property_id, user_id, type, title, occurred_at
		) VALUES ($1, $2, $3, 'VENDA', 'Venda registrada', $4::timestamp)
	`, uuid.NewString(), propertyID, actor, saleDate)
	if err != nil {
		return fmt.Errorf("insert sale event: %w", err)
	}
	return nil
}
