package handler

import (
	"errors"
	"net/http"
	"regexp"
	"strings"
	"unicode/utf16"

	"controle-facil/backend-go/internal/model"
	"controle-facil/backend-go/internal/repository"

	"github.com/gin-gonic/gin"
	"net/mail"
)

var partnerTypes = []string{"LEILOEIRO", "CORRETOR", "EMPREITEIRA", "COMPRADOR"}
var partnerDomainPattern = regexp.MustCompile(`\.[A-Za-z]{2,}$`)

type PartnersHandler struct {
	partners repository.PartnerStore
}

func NewPartnersHandler(partners repository.PartnerStore) *PartnersHandler {
	return &PartnersHandler{partners: partners}
}

func (h *PartnersHandler) List(c *gin.Context) {
	typeValue, typeProvided := c.GetQuery("type")
	partners, err := h.partners.List(c.Request.Context(), model.PartnerFilters{
		Type: typeValue, TypeProvided: typeProvided, Search: c.Query("search"),
	})
	if err != nil {
		writeInternalError(c)
		return
	}
	c.JSON(http.StatusOK, partners)
}

func (h *PartnersHandler) Create(c *gin.Context) {
	input, messages, ok := readPartnerInput(c, true)
	if !ok {
		writeValidationError(c, messages)
		return
	}
	partner, err := h.partners.Create(c.Request.Context(), input)
	if err != nil {
		writeInternalError(c)
		return
	}
	c.Data(http.StatusCreated, "application/json; charset=utf-8", partner)
}

func (h *PartnersHandler) Update(c *gin.Context) {
	input, messages, ok := readPartnerInput(c, false)
	if !ok {
		writeValidationError(c, messages)
		return
	}
	partner, err := h.partners.Update(c.Request.Context(), c.Param("id"), input)
	if err != nil {
		h.writePartnerError(c, err)
		return
	}
	c.Data(http.StatusOK, "application/json; charset=utf-8", partner)
}

func (h *PartnersHandler) Remove(c *gin.Context) {
	partner, err := h.partners.Remove(c.Request.Context(), c.Param("id"))
	if err != nil {
		h.writePartnerError(c, err)
		return
	}
	c.Data(http.StatusOK, "application/json; charset=utf-8", partner)
}

func (h *PartnersHandler) writePartnerError(c *gin.Context, err error) {
	if errors.Is(err, repository.ErrPartnerNotFound) {
		writeNestError(c, http.StatusNotFound, "Cadastro não encontrado", "Not Found")
		return
	}
	writeInternalError(c)
}

func readPartnerInput(c *gin.Context, create bool) (model.PartnerInput, []string, bool) {
	fields, err := readJSONFields(c)
	if err != nil {
		return model.PartnerInput{}, []string{"request body must be valid JSON"}, false
	}
	var input model.PartnerInput
	var messages []string
	stringFields := []struct {
		name string
		dest *model.Optional[string]
	}{
		{"type", &input.Type}, {"name", &input.Name}, {"document", &input.Document},
		{"email", &input.Email}, {"phone", &input.Phone}, {"company", &input.Company},
		{"notes", &input.Notes},
	}
	for _, field := range stringFields {
		if err := decodeOptionalString(fields, field.name, field.dest); err != nil {
			switch field.name {
			case "type":
			case "email":
				messages = append(messages, "email must be an email")
			default:
				messages = append(messages, err.Error())
			}
		}
	}
	for _, field := range []struct {
		name string
		dest *model.Optional[string]
	}{
		{"document", &input.Document}, {"email", &input.Email},
		{"phone", &input.Phone}, {"company", &input.Company}, {"notes", &input.Notes},
	} {
		if field.dest.Set && !field.dest.Null && field.dest.Value == "" {
			field.dest.Null = true
		}
	}
	if create && (!input.Type.Set || input.Type.Null || !oneOf(input.Type.Value, partnerTypes...)) {
		messages = append(messages, "type must be one of the following values: "+strings.Join(partnerTypes, ", "))
	} else if input.Type.Set && !input.Type.Null && !oneOf(input.Type.Value, partnerTypes...) {
		messages = append(messages, "type must be one of the following values: "+strings.Join(partnerTypes, ", "))
	}
	if create && (!input.Name.Set || input.Name.Null) {
		messages = append(messages, "name must be a string")
	}
	if input.Name.Set && !input.Name.Null && utf16Length(input.Name.Value) > 120 {
		messages = append(messages, "name must be shorter than or equal to 120 characters")
	}
	if input.Document.Set && !input.Document.Null && utf16Length(input.Document.Value) > 18 {
		messages = append(messages, "document must be shorter than or equal to 18 characters")
	}
	if input.Email.Set && !input.Email.Null && !validPartnerEmail(input.Email.Value) {
		messages = append(messages, "email must be an email")
	}
	if input.Phone.Set && !input.Phone.Null && utf16Length(input.Phone.Value) > 30 {
		messages = append(messages, "phone must be shorter than or equal to 30 characters")
	}
	if input.Company.Set && !input.Company.Null && utf16Length(input.Company.Value) > 120 {
		messages = append(messages, "company must be shorter than or equal to 120 characters")
	}
	if len(messages) > 0 {
		return model.PartnerInput{}, messages, false
	}
	return input, nil, true
}

func validPartnerEmail(value string) bool {
	address, err := mail.ParseAddress(value)
	if err != nil || address.Address != value {
		return false
	}
	at := strings.LastIndexByte(value, '@')
	if at < 1 || at == len(value)-1 {
		return false
	}
	return partnerDomainPattern.MatchString(value[at+1:])
}

func utf16Length(value string) int {
	return len(utf16.Encode([]rune(value)))
}
