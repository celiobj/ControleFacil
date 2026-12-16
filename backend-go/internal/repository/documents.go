package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"controle-facil/backend-go/internal/documents"
	"controle-facil/backend-go/internal/model"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type DocumentRepository struct {
	pool *pgxpool.Pool
}

func NewDocumentRepository(pool *pgxpool.Pool) *DocumentRepository {
	return &DocumentRepository{pool: pool}
}

func (r *DocumentRepository) PropertyExists(ctx context.Context, propertyID string) (bool, error) {
	var exists bool
	if err := r.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM properties WHERE id = $1)`, propertyID).Scan(&exists); err != nil {
		return false, fmt.Errorf("check property for documents: %w", err)
	}
	return exists, nil
}

func (r *DocumentRepository) ListDocuments(ctx context.Context, propertyID string) ([]json.RawMessage, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT to_jsonb(document)
		FROM property_documents document
		WHERE document.property_id = $1
		ORDER BY document.uploaded_at DESC
	`, propertyID)
	if err != nil {
		return nil, fmt.Errorf("list property documents: %w", err)
	}
	defer rows.Close()

	result := make([]json.RawMessage, 0)
	for rows.Next() {
		var raw []byte
		if err := rows.Scan(&raw); err != nil {
			return nil, fmt.Errorf("scan property document: %w", err)
		}
		normalized, err := normalizeDatabaseJSON(raw)
		if err != nil {
			return nil, fmt.Errorf("normalize property document: %w", err)
		}
		result = append(result, normalized)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate property documents: %w", err)
	}
	return result, nil
}

func (r *DocumentRepository) CreateDocument(ctx context.Context, input model.DocumentCreate) (json.RawMessage, error) {
	status := input.Status.Set && !input.Status.Null
	statusValue := optionalValue(input.Status)
	dateProvided := input.DocumentDate.Set && !input.DocumentDate.Null
	dateValue := optionalValue(input.DocumentDate)
	description := optionalValue(input.Description)

	var raw []byte
	err := r.pool.QueryRow(ctx, `
		INSERT INTO property_documents (
			id, property_id, type, status, title, file_name, file_path,
			mime_type, file_size, document_date, notes, updated_at
		)
		VALUES (
			$1, $2, $3::"PropertyDocumentType",
			CASE WHEN $4 THEN $5::"PropertyDocumentStatus" ELSE 'PENDING'::"PropertyDocumentStatus" END,
			$6, $7, $8, $9, $10::integer,
			CASE WHEN $11 THEN $12::timestamp(3) ELSE NULL END,
			$13, CURRENT_TIMESTAMP
		)
		RETURNING to_jsonb(property_documents)
	`,
		input.ID, input.PropertyID, input.Type, status, statusValue, input.Title,
		input.FileName, input.FilePath, input.MimeType, input.FileSize,
		dateProvided, dateValue, description,
	).Scan(&raw)
	if err != nil {
		return nil, fmt.Errorf("create property document: %w", err)
	}
	return normalizeDatabaseJSON(raw)
}

func (r *DocumentRepository) GetDocument(ctx context.Context, documentID string) (model.DocumentRecord, error) {
	var raw []byte
	err := r.pool.QueryRow(ctx, `
		SELECT to_jsonb(document)
		FROM property_documents document
		WHERE document.id = $1
	`, documentID).Scan(&raw)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.DocumentRecord{}, documents.ErrDocumentNotFound
	}
	if err != nil {
		return model.DocumentRecord{}, fmt.Errorf("get property document: %w", err)
	}
	normalized, err := normalizeDatabaseJSON(raw)
	if err != nil {
		return model.DocumentRecord{}, fmt.Errorf("normalize property document: %w", err)
	}
	var record model.DocumentRecord
	if err := json.Unmarshal(normalized, &record); err != nil {
		return model.DocumentRecord{}, fmt.Errorf("decode property document: %w", err)
	}
	return record, nil
}

func (r *DocumentRepository) UpdateDocument(
	ctx context.Context,
	documentID string,
	input model.DocumentUpdate,
) (json.RawMessage, error) {
	var raw []byte
	err := r.pool.QueryRow(ctx, `
		UPDATE property_documents
		SET
			type = CASE WHEN $2 THEN $3::"PropertyDocumentType" ELSE type END,
			title = CASE WHEN $4 THEN $5::text ELSE title END,
			status = CASE WHEN $6 THEN $7::"PropertyDocumentStatus" ELSE status END,
			document_date = CASE WHEN $8 THEN $9::timestamp(3) ELSE document_date END,
			notes = CASE WHEN $10 THEN $11::text ELSE notes END,
			updated_at = CURRENT_TIMESTAMP
		WHERE id = $1
		RETURNING to_jsonb(property_documents)
	`,
		documentID,
		input.Type.Set, optionalValue(input.Type),
		input.Title.Set, optionalValue(input.Title),
		input.Status.Set, optionalValue(input.Status),
		input.DocumentDate.Set, optionalValue(input.DocumentDate),
		input.Description.Set, optionalValue(input.Description),
	).Scan(&raw)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, documents.ErrDocumentNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("update property document: %w", err)
	}
	return normalizeDatabaseJSON(raw)
}

func (r *DocumentRepository) DeleteDocument(ctx context.Context, documentID string) error {
	result, err := r.pool.Exec(ctx, `DELETE FROM property_documents WHERE id = $1`, documentID)
	if err != nil {
		return fmt.Errorf("delete property document: %w", err)
	}
	if result.RowsAffected() == 0 {
		return documents.ErrDocumentNotFound
	}
	return nil
}
