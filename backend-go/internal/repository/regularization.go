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

var (
	ErrRegularizationNotFound     = errors.New("regularization not found")
	ErrRegularizationTaskNotFound = errors.New("regularization task not found")
)

type RegularizationStore interface {
	FindForProperty(context.Context, string) (json.RawMessage, error)
	CreateForProperty(context.Context, string, model.RegularizationInput) (json.RawMessage, error)
	Update(context.Context, string, model.RegularizationInput) (json.RawMessage, error)
	FindTasksForProperty(context.Context, string) (json.RawMessage, error)
	AddTask(context.Context, string, model.RegularizationTaskCreateInput) (json.RawMessage, error)
	UpdateTask(context.Context, string, model.RegularizationTaskUpdateInput) (json.RawMessage, error)
}

type RegularizationRepository struct {
	pool *pgxpool.Pool
}

func NewRegularizationRepository(pool *pgxpool.Pool) *RegularizationRepository {
	return &RegularizationRepository{pool: pool}
}

type defaultRegularizationTask struct {
	category string
	title    string
}

var defaultRegularizationTasks = []defaultRegularizationTask{
	{"CAIXA", "Receber documentação da CAIXA"},
	{"DOCUMENTACAO", "Conferir termo de arrematação"},
	{"DOCUMENTACAO", "Solicitar documentação necessária"},
	{"ITBI", "Emitir ou calcular ITBI"},
	{"ITBI", "Pagar ITBI"},
	{"CARTORIO", "Elaborar escritura quando aplicável"},
	{"CARTORIO", "Assinar escritura ou contrato"},
	{"CARTORIO", "Protocolar no Registro de Imóveis"},
	{"CARTORIO", "Acompanhar protocolo"},
	{"CARTORIO", "Obter matrícula atualizada"},
	{"JURIDICO", "Conferir titularidade"},
	{"PREFEITURA", "Atualizar cadastro municipal"},
	{"CONDOMINIO", "Atualizar cadastro do condomínio"},
	{"DOCUMENTACAO", "Arquivar documentação final"},
}

func (r *RegularizationRepository) FindForProperty(ctx context.Context, propertyID string) (json.RawMessage, error) {
	if err := requireProperty(ctx, r.pool, propertyID); err != nil {
		return nil, err
	}
	raw, err := regularizationJSONForProperty(ctx, r.pool, propertyID)
	if errors.Is(err, pgx.ErrNoRows) {
		return json.RawMessage("null"), nil
	}
	if err != nil {
		return nil, fmt.Errorf("load property regularization: %w", err)
	}
	return normalizeDatabaseJSON(raw)
}

func (r *RegularizationRepository) CreateForProperty(ctx context.Context, propertyID string, input model.RegularizationInput) (json.RawMessage, error) {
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
		add("status", `::"RegularizationStatus"`, optionalValue(input.Status))
	}
	if input.StartedAt.Set {
		add("started_at", "", optionalValue(input.StartedAt))
	}
	if input.CompletedAt.Set {
		add("completed_at", "", optionalValue(input.CompletedAt))
	}
	if input.Notes.Set {
		add("notes", "", optionalValue(input.Notes))
	}
	query := fmt.Sprintf(`
		INSERT INTO property_regularizations (%s)
		VALUES (%s)
		ON CONFLICT (property_id) DO UPDATE SET %s
		RETURNING id
	`, strings.Join(columns, ", "), strings.Join(values, ", "), strings.Join(updates, ", "))
	var regularizationID string
	if err := r.pool.QueryRow(ctx, query, args...).Scan(&regularizationID); err != nil {
		return nil, fmt.Errorf("upsert property regularization: %w", err)
	}
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin regularization task reconciliation: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var lockedID string
	if err := tx.QueryRow(ctx, `
		SELECT id FROM property_regularizations WHERE id = $1 FOR UPDATE
	`, regularizationID).Scan(&lockedID); err != nil {
		return nil, fmt.Errorf("lock property regularization: %w", err)
	}
	if err := ensureDefaultRegularizationTasks(ctx, tx, lockedID); err != nil {
		return nil, err
	}
	raw, err := regularizationJSONByID(ctx, tx, regularizationID)
	if err != nil {
		return nil, fmt.Errorf("load regularization after upsert: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit regularization upsert: %w", err)
	}
	return normalizeDatabaseJSON(raw)
}

