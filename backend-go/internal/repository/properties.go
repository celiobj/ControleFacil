package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"

	"controle-facil/backend-go/internal/model"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrPropertyNotFound = errors.New("property not found")
	propertyCodeDigits  = regexp.MustCompile(`\d+`)
)

type PropertyStore interface {
	List(context.Context, model.PropertyFilters) (model.PropertyPage, error)
	Find(context.Context, string) (json.RawMessage, error)
	Create(context.Context, model.PropertyInput) (json.RawMessage, error)
	Update(context.Context, string, model.PropertyInput, string) (json.RawMessage, error)
	Remove(context.Context, string) (json.RawMessage, error)
	CancelExpiredNegotiations(context.Context) (int64, error)
}

type PropertyRepository struct {
	pool *pgxpool.Pool
}

func NewPropertyRepository(pool *pgxpool.Pool) *PropertyRepository {
	return &PropertyRepository{pool: pool}
}

func (r *PropertyRepository) List(ctx context.Context, filters model.PropertyFilters) (model.PropertyPage, error) {
	page := filters.Page
	if page < 1 {
		page = 1
	}
	limit := filters.Limit
	if limit < 1 {
		limit = 1
	}
	if limit > 100 {
		limit = 100
	}
	where := []string{"TRUE"}
	args := make([]any, 0, 4)
	addFilter := func(column, operator string, value any) {
		args = append(args, value)
		where = append(where, fmt.Sprintf("%s %s $%d", column, operator, len(args)))
	}
	if filters.City != "" {
		addFilter("p.city", "ILIKE", "%"+filters.City+"%")
	}
	if filters.Neighborhood != "" {
		addFilter("p.neighborhood", "ILIKE", "%"+filters.Neighborhood+"%")
	}
	if filters.StatusProvided || filters.Status != "" {
		addFilter("p.status", "=", filters.Status)
	}
	if filters.TypeProvided || filters.Type != "" {
		addFilter("p.type", "=", filters.Type)
	}
	clause := strings.Join(where, " AND ")
	var total int64
	if err := r.pool.QueryRow(ctx, "SELECT count(*) FROM properties p WHERE "+clause, args...).Scan(&total); err != nil {
		return model.PropertyPage{}, fmt.Errorf("count properties: %w", err)
	}

	args = append(args, limit, (page-1)*limit)
	limitArg, offsetArg := len(args)-1, len(args)
	rows, err := r.pool.Query(ctx, fmt.Sprintf(`
		SELECT to_jsonb(p),
			COALESCE((SELECT to_jsonb(a) FROM auctions a WHERE a.property_id = p.id), 'null'::jsonb),
			COALESCE((SELECT to_jsonb(s) FROM sales s WHERE s.property_id = p.id), 'null'::jsonb)
		FROM properties p
		WHERE %s
		ORDER BY p.updated_at DESC
		LIMIT $%d OFFSET $%d
	`, clause, limitArg, offsetArg), args...)
	if err != nil {
		return model.PropertyPage{}, fmt.Errorf("list properties: %w", err)
	}
	defer rows.Close()

	data := make([]json.RawMessage, 0)
	for rows.Next() {
		var property, auction, sale []byte
		if err := rows.Scan(&property, &auction, &sale); err != nil {
			return model.PropertyPage{}, fmt.Errorf("scan property: %w", err)
		}
		item, err := composePropertyJSON(property, map[string][]byte{
			"auction": auction,
			"sale":    sale,
		})
		if err != nil {
			return model.PropertyPage{}, fmt.Errorf("encode property: %w", err)
		}
		data = append(data, item)
	}
	if err := rows.Err(); err != nil {
		return model.PropertyPage{}, fmt.Errorf("iterate properties: %w", err)
	}
	return model.PropertyPage{
		Data: data,
		Meta: model.PropertyPageMeta{
			Page: page, Limit: limit, Total: total,
			Pages: int64(math.Ceil(float64(total) / float64(limit))),
		},
	}, nil
}

