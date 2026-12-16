package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf16"

	"controle-facil/backend-go/internal/model"
	"controle-facil/backend-go/internal/repository"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

var (
	eventTypes = []string{
		"NOTE", "STATUS_CHANGE", "DOCUMENT", "POSSESSION", "REGULARIZATION",
		"EXPENSE", "SALE", "OTHER", "ANALISE", "LANCE", "ARREMATACAO",
		"PAGAMENTO", "FGTS", "FINANCIAMENTO", "ITBI", "CARTORIO", "REFORMA",
		"DOCUMENTO", "REGULARIZACAO", "POSSE", "DESPESA", "VENDA", "OUTRO",
	}
	checklistStatuses      = []string{"PENDENTE", "EM_ANDAMENTO", "CONCLUIDO", "NAO_APLICAVEL"}
	regularizationStatuses = []string{
		"NOT_STARTED", "IN_PROGRESS", "COMPLETED", "BLOCKED",
		"PENDENTE", "EM_ANDAMENTO", "CONCLUIDA", "BLOQUEADA",
	}
	regularizationCategories = []string{
		"CAIXA", "CARTORIO", "PREFEITURA", "ITBI", "CONDOMINIO",
		"DOCUMENTACAO", "JURIDICO", "OUTROS",
	}
	regularizationTaskStatuses = []string{"PENDING", "IN_PROGRESS", "COMPLETED", "BLOCKED", "CANCELLED"}
	possessionStatuses         = []string{"NOT_TAKEN", "PENDING", "TAKEN", "DISPUTED", "VACANT"}
	occupationStatuses         = []string{"UNKNOWN", "VACANT", "OCCUPIED", "FORMER_OWNER", "TENANT", "THIRD_PARTY", "DISPUTED"}
)

type EventsHandler struct {
	events repository.EventStore
}

func NewEventsHandler(events repository.EventStore) *EventsHandler {
	return &EventsHandler{events: events}
}

func (h *EventsHandler) List(c *gin.Context) {
	result, err := h.events.ListForProperty(c.Request.Context(), c.Param("id"))
	if err != nil {
		writePhase8Error(c, err, repository.ErrPropertyNotFound, "Imóvel não encontrado")
		return
	}
	c.Data(http.StatusOK, "application/json; charset=utf-8", result)
}

func (h *EventsHandler) Create(c *gin.Context) {
	fields, err := readJSONFields(c)
	if err != nil || fields == nil {
		writeValidationError(c, []string{"request body must be valid JSON"})
		return
	}
	input, messages := readEventInput(fields)
	if len(messages) > 0 {
		writeValidationError(c, messages)
		return
	}
	userID, _ := c.Get("userID")
	actor, _ := userID.(string)
	result, err := h.events.Create(c.Request.Context(), c.Param("id"), actor, input)
	if err != nil {
		writePhase8Error(c, err, repository.ErrPropertyNotFound, "Imóvel não encontrado")
		return
	}
	c.Data(http.StatusCreated, "application/json; charset=utf-8", result)
}

type ChecklistsHandler struct {
	checklists repository.ChecklistStore
}

func NewChecklistsHandler(checklists repository.ChecklistStore) *ChecklistsHandler {
	return &ChecklistsHandler{checklists: checklists}
}

func (h *ChecklistsHandler) Ensure(c *gin.Context) {
	var result json.RawMessage
	var err error
	if c.GetString("currentUserRole") == "CONSULTA" {
		result, err = h.checklists.FindForProperty(c.Request.Context(), c.Param("id"))
	} else {
		result, err = h.checklists.Ensure(c.Request.Context(), c.Param("id"))
	}
	if err != nil {
		writePhase8Error(c, err, repository.ErrPropertyNotFound, "Imóvel não encontrado")
		return
	}
	c.Data(http.StatusOK, "application/json; charset=utf-8", result)
}