func (r *RegularizationRepository) Update(ctx context.Context, id string, input model.RegularizationInput) (json.RawMessage, error) {
	assignments := make([]string, 0, 4)
	args := []any{id}
	add := func(column, cast string, value any) {
		args = append(args, value)
		assignments = append(assignments, fmt.Sprintf("%s = $%d%s", column, len(args), cast))
	}
	if input.Status.Set {
		add("status", `::"RegularizationStatus"`, optionalValue(input.Status))
	}
	if input.StartedAt.Set {
		add("started_at", "", optionalValue(input.StartedAt))
	}
	if input.CompletedAt.Set {
		add("completed_at", "", optionalValue(input.CompletedAt))
	}
	if input.Notes.Set {
		add("notes", "", optionalValue(input.Notes))
	}
	assignments = append(assignments, "updated_at = now()")
	var regularizationID string
	err := r.pool.QueryRow(ctx, `
		UPDATE property_regularizations
		SET `+strings.Join(assignments, ", ")+`
		WHERE id = $1
		RETURNING id
	`, args...).Scan(&regularizationID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrRegularizationNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("update property regularization: %w", err)
	}
	raw, err := regularizationJSONByID(ctx, r.pool, regularizationID)
	if err != nil {
		return nil, fmt.Errorf("load updated regularization: %w", err)
	}
	return normalizeDatabaseJSON(raw)
}

func (r *RegularizationRepository) FindTasksForProperty(ctx context.Context, propertyID string) (json.RawMessage, error) {
	if err := requireProperty(ctx, r.pool, propertyID); err != nil {
		return nil, err
	}
	var result []byte
	err := r.pool.QueryRow(ctx, `
		SELECT COALESCE((
			SELECT jsonb_agg(
				to_jsonb(t) || jsonb_build_object(
					'responsibleUser',
					CASE WHEN u.id IS NULL THEN NULL
						ELSE jsonb_build_object('id', u.id, 'name', u.name)
					END
				)
				ORDER BY t.sort_order
			)
			FROM property_regularizations r
			JOIN regularization_tasks t ON t.regularization_id = r.id
			LEFT JOIN users u ON u.id = t.responsible_user_id
			WHERE r.property_id = $1
		), '[]'::jsonb)
	`, propertyID).Scan(&result)
	if err != nil {
		return nil, fmt.Errorf("list regularization tasks: %w", err)
	}
	return normalizeDatabaseJSON(result)
}

func (r *RegularizationRepository) AddTask(ctx context.Context, propertyID string, input model.RegularizationTaskCreateInput) (json.RawMessage, error) {
	if _, err := r.CreateForProperty(ctx, propertyID, model.RegularizationInput{}); err != nil {
		return nil, err
	}
	if input.ResponsibleUserID.Set && !input.ResponsibleUserID.Null {
		if err := requireActiveUser(ctx, r.pool, input.ResponsibleUserID.Value); err != nil {
			return nil, err
		}
	}

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin regularization task creation: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var regularizationID string
	if err := tx.QueryRow(ctx, `
		SELECT id FROM property_regularizations WHERE property_id = $1 FOR UPDATE
	`, propertyID).Scan(&regularizationID); errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrPropertyNotFound
	} else if err != nil {
		return nil, fmt.Errorf("load regularization for task: %w", err)
	}
	var result []byte
	err = tx.QueryRow(ctx, `
		INSERT INTO regularization_tasks (
			id, regularization_id, category, title, description, responsible,
			responsible_user_id, due_date, cost, notes, sort_order, created_at, updated_at
		)
		VALUES (
			$1, $2, COALESCE($3::"RegularizationTaskCategory", 'OUTROS'),
			$4, $5, $6, $7, $8, $9::numeric, $10,
			COALESCE((SELECT MAX(sort_order) + 1
				FROM regularization_tasks WHERE regularization_id = $2), 0),
			now(), now()
		)
		RETURNING to_jsonb(regularization_tasks)
	`, uuid.NewString(), regularizationID, optionalValue(input.Category),
		input.Title.Value, optionalValue(input.Description),
		optionalValue(input.Responsible), optionalValue(input.ResponsibleUserID),
		optionalValue(input.DueDate), optionalValue(input.Cost),
		optionalValue(input.Notes)).Scan(&result)
	if err != nil {
		return nil, fmt.Errorf("create regularization task: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit regularization task creation: %w", err)
	}
	return normalizeDatabaseJSON(result)
}