func (r *PropertyRepository) Find(ctx context.Context, id string) (json.RawMessage, error) {
	item, err := propertyJSONByID(ctx, r.pool, id, true)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrPropertyNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find property: %w", err)
	}
	return item, nil
}

func (r *PropertyRepository) Create(ctx context.Context, input model.PropertyInput) (json.RawMessage, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin property creation: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	code, err := generatePropertyCode(ctx, tx)
	if err != nil {
		return nil, err
	}
	id := uuid.NewString()
	statusValue := optionalValue(input.Status)
	_, err = tx.Exec(ctx, `
		INSERT INTO properties (
			id, code, title, type, negotiation_type, negotiation_deadline,
			address, number, complement, neighborhood, city, state, zip_code,
			total_area, built_area, registry_number, description, status, notes,
			updated_at
		) VALUES (
			$1, $2, $3, $4::"PropertyType", $5::"PropertyNegotiationType", $6::date,
			$7, $8, $9, $10, $11, $12, $13, $14::numeric, $15::numeric,
			$16, $17,
			CASE WHEN $18::boolean THEN $19::"PropertyStatus" ELSE 'EM_ANALISE'::"PropertyStatus" END,
			$20, now()
		)
	`, id, code, input.Title.Value, input.Type.Value,
		optionalValue(input.NegotiationType), optionalDateValue(input.NegotiationDeadline),
		input.Address.Value, optionalValue(input.Number), optionalValue(input.Complement),
		input.Neighborhood.Value, input.City.Value, input.State.Value,
		optionalValue(input.ZipCode), optionalDecimalValue(input.TotalArea),
		optionalDecimalValue(input.BuiltArea), optionalValue(input.RegistryNumber),
		optionalValue(input.Description), input.Status.Set, statusValue,
		optionalValue(input.Notes))
	if err != nil {
		return nil, fmt.Errorf("insert property: %w", err)
	}
	status := "EM_ANALISE"
	if input.Status.Set && !input.Status.Null {
		status = input.Status.Value
	}
	if err := insertPropertyStatusHistory(ctx, tx, id, nil, status); err != nil {
		return nil, err
	}
	item, err := propertyJSONByID(ctx, tx, id, false)
	if err != nil {
		return nil, fmt.Errorf("load created property: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit property creation: %w", err)
	}

	checklistTx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin property checklist creation: %w", err)
	}
	defer func() { _ = checklistTx.Rollback(ctx) }()
	if err := ensureDefaultChecklist(ctx, checklistTx, id); err != nil {
		return nil, err
	}
	if err := checklistTx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit property checklist creation: %w", err)
	}
	return item, nil
}

