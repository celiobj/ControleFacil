package documents

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"os"
	"path"
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf16"

	"controle-facil/backend-go/internal/model"
	"github.com/google/uuid"
)

const MaxFileSize int64 = 25 * 1024 * 1024

var (
	documentTypes = []string{
		"REGISTRY", "AUCTION_NOTICE", "PURCHASE_CONTRACT", "TAX", "CERTIFICATE",
		"PHOTO", "OTHER", "EDITAL", "ANUNCIO_CAIXA", "MATRICULA",
		"CERTIDAO_MATRICULA", "TERMO_ARREMATACAO", "COMPROVANTE_PAGAMENTO",
		"COMPROVANTE_FGTS", "CONTRATO_CAIXA", "ITBI", "COMPROVANTE_ITBI",
		"PROTOCOLO_CARTORIO", "REGISTRO_IMOVEL", "MATRICULA_ATUALIZADA", "IPTU",
		"CONDOMINIO", "VISTORIA", "ORCAMENTO", "NOTA_FISCAL", "FOTO",
		"CONTRATO_VENDA", "OUTRO",
	}
	documentStatuses = []string{
		"PENDING", "VALID", "EXPIRED", "REJECTED", "RECEIVED", "VALIDATED",
		"CANCELLED", "PENDENTE", "RECEBIDO", "VALIDADO", "VENCIDO", "CANCELADO",
	}
)

var (
	ErrPropertyNotFound   = errors.New("property not found")
	ErrDocumentNotFound   = errors.New("document not found")
	ErrFilePathMissing    = errors.New("document file path is missing")
	ErrStoredFileNotFound = errors.New("stored document file not found")
	ErrNoFile             = errors.New("document file is required")
	ErrFileTooLarge       = errors.New("document file exceeds the maximum size")
	ErrInvalidPath        = errors.New("invalid document path")
	ErrInvalidFileType    = errors.New("unsupported or mismatched document file type")
)

type Repository interface {
	PropertyExists(context.Context, string) (bool, error)
	ListDocuments(context.Context, string) ([]json.RawMessage, error)
	CreateDocument(context.Context, model.DocumentCreate) (json.RawMessage, error)
	GetDocument(context.Context, string) (model.DocumentRecord, error)
	UpdateDocument(context.Context, string, model.DocumentUpdate) (json.RawMessage, error)
	DeleteDocument(context.Context, string) error
}

type Service struct {
	repository Repository
	storage    *Storage
}

type ValidationError struct {
	Messages []string
}

func (e *ValidationError) Error() string {
	return strings.Join(e.Messages, ", ")
}

type Download struct {
	File     *os.File
	FileName string
	MimeType string
}

func NewService(repository Repository, uploadDirectory string) (*Service, error) {
	storage, err := NewStorage(uploadDirectory)
	if err != nil {
		return nil, err
	}
	return &Service{repository: repository, storage: storage}, nil
}

func (s *Service) ListForProperty(ctx context.Context, propertyID string) ([]json.RawMessage, error) {
	exists, err := s.repository.PropertyExists(ctx, propertyID)
	if err != nil {
		return nil, fmt.Errorf("check property for document list: %w", err)
	}
	if !exists {
		return nil, ErrPropertyNotFound
	}
	return s.repository.ListDocuments(ctx, propertyID)
}