func (r *RegularizationRepository) UpdateTask(ctx context.Context, id string, input model.RegularizationTaskUpdateInput) (json.RawMessage, error) {
	if input.ResponsibleUserID.Set && !input.ResponsibleUserID.Null {
		if err := requireActiveUser(ctx, r.pool, input.ResponsibleUserID.Value); err != nil {
			return nil, err
		}
	}

	assignments := make([]string, 0, 10)
	args := []any{id}
	add := func(column, cast string, value any) {
		args = append(args, value)
		assignments = append(assignments, fmt.Sprintf("%s = $%d%s", column, len(args), cast))
	}
	if input.Category.Set {
		add("category", `::"RegularizationTaskCategory"`, optionalValue(input.Category))
	}
	if input.Title.Set {
		add("title", "", optionalValue(input.Title))
	}
	if input.Description.Set {
		add("description", "", optionalValue(input.Description))
	}
	if input.Responsible.Set {
		add("responsible", "", optionalValue(input.Responsible))
	}
	if input.ResponsibleUserID.Set {
		add("responsible_user_id", "", optionalValue(input.ResponsibleUserID))
	}
	if input.DueDate.Set {
		add("due_date", "", optionalValue(input.DueDate))
	}
	if input.Cost.Set {
		add("cost", "::numeric", optionalValue(input.Cost))
	}
	if input.Notes.Set {
		add("notes", "", optionalValue(input.Notes))
	}
	if input.Status.Set {
		add("status", `::"RegularizationTaskStatus"`, optionalValue(input.Status))
		args = append(args, optionalValue(input.Status))
		assignments = append(assignments, fmt.Sprintf(
			"completed_at = CASE WHEN $%d::\"RegularizationTaskStatus\" = 'COMPLETED' THEN now() ELSE NULL END",
			len(args),
		))
	}
	assignments = append(assignments, "updated_at = now()")

	var taskID string
	err := r.pool.QueryRow(ctx, `
		UPDATE regularization_tasks
		SET `+strings.Join(assignments, ", ")+`
		WHERE id = $1
		RETURNING id
	`, args...).Scan(&taskID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrRegularizationTaskNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("update regularization task: %w", err)
	}
	var result []byte
	if err := r.pool.QueryRow(ctx, `
		SELECT to_jsonb(t) FROM regularization_tasks t WHERE t.id = $1
	`, taskID).Scan(&result); err != nil {
		return nil, fmt.Errorf("load updated regularization task: %w", err)
	}
	return normalizeDatabaseJSON(result)
}

func ensureDefaultRegularizationTasks(ctx context.Context, tx pgx.Tx, regularizationID string) error {
	rows, err := tx.Query(ctx, `
		SELECT title, sort_order
		FROM regularization_tasks
		WHERE regularization_id = $1
	`, regularizationID)
	if err != nil {
		return fmt.Errorf("load regularization task defaults: %w", err)
	}
	existing := make(map[string]struct{})
	maxSortOrder := -1
	for rows.Next() {
		var title string
		var sortOrder int
		if err := rows.Scan(&title, &sortOrder); err != nil {
			rows.Close()
			return fmt.Errorf("scan regularization task default: %w", err)
		}
		existing[title] = struct{}{}
		if sortOrder > maxSortOrder {
			maxSortOrder = sortOrder
		}
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return fmt.Errorf("iterate regularization task defaults: %w", err)
	}
	rows.Close()

	for _, task := range defaultRegularizationTasks {
		if _, ok := existing[task.title]; ok {
			continue
		}
		maxSortOrder++
		if _, err := tx.Exec(ctx, `
			INSERT INTO regularization_tasks (
				id, regularization_id, category, title, status, sort_order,
				created_at, updated_at
			)
			VALUES ($1, $2, $3::"RegularizationTaskCategory", $4, 'PENDING', $5, now(), now())
		`, uuid.NewString(), regularizationID, task.category, task.title, maxSortOrder); err != nil {
			return fmt.Errorf("insert default regularization task: %w", err)
		}
	}
	return nil
}

func regularizationJSONForProperty(ctx context.Context, queryer propertyRowQuerier, propertyID string) ([]byte, error) {
	var raw []byte
	err := queryer.QueryRow(ctx, `
		SELECT `+regularizationJSONSelect+`
		FROM property_regularizations r
		WHERE r.property_id = $1
	`, propertyID).Scan(&raw)
	return raw, err
}

func regularizationJSONByID(ctx context.Context, queryer propertyRowQuerier, id string) ([]byte, error) {
	var raw []byte
	err := queryer.QueryRow(ctx, `
		SELECT `+regularizationJSONSelect+`
		FROM property_regularizations r
		WHERE r.id = $1
	`, id).Scan(&raw)
	return raw, err
}

const regularizationJSONSelect = `
	to_jsonb(r) || jsonb_build_object(
		'tasks',
		COALESCE((
			SELECT jsonb_agg(
				to_jsonb(t) || jsonb_build_object(
					'responsibleUser',
					CASE WHEN u.id IS NULL THEN NULL
						ELSE jsonb_build_object('id', u.id, 'name', u.name)
					END
				)
				ORDER BY t.sort_order
			)
			FROM regularization_tasks t
			LEFT JOIN users u ON u.id = t.responsible_user_id
			WHERE t.regularization_id = r.id
		), '[]'::jsonb)
	)
`