func (r *PropertyRepository) Update(ctx context.Context, id string, input model.PropertyInput, userID string) (json.RawMessage, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin property update: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var currentStatus string
	if err := tx.QueryRow(ctx, `
		SELECT status FROM properties WHERE id = $1 FOR UPDATE
	`, id).Scan(&currentStatus); errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrPropertyNotFound
	} else if err != nil {
		return nil, fmt.Errorf("load property status: %w", err)
	}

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
	addField("title", "text", input.Title.Set, optionalValue(input.Title))
	addField("type", `"PropertyType"`, input.Type.Set, optionalValue(input.Type))
	addField("negotiation_type", `"PropertyNegotiationType"`, input.NegotiationType.Set, optionalValue(input.NegotiationType))
	addField("negotiation_deadline", "date", input.NegotiationDeadline.Set, optionalDateValue(input.NegotiationDeadline))
	addField("address", "text", input.Address.Set, optionalValue(input.Address))
	addField("number", "text", input.Number.Set, optionalValue(input.Number))
	addField("complement", "text", input.Complement.Set, optionalValue(input.Complement))
	addField("neighborhood", "text", input.Neighborhood.Set, optionalValue(input.Neighborhood))
	addField("city", "text", input.City.Set, optionalValue(input.City))
	addField("state", "text", input.State.Set, optionalValue(input.State))
	addField("zip_code", "text", input.ZipCode.Set, optionalValue(input.ZipCode))
	addField("total_area", "numeric", input.TotalArea.Set, optionalDecimalValue(input.TotalArea))
	addField("built_area", "numeric", input.BuiltArea.Set, optionalDecimalValue(input.BuiltArea))
	addField("registry_number", "text", input.RegistryNumber.Set, optionalValue(input.RegistryNumber))
	addField("description", "text", input.Description.Set, optionalValue(input.Description))
	addField("status", `"PropertyStatus"`, input.Status.Set, optionalValue(input.Status))
	addField("notes", "text", input.Notes.Set, optionalValue(input.Notes))

	_, err = tx.Exec(ctx, `
		UPDATE properties SET `+strings.Join(assignments, ", ")+`
		WHERE id = $1
	`, args...)
	if err != nil {
		return nil, fmt.Errorf("update property: %w", err)
	}
	if input.Status.Set && !input.Status.Null && input.Status.Value != currentStatus {
		if err := insertPropertyStatusHistory(ctx, tx, id, &currentStatus, input.Status.Value); err != nil {
			return nil, err
		}
		if err := insertPropertyStatusEvent(ctx, tx, id, userID, "Status do imóvel alterado",
			currentStatus+" → "+input.Status.Value); err != nil {
			return nil, err
		}
	}
	item, err := propertyJSONByID(ctx, tx, id, false)
	if err != nil {
		return nil, fmt.Errorf("load updated property: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit property update: %w", err)
	}
	return item, nil
}

func (r *PropertyRepository) Remove(ctx context.Context, id string) (json.RawMessage, error) {
	return r.Update(ctx, id, model.PropertyInput{
		Status: model.Optional[string]{Set: true, Value: "CANCELADO"},
	}, "")
}

func (r *PropertyRepository) CancelExpiredNegotiations(ctx context.Context) (int64, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return 0, fmt.Errorf("begin expired negotiation cancellation: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	now := time.Now().In(time.Local)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.Local)
	rows, err := tx.Query(ctx, `
		SELECT id FROM properties
		WHERE status = 'EM_ANALISE' AND negotiation_deadline < $1::date
		FOR UPDATE
	`, today.Format("2006-01-02"))
	if err != nil {
		return 0, fmt.Errorf("find expired negotiations: %w", err)
	}
	ids := make([]string, 0)
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return 0, fmt.Errorf("scan expired property: %w", err)
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return 0, fmt.Errorf("iterate expired properties: %w", err)
	}
	rows.Close()

	var count int64
	for _, id := range ids {
		tag, err := tx.Exec(ctx, `
			UPDATE properties SET status = 'CANCELADO', updated_at = now()
			WHERE id = $1 AND status = 'EM_ANALISE'
		`, id)
		if err != nil {
			return 0, fmt.Errorf("cancel expired property: %w", err)
		}
		if tag.RowsAffected() == 0 {
			continue
		}
		if err := insertPropertyStatusHistory(ctx, tx, id, stringPointer("EM_ANALISE"), "CANCELADO"); err != nil {
			return 0, err
		}
		if err := insertPropertyStatusEvent(ctx, tx, id, "", "Análise cancelada por prazo vencido",
			"O prazo de negociação foi encerrado."); err != nil {
			return 0, err
		}
		count += tag.RowsAffected()
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, fmt.Errorf("commit expired negotiation cancellation: %w", err)
	}
	return count, nil
}

type propertyRowQuerier interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}

