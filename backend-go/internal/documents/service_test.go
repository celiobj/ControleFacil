package documents

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"controle-facil/backend-go/internal/model"

	"github.com/google/uuid"
)

type fakeDocumentRepository struct {
	propertyExists bool
	createErr      error
	deleteErr      error
	createInput    model.DocumentCreate
	record         model.DocumentRecord
	createCalls    int
	deleteCalls    int
}

func (r *fakeDocumentRepository) PropertyExists(context.Context, string) (bool, error) {
	return r.propertyExists, nil
}

func (r *fakeDocumentRepository) ListDocuments(context.Context, string) ([]json.RawMessage, error) {
	return []json.RawMessage{}, nil
}

func (r *fakeDocumentRepository) CreateDocument(_ context.Context, input model.DocumentCreate) (json.RawMessage, error) {
	r.createCalls++
	r.createInput = input
	if r.createErr != nil {
		return nil, r.createErr
	}
	return json.RawMessage(`{"id":"` + input.ID + `"}`), nil
}

func (r *fakeDocumentRepository) GetDocument(context.Context, string) (model.DocumentRecord, error) {
	return r.record, nil
}

func (r *fakeDocumentRepository) UpdateDocument(context.Context, string, model.DocumentUpdate) (json.RawMessage, error) {
	return json.RawMessage(`{}`), nil
}

func (r *fakeDocumentRepository) DeleteDocument(context.Context, string) error {
	r.deleteCalls++
	return r.deleteErr
}

func TestCreatePreservesPDFMetadataAndCleansUpAfterDatabaseFailure(t *testing.T) {
	propertyID := uuid.NewString()
	repository := &fakeDocumentRepository{propertyExists: true}
	service, err := NewService(repository, t.TempDir())
	if err != nil {
		t.Fatalf("create document service: %v", err)
	}
	input := model.DocumentCreate{
		Type:          "OTHER",
		Title:         "Document",
		TitleProvided: true,
	}

	contentPDF := "%PDF-1.7\nexample\n%%EOF"
	if _, err := service.Create(context.Background(), propertyID, input, strings.NewReader(contentPDF), `C:\incoming\document.PDF`, "application/pdf"); err != nil {
		t.Fatalf("create PDF document: %v", err)
	}
	if repository.createInput.FileName != "document.PDF" ||
		repository.createInput.MimeType != "application/pdf" ||
		repository.createInput.FileSize != int64(len(contentPDF)) {
		t.Fatalf("stored document metadata differs from upload: %+v", repository.createInput)
	}
	if !strings.HasPrefix(repository.createInput.FilePath, "properties/"+propertyID+"/documents/") ||
		!strings.HasSuffix(repository.createInput.FilePath, ".pdf") {
		t.Fatalf("generated storage path is not a property-scoped UUID path: %q", repository.createInput.FilePath)
	}
	storedPath := filepath.Join(service.storage.root, filepath.FromSlash(repository.createInput.FilePath))
	content, err := os.ReadFile(storedPath)
	if err != nil || string(content) != contentPDF {
		t.Fatalf("uploaded file content was not stored: content=%q err=%v", content, err)
	}

	repository.createErr = errors.New("database unavailable")
	if _, err := service.Create(context.Background(), propertyID, input, strings.NewReader(contentPDF), "rollback.pdf", "application/pdf"); err == nil {
		t.Fatal("database create failure was not returned")
	}
	failedPath := filepath.Join(service.storage.root, filepath.FromSlash(repository.createInput.FilePath))
	if _, err := os.Stat(failedPath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("file remained after document row creation failed: %v", err)
	}
}

func TestCreateStorageFailureDoesNotCreateDatabaseRow(t *testing.T) {
	root := filepath.Join(t.TempDir(), "not-a-directory")
	if err := os.WriteFile(root, []byte("block upload root"), 0o600); err != nil {
		t.Fatalf("create upload root blocker: %v", err)
	}
	repository := &fakeDocumentRepository{propertyExists: true}
	service, err := NewService(repository, root)
	if err != nil {
		t.Fatalf("create document service: %v", err)
	}
	_, err = service.Create(context.Background(), uuid.NewString(), model.DocumentCreate{
		Type: "OTHER", Title: "Storage failure", TitleProvided: true,
	}, strings.NewReader("%PDF-1.7\n%%EOF"), "document.pdf", "application/pdf")
	if err == nil {
		t.Fatal("storage failure was not returned")
	}
	if repository.createCalls != 0 {
		t.Fatalf("database row was created despite storage failure: calls=%d", repository.createCalls)
	}
}