func (h *ChecklistsHandler) AddItem(c *gin.Context) {
	fields, err := readJSONFields(c)
	if err != nil || fields == nil {
		writeValidationError(c, []string{"request body must be valid JSON"})
		return
	}
	input, messages := readChecklistItemCreateInput(fields)
	if len(messages) > 0 {
		writeValidationError(c, messages)
		return
	}
	result, err := h.checklists.AddItem(c.Request.Context(), c.Param("id"), input)
	if err != nil {
		if errors.Is(err, repository.ErrActiveUserNotFound) {
			writeNestError(c, http.StatusNotFound, "Usuário ativo não encontrado", "Not Found")
			return
		}
		writePhase8Error(c, err, repository.ErrPropertyNotFound, "Imóvel não encontrado")
		return
	}
	c.Data(http.StatusCreated, "application/json; charset=utf-8", result)
}

func (h *ChecklistsHandler) UpdateItem(c *gin.Context) {
	fields, err := readJSONFields(c)
	if err != nil || fields == nil {
		writeValidationError(c, []string{"request body must be valid JSON"})
		return
	}
	input, messages := readChecklistItemUpdateInput(fields)
	if len(messages) > 0 {
		writeValidationError(c, messages)
		return
	}
	result, err := h.checklists.UpdateItem(c.Request.Context(), c.Param("itemId"), input)
	if errors.Is(err, repository.ErrActiveUserNotFound) {
		writeNestError(c, http.StatusNotFound, "Usuário ativo não encontrado", "Not Found")
		return
	}
	if errors.Is(err, repository.ErrChecklistItemNotFound) {
		writeNestError(c, http.StatusNotFound, "Item do checklist não encontrado", "Not Found")
		return
	}
	if err != nil {
		writeInternalError(c)
		return
	}
	c.Data(http.StatusOK, "application/json; charset=utf-8", result)
}

type RegularizationHandler struct {
	regularization repository.RegularizationStore
}

func NewRegularizationHandler(regularization repository.RegularizationStore) *RegularizationHandler {
	return &RegularizationHandler{regularization: regularization}
}

func (h *RegularizationHandler) FindForProperty(c *gin.Context) {
	result, err := h.regularization.FindForProperty(c.Request.Context(), c.Param("id"))
	if err != nil {
		writePhase8Error(c, err, repository.ErrPropertyNotFound, "Imóvel não encontrado")
		return
	}
	c.Data(http.StatusOK, "application/json; charset=utf-8", result)
}

func (h *RegularizationHandler) CreateForProperty(c *gin.Context) {
	fields, err := readJSONFields(c)
	if err != nil || fields == nil {
		writeValidationError(c, []string{"request body must be valid JSON"})
		return
	}
	input, messages := readRegularizationInput(fields)
	if len(messages) > 0 {
		writeValidationError(c, messages)
		return
	}
	result, err := h.regularization.CreateForProperty(c.Request.Context(), c.Param("id"), input)
	if err != nil {
		writePhase8Error(c, err, repository.ErrPropertyNotFound, "Imóvel não encontrado")
		return
	}
	c.Data(http.StatusCreated, "application/json; charset=utf-8", result)
}

func (h *RegularizationHandler) Update(c *gin.Context) {
	fields, err := readJSONFields(c)
	if err != nil || fields == nil {
		writeValidationError(c, []string{"request body must be valid JSON"})
		return
	}
	input, messages := readRegularizationInput(fields)
	if len(messages) > 0 {
		writeValidationError(c, messages)
		return
	}
	result, err := h.regularization.Update(c.Request.Context(), c.Param("regularizationId"), input)
	if errors.Is(err, repository.ErrRegularizationNotFound) {
		writeNestError(c, http.StatusNotFound, "Regularização não encontrada", "Not Found")
		return
	}
	if err != nil {
		writeInternalError(c)
		return
	}
	c.Data(http.StatusOK, "application/json; charset=utf-8", result)
}

