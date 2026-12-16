package migrations

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"controle-facil/backend-go/internal/documents"
	"controle-facil/backend-go/internal/model"
	"controle-facil/backend-go/internal/repository"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

func verifyDocumentsPersistence(t *testing.T, ctx context.Context, pool *pgxpool.Pool) {
	t.Helper()
	propertyID := createDashboardProperty(
		t, ctx, repository.NewPropertyRepository(pool), "Phase 7 Document Property", "EM_ANALISE", nil,
	)
	t.Cleanup(func() {
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if _, err := pool.Exec(cleanupCtx, `DELETE FROM properties WHERE id = $1`, propertyID); err != nil {
			t.Errorf("remove document integration property %s: %v", propertyID, err)
		}
	})

	uploadDirectory := t.TempDir()
	documentsRepository := repository.NewDocumentRepository(pool)
	service, err := documents.NewService(documentsRepository, uploadDirectory)
	if err != nil {
		t.Fatalf("create document service: %v", err)
	}

	created, err := service.Create(ctx, propertyID, model.DocumentCreate{
		Type:          "OTHER",
		Title:         "Phase 7 document",
		TitleProvided: true,
		Status:        model.Optional[string]{Set: true, Value: "VALID"},
		DocumentDate:  model.Optional[string]{Set: true, Value: "2026-03-15"},
		Description:   model.Optional[string]{Set: true, Value: "original description"},
	}, strings.NewReader("%PDF-1.4\ndisposable document bytes"), "phase7.pdf", "application/pdf")
	if err != nil {
		t.Fatalf("create document row and file: %v", err)
	}
	var createdRecord struct {
		ID           string `json:"id"`
		FilePath     string `json:"filePath"`
		FileName     string `json:"fileName"`
		MimeType     string `json:"mimeType"`
		FileSize     int64  `json:"fileSize"`
		Status       string `json:"status"`
		Notes        string `json:"notes"`
		DocumentDate string `json:"documentDate"`
	}
	if err := json.Unmarshal(created, &createdRecord); err != nil {
		t.Fatalf("decode created document: %v", err)
	}
	if createdRecord.ID == "" || createdRecord.FilePath == "" ||
		createdRecord.FileName != "phase7.pdf" ||
		createdRecord.MimeType != "application/pdf" ||
		createdRecord.FileSize != int64(len("%PDF-1.4\ndisposable document bytes")) ||
		createdRecord.Status != "VALID" ||
		createdRecord.Notes != "original description" ||
		createdRecord.DocumentDate != "2026-03-15T00:00:00.000Z" {
		t.Fatalf("created document metadata differs from the contract: %+v", createdRecord)
	}
	absolutePath := filepath.Join(uploadDirectory, filepath.FromSlash(createdRecord.FilePath))
	content, err := os.ReadFile(absolutePath)
	if err != nil || string(content) != "%PDF-1.4\ndisposable document bytes" {
		t.Fatalf("document content differs: content=%q err=%v", content, err)
	}

	list, err := service.ListForProperty(ctx, propertyID)
	if err != nil || len(list) != 1 {
		t.Fatalf("list property documents: count=%d err=%v", len(list), err)
	}
	var listed struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(list[0], &listed); err != nil || listed.ID != createdRecord.ID {
		t.Fatalf("listed document differs: %+v err=%v", listed, err)
	}

	updated, err := service.Update(ctx, createdRecord.ID, model.DocumentUpdate{
		Status:      model.Optional[string]{Set: true, Value: "VALIDADO"},
		Description: model.Optional[string]{Set: true, Value: "updated description"},
	})
	if err != nil {
		t.Fatalf("update document metadata: %v", err)
	}
	var updatedRecord struct {
		Status string `json:"status"`
		Notes  string `json:"notes"`
	}
	if err := json.Unmarshal(updated, &updatedRecord); err != nil ||
		updatedRecord.Status != "VALIDADO" || updatedRecord.Notes != "updated description" {
		t.Fatalf("updated document metadata differs: %+v err=%v", updatedRecord, err)
	}

	download, err := service.Download(ctx, createdRecord.ID)
	if err != nil {
		t.Fatalf("open document download: %v", err)
	}
	downloaded, readErr := io.ReadAll(download.File)
	closeErr := download.File.Close()
	if readErr != nil || closeErr != nil ||
		string(downloaded) != "%PDF-1.4\ndisposable document bytes" ||
		download.FileName != "phase7.pdf" ||
		download.MimeType != "application/pdf" {
		t.Fatalf("download differs from stored content and metadata: name=%q mime=%q body=%q readErr=%v closeErr=%v",
			download.FileName, download.MimeType, downloaded, readErr, closeErr)
	}

	if err := service.Delete(ctx, createdRecord.ID); err != nil {
		t.Fatalf("delete document and file: %v", err)
	}
	if _, err := os.Stat(absolutePath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("document file remains after delete: %v", err)
	}
	if _, err := documentsRepository.GetDocument(ctx, createdRecord.ID); !errors.Is(err, documents.ErrDocumentNotFound) {
		t.Fatalf("document row remains after delete: %v", err)
	}
	verifyDocumentFailureOrdering(t, ctx, pool, service, documentsRepository, propertyID, uploadDirectory)
}