func TestUploadRequiresMatchingAllowedExtensionMIMEAndContent(t *testing.T) {
	tests := []struct {
		name, fileName, mimeType string
		content                  []byte
		valid                    bool
	}{
		{"PDF", "file.pdf", "application/pdf", []byte("%PDF-1.7\n%%EOF"), true},
		{"PNG", "file.png", "image/png", []byte("\x89PNG\r\n\x1a\nmore"), true},
		{"JPEG", "file.jpg", "image/jpeg", []byte("\xff\xd8\xffmore"), true},
		{"executable extension", "file.exe", "application/pdf", []byte("%PDF-1.7\n%%EOF"), false},
		{"mismatched content", "file.pdf", "application/pdf", []byte("<script>alert(1)</script>"), false},
		{"mismatched MIME", "file.pdf", "image/png", []byte("%PDF-1.7\n%%EOF"), false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			repo := &fakeDocumentRepository{propertyExists: true}
			service, err := NewService(repo, t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			_, err = service.Create(context.Background(), uuid.NewString(),
				model.DocumentCreate{Type: "OTHER", Title: "Test", TitleProvided: true},
				bytes.NewReader(test.content), test.fileName, test.mimeType)
			if test.valid && err != nil {
				t.Fatalf("valid upload rejected: %v", err)
			}
			if !test.valid && (!errors.Is(err, ErrInvalidFileType) || repo.createCalls != 0) {
				t.Fatalf("invalid upload was not rejected before persistence: %v", err)
			}
		})
	}
}