func (s *Service) Create(
	ctx context.Context,
	propertyID string,
	input model.DocumentCreate,
	source io.Reader,
	originalName string,
	mimeType string,
) (json.RawMessage, error) {
	input.PropertyID = propertyID
	if validationErr := validateCreate(&input); validationErr != nil {
		return nil, validationErr
	}
	exists, err := s.repository.PropertyExists(ctx, propertyID)
	if err != nil {
		return nil, fmt.Errorf("check property for document upload: %w", err)
	}
	if !exists {
		return nil, ErrPropertyNotFound
	}
	if source == nil {
		return nil, ErrNoFile
	}
	propertyUUID, err := uuid.Parse(propertyID)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid property identifier", ErrInvalidPath)
	}

	input.FileName = safeOriginalName(originalName)
	buffered := bufio.NewReader(source)
	head, peekErr := buffered.Peek(512)
	if peekErr != nil && !errors.Is(peekErr, io.EOF) {
		return nil, fmt.Errorf("inspect uploaded file: %w", peekErr)
	}
	claimedType, _, mimeErr := mime.ParseMediaType(mimeType)
	extension := safeExtension(input.FileName)
	expectedType := map[string]string{
		".pdf":  "application/pdf",
		".jpg":  "image/jpeg",
		".jpeg": "image/jpeg",
		".png":  "image/png",
	}[extension]
	if expectedType == "" || mimeErr != nil || claimedType != expectedType || http.DetectContentType(head) != expectedType {
		return nil, ErrInvalidFileType
	}
	diskName := uuid.NewString() + safeExtension(input.FileName)
	input.FilePath = path.Join("properties", propertyUUID.String(), "documents", diskName)
	input.MimeType = expectedType
	input.ID = uuid.NewString()

	size, err := s.storage.Save(input.FilePath, buffered, MaxFileSize)
	if err != nil {
		return nil, err
	}
	input.FileSize = size

	result, err := s.repository.CreateDocument(ctx, input)
	if err == nil {
		return result, nil
	}
	cleanupErr := s.storage.Remove(input.FilePath)
	if cleanupErr != nil {
		return nil, errors.Join(fmt.Errorf("create document record: %w", err), cleanupErr)
	}
	return nil, fmt.Errorf("create document record: %w", err)
}

func (s *Service) Update(
	ctx context.Context,
	documentID string,
	input model.DocumentUpdate,
) (json.RawMessage, error) {
	if validationErr := validateUpdate(&input); validationErr != nil {
		return nil, validationErr
	}
	return s.repository.UpdateDocument(ctx, documentID, input)
}

func (s *Service) Download(ctx context.Context, documentID string) (*Download, error) {
	record, err := s.repository.GetDocument(ctx, documentID)
	if err != nil {
		return nil, err
	}
	if record.FilePath == nil || *record.FilePath == "" {
		return nil, ErrFilePathMissing
	}
	if err := validateStoredDocumentPath(record.PropertyID, *record.FilePath); err != nil {
		return nil, err
	}
	file, err := s.storage.Open(*record.FilePath)
	if errors.Is(err, os.ErrNotExist) {
		return nil, ErrStoredFileNotFound
	}
	if err != nil {
		return nil, err
	}
	fileName := record.Title
	if record.FileName != nil && *record.FileName != "" {
		fileName = *record.FileName
	}
	mimeType := "application/octet-stream"
	if record.MimeType != nil && *record.MimeType != "" {
		mimeType = safeDownloadMIME(fileName, *record.MimeType)
	}
	return &Download{File: file, FileName: safeOriginalName(fileName), MimeType: mimeType}, nil
}

func safeDownloadMIME(fileName, mimeType string) string {
	allowed := map[string]string{
		".pdf": "application/pdf", ".jpg": "image/jpeg",
		".jpeg": "image/jpeg", ".png": "image/png",
	}
	if expected := allowed[safeExtension(fileName)]; expected != "" && mimeType == expected {
		return expected
	}
	return "application/octet-stream"
}

func (s *Service) Delete(ctx context.Context, documentID string) error {
	record, err := s.repository.GetDocument(ctx, documentID)
	if err != nil {
		return err
	}
	if record.FilePath != nil && *record.FilePath != "" {
		if err := validateStoredDocumentPath(record.PropertyID, *record.FilePath); err != nil {
			return err
		}
		if err := s.storage.Remove(*record.FilePath); err != nil {
			return err
		}
	}
	if err := s.repository.DeleteDocument(ctx, documentID); err != nil {
		return fmt.Errorf("delete document record: %w", err)
	}
	return nil
}

func validateStoredDocumentPath(propertyID, value string) error {
	propertyUUID, err := uuid.Parse(propertyID)
	if err != nil {
		return ErrInvalidPath
	}
	parts := strings.Split(strings.ReplaceAll(value, "\\", "/"), "/")
	if len(parts) != 4 || parts[0] != "properties" || parts[1] != propertyUUID.String() ||
		parts[2] != "documents" || parts[3] == "" || parts[3] == "." || parts[3] == ".." {
		return ErrInvalidPath
	}
	return nil
}

