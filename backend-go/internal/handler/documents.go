package handler

import (
	"errors"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"strings"

	"controle-facil/backend-go/internal/documents"
	"controle-facil/backend-go/internal/model"

	"github.com/gin-gonic/gin"
)

type DocumentsHandler struct {
	documents *documents.Service
}

func NewDocumentsHandler(service *documents.Service) *DocumentsHandler {
	return &DocumentsHandler{documents: service}
}

func (h *DocumentsHandler) List(c *gin.Context) {
	result, err := h.documents.ListForProperty(c.Request.Context(), c.Param("id"))
	if err != nil {
		writeDocumentError(c, err)
		return
	}
	c.JSON(http.StatusOK, result)
}

func (h *DocumentsHandler) Create(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, documents.MaxFileSize+(1<<20))
	parseErr := c.Request.ParseMultipartForm(documents.MaxFileSize + (1 << 20))
	if c.Request.MultipartForm != nil {
		defer c.Request.MultipartForm.RemoveAll()
	}
	if parseErr != nil {
		writeMultipartError(c, parseErr)
		return
	}

	form := c.Request.MultipartForm
	input := model.DocumentCreate{}
	input.Type, _ = multipartValue(form, "type")
	input.Title, input.TitleProvided = multipartValue(form, "title")
	input.Status = multipartOptional(form, "status")
	input.DocumentDate = multipartOptional(form, "documentDate")
	input.Description = multipartOptional(form, "description")
	if err := documents.ValidateCreateInput(&input); err != nil {
		writeDocumentError(c, err)
		return
	}

	file, header, fileErr := c.Request.FormFile("file")
	if fileErr != nil {
		_, err := h.documents.Create(c.Request.Context(), c.Param("id"), input, nil, "", "")
		if err != nil {
			writeDocumentError(c, err)
			return
		}
		writeNestError(c, http.StatusBadRequest, "Selecione um arquivo", "Bad Request")
		return
	}
	if header.Size >= documents.MaxFileSize {
		_ = file.Close()
		writeNestError(c, http.StatusRequestEntityTooLarge, "File too large", "Payload Too Large")
		return
	}
	mimeType := header.Header.Get("Content-Type")
	result, err := h.documents.Create(
		c.Request.Context(),
		c.Param("id"),
		input,
		file,
		header.Filename,
		mimeType,
	)
	closeErr := file.Close()
	if err != nil {
		writeDocumentError(c, err)
		return
	}
	if closeErr != nil {
		writeInternalError(c)
		return
	}
	c.Data(http.StatusCreated, "application/json; charset=utf-8", result)
}

func (h *DocumentsHandler) Download(c *gin.Context) {
	download, err := h.documents.Download(c.Request.Context(), c.Param("id"))
	if err != nil {
		writeDocumentError(c, err)
		return
	}
	defer download.File.Close()
	content, err := io.ReadAll(download.File)
	if err != nil {
		writeInternalError(c)
		return
	}
	c.Header("Content-Disposition", documentAttachmentHeader(download.FileName))
	c.Data(http.StatusOK, download.MimeType, content)
}

func documentAttachmentHeader(fileName string) string {
	header := mime.FormatMediaType("attachment", map[string]string{"filename": fileName})
	const prefix = "attachment; filename="
	if strings.HasPrefix(header, prefix) {
		encodedName := strings.TrimPrefix(header, prefix)
		if !strings.HasPrefix(encodedName, `"`) {
			return prefix + `"` + encodedName + `"`
		}
	}
	return header
}

func (h *DocumentsHandler) Update(c *gin.Context) {
	input := model.DocumentUpdate{}
	if err := c.ShouldBindJSON(&input); err != nil {
		writeValidationError(c, []string{"request body must be valid JSON"})
		return
	}
	result, err := h.documents.Update(c.Request.Context(), c.Param("id"), input)
	if err != nil {
		writeDocumentError(c, err)
		return
	}
	c.Data(http.StatusOK, "application/json; charset=utf-8", result)
}

func (h *DocumentsHandler) Delete(c *gin.Context) {
	if err := h.documents.Delete(c.Request.Context(), c.Param("id")); err != nil {
		writeDocumentError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"deleted": true})
}

func multipartValue(form *multipart.Form, name string) (string, bool) {
	if form == nil {
		return "", false
	}
	values, ok := form.Value[name]
	if !ok || len(values) == 0 {
		return "", false
	}
	return values[0], true
}

func multipartOptional(form *multipart.Form, name string) model.Optional[string] {
	value, present := multipartValue(form, name)
	if !present {
		return model.Optional[string]{}
	}
	return model.Optional[string]{Set: true, Value: value}
}

func writeMultipartError(c *gin.Context, err error) {
	var maxBytesErr *http.MaxBytesError
	if errors.As(err, &maxBytesErr) || strings.Contains(err.Error(), "request body too large") {
		writeNestError(c, http.StatusRequestEntityTooLarge, "File too large", "Payload Too Large")
		return
	}
	writeValidationError(c, []string{"multipart request must be valid"})
}

func writeDocumentError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, documents.ErrPropertyNotFound):
		writeNestError(c, http.StatusNotFound, "Imóvel não encontrado", "Not Found")
	case errors.Is(err, documents.ErrDocumentNotFound):
		writeNestError(c, http.StatusNotFound, "Documento não encontrado", "Not Found")
	case errors.Is(err, documents.ErrStoredFileNotFound):
		writeNestError(c, http.StatusNotFound, "Arquivo não encontrado no armazenamento", "Not Found")
	case errors.Is(err, documents.ErrFilePathMissing):
		writeNestError(c, http.StatusNotFound, "Arquivo não encontrado", "Not Found")
	case errors.Is(err, documents.ErrNoFile):
		writeNestError(c, http.StatusBadRequest, "Selecione um arquivo", "Bad Request")
	case errors.Is(err, documents.ErrFileTooLarge):
		writeNestError(c, http.StatusRequestEntityTooLarge, "File too large", "Payload Too Large")
	case errors.Is(err, documents.ErrInvalidFileType):
		writeNestError(c, http.StatusBadRequest, "Tipo de arquivo inválido", "Bad Request")
	default:
		var validationErr *documents.ValidationError
		if errors.As(err, &validationErr) {
			writeValidationError(c, validationErr.Messages)
			return
		}
		if errors.Is(err, documents.ErrInvalidPath) {
			writeNestError(c, http.StatusBadRequest, "Caminho de arquivo inválido", "Bad Request")
			return
		}
		writeInternalError(c)
	}
}