func propertyJSONByID(ctx context.Context, queryer propertyRowQuerier, id string, details bool) (json.RawMessage, error) {
	if !details {
		var property []byte
		if err := queryer.QueryRow(ctx, `
			SELECT to_jsonb(p) FROM properties p WHERE p.id = $1
		`, id).Scan(&property); err != nil {
			return nil, err
		}
		return normalizeDatabaseJSON(property)
	}

	var property, auction, sale []byte
	query := `
		SELECT to_jsonb(p),
			COALESCE((SELECT to_jsonb(a) FROM auctions a WHERE a.property_id = p.id), 'null'::jsonb),
			COALESCE((SELECT jsonb_agg(to_jsonb(e)) FROM expenses e WHERE e.property_id = p.id), '[]'::jsonb),
			COALESCE((SELECT jsonb_agg(to_jsonb(r)) FROM renovations r WHERE r.property_id = p.id), '[]'::jsonb),
			COALESCE((SELECT to_jsonb(s) FROM sales s WHERE s.property_id = p.id), 'null'::jsonb),
			COALESCE((SELECT jsonb_agg(to_jsonb(h) ORDER BY h.changed_at ASC) FROM property_status_history h WHERE h.property_id = p.id), '[]'::jsonb)
		FROM properties p WHERE p.id = $1
	`
	var expenses, renovations, history []byte
	if err := queryer.QueryRow(ctx, query, id).Scan(
		&property, &auction, &expenses, &renovations, &sale, &history,
	); err != nil {
		return nil, err
	}
	return composePropertyJSON(property, map[string][]byte{
		"auction": auction, "expenses": expenses, "renovations": renovations,
		"sale": sale, "statusHistory": history,
	})
}

func composePropertyJSON(property []byte, relations map[string][]byte) (json.RawMessage, error) {
	return composeJSONWithRelations(property, relations)
}

func composeJSONWithRelations(base []byte, relations map[string][]byte) (json.RawMessage, error) {
	var object map[string]json.RawMessage
	if err := json.Unmarshal(base, &object); err != nil {
		return nil, err
	}
	for name, relation := range relations {
		normalized, err := normalizeDatabaseJSON(relation)
		if err != nil {
			return nil, err
		}
		object[name] = normalized
	}
	combined, err := json.Marshal(object)
	if err != nil {
		return nil, err
	}
	return normalizeDatabaseJSON(combined)
}

func normalizeDatabaseJSON(raw []byte) (json.RawMessage, error) {
	decoder := json.NewDecoder(strings.NewReader(string(raw)))
	decoder.UseNumber()
	var value any
	if err := decoder.Decode(&value); err != nil {
		return nil, err
	}
	normalized, err := json.Marshal(normalizeDatabaseValue(value, ""))
	if err != nil {
		return nil, err
	}
	return normalized, nil
}

func normalizeDatabaseValue(value any, key string) any {
	switch typed := value.(type) {
	case map[string]any:
		result := make(map[string]any, len(typed))
		for name, child := range typed {
			camelName := snakeToCamel(name)
			result[camelName] = normalizeDatabaseValue(child, camelName)
		}
		return result
	case []any:
		result := make([]any, len(typed))
		for index, child := range typed {
			result[index] = normalizeDatabaseValue(child, key)
		}
		return result
	case json.Number:
		if isDecimalField(key) {
			return normalizeDecimalString(typed.String())
		}
		return typed
	case string:
		if isDateField(key) {
			return normalizeDatabaseDate(typed)
		}
		return typed
	default:
		return value
	}
}

func normalizeDecimalString(value string) string {
	if strings.ContainsAny(value, "eE") {
		number, err := strconv.ParseFloat(value, 64)
		if err == nil {
			value = strconv.FormatFloat(number, 'f', -1, 64)
		}
	}
	if strings.Contains(value, ".") {
		value = strings.TrimRight(strings.TrimRight(value, "0"), ".")
	}
	if value == "-0" {
		return "0"
	}
	return value
}

func snakeToCamel(value string) string {
	var result strings.Builder
	uppercase := false
	for _, character := range value {
		if character == '_' {
			uppercase = true
			continue
		}
		if uppercase {
			result.WriteRune(rune(strings.ToUpper(string(character))[0]))
			uppercase = false
			continue
		}
		result.WriteRune(character)
	}
	return result.String()
}

