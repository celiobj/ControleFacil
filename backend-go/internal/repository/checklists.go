package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"

	"controle-facil/backend-go/internal/model"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrChecklistItemNotFound = errors.New("checklist item not found")
	ErrActiveUserNotFound    = errors.New("active user not found")
)

type ChecklistStore interface {
	Ensure(context.Context, string) (json.RawMessage, error)
	FindForProperty(context.Context, string) (json.RawMessage, error)
	AddItem(context.Context, string, model.ChecklistItemCreateInput) (json.RawMessage, error)
	UpdateItem(context.Context, string, model.ChecklistItemUpdateInput) (json.RawMessage, error)
}

type ChecklistRepository struct {
	pool *pgxpool.Pool
}

func NewChecklistRepository(pool *pgxpool.Pool) *ChecklistRepository {
	return &ChecklistRepository{pool: pool}
}

func (r *ChecklistRepository) FindForProperty(ctx context.Context, propertyID string) (json.RawMessage, error) {
	if err := requireProperty(ctx, r.pool, propertyID); err != nil {
		return nil, err
	}
	raw, err := checklistJSON(ctx, r.pool, propertyID)
	if errors.Is(err, pgx.ErrNoRows) {
		return json.RawMessage("null"), nil
	}
	if err != nil {
		return nil, err
	}
	return withChecklistProgress(raw)
}

func (r *ChecklistRepository) Ensure(ctx context.Context, propertyID string) (json.RawMessage, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin checklist ensure: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if err := requireProperty(ctx, tx, propertyID); err != nil {
		return nil, err
	}
	if err := ensureDefaultChecklist(ctx, tx, propertyID); err != nil {
		return nil, err
	}
	raw, err := checklistJSON(ctx, tx, propertyID)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit checklist ensure: %w", err)
	}
	return withChecklistProgress(raw)
}

func (r *ChecklistRepository) AddItem(ctx context.Context, propertyID string, input model.ChecklistItemCreateInput) (json.RawMessage, error) {
	if _, err := r.Ensure(ctx, propertyID); err != nil {
		return nil, err
	}
	if input.ResponsibleUserID.Set && !input.ResponsibleUserID.Null {
		if err := requireActiveUser(ctx, r.pool, input.ResponsibleUserID.Value); err != nil {
			return nil, err
		}
	}

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin checklist item creation: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var checklistID string
	if err := tx.QueryRow(ctx, `
		SELECT id FROM property_checklists WHERE property_id = $1
	`, propertyID).Scan(&checklistID); err != nil {
		return nil, fmt.Errorf("load property checklist: %w", err)
	}
	var result []byte
	err = tx.QueryRow(ctx, `
		INSERT INTO checklist_items (
			id, checklist_id, phase, stage, task, category, title, responsible,
			responsible_user_id, due_date, notes, sort_order
		)
		SELECT $1, c.id, $3, $4, $5, $4, $5, $6, $7, $8, $9,
			COALESCE((SELECT MAX(i.sort_order) + 1
				FROM checklist_items i WHERE i.checklist_id = c.id), 0)
		FROM property_checklists c
		WHERE c.id = $2
		RETURNING to_jsonb(checklist_items)
	`, uuid.NewString(), checklistID, input.Phase.Value, input.Stage.Value,
		input.Task.Value, optionalValue(input.Responsible),
		optionalValue(input.ResponsibleUserID), optionalValue(input.DueDate),
		optionalValue(input.Notes)).Scan(&result)
	if err != nil {
		return nil, fmt.Errorf("create checklist item: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit checklist item creation: %w", err)
	}
	return normalizeDatabaseJSON(result)
}