func verifyDocumentFailureOrdering(
	t *testing.T,
	ctx context.Context,
	pool *pgxpool.Pool,
	service *documents.Service,
	documentsRepository *repository.DocumentRepository,
	propertyID string,
	uploadDirectory string,
) {
	t.Helper()
	suffix := strings.ReplaceAll(uuid.NewString(), "-", "")[:16]
	createFunction := "phase7_fail_document_create_" + suffix
	createTrigger := "phase7_fail_document_create_trigger_" + suffix
	_, err := pool.Exec(ctx, fmt.Sprintf(`
		CREATE FUNCTION %s() RETURNS trigger LANGUAGE plpgsql AS $$
		BEGIN
			RAISE EXCEPTION 'phase 7 test create failure';
		END;
		$$
	`, createFunction))
	if err != nil {
		t.Fatalf("create document insert failure trigger function: %v", err)
	}
	t.Cleanup(func() {
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if _, err := pool.Exec(cleanupCtx, fmt.Sprintf(`DROP TRIGGER IF EXISTS %s ON property_documents`, createTrigger)); err != nil {
			t.Errorf("drop document insert failure trigger: %v", err)
		}
		if _, err := pool.Exec(cleanupCtx, fmt.Sprintf(`DROP FUNCTION IF EXISTS %s()`, createFunction)); err != nil {
			t.Errorf("drop document insert failure function: %v", err)
		}
	})
	_, err = pool.Exec(ctx, fmt.Sprintf(`
		CREATE TRIGGER %s BEFORE INSERT ON property_documents
		FOR EACH ROW WHEN (NEW.title = 'database failure upload')
		EXECUTE FUNCTION %s()
	`, createTrigger, createFunction))
	if err != nil {
		t.Fatalf("create document insert failure trigger: %v", err)
	}
	_, uploadErr := service.Create(ctx, propertyID, model.DocumentCreate{
		Type: "OTHER", Title: "database failure upload", TitleProvided: true,
	}, strings.NewReader("%PDF-1.4\nmust be cleaned up"), "failure.pdf", "application/pdf")
	if uploadErr == nil {
		t.Fatal("document upload unexpectedly succeeded while PostgreSQL trigger rejected the row")
	}
	if _, err := pool.Exec(ctx, fmt.Sprintf(`DROP TRIGGER %s ON property_documents`, createTrigger)); err != nil {
		t.Fatalf("drop document insert failure trigger: %v", err)
	}
	if _, err := pool.Exec(ctx, fmt.Sprintf(`DROP FUNCTION %s()`, createFunction)); err != nil {
		t.Fatalf("drop document insert failure function: %v", err)
	}
	if err := assertNoFiles(uploadDirectory); err != nil {
		t.Fatalf("uploaded file was not cleaned after database create failure: %v", err)
	}

	created, err := service.Create(ctx, propertyID, model.DocumentCreate{
		Type: "OTHER", Title: "database failure delete", TitleProvided: true,
	}, strings.NewReader("%PDF-1.4\nfile is removed before row deletion"), "delete.pdf", "application/pdf")
	if err != nil {
		t.Fatalf("create document for delete failure: %v", err)
	}
	var document struct {
		ID       string `json:"id"`
		FilePath string `json:"filePath"`
	}
	if err := json.Unmarshal(created, &document); err != nil {
		t.Fatalf("decode document for delete failure: %v", err)
	}
	deleteFunction := "phase7_fail_document_delete_" + suffix
	deleteTrigger := "phase7_fail_document_delete_trigger_" + suffix
	_, err = pool.Exec(ctx, fmt.Sprintf(`
		CREATE FUNCTION %s() RETURNS trigger LANGUAGE plpgsql AS $$
		BEGIN
			RAISE EXCEPTION 'phase 7 test delete failure';
		END;
		$$
	`, deleteFunction))
	if err != nil {
		t.Fatalf("create document delete failure trigger function: %v", err)
	}
	t.Cleanup(func() {
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if _, err := pool.Exec(cleanupCtx, fmt.Sprintf(`DROP TRIGGER IF EXISTS %s ON property_documents`, deleteTrigger)); err != nil {
			t.Errorf("drop document delete failure trigger: %v", err)
		}
		if _, err := pool.Exec(cleanupCtx, fmt.Sprintf(`DROP FUNCTION IF EXISTS %s()`, deleteFunction)); err != nil {
			t.Errorf("drop document delete failure function: %v", err)
		}
	})
	_, err = pool.Exec(ctx, fmt.Sprintf(`
		CREATE TRIGGER %s BEFORE DELETE ON property_documents
		FOR EACH ROW WHEN (OLD.id = '%s')
		EXECUTE FUNCTION %s()
	`, deleteTrigger, document.ID, deleteFunction))
	if err != nil {
		t.Fatalf("create document delete failure trigger: %v", err)
	}

	deleteErr := service.Delete(ctx, document.ID)
	if deleteErr == nil {
		t.Fatal("document delete unexpectedly succeeded while PostgreSQL trigger rejected the row")
	}
	if _, err := os.Stat(filepath.Join(uploadDirectory, filepath.FromSlash(document.FilePath))); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("file remains after the database rejected row deletion: %v", err)
	}
	var rowExists bool
	if err := pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM property_documents WHERE id = $1)`, document.ID).Scan(&rowExists); err != nil {
		t.Fatalf("check document row after delete failure: %v", err)
	}
	if !rowExists {
		t.Fatal("document row did not remain after PostgreSQL rejected its deletion")
	}
	if _, err := pool.Exec(ctx, fmt.Sprintf(`DROP TRIGGER %s ON property_documents`, deleteTrigger)); err != nil {
		t.Fatalf("drop document delete failure trigger: %v", err)
	}
	if _, err := pool.Exec(ctx, fmt.Sprintf(`DROP FUNCTION %s()`, deleteFunction)); err != nil {
		t.Fatalf("drop document delete failure function: %v", err)
	}
	if err := documentsRepository.DeleteDocument(ctx, document.ID); err != nil {
		t.Fatalf("clean up document row after delete failure test: %v", err)
	}
}

func assertNoFiles(root string) error {
	found := false
	err := filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !entry.IsDir() {
			found = true
		}
		return nil
	})
	if err != nil {
		return err
	}
	if found {
		return fmt.Errorf("unexpected file remains under temporary upload directory")
	}
	return nil
}