func (h *RegularizationHandler) FindTasksForProperty(c *gin.Context) {
	result, err := h.regularization.FindTasksForProperty(c.Request.Context(), c.Param("id"))
	if err != nil {
		writePhase8Error(c, err, repository.ErrPropertyNotFound, "Imóvel não encontrado")
		return
	}
	c.Data(http.StatusOK, "application/json; charset=utf-8", result)
}

func (h *RegularizationHandler) AddTask(c *gin.Context) {
	fields, err := readJSONFields(c)
	if err != nil || fields == nil {
		writeValidationError(c, []string{"request body must be valid JSON"})
		return
	}
	input, messages := readRegularizationTaskCreateInput(fields)
	if len(messages) > 0 {
		writeValidationError(c, messages)
		return
	}
	result, err := h.regularization.AddTask(c.Request.Context(), c.Param("id"), input)
	if errors.Is(err, repository.ErrActiveUserNotFound) {
		writeNestError(c, http.StatusNotFound, "Usuário ativo não encontrado", "Not Found")
		return
	}
	if errors.Is(err, repository.ErrPropertyNotFound) {
		writeNestError(c, http.StatusNotFound, "Imóvel não encontrado", "Not Found")
		return
	}
	if err != nil {
		writeInternalError(c)
		return
	}
	c.Data(http.StatusCreated, "application/json; charset=utf-8", result)
}

func (h *RegularizationHandler) UpdateTask(c *gin.Context) {
	fields, err := readJSONFields(c)
	if err != nil || fields == nil {
		writeValidationError(c, []string{"request body must be valid JSON"})
		return
	}
	input, messages := readRegularizationTaskUpdateInput(fields)
	if len(messages) > 0 {
		writeValidationError(c, messages)
		return
	}
	result, err := h.regularization.UpdateTask(c.Request.Context(), c.Param("taskId"), input)
	if errors.Is(err, repository.ErrActiveUserNotFound) {
		writeNestError(c, http.StatusNotFound, "Usuário ativo não encontrado", "Not Found")
		return
	}
	if errors.Is(err, repository.ErrRegularizationTaskNotFound) {
		writeNestError(c, http.StatusNotFound, "Tarefa de regularização não encontrada", "Not Found")
		return
	}
	if err != nil {
		writeInternalError(c)
		return
	}
	c.Data(http.StatusOK, "application/json; charset=utf-8", result)
}

type PossessionHandler struct {
	possession repository.PossessionStore
}

func NewPossessionHandler(possession repository.PossessionStore) *PossessionHandler {
	return &PossessionHandler{possession: possession}
}

func (h *PossessionHandler) FindForProperty(c *gin.Context) {
	result, err := h.possession.FindForProperty(c.Request.Context(), c.Param("id"))
	if err != nil {
		writePhase8Error(c, err, repository.ErrPropertyNotFound, "Imóvel não encontrado")
		return
	}
	c.Data(http.StatusOK, "application/json; charset=utf-8", result)
}

func (h *PossessionHandler) CreateForProperty(c *gin.Context) {
	fields, err := readJSONFields(c)
	if err != nil || fields == nil {
		writeValidationError(c, []string{"request body must be valid JSON"})
		return
	}
	input, messages := readPossessionInput(fields)
	if len(messages) > 0 {
		writeValidationError(c, messages)
		return
	}
	result, err := h.possession.CreateForProperty(c.Request.Context(), c.Param("id"), input)
	if err != nil {
		writePhase8Error(c, err, repository.ErrPropertyNotFound, "Imóvel não encontrado")
		return
	}
	c.Data(http.StatusCreated, "application/json; charset=utf-8", result)
}