func TestUploadRejectsFileAtSizeLimit(t *testing.T) {
	repo := &fakeDocumentRepository{propertyExists: true}
	service, err := NewService(repo, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	content := io.MultiReader(strings.NewReader("%PDF-1.7\n"), bytes.NewReader(make([]byte, MaxFileSize)))
	_, err = service.Create(context.Background(), uuid.NewString(),
		model.DocumentCreate{Type: "OTHER", Title: "Test", TitleProvided: true}, content, "file.pdf", "application/pdf")
	if !errors.Is(err, ErrFileTooLarge) || repo.createCalls != 0 {
		t.Fatalf("oversized file was not rejected: %v", err)
	}
}

func TestDocumentPathMustMatchProperty(t *testing.T) {
	propertyID := uuid.NewString()
	for _, value := range []string{
		"../outside.pdf",
		"properties/" + uuid.NewString() + "/documents/file.pdf",
		"properties/" + propertyID + "/documents/../file.pdf",
	} {
		if !errors.Is(validateStoredDocumentPath(propertyID, value), ErrInvalidPath) {
			t.Errorf("unsafe path accepted: %s", value)
		}
	}
}

func TestLegacyDownloadMIMECannotRenderActiveContent(t *testing.T) {
	for _, test := range []struct{ fileName, mimeType, want string }{
		{"legacy.html", "text/html", "application/octet-stream"},
		{"document.pdf", "text/html", "application/octet-stream"},
		{"document.PDF", "application/pdf", "application/pdf"},
		{"photo.jpg", "image/jpeg", "image/jpeg"},
	} {
		if got := safeDownloadMIME(test.fileName, test.mimeType); got != test.want {
			t.Errorf("%s: got %s, want %s", test.fileName, got, test.want)
		}
	}
}

func TestDeleteRemovesFileBeforeDatabaseDeleteFailure(t *testing.T) {
	root := t.TempDir()
	propertyID := uuid.NewString()
	relativePath := filepath.ToSlash(filepath.Join("properties", propertyID, "documents", "stored.pdf"))
	absolutePath := filepath.Join(root, filepath.FromSlash(relativePath))
	if err := os.MkdirAll(filepath.Dir(absolutePath), 0o700); err != nil {
		t.Fatalf("create test document directory: %v", err)
	}
	if err := os.WriteFile(absolutePath, []byte("document"), 0o600); err != nil {
		t.Fatalf("create test document file: %v", err)
	}

	repository := &fakeDocumentRepository{
		deleteErr: errors.New("database unavailable"),
		record: model.DocumentRecord{
			ID: "document-id", PropertyID: propertyID, FilePath: &relativePath,
		},
	}
	service, err := NewService(repository, root)
	if err != nil {
		t.Fatalf("create document service: %v", err)
	}
	if err := service.Delete(context.Background(), "document-id"); err == nil {
		t.Fatal("database delete failure was not returned")
	}
	if repository.deleteCalls != 1 {
		t.Fatalf("database delete was called %d times", repository.deleteCalls)
	}
	if _, err := os.Stat(absolutePath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("stored file remained after database delete failed: %v", err)
	}
}

func TestDeleteLeavesDatabaseRowWhenStorageRemovalFails(t *testing.T) {
	root := t.TempDir()
	propertyID := uuid.NewString()
	relativePath := filepath.ToSlash(filepath.Join("properties", propertyID, "documents", "not-a-file"))
	directoryPath := filepath.Join(root, filepath.FromSlash(relativePath))
	if err := os.MkdirAll(filepath.Join(directoryPath, "nested"), 0o700); err != nil {
		t.Fatalf("create non-empty storage directory: %v", err)
	}
	if err := os.WriteFile(filepath.Join(directoryPath, "nested", "keep.txt"), []byte("keep"), 0o600); err != nil {
		t.Fatalf("create non-empty storage fixture: %v", err)
	}

	repository := &fakeDocumentRepository{record: model.DocumentRecord{
		ID: "document-id", PropertyID: propertyID, FilePath: &relativePath,
	}}
	service, err := NewService(repository, root)
	if err != nil {
		t.Fatalf("create document service: %v", err)
	}
	if err := service.Delete(context.Background(), "document-id"); err == nil {
		t.Fatal("storage removal failure was not returned")
	}
	if repository.deleteCalls != 0 {
		t.Fatalf("database row was deleted despite a storage removal failure: calls=%d", repository.deleteCalls)
	}
	if _, err := os.Stat(filepath.Join(directoryPath, "nested", "keep.txt")); err != nil {
		t.Fatalf("storage fixture changed after failed removal: %v", err)
	}
}

func TestStorageRejectsTraversalAndSymlinkEscape(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	secretPath := filepath.Join(outside, "secret.txt")
	if err := os.WriteFile(secretPath, []byte("outside"), 0o600); err != nil {
		t.Fatalf("create outside file: %v", err)
	}
	storage, err := NewStorage(root)
	if err != nil {
		t.Fatalf("create storage: %v", err)
	}

	if _, err := storage.Open("../secret.txt"); !errors.Is(err, ErrInvalidPath) {
		t.Fatalf("path traversal was not rejected: %v", err)
	}
	if _, err := storage.Open(`C:\secret.txt`); !errors.Is(err, ErrInvalidPath) {
		t.Fatalf("Windows absolute path was not rejected: %v", err)
	}

	if err := os.Symlink(outside, filepath.Join(root, "linked")); err != nil {
		t.Fatalf("create symlink fixture: %v", err)
	}
	file, err := storage.Open("linked/secret.txt")
	if err == nil {
		file.Close()
		t.Fatal("storage opened a file through a symlink outside its root")
	}
	if content, err := os.ReadFile(secretPath); err != nil || string(content) != "outside" {
		t.Fatalf("outside file changed: content=%q err=%v", content, err)
	}
	if _, err := storage.Save("linked/created.txt", strings.NewReader("blocked"), MaxFileSize); err == nil {
		t.Fatal("storage wrote a file through a symlink outside its root")
	}
	if _, err := os.Stat(filepath.Join(outside, "created.txt")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("storage created a file outside its root: %v", err)
	}
}

func TestStorageEnforcesExact25MiBLimit(t *testing.T) {
	storage, err := NewStorage(t.TempDir())
	if err != nil {
		t.Fatalf("create storage: %v", err)
	}

	acceptedPath := "properties/" + uuid.NewString() + "/documents/max-minus-one.bin"
	acceptedSize := MaxFileSize - 1
	size, err := storage.Save(acceptedPath, bytes.NewReader(make([]byte, acceptedSize)), MaxFileSize)
	if err != nil || size != acceptedSize {
		t.Fatalf("file just below the 25 MiB threshold was not accepted: size=%d err=%v", size, err)
	}
	if err := storage.Remove(acceptedPath); err != nil {
		t.Fatalf("remove exact-limit fixture: %v", err)
	}

	rejectedPath := "properties/" + uuid.NewString() + "/documents/exact-limit.bin"
	_, err = storage.Save(rejectedPath, io.LimitReader(bytes.NewReader(make([]byte, MaxFileSize)), MaxFileSize), MaxFileSize)
	if !errors.Is(err, ErrFileTooLarge) {
		t.Fatalf("file exactly at the Multer threshold was not rejected: %v", err)
	}
	if _, err := storage.Open(rejectedPath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("partial oversized file was not removed: %v", err)
	}
}