func (r *ChecklistRepository) UpdateItem(ctx context.Context, itemID string, input model.ChecklistItemUpdateInput) (json.RawMessage, error) {
	if input.ResponsibleUserID.Set && !input.ResponsibleUserID.Null {
		if err := requireActiveUser(ctx, r.pool, input.ResponsibleUserID.Value); err != nil {
			return nil, err
		}
	}

	assignments := make([]string, 0, 7)
	args := []any{itemID}
	add := func(column, cast string, value any) {
		args = append(args, value)
		assignments = append(assignments, fmt.Sprintf("%s = $%d%s", column, len(args), cast))
	}
	if input.Status.Set {
		add("status", `::"ChecklistItemStatus"`, optionalValue(input.Status))
		args = append(args, optionalValue(input.Status))
		assignments = append(assignments, fmt.Sprintf(
			"completed_at = CASE WHEN $%d::\"ChecklistItemStatus\" = 'CONCLUIDO' THEN now() ELSE NULL END",
			len(args),
		))
	}
	if input.Responsible.Set {
		add("responsible", "", optionalValue(input.Responsible))
	}
	if input.ResponsibleUserID.Set {
		add("responsible_user_id", "", optionalValue(input.ResponsibleUserID))
	}
	if input.DueDate.Set && !input.DueDate.Null {
		add("due_date", "", input.DueDate.Value)
	}
	if input.Notes.Set {
		add("notes", "", optionalValue(input.Notes))
	}
	if len(assignments) == 0 {
		var existing []byte
		if err := r.pool.QueryRow(ctx, `
			SELECT to_jsonb(i) FROM checklist_items i WHERE i.id = $1
		`, itemID).Scan(&existing); errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrChecklistItemNotFound
		} else if err != nil {
			return nil, fmt.Errorf("load checklist item: %w", err)
		}
		return normalizeDatabaseJSON(existing)
	}

	var result []byte
	err := r.pool.QueryRow(ctx, `
		UPDATE checklist_items
		SET `+strings.Join(assignments, ", ")+`
		WHERE id = $1
		RETURNING to_jsonb(checklist_items)
	`, args...).Scan(&result)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrChecklistItemNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("update checklist item: %w", err)
	}
	return normalizeDatabaseJSON(result)
}

func checklistJSON(ctx context.Context, queryer propertyRowQuerier, propertyID string) (json.RawMessage, error) {
	var raw []byte
	err := queryer.QueryRow(ctx, `
		SELECT to_jsonb(c) || jsonb_build_object(
			'items',
			COALESCE((
				SELECT jsonb_agg(
					to_jsonb(i) || jsonb_build_object(
						'responsibleUser',
						CASE WHEN u.id IS NULL THEN NULL
							ELSE jsonb_build_object('id', u.id, 'name', u.name)
						END
					)
					ORDER BY i.sort_order
				)
				FROM checklist_items i
				LEFT JOIN users u ON u.id = i.responsible_user_id
				WHERE i.checklist_id = c.id
			), '[]'::jsonb)
		)
		FROM property_checklists c
		WHERE c.property_id = $1
	`, propertyID).Scan(&raw)
	if err != nil {
		return nil, fmt.Errorf("load property checklist: %w", err)
	}
	return normalizeDatabaseJSON(raw)
}

func withChecklistProgress(raw json.RawMessage) (json.RawMessage, error) {
	var checklist struct {
		Items []struct {
			Status string `json:"status"`
		} `json:"items"`
	}
	if err := json.Unmarshal(raw, &checklist); err != nil {
		return nil, fmt.Errorf("decode checklist progress: %w", err)
	}
	completed := 0
	applicable := 0
	for _, item := range checklist.Items {
		if item.Status == "NAO_APLICAVEL" {
			continue
		}
		applicable++
		if item.Status == "CONCLUIDO" {
			completed++
		}
	}
	percentage := 100
	if applicable > 0 {
		percentage = int(math.Round(float64(completed) / float64(applicable) * 100))
	}
	var object map[string]json.RawMessage
	if err := json.Unmarshal(raw, &object); err != nil {
		return nil, fmt.Errorf("decode checklist response: %w", err)
	}
	progress, err := json.Marshal(map[string]int{
		"total": len(checklist.Items), "completed": completed, "percentage": percentage,
	})
	if err != nil {
		return nil, fmt.Errorf("encode checklist progress: %w", err)
	}
	object["progress"] = progress
	result, err := json.Marshal(object)
	if err != nil {
		return nil, fmt.Errorf("encode checklist response: %w", err)
	}
	return result, nil
}

func requireProperty(ctx context.Context, queryer propertyRowQuerier, propertyID string) error {
	var exists bool
	if err := queryer.QueryRow(ctx, `
		SELECT EXISTS (SELECT 1 FROM properties WHERE id = $1)
	`, propertyID).Scan(&exists); err != nil {
		return fmt.Errorf("check property existence: %w", err)
	}
	if !exists {
		return ErrPropertyNotFound
	}
	return nil
}

func requireActiveUser(ctx context.Context, queryer propertyRowQuerier, userID string) error {
	var exists bool
	if err := queryer.QueryRow(ctx, `
		SELECT EXISTS (SELECT 1 FROM users WHERE id = $1 AND active = true)
	`, userID).Scan(&exists); err != nil {
		return fmt.Errorf("check active user: %w", err)
	}
	if !exists {
		return ErrActiveUserNotFound
	}
	return nil
}
