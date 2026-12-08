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

var ErrInvalidAuctionPartner = errors.New("invalid partner for auction")

type AuctionStore interface {
	List(context.Context) ([]json.RawMessage, error)
	Upsert(context.Context, model.AuctionInput, string) (json.RawMessage, error)
}

type AuctionRepository struct {
	pool *pgxpool.Pool
}

func NewAuctionRepository(pool *pgxpool.Pool) *AuctionRepository {
	return &AuctionRepository{pool: pool}
}

func (r *AuctionRepository) List(ctx context.Context) ([]json.RawMessage, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT to_jsonb(a), to_jsonb(p)
		FROM auctions a
		JOIN properties p ON p.id = a.property_id
		ORDER BY a.auction_date DESC
	`)
	if err != nil {
		return nil, fmt.Errorf("list auctions: %w", err)
	}
	defer rows.Close()

	auctions := make([]json.RawMessage, 0)
	for rows.Next() {
		var auction, property []byte
		if err := rows.Scan(&auction, &property); err != nil {
			return nil, fmt.Errorf("scan auction: %w", err)
		}
		item, err := composeJSONWithRelations(auction, map[string][]byte{"property": property})
		if err != nil {
			return nil, fmt.Errorf("encode auction: %w", err)
		}
		auctions = append(auctions, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate auctions: %w", err)
	}
	return auctions, nil
}

func (r *AuctionRepository) Upsert(ctx context.Context, input model.AuctionInput, userID string) (json.RawMessage, error) {
	auctioneer, err := r.resolveAuctionPartner(ctx, input.AuctioneerPartnerID, "LEILOEIRO")
	if err != nil {
		return nil, err
	}
	broker, err := r.resolveAuctionPartner(ctx, input.BrokerPartnerID, "CORRETOR")
	if err != nil {
		return nil, err
	}
	if auctioneer != "" && (!input.Auctioneer.Set || input.Auctioneer.Null) {
		input.Auctioneer = model.Optional[string]{Set: true, Value: auctioneer}
	}
	if broker != "" && (!input.Broker.Set || input.Broker.Null) {
		input.Broker = model.Optional[string]{Set: true, Value: broker}
	}
	if input.Auctioneer.Null && auctioneer == "" {
		input.Auctioneer.Set = false
	}
	if input.Broker.Null && broker == "" {
		input.Broker.Set = false
	}

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin auction upsert: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	columns := []string{"id", "property_id"}
	values := []string{"$1", "$2"}
	args := []any{uuid.NewString(), optionalValue(input.PropertyID)}
	assignments := make([]string, 0, 12)
	addField := func(column, cast string, field model.Optional[string], value any) {
		if !field.Set {
			return
		}
		args = append(args, value)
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
	addField("auctioneer_partner_id", "text", input.AuctioneerPartnerID, optionalValue(input.AuctioneerPartnerID))
	addField("broker_partner_id", "text", input.BrokerPartnerID, optionalValue(input.BrokerPartnerID))
	addField("auctioneer", "text", input.Auctioneer, optionalValue(input.Auctioneer))
	addField("broker", "text", input.Broker, optionalValue(input.Broker))
	addField("portal", "text", input.Portal, optionalValue(input.Portal))
	addField("process_number", "text", input.ProcessNumber, optionalValue(input.ProcessNumber))
	addDecimal("appraisal_value", input.AppraisalValue)
	addDecimal("minimum_value", input.MinimumValue)
	addDecimal("auction_value", input.AuctionValue)
	addField("auction_date", "timestamp", input.AuctionDate, optionalValue(input.AuctionDate))
	addField("acquisition_date", "timestamp", input.AcquisitionDate, optionalValue(input.AcquisitionDate))
	addField("notes", "text", input.Notes, optionalValue(input.Notes))
	if len(assignments) == 0 {
		assignments = append(assignments, "id = auctions.id")
	}

	var auctionRaw []byte
	query := fmt.Sprintf(`
		INSERT INTO auctions (%s)
		VALUES (%s)
		ON CONFLICT (property_id) DO UPDATE SET %s
		RETURNING to_jsonb(auctions)
	`, strings.Join(columns, ", "), strings.Join(values, ", "), strings.Join(assignments, ", "))
	if err := tx.QueryRow(ctx, query, args...).Scan(&auctionRaw); err != nil {
		return nil, fmt.Errorf("upsert auction: %w", err)
	}

	var currentStatus string
	if err := tx.QueryRow(ctx, `
		SELECT status FROM properties WHERE id = $1 FOR UPDATE
	`, optionalValue(input.PropertyID)).Scan(&currentStatus); err != nil {
		return nil, fmt.Errorf("load auction property status: %w", err)
	}
	if _, err := tx.Exec(ctx, `
		UPDATE properties SET status = 'ARREMATADO', updated_at = now()
		WHERE id = $1
	`, optionalValue(input.PropertyID)); err != nil {
		return nil, fmt.Errorf("mark property as acquired: %w", err)
	}
	if currentStatus != "ARREMATADO" {
		if err := insertPropertyStatusHistory(ctx, tx, input.PropertyID.Value, &currentStatus, "ARREMATADO"); err != nil {
			return nil, err
		}
	}
	if err := insertAuctionEvent(ctx, tx, input.PropertyID.Value, userID, input.AuctionDate.Value); err != nil {
		return nil, err
	}
	normalized, err := normalizeDatabaseJSON(auctionRaw)
	if err != nil {
		return nil, fmt.Errorf("encode upserted auction: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit auction upsert: %w", err)
	}
	return normalized, nil
}

func (r *AuctionRepository) resolveAuctionPartner(ctx context.Context, partnerID model.Optional[string], expectedType string) (string, error) {
	if !partnerID.Set || partnerID.Null || partnerID.Value == "" {
		return "", nil
	}
	var name, partnerType string
	err := r.pool.QueryRow(ctx, `
		SELECT name, type FROM partners WHERE id = $1
	`, partnerID.Value).Scan(&name, &partnerType)
	if errors.Is(err, pgx.ErrNoRows) || err == nil && partnerType != expectedType {
		return "", ErrInvalidAuctionPartner
	}
	if err != nil {
		return "", fmt.Errorf("load auction partner: %w", err)
	}
	return name, nil
}

func insertAuctionEvent(ctx context.Context, tx pgx.Tx, propertyID, userID, auctionDate string) error {
	var actor any
	if userID != "" {
		actor = userID
	}
	_, err := tx.Exec(ctx, `
		INSERT INTO property_events (
			id, property_id, user_id, type, title, occurred_at
		) VALUES ($1, $2, $3, 'ARREMATACAO', 'Arrematação registrada', $4::timestamp)
	`, uuid.NewString(), propertyID, actor, auctionDate)
	if err != nil {
		return fmt.Errorf("insert auction event: %w", err)
	}
	return nil
}