func (h *PossessionHandler) Update(c *gin.Context) {
	fields, err := readJSONFields(c)
	if err != nil || fields == nil {
		writeValidationError(c, []string{"request body must be valid JSON"})
		return
	}
	input, messages := readPossessionInput(fields)
	if len(messages) > 0 {
		writeValidationError(c, messages)
		return
	}
	result, err := h.possession.Update(c.Request.Context(), c.Param("possessionId"), input)
	if errors.Is(err, repository.ErrPossessionNotFound) {
		writeNestError(c, http.StatusNotFound, "Registro de posse não encontrado", "Not Found")
		return
	}
	if err != nil {
		writeInternalError(c)
		return
	}
	c.Data(http.StatusOK, "application/json; charset=utf-8", result)
}

func readEventInput(fields map[string]json.RawMessage) (model.EventInput, []string) {
	messages := make([]string, 0)
	input := model.EventInput{}
	enumMessage := "type must be one of the following values: " + strings.Join(eventTypes, ", ")
	input.Type = readPhase8Enum(fields, "type", eventTypes, true, enumMessage, &messages)
	input.Title = readPhase8String(fields, "title", true, false, 200, &messages)
	input.Description = readPhase8String(fields, "description", false, false, 2000, &messages)
	input.EventDate = readPhase8Date(fields, "eventDate", false, &messages)
	return input, messages
}

func readChecklistItemCreateInput(fields map[string]json.RawMessage) (model.ChecklistItemCreateInput, []string) {
	messages := make([]string, 0)
	input := model.ChecklistItemCreateInput{}
	input.Phase = readPhase8String(fields, "phase", true, true, 0, &messages)
	input.Stage = readPhase8String(fields, "stage", true, true, 0, &messages)
	input.Task = readPhase8String(fields, "task", true, true, 0, &messages)
	input.Responsible = readPhase8String(fields, "responsible", false, false, 0, &messages)
	input.ResponsibleUserID = readPhase8UUID(fields, "responsibleUserId", &messages)
	input.DueDate = readPhase8Date(fields, "dueDate", true, &messages)
	input.Notes = readPhase8String(fields, "notes", false, false, 0, &messages)
	return input, messages
}

func readChecklistItemUpdateInput(fields map[string]json.RawMessage) (model.ChecklistItemUpdateInput, []string) {
	messages := make([]string, 0)
	input := model.ChecklistItemUpdateInput{}
	enumMessage := "status must be one of the following values: " + strings.Join(checklistStatuses, ", ")
	input.Status = readPhase8Enum(fields, "status", checklistStatuses, false, enumMessage, &messages)
	input.Responsible = readPhase8String(fields, "responsible", false, false, 0, &messages)
	input.ResponsibleUserID = readPhase8UUID(fields, "responsibleUserId", &messages)
	input.DueDate = readPhase8Date(fields, "dueDate", true, &messages)
	input.Notes = readPhase8String(fields, "notes", false, false, 0, &messages)
	return input, messages
}

func readRegularizationInput(fields map[string]json.RawMessage) (model.RegularizationInput, []string) {
	messages := make([]string, 0)
	input := model.RegularizationInput{}
	enumMessage := "status must be one of the following values: " + strings.Join(regularizationStatuses, ", ")
	input.Status = readPhase8Enum(fields, "status", regularizationStatuses, false, enumMessage, &messages)
	input.StartedAt = readPhase8Date(fields, "startedAt", false, &messages)
	input.CompletedAt = readPhase8Date(fields, "completedAt", false, &messages)
	input.Notes = readPhase8String(fields, "notes", false, false, 2000, &messages)
	return input, messages
}