func isDecimalField(key string) bool {
	switch key {
	case "totalArea", "builtArea", "appraisalValue", "minimumValue", "auctionValue",
		"amount", "plannedAmount", "contractedAmount", "actualAmount", "saleAmount", "brokerage", "taxes",
		"purchasePrice", "auctioneerCommission", "ownResourcesAmount", "fgtsAmount",
		"financingAmount", "otherResourcesAmount", "cost", "projectedSalePrice",
		"brokeragePercent", "projectedBrokerage", "projectedTaxes", "otherSaleCosts",
		"netProfit", "roi":
		return true
	default:
		return false
	}
}

func isDateField(key string) bool {
	return strings.HasSuffix(key, "At") || strings.HasSuffix(key, "Date") ||
		strings.HasSuffix(key, "Deadline") || key == "date"
}

func normalizeDatabaseDate(value string) string {
	layouts := []string{
		time.RFC3339Nano,
		"2006-01-02T15:04:05.999999999",
		"2006-01-02 15:04:05.999999999",
		"2006-01-02",
	}
	for _, layout := range layouts {
		if parsed, err := time.Parse(layout, value); err == nil {
			return parsed.UTC().Format("2006-01-02T15:04:05.000Z")
		}
	}
	return value
}

func optionalValue[T any](value model.Optional[T]) any {
	if !value.Set || value.Null {
		return nil
	}
	return value.Value
}

func optionalDecimalValue(value model.DecimalInput) any {
	if !value.Set || value.Null {
		return nil
	}
	return value.Value
}

func optionalDateValue(value model.Optional[string]) any {
	return optionalValue(value)
}

func generatePropertyCode(ctx context.Context, tx pgx.Tx) (string, error) {
	rows, err := tx.Query(ctx, `
		SELECT code FROM properties ORDER BY created_at DESC LIMIT 200
	`)
	if err != nil {
		return "", fmt.Errorf("load recent property codes: %w", err)
	}
	highest := 0
	for rows.Next() {
		var code string
		if err := rows.Scan(&code); err != nil {
			rows.Close()
			return "", fmt.Errorf("scan property code: %w", err)
		}
		digits := propertyCodeDigits.FindString(code)
		number, err := strconv.Atoi(digits)
		if err == nil && number > highest {
			highest = number
		}
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return "", fmt.Errorf("iterate property codes: %w", err)
	}
	rows.Close()

	for next := highest + 1; ; next++ {
		code := fmt.Sprintf("CF-%04d", next)
		var exists bool
		if err := tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM properties WHERE code = $1)", code).Scan(&exists); err != nil {
			return "", fmt.Errorf("check property code: %w", err)
		}
		if !exists {
			return code, nil
		}
	}
}

func insertPropertyStatusHistory(ctx context.Context, tx pgx.Tx, propertyID string, fromStatus *string, toStatus string) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO property_status_history (id, property_id, from_status, to_status)
		VALUES ($1, $2, $3::"PropertyStatus", $4::"PropertyStatus")
	`, uuid.NewString(), propertyID, fromStatus, toStatus)
	if err != nil {
		return fmt.Errorf("insert property status history: %w", err)
	}
	return nil
}

func insertPropertyStatusEvent(ctx context.Context, tx pgx.Tx, propertyID, userID, title, description string) error {
	var actor any
	if userID != "" {
		actor = userID
	}
	_, err := tx.Exec(ctx, `
		INSERT INTO property_events (
			id, property_id, user_id, type, title, description
		) VALUES ($1, $2, $3, 'STATUS_CHANGE', $4, $5)
	`, uuid.NewString(), propertyID, actor, title, description)
	if err != nil {
		return fmt.Errorf("insert property status event: %w", err)
	}
	return nil
}

func stringPointer(value string) *string {
	return &value
}
