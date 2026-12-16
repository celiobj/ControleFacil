package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"controle-facil/backend-go/internal/model"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type EventStore interface {
	ListForProperty(context.Context, string) (json.RawMessage, error)
	Create(context.Context, string, string, model.EventInput) (json.RawMessage, error)
}

type EventRepository struct {
	pool *pgxpool.Pool
}

func NewEventRepository(pool *pgxpool.Pool) *EventRepository {
	return &EventRepository{pool: pool}
}

func (r *EventRepository) ListForProperty(ctx context.Context, propertyID string) (json.RawMessage, error) {
	var exists bool
	if err := r.pool.QueryRow(ctx, `
		SELECT EXISTS (SELECT 1 FROM properties WHERE id = $1)
	`, propertyID).Scan(&exists); err != nil {
		return nil, fmt.Errorf("check event property: %w", err)
	}
	if !exists {
		return nil, ErrPropertyNotFound
	}

	var result []byte
	if err := r.pool.QueryRow(ctx, `
		SELECT COALESCE(
			jsonb_agg(
				to_jsonb(e) || jsonb_build_object(
					'user',
					CASE WHEN u.id IS NULL THEN NULL
						ELSE jsonb_build_object('id', u.id, 'name', u.name)
					END
				)
				ORDER BY e.occurred_at DESC, e.created_at DESC
			),
			'[]'::jsonb
		)
		FROM property_events e
		LEFT JOIN users u ON u.id = e.user_id
		WHERE e.property_id = $1
	`, propertyID).Scan(&result); err != nil {
		return nil, fmt.Errorf("list property events: %w", err)
	}
	return normalizeDatabaseJSON(result)
}

func (r *EventRepository) Create(ctx context.Context, propertyID, userID string, input model.EventInput) (json.RawMessage, error) {
	id := uuid.NewString()
	var occurredAt any
	includeOccurredAt := input.EventDate.Set
	if input.EventDate.Null {
		occurredAt = nil
	} else if includeOccurredAt {
		occurredAt = input.EventDate.Value
	}

	var result []byte
	var err error
	if includeOccurredAt {
		err = r.pool.QueryRow(ctx, `
			WITH inserted AS (
				INSERT INTO property_events (
					id, property_id, user_id, type, title, description, occurred_at
				)
				SELECT $1, p.id, NULLIF($3, ''), $4::"PropertyEventType",
					$5, $6, $7
				FROM properties p
				WHERE p.id = $2
				RETURNING *
			)
			SELECT to_jsonb(e) || jsonb_build_object(
				'user',
				CASE WHEN u.id IS NULL THEN NULL
					ELSE jsonb_build_object('id', u.id, 'name', u.name)
				END
			)
			FROM inserted e
			LEFT JOIN users u ON u.id = e.user_id
		`, id, propertyID, userID, input.Type.Value, input.Title.Value,
			optionalValue(input.Description), occurredAt).Scan(&result)
	} else {
		err = r.pool.QueryRow(ctx, `
			WITH inserted AS (
				INSERT INTO property_events (
					id, property_id, user_id, type, title, description
				)
				SELECT $1, p.id, NULLIF($3, ''), $4::"PropertyEventType",
					$5, $6
				FROM properties p
				WHERE p.id = $2
				RETURNING *
			)
			SELECT to_jsonb(e) || jsonb_build_object(
				'user',
				CASE WHEN u.id IS NULL THEN NULL
					ELSE jsonb_build_object('id', u.id, 'name', u.name)
				END
			)
			FROM inserted e
			LEFT JOIN users u ON u.id = e.user_id
		`, id, propertyID, userID, input.Type.Value, input.Title.Value,
			optionalValue(input.Description)).Scan(&result)
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrPropertyNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("create property event: %w", err)
	}
	return normalizeDatabaseJSON(result)
}
