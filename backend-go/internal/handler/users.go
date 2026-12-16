package handler

import (
	"errors"
	"net/http"

	"controle-facil/backend-go/internal/model"
	"controle-facil/backend-go/internal/repository"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

type UsersHandler struct {
	users repository.UserStore
}

func NewUsersHandler(users repository.UserStore) *UsersHandler {
	return &UsersHandler{users: users}
}

func (h *UsersHandler) List(c *gin.Context) {
	users, err := h.users.List(c.Request.Context())
	if err != nil {
		writeInternalError(c)
		return
	}
	c.JSON(http.StatusOK, users)
}

func (h *UsersHandler) ListAssignees(c *gin.Context) {
	users, err := h.users.List(c.Request.Context())
	if err != nil {
		writeInternalError(c)
		return
	}
	assignees := make([]model.UserAssigneeResponse, 0, len(users))
	for _, user := range users {
		assignees = append(assignees, model.UserAssigneeResponse{
			ID: user.ID, Name: user.Name, Active: user.Active,
		})
	}
	c.JSON(http.StatusOK, assignees)
}

func (h *UsersHandler) Update(c *gin.Context) {
	var request model.UserUpdateRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		writeValidationError(c, []string{"request body must be a valid JSON object"})
		return
	}
	if request.Password != nil && !validPassword(*request.Password) {
		writeValidationError(c, []string{"password must contain at least 8 characters and at most 72 bytes"})
		return
	}
	params, err := userUpdateParams(c.Param("id"), request)
	if err != nil {
		writeInternalError(c)
		return
	}
	user, err := h.users.Update(c.Request.Context(), params)
	if err != nil {
		h.writeUpdateError(c, err)
		return
	}
	c.JSON(http.StatusOK, user.Response())
}

func (h *UsersHandler) UpdatePassword(c *gin.Context) {
	var request model.PasswordUpdateRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		writeValidationError(c, []string{"request body must be a valid JSON object"})
		return
	}
	if request.Password == nil || !validPassword(*request.Password) {
		writeValidationError(c, []string{"password must contain at least 8 characters and at most 72 bytes"})
		return
	}
	params := repository.UpdateUserParams{ID: c.Param("id")}
	if request.Password != nil && *request.Password != "" {
		passwordHash, err := bcrypt.GenerateFromPassword([]byte(*request.Password), bcrypt.DefaultCost)
		if err != nil {
			writeInternalError(c)
			return
		}
		hash := string(passwordHash)
		params.PasswordHash = &hash
	}
	user, err := h.users.Update(c.Request.Context(), params)
	if err != nil {
		h.writeUpdateError(c, err)
		return
	}
	c.JSON(http.StatusOK, user.Response())
}

func (h *UsersHandler) Remove(c *gin.Context) {
	active := false
	user, err := h.users.Update(c.Request.Context(), repository.UpdateUserParams{
		ID: c.Param("id"), Active: &active,
	})
	if err != nil {
		h.writeUpdateError(c, err)
		return
	}
	c.JSON(http.StatusOK, user.Response())
}

func userUpdateParams(id string, request model.UserUpdateRequest) (repository.UpdateUserParams, error) {
	params := repository.UpdateUserParams{
		ID: id, Name: request.Name, Role: request.Role, Active: request.Active,
	}
	if request.Password == nil || *request.Password == "" {
		return params, nil
	}
	passwordHash, err := bcrypt.GenerateFromPassword([]byte(*request.Password), bcrypt.DefaultCost)
	if err != nil {
		return repository.UpdateUserParams{}, err
	}
	hash := string(passwordHash)
	params.PasswordHash = &hash
	return params, nil
}

func (h *UsersHandler) writeUpdateError(c *gin.Context, err error) {
	if errors.Is(err, repository.ErrUserNotFound) {
		writeNestError(c, http.StatusNotFound, "Usuário não encontrado", "Not Found")
		return
	}
	writeInternalError(c)
}
