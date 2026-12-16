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

var ErrAcquisitionNotFound = errors.New("acquisition not found")

type AcquisitionStore interface {
	List(context.Context, string) ([]json.RawMessage, error)
	Find(context.Context, string) (json.RawMessage, error)
	Create(context.Context, model.AcquisitionInput) (json.RawMessage, error)
	Update(context.Context, string, model.AcquisitionInput) (json.RawMessage, error)
}

type AcquisitionRepository struct {
	pool *pgxpool.Pool
}

func NewAcquisitionRepository(pool *pgxpool.Pool) *AcquisitionRepository {
	return &AcquisitionRepository{pool: pool}
}

func (r *AcquisitionRepository) List(ctx context.Context, propertyID string) ([]json.RawMessage, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT to_jsonb(a), to_jsonb(p),
			COALESCE(to_jsonb(auction), 'null'::jsonb)
		FROM acquisitions a
		JOIN properties p ON p.id = a.property_id
		LEFT JOIN auctions auction ON auction.property_id = p.id
		WHERE ($1 = '' OR a.property_id = $1)
		ORDER BY a.created_at DESC
	`, propertyID)
	if err != nil {
		return nil, fmt.Errorf("list acquisitions: %w", err)
	}
	defer rows.Close()

	acquisitions := make([]json.RawMessage, 0)
	for rows.Next() {
		var acquisition, property, auction []byte
		if err := rows.Scan(&acquisition, &property, &auction); err != nil {
			return nil, fmt.Errorf("scan acquisition: %w", err)
		}
		item, err := composeAcquisitionJSON(acquisition, property, auction)
		if err != nil {
			return nil, fmt.Errorf("encode acquisition: %w", err)
		}
		acquisitions = append(acquisitions, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate acquisitions: %w", err)
	}
	return acquisitions, nil
}

func (r *AcquisitionRepository) Find(ctx context.Context, id string) (json.RawMessage, error) {
	item, err := acquisitionJSONByID(ctx, r.pool, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrAcquisitionNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find acquisition: %w", err)
	}
	return item, nil
}

func (r *AcquisitionRepository) Create(ctx context.Context, input model.AcquisitionInput) (json.RawMessage, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin acquisition creation: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	columns := []string{"id", "property_id", "updated_at"}
	values := []string{"$1", "$2", "now()"}
	args := []any{uuid.NewString(), optionalValue(input.PropertyID)}
	addField := func(column, cast string, set bool, value any) {
		if !set {
			return
		}
		args = append(args, value)
		placeholder := fmt.Sprintf("$%d", len(args))
		if cast != "" {
			placeholder += "::" + cast
		}
		columns = append(columns, column)
		values = append(values, placeholder)
	}
	addField("purchase_price", "numeric", input.PurchasePrice.Set, optionalDecimalValue(input.PurchasePrice))
	addField("purchase_date", "timestamp", input.PurchaseDate.Set, optionalValue(input.PurchaseDate))
	addField("auctioneer_commission", "numeric", input.AuctioneerCommission.Set, optionalDecimalValue(input.AuctioneerCommission))
	addField("own_resources_amount", "numeric", input.OwnResourcesAmount.Set, optionalDecimalValue(input.OwnResourcesAmount))
	addField("fgts_amount", "numeric", input.FGTSAmount.Set, optionalDecimalValue(input.FGTSAmount))
	addField("financing_amount", "numeric", input.FinancingAmount.Set, optionalDecimalValue(input.FinancingAmount))
	addField("other_resources_amount", "numeric", input.OtherResourcesAmount.Set, optionalDecimalValue(input.OtherResourcesAmount))
	addField("acquisition_date", "timestamp", input.AcquisitionDate.Set, optionalValue(input.AcquisitionDate))
	addField("payment_date", "timestamp", input.PaymentDate.Set, optionalValue(input.PaymentDate))
	addField("payment_method", `"AcquisitionPaymentMethod"`, input.PaymentMethod.Set, optionalValue(input.PaymentMethod))
	addField("status", `"AcquisitionStatus"`, input.Status.Set, optionalValue(input.Status))
	addField("source", `"AcquisitionSource"`, input.Source.Set, optionalValue(input.Source))
	addField("notes", "text", input.Notes.Set, optionalValue(input.Notes))

	query := fmt.Sprintf(
		"INSERT INTO acquisitions (%s) VALUES (%s)",
		strings.Join(columns, ", "), strings.Join(values, ", "),
	)
	if _, err := tx.Exec(ctx, query, args...); err != nil {
		return nil, fmt.Errorf("create acquisition: %w", err)
	}
	var id string
	if err := tx.QueryRow(ctx, "SELECT id FROM acquisitions WHERE id = $1", args[0]).Scan(&id); err != nil {
		return nil, fmt.Errorf("load created acquisition ID: %w", err)
	}
	item, err := acquisitionJSONByID(ctx, tx, id)
	if err != nil {
		return nil, fmt.Errorf("load created acquisition: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit acquisition creation: %w", err)
	}
	return item, nil
}

func (r *AcquisitionRepository) Update(ctx context.Context, id string, input model.AcquisitionInput) (json.RawMessage, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin acquisition update: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	assignments := []string{"updated_at = now()"}
	args := []any{id}
	addField := func(column, cast string, set bool, value any) {
		if !set {
			return
		}
		args = append(args, value)
		placeholder := fmt.Sprintf("$%d", len(args))
		if cast != "" {
			placeholder += "::" + cast
		}
		assignments = append(assignments, column+" = "+placeholder)
	}
	addField("property_id", "text", input.PropertyID.Set, optionalValue(input.PropertyID))
	addField("purchase_price", "numeric", input.PurchasePrice.Set, optionalDecimalValue(input.PurchasePrice))
	addField("purchase_date", "timestamp", input.PurchaseDate.Set, optionalValue(input.PurchaseDate))
	addField("auctioneer_commission", "numeric", input.AuctioneerCommission.Set, optionalDecimalValue(input.AuctioneerCommission))
	addField("own_resources_amount", "numeric", input.OwnResourcesAmount.Set, optionalDecimalValue(input.OwnResourcesAmount))
	addField("fgts_amount", "numeric", input.FGTSAmount.Set, optionalDecimalValue(input.FGTSAmount))
	addField("financing_amount", "numeric", input.FinancingAmount.Set, optionalDecimalValue(input.FinancingAmount))
	addField("other_resources_amount", "numeric", input.OtherResourcesAmount.Set, optionalDecimalValue(input.OtherResourcesAmount))
	addField("acquisition_date", "timestamp", input.AcquisitionDate.Set, optionalValue(input.AcquisitionDate))
	addField("payment_date", "timestamp", input.PaymentDate.Set, optionalValue(input.PaymentDate))
	addField("payment_method", `"AcquisitionPaymentMethod"`, input.PaymentMethod.Set, optionalValue(input.PaymentMethod))
	addField("status", `"AcquisitionStatus"`, input.Status.Set, optionalValue(input.Status))
	addField("source", `"AcquisitionSource"`, input.Source.Set, optionalValue(input.Source))
	addField("notes", "text", input.Notes.Set, optionalValue(input.Notes))

	var updatedID string
	err = tx.QueryRow(ctx, `
		UPDATE acquisitions SET `+strings.Join(assignments, ", ")+`
		WHERE id = $1 RETURNING id
	`, args...).Scan(&updatedID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrAcquisitionNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("update acquisition: %w", err)
	}
	item, err := acquisitionJSONByID(ctx, tx, updatedID)
	if err != nil {
		return nil, fmt.Errorf("load updated acquisition: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit acquisition update: %w", err)
	}
	return item, nil
}

type acquisitionRowQuerier interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}

func acquisitionJSONByID(ctx context.Context, queryer acquisitionRowQuerier, id string) (json.RawMessage, error) {
	var acquisition, property, auction []byte
	err := queryer.QueryRow(ctx, `
		SELECT to_jsonb(a), to_jsonb(p),
			COALESCE(to_jsonb(auction), 'null'::jsonb)
		FROM acquisitions a
		JOIN properties p ON p.id = a.property_id
		LEFT JOIN auctions auction ON auction.property_id = p.id
		WHERE a.id = $1
	`, id).Scan(&acquisition, &property, &auction)
	if err != nil {
		return nil, err
	}
	return composeAcquisitionJSON(acquisition, property, auction)
}

func composeAcquisitionJSON(acquisition, property, auction []byte) (json.RawMessage, error) {
	propertyWithAuction, err := composeJSONWithRelations(property, map[string][]byte{"auction": auction})
	if err != nil {
		return nil, err
	}
	return composeJSONWithRelations(acquisition, map[string][]byte{"property": propertyWithAuction})
}
