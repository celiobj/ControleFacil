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

var ErrPartnerNotFound = errors.New("partner not found")

type PartnerStore interface {
	List(context.Context, model.PartnerFilters) ([]json.RawMessage, error)
	Create(context.Context, model.PartnerInput) (json.RawMessage, error)
	Update(context.Context, string, model.PartnerInput) (json.RawMessage, error)
	Remove(context.Context, string) (json.RawMessage, error)
}

type PartnerRepository struct {
	pool *pgxpool.Pool
}

func NewPartnerRepository(pool *pgxpool.Pool) *PartnerRepository {
	return &PartnerRepository{pool: pool}
}

func (r *PartnerRepository) List(ctx context.Context, filters model.PartnerFilters) ([]json.RawMessage, error) {
	where := []string{"TRUE"}
	args := make([]any, 0, 5)
	addFilter := func(clause string, value any) string {
		args = append(args, value)
		return fmt.Sprintf(clause, len(args))
	}
	if filters.TypeProvided || filters.Type != "" {
		where = append(where, addFilter(`p.type = $%d::"PartnerType"`, filters.Type))
	}
	search := strings.TrimSpace(filters.Search)
	if search != "" {
		placeholder := addFilter("p.name ILIKE $%d", "%"+search+"%")
		companyPlaceholder := addFilter("p.company ILIKE $%d", "%"+search+"%")
		documentPlaceholder := addFilter("p.document ILIKE $%d", "%"+search+"%")
		emailPlaceholder := addFilter("p.email ILIKE $%d", "%"+search+"%")
		where = append(where, "("+placeholder+" OR "+companyPlaceholder+" OR "+documentPlaceholder+" OR "+emailPlaceholder+")")
	}
	rows, err := r.pool.Query(ctx, `
		SELECT to_jsonb(p)
		FROM partners p
		WHERE `+strings.Join(where, " AND ")+`
		ORDER BY p.created_at DESC
	`, args...)
	if err != nil {
		return nil, fmt.Errorf("list partners: %w", err)
	}
	defer rows.Close()

	partners := make([]json.RawMessage, 0)
	for rows.Next() {
		var raw []byte
		if err := rows.Scan(&raw); err != nil {
			return nil, fmt.Errorf("scan partner: %w", err)
		}
		normalized, err := normalizeDatabaseJSON(raw)
		if err != nil {
			return nil, fmt.Errorf("encode partner: %w", err)
		}
		partners = append(partners, normalized)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate partners: %w", err)
	}
	return partners, nil
}

func (r *PartnerRepository) Create(ctx context.Context, input model.PartnerInput) (json.RawMessage, error) {
	id := uuid.NewString()
	columns := []string{"id", "type", "name", "updated_at"}
	values := []string{"$1", "$2::\"PartnerType\"", "$3", "now()"}
	args := []any{id, optionalValue(input.Type), optionalValue(input.Name)}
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
	addField("document", "text", input.Document.Set, optionalValue(input.Document))
	addField("email", "text", input.Email.Set, optionalValue(input.Email))
	addField("phone", "text", input.Phone.Set, optionalValue(input.Phone))
	addField("company", "text", input.Company.Set, optionalValue(input.Company))
	addField("notes", "text", input.Notes.Set, optionalValue(input.Notes))

	query := fmt.Sprintf(
		"INSERT INTO partners (%s) VALUES (%s) RETURNING to_jsonb(partners)",
		strings.Join(columns, ", "), strings.Join(values, ", "),
	)
	var raw []byte
	if err := r.pool.QueryRow(ctx, query, args...).Scan(&raw); err != nil {
		return nil, fmt.Errorf("create partner: %w", err)
	}
	normalized, err := normalizeDatabaseJSON(raw)
	if err != nil {
		return nil, fmt.Errorf("encode created partner: %w", err)
	}
	return normalized, nil
}

func (r *PartnerRepository) Update(ctx context.Context, id string, input model.PartnerInput) (json.RawMessage, error) {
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
	addField("type", `"PartnerType"`, input.Type.Set, optionalValue(input.Type))
	addField("name", "text", input.Name.Set, optionalValue(input.Name))
	addField("document", "text", input.Document.Set, optionalValue(input.Document))
	addField("email", "text", input.Email.Set, optionalValue(input.Email))
	addField("phone", "text", input.Phone.Set, optionalValue(input.Phone))
	addField("company", "text", input.Company.Set, optionalValue(input.Company))
	addField("notes", "text", input.Notes.Set, optionalValue(input.Notes))

	var raw []byte
	err := r.pool.QueryRow(ctx, `
		UPDATE partners SET `+strings.Join(assignments, ", ")+`
		WHERE id = $1 RETURNING to_jsonb(partners)
	`, args...).Scan(&raw)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrPartnerNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("update partner: %w", err)
	}
	normalized, err := normalizeDatabaseJSON(raw)
	if err != nil {
		return nil, fmt.Errorf("encode updated partner: %w", err)
	}
	return normalized, nil
}

func (r *PartnerRepository) Remove(ctx context.Context, id string) (json.RawMessage, error) {
	var raw []byte
	err := r.pool.QueryRow(ctx, `
		DELETE FROM partners WHERE id = $1 RETURNING to_jsonb(partners)
	`, id).Scan(&raw)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrPartnerNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("delete partner: %w", err)
	}
	normalized, err := normalizeDatabaseJSON(raw)
	if err != nil {
		return nil, fmt.Errorf("encode deleted partner: %w", err)
	}
	return normalized, nil
}