func validateCreate(input *model.DocumentCreate) *ValidationError {
	messages := make([]string, 0)
	if !validDocumentType(input.Type) {
		messages = append(messages, enumValidationMessage("type", documentTypes))
	}
	if !input.TitleProvided {
		messages = append(messages, "title must be a string")
	} else if utf16Length(input.Title) > 200 {
		messages = append(messages, "title must be shorter than or equal to 200 characters")
	}
	if input.Status.Set && !input.Status.Null && !validDocumentStatus(input.Status.Value) {
		messages = append(messages, "status must be a valid document status")
	}
	if input.DocumentDate.Set && !input.DocumentDate.Null {
		canonical, err := normalizeDate(input.DocumentDate.Value)
		if err != nil {
			messages = append(messages, "documentDate must be a Date instance")
		} else {
			input.DocumentDate.Value = canonical
		}
	}
	if input.Description.Set && !input.Description.Null {
		if utf16Length(input.Description.Value) > 2000 {
			messages = append(messages, "description must be shorter than or equal to 2000 characters")
		}
	}
	if len(messages) == 0 {
		return nil
	}
	return &ValidationError{Messages: messages}
}

func ValidateCreateInput(input *model.DocumentCreate) error {
	if err := validateCreate(input); err != nil {
		return err
	}
	return nil
}

func validateUpdate(input *model.DocumentUpdate) *ValidationError {
	messages := make([]string, 0)
	if input.Type.Set && !input.Type.Null && !validDocumentType(input.Type.Value) {
		messages = append(messages, enumValidationMessage("type", documentTypes))
	}
	if input.Title.Set && !input.Title.Null && utf16Length(input.Title.Value) > 200 {
		messages = append(messages, "title must be shorter than or equal to 200 characters")
	}
	if input.Status.Set && !input.Status.Null && !validDocumentStatus(input.Status.Value) {
		messages = append(messages, enumValidationMessage("status", documentStatuses))
	}
	if input.DocumentDate.Set && !input.DocumentDate.Null {
		canonical, err := normalizeDate(input.DocumentDate.Value)
		if err != nil {
			messages = append(messages, "documentDate must be a Date instance")
		} else {
			input.DocumentDate.Value = canonical
		}
	}
	if input.Description.Set && !input.Description.Null && utf16Length(input.Description.Value) > 2000 {
		messages = append(messages, "description must be shorter than or equal to 2000 characters")
	}
	if len(messages) == 0 {
		return nil
	}
	return &ValidationError{Messages: messages}
}

func validDocumentType(value string) bool {
	return contains(documentTypes, value)
}

func validDocumentStatus(value string) bool {
	return contains(documentStatuses, value)
}

func contains(values []string, value string) bool {
	for _, candidate := range values {
		if candidate == value {
			return true
		}
	}
	return false
}

func enumValidationMessage(field string, values []string) string {
	return field + " must be one of the following values: " + strings.Join(values, ", ")
}

func normalizeDate(value string) (string, error) {
	layouts := []string{
		time.RFC3339Nano,
		"2006-01-02T15:04:05.999999999",
		"2006-01-02T15:04:05",
		"2006-01-02",
	}
	for _, layout := range layouts {
		parsed, err := time.Parse(layout, value)
		if err == nil {
			return parsed.UTC().Format("2006-01-02T15:04:05.000"), nil
		}
	}
	return "", errors.New("invalid date")
}

var extensionPattern = regexp.MustCompile(`^\.[a-z0-9]{1,10}$`)

func safeExtension(fileName string) string {
	extension := strings.ToLower(path.Ext(fileName))
	if !extensionPattern.MatchString(extension) {
		return ""
	}
	return extension
}

func safeOriginalName(value string) string {
	value = strings.ReplaceAll(value, "\\", "/")
	value = path.Base(value)
	value = strings.Map(func(character rune) rune {
		if unicode.IsControl(character) || strings.ContainsRune(`<>:"|?*`, character) {
			return '_'
		}
		return character
	}, value)
	value = strings.TrimSpace(value)
	if value == "" || value == "." || value == ".." {
		return "documento"
	}

	var builder strings.Builder
	length := 0
	for _, character := range value {
		units := 1
		if character > 0xffff {
			units = 2
		}
		if length+units > 255 {
			break
		}
		builder.WriteRune(character)
		length += units
	}
	result := strings.TrimSpace(builder.String())
	if result == "" || result == "." || result == ".." {
		return "documento"
	}
	return result
}

func utf16Length(value string) int {
	return len(utf16.Encode([]rune(value)))
}
