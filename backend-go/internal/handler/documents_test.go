package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"os"
	"path/filepath"
	"testing"

	"controle-facil/backend-go/internal/documents"
	"controle-facil/backend-go/internal/model"
	"controle-facil/backend-go/internal/repository"
	"controle-facil/backend-go/internal/security"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type handlerDocumentRepository struct {
	propertyExists bool
	createInput    model.DocumentCreate
}

func (r *handlerDocumentRepository) PropertyExists(context.Context, string) (bool, error) {
	return r.propertyExists, nil
}

func (r *handlerDocumentRepository) ListDocuments(context.Context, string) ([]json.RawMessage, error) {
	return []json.RawMessage{}, nil
}

func (r *handlerDocumentRepository) CreateDocument(_ context.Context, input model.DocumentCreate) (json.RawMessage, error) {
	r.createInput = input
	return json.RawMessage(`{"id":"` + input.ID + `"}`), nil
}

func (r *handlerDocumentRepository) GetDocument(context.Context, string) (model.DocumentRecord, error) {
	return model.DocumentRecord{}, documents.ErrDocumentNotFound
}

func (r *handlerDocumentRepository) UpdateDocument(context.Context, string, model.DocumentUpdate) (json.RawMessage, error) {
	return json.RawMessage(`{}`), nil
}

func (r *handlerDocumentRepository) DeleteDocument(context.Context, string) error {
	return nil
}

func TestDocumentUploadRoutePreservesMultipartMetadataAndRequiresAuthentication(t *testing.T) {
	gin.SetMode(gin.TestMode)
	root := t.TempDir()
	documentRepo := &handlerDocumentRepository{propertyExists: true}
	service, err := documents.NewService(documentRepo, root)
	if err != nil {
		t.Fatalf("create document service: %v", err)
	}
	manager := security.NewJWTManager("test-secret")
	router := NewRouterWithStores(&fakeUserStore{}, manager, RouteStores{
		Properties: repository.NewPropertyRepository(nil),
		Documents:  service,
	})
	propertyID := uuid.NewString()

	request, contentType := newDocumentUploadRequest(t, propertyID, "OTHER", "Test file", "%PDF-1.7\n%%EOF", "application/pdf")
	request.Header.Set("Content-Type", contentType)
	unauthenticated := httptest.NewRecorder()
	router.ServeHTTP(unauthenticated, request)
	if unauthenticated.Code != http.StatusUnauthorized {
		t.Fatalf("document upload without bearer token returned %d: %s", unauthenticated.Code, unauthenticated.Body.String())
	}

	unauthenticatedDownload := httptest.NewRecorder()
	router.ServeHTTP(unauthenticatedDownload, httptest.NewRequest(
		http.MethodGet, "/documents/document-1/download", nil,
	))
	if unauthenticatedDownload.Code != http.StatusUnauthorized {
		t.Fatalf("document download without bearer token returned %d", unauthenticatedDownload.Code)
	}
	unauthenticatedDelete := httptest.NewRecorder()
	router.ServeHTTP(unauthenticatedDelete, httptest.NewRequest(http.MethodDelete, "/documents/document-1", nil))
	if unauthenticatedDelete.Code != http.StatusUnauthorized {
		t.Fatalf("document deletion without bearer token returned %d", unauthenticatedDelete.Code)
	}

	token, err := manager.Issue("user-1", "user@example.test", "INVESTIDOR", 1)
	if err != nil {
		t.Fatalf("issue access token: %v", err)
	}
	request, contentType = newDocumentUploadRequest(t, propertyID, "OTHER", "Test file", "%PDF-1.7\n%%EOF", "application/pdf")
	request.Header.Set("Content-Type", contentType)
	request.Header.Set("Authorization", "Bearer "+token)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusCreated {
		t.Fatalf("document upload returned %d: %s", response.Code, response.Body.String())
	}
	if documentRepo.createInput.MimeType != "application/pdf" ||
		documentRepo.createInput.FileName != "sample.pdf" ||
		documentRepo.createInput.FileSize != int64(len("%PDF-1.7\n%%EOF")) {
		t.Fatalf("uploaded metadata was not preserved: %+v", documentRepo.createInput)
	}
	storedPath := filepath.Join(root, filepath.FromSlash(documentRepo.createInput.FilePath))
	content, err := os.ReadFile(storedPath)
	if err != nil || string(content) != "%PDF-1.7\n%%EOF" {
		t.Fatalf("uploaded content was not stored: content=%q err=%v", content, err)
	}

	invalidRequest, invalidType := newDocumentUploadRequest(t, propertyID, "NOT_A_TYPE", "Test file", "x", "application/octet-stream")
	invalidRequest.Header.Set("Content-Type", invalidType)
	invalidRequest.Header.Set("Authorization", "Bearer "+token)
	invalidResponse := httptest.NewRecorder()
	router.ServeHTTP(invalidResponse, invalidRequest)
	if invalidResponse.Code != http.StatusBadRequest {
		t.Fatalf("invalid document type returned %d: %s", invalidResponse.Code, invalidResponse.Body.String())
	}
}

func newDocumentUploadRequest(
	t *testing.T,
	propertyID string,
	documentType string,
	title string,
	content string,
	mimeType string,
) (*http.Request, string) {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	if err := writer.WriteField("type", documentType); err != nil {
		t.Fatalf("write type field: %v", err)
	}
	if err := writer.WriteField("title", title); err != nil {
		t.Fatalf("write title field: %v", err)
	}
	fileHeader := make(textproto.MIMEHeader)
	fileHeader.Set("Content-Disposition", `form-data; name="file"; filename="sample.pdf"`)
	fileHeader.Set("Content-Type", mimeType)
	fileWriter, err := writer.CreatePart(fileHeader)
	if err != nil {
		t.Fatalf("create multipart file field: %v", err)
	}
	if _, err := io.WriteString(fileWriter, content); err != nil {
		t.Fatalf("write multipart file: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close multipart writer: %v", err)
	}
	request := httptest.NewRequest(http.MethodPost, "/properties/"+propertyID+"/documents", &body)
	return request, writer.FormDataContentType()
}