func readRegularizationTaskCreateInput(fields map[string]json.RawMessage) (model.RegularizationTaskCreateInput, []string) {
	messages := make([]string, 0)
	input := model.RegularizationTaskCreateInput{}
	categoryMessage := "category must be one of the following values: " + strings.Join(regularizationCategories, ", ")
	input.Category = readPhase8Enum(fields, "category", regularizationCategories, false, categoryMessage, &messages)
	input.Title = readPhase8String(fields, "title", true, false, 200, &messages)
	input.Description = readPhase8String(fields, "description", false, false, 2000, &messages)
	input.Responsible = readPhase8String(fields, "responsible", false, false, 120, &messages)
	input.ResponsibleUserID = readPhase8UUID(fields, "responsibleUserId", &messages)
	input.DueDate = readPhase8Date(fields, "dueDate", false, &messages)
	input.Cost = readPhase8Cost(fields, "cost", &messages)
	input.Notes = readPhase8String(fields, "notes", false, false, 2000, &messages)
	return input, messages
}

func readRegularizationTaskUpdateInput(fields map[string]json.RawMessage) (model.RegularizationTaskUpdateInput, []string) {
	messages := make([]string, 0)
	input := model.RegularizationTaskUpdateInput{}
	categoryMessage := "category must be one of the following values: " + strings.Join(regularizationCategories, ", ")
	statusMessage := "status must be one of the following values: " + strings.Join(regularizationTaskStatuses, ", ")
	input.Category = readPhase8Enum(fields, "category", regularizationCategories, false, categoryMessage, &messages)
	input.Title = readPhase8String(fields, "title", false, false, 200, &messages)
	input.Description = readPhase8String(fields, "description", false, false, 2000, &messages)
	input.Responsible = readPhase8String(fields, "responsible", false, false, 120, &messages)
	input.ResponsibleUserID = readPhase8UUID(fields, "responsibleUserId", &messages)
	input.DueDate = readPhase8Date(fields, "dueDate", false, &messages)
	input.Cost = readPhase8Cost(fields, "cost", &messages)
	input.Notes = readPhase8String(fields, "notes", false, false, 2000, &messages)
	input.Status = readPhase8Enum(fields, "status", regularizationTaskStatuses, false, statusMessage, &messages)
	return input, messages
}

func readPossessionInput(fields map[string]json.RawMessage) (model.PossessionInput, []string) {
	messages := make([]string, 0)
	input := model.PossessionInput{}
	statusMessage := "status must be one of the following values: " + strings.Join(possessionStatuses, ", ")
	occupationMessage := "occupationStatus must be one of the following values: " + strings.Join(occupationStatuses, ", ")
	input.Status = readPhase8Enum(fields, "status", possessionStatuses, false, statusMessage, &messages)
	input.OccupationStatus = readPhase8Enum(fields, "occupationStatus", occupationStatuses, false, occupationMessage, &messages)
	input.PossessionDate = readPhase8Date(fields, "possessionDate", false, &messages)
	input.KeyReceivedDate = readPhase8Date(fields, "keyReceivedDate", false, &messages)
	input.InspectionDate = readPhase8Date(fields, "inspectionDate", false, &messages)
	input.Notes = readPhase8String(fields, "notes", false, false, 2000, &messages)
	return input, messages
}

func readPhase8Enum(fields map[string]json.RawMessage, name string, allowed []string, required bool, message string, messages *[]string) model.Optional[string] {
	value := model.Optional[string]{}
	raw, exists := fields[name]
	if !exists {
		if required {
			*messages = append(*messages, message)
		}
		return value
	}
	value.Set = true
	if strings.TrimSpace(string(raw)) == "null" {
		value.Null = true
		return value
	}
	if err := json.Unmarshal(raw, &value.Value); err != nil || !oneOf(value.Value, allowed...) {
		*messages = append(*messages, message)
	}
	return value
}

