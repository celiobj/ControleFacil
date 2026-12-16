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

var ErrPossessionNotFound = errors.New("possession not found")

const occupiedPossessionAlert = "Imóvel ocupado. Avaliar procedimento com advogado especializado."

type PossessionStore interface {
	FindForProperty(context.Context, string) (json.RawMessage, error)
	CreateForProperty(context.Context, string, model.PossessionInput) (json.RawMessage, error)
	Update(context.Context, string, model.PossessionInput) (json.RawMessage, error)
}

type PossessionRepository struct {
	pool *pgxpool.Pool
}

func NewPossessionRepository(pool *pgxpool.Pool) *PossessionRepository {
	return &PossessionRepository{pool: pool}
}

func (r *PossessionRepository) FindForProperty(ctx context.Context, propertyID string) (json.RawMessage, error) {
	if err := requireProperty(ctx, r.pool, propertyID); err != nil {
		return nil, err
	}
	var result []byte
	err := r.pool.QueryRow(ctx, `
		SELECT to_jsonb(p) FROM property_possessions p WHERE p.property_id = $1
	`, propertyID).Scan(&result)
	if errors.Is(err, pgx.ErrNoRows) {
		return json.RawMessage("null"), nil
	}
	if err != nil {
		return nil, fmt.Errorf("load property possession: %w", err)
	}
	normalized, err := normalizeDatabaseJSON(result)
	if err != nil {
		return nil, err
	}
	return withOccupationAlert(normalized)
}

func (r *PossessionRepository) CreateForProperty(ctx context.Context, propertyID string, input model.PossessionInput) (json.RawMessage, error) {
	if err := requireProperty(ctx, r.pool, propertyID); err != nil {
		return nil, err
	}
	columns := []string{"id", "property_id", "updated_at"}
	values := []string{"$1", "$2", "now()"}
	updates := []string{"updated_at = now()"}
	args := []any{uuid.NewString(), propertyID}
	add := func(column, cast string, value any) {
		args = append(args, value)
		placeholder := fmt.Sprintf("$%d%s", len(args), cast)
		columns = append(columns, column)
		values = append(values, placeholder)
		updates = append(updates, fmt.Sprintf("%s = EXCLUDED.%s", column, column))
	}
	if input.Status.Set {
		add("status", `::"PossessionStatus"`, optionalValue(input.Status))
	}
	if input.OccupationStatus.Set {
		add("occupation_status", `::"OccupationStatus"`, optionalValue(input.OccupationStatus))
	}
	if input.PossessionDate.Set {
		add("possession_date", "", optionalValue(input.PossessionDate))
	}
	if input.KeyReceivedDate.Set {
		add("key_received_date", "", optionalValue(input.KeyReceivedDate))
	}
	if input.InspectionDate.Set {
		add("inspection_date", "", optionalValue(input.InspectionDate))
	}
	if input.Notes.Set {
		add("notes", "", optionalValue(input.Notes))
	}

	query := fmt.Sprintf(`
		INSERT INTO property_possessions (%s)
		VALUES (%s)
		ON CONFLICT (property_id) DO UPDATE SET %s
		RETURNING to_jsonb(property_possessions)
	`, strings.Join(columns, ", "), strings.Join(values, ", "), strings.Join(updates, ", "))
	var result []byte
	if err := r.pool.QueryRow(ctx, query, args...).Scan(&result); err != nil {
		return nil, fmt.Errorf("upsert property possession: %w", err)
	}
	normalized, err := normalizeDatabaseJSON(result)
	if err != nil {
		return nil, err
	}
	return withOccupationAlert(normalized)
}

func (r *PossessionRepository) Update(ctx context.Context, id string, input model.PossessionInput) (json.RawMessage, error) {
	assignments := make([]string, 0, 7)
	args := []any{id}
	add := func(column, cast string, value any) {
		args = append(args, value)
		assignments = append(assignments, fmt.Sprintf("%s = $%d%s", column, len(args), cast))
	}
	if input.Status.Set {
		add("status", `::"PossessionStatus"`, optionalValue(input.Status))
	}
	if input.OccupationStatus.Set {
		add("occupation_status", `::"OccupationStatus"`, optionalValue(input.OccupationStatus))
	}
	if input.PossessionDate.Set {
		add("possession_date", "", optionalValue(input.PossessionDate))
	}
	if input.KeyReceivedDate.Set {
		add("key_received_date", "", optionalValue(input.KeyReceivedDate))
	}
	if input.InspectionDate.Set {
		add("inspection_date", "", optionalValue(input.InspectionDate))
	}
	if input.Notes.Set {
		add("notes", "", optionalValue(input.Notes))
	}
	assignments = append(assignments, "updated_at = now()")
	var result []byte
	err := r.pool.QueryRow(ctx, `
		UPDATE property_possessions
		SET `+strings.Join(assignments, ", ")+`
		WHERE id = $1
		RETURNING to_jsonb(property_possessions)
	`, args...).Scan(&result)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrPossessionNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("update property possession: %w", err)
	}
	normalized, err := normalizeDatabaseJSON(result)
	if err != nil {
		return nil, err
	}
	return withOccupationAlert(normalized)
}

func withOccupationAlert(raw json.RawMessage) (json.RawMessage, error) {
	var possession map[string]json.RawMessage
	if err := json.Unmarshal(raw, &possession); err != nil {
		return nil, fmt.Errorf("decode possession response: %w", err)
	}
	alert := json.RawMessage("null")
	if string(possession["occupationStatus"]) == `"OCCUPIED"` {
		value, err := json.Marshal(occupiedPossessionAlert)
		if err != nil {
			return nil, fmt.Errorf("encode possession alert: %w", err)
		}
		alert = value
	}
	possession["alert"] = alert
	result, err := json.Marshal(possession)
	if err != nil {
		return nil, fmt.Errorf("encode possession response: %w", err)
	}
	return result, nil
}