func readPhase8String(fields map[string]json.RawMessage, name string, required, notEmpty bool, maxLength int, messages *[]string) model.Optional[string] {
	value := model.Optional[string]{}
	raw, exists := fields[name]
	if !exists {
		if required {
			*messages = append(*messages, name+" must be a string")
		}
		return value
	}
	value.Set = true
	if strings.TrimSpace(string(raw)) == "null" {
		value.Null = true
		if required {
			*messages = append(*messages, name+" must be a string")
		}
		return value
	}
	if err := json.Unmarshal(raw, &value.Value); err != nil {
		*messages = append(*messages, name+" must be a string")
		return value
	}
	if notEmpty && value.Value == "" {
		*messages = append(*messages, name+" should not be empty")
	}
	if maxLength > 0 && len(utf16.Encode([]rune(value.Value))) > maxLength {
		*messages = append(*messages, fmt.Sprintf("%s must be shorter than or equal to %d characters", name, maxLength))
	}
	return value
}

func readPhase8UUID(fields map[string]json.RawMessage, name string, messages *[]string) model.Optional[string] {
	value := readPhase8String(fields, name, false, false, 0, messages)
	if !value.Set || value.Null {
		return value
	}
	parsed, err := uuid.Parse(value.Value)
	if err != nil || len(value.Value) != 36 || parsed.String() != strings.ToLower(value.Value) {
		*messages = append(*messages, name+" must be a UUID")
	}
	return value
}

func readPhase8Date(fields map[string]json.RawMessage, name string, isoString bool, messages *[]string) model.Optional[time.Time] {
	value := model.Optional[time.Time]{}
	raw, exists := fields[name]
	if !exists {
		return value
	}
	value.Set = true
	if strings.TrimSpace(string(raw)) == "null" {
		value.Null = true
		return value
	}
	var dateString string
	if err := json.Unmarshal(raw, &dateString); err != nil {
		*messages = append(*messages, phase8DateError(name, isoString))
		return value
	}
	parsed, err := parsePhase8Date(dateString)
	if err != nil {
		*messages = append(*messages, phase8DateError(name, isoString))
		return value
	}
	value.Value = parsed
	return value
}

func phase8DateError(name string, isoString bool) string {
	if isoString {
		return name + " must be a valid ISO 8601 date string"
	}
	return name + " must be a Date instance"
}

func parsePhase8Date(value string) (time.Time, error) {
	if parsed, err := time.Parse(time.RFC3339Nano, value); err == nil {
		return parsed, nil
	}
	if parsed, err := time.Parse("2006-01-02", value); err == nil {
		return parsed, nil
	}
	for _, layout := range []string{"2006-01-02T15:04:05.999999999", "2006-01-02T15:04:05.999"} {
		if parsed, err := time.ParseInLocation(layout, value, time.Local); err == nil {
			return parsed, nil
		}
	}
	return time.Time{}, errors.New("invalid date")
}

func readPhase8Cost(fields map[string]json.RawMessage, name string, messages *[]string) model.Optional[string] {
	value := model.Optional[string]{}
	raw, exists := fields[name]
	if !exists {
		return value
	}
	value.Set = true
	if strings.TrimSpace(string(raw)) == "null" {
		value.Null = true
		return value
	}
	var rawValue string
	if len(raw) > 0 && raw[0] == '"' {
		if err := json.Unmarshal(raw, &rawValue); err != nil {
			*messages = append(*messages, name+" must be a number conforming to the specified constraints")
			return value
		}
	} else {
		var number json.Number
		if err := json.Unmarshal(raw, &number); err != nil {
			*messages = append(*messages, name+" must be a number conforming to the specified constraints")
			return value
		}
		rawValue = number.String()
	}
	number, err := strconv.ParseFloat(rawValue, 64)
	if err != nil || math.IsNaN(number) || math.IsInf(number, 0) || number < 0 ||
		math.Abs(number*100-math.Round(number*100)) > 1e-8 {
		*messages = append(*messages, name+" must not have more than 2 decimal places")
		return value
	}
	value.Value = strconv.FormatFloat(number, 'f', 2, 64)
	return value
}

func writePhase8Error(c *gin.Context, err error, target error, message string) {
	if errors.Is(err, target) {
		writeNestError(c, http.StatusNotFound, message, "Not Found")
		return
	}
	writeInternalError(c)
}
