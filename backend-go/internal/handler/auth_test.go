package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"controle-facil/backend-go/internal/model"
	"controle-facil/backend-go/internal/repository"
	"controle-facil/backend-go/internal/security"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgconn"
	"golang.org/x/crypto/bcrypt"
)

type fakeUserStore struct {
	user        model.User
	createArgs  repository.CreateUserParams
	updateArgs  repository.UpdateUserParams
	createError error
}

func (s *fakeUserStore) ByEmail(_ context.Context, email string) (model.User, error) {
	if email != s.user.Email {
		return model.User{}, repository.ErrUserNotFound
	}
	return s.user, nil
}

func (s *fakeUserStore) ByID(_ context.Context, id string) (model.User, error) {
	if id != s.user.ID {
		return model.User{}, repository.ErrUserNotFound
	}
	return s.user, nil
}

func (s *fakeUserStore) List(context.Context) ([]model.User, error) {
	return []model.User{s.user}, nil
}

func (s *fakeUserStore) Create(_ context.Context, params repository.CreateUserParams) (model.User, error) {
	s.createArgs = params
	if s.createError != nil {
		return model.User{}, s.createError
	}
	return model.User{
		ID: "user-2", Name: params.Name, Email: params.Email,
		Role: "INVESTIDOR", Active: true,
		CreatedAt: time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC),
		UpdatedAt: time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC),
	}, nil
}

func (s *fakeUserStore) Update(_ context.Context, params repository.UpdateUserParams) (model.User, error) {
	s.updateArgs = params
	if params.ID != s.user.ID {
		return model.User{}, repository.ErrUserNotFound
	}
	user := s.user
	if params.Active != nil {
		user.Active = *params.Active
	}
	if params.Name != nil {
		user.Name = *params.Name
	}
	return user, nil
}

func TestLoginReturnsNestCompatibleBearerTokenResponse(t *testing.T) {
	gin.SetMode(gin.TestMode)
	passwordHash, err := bcrypt.GenerateFromPassword([]byte("secret-password"), bcrypt.DefaultCost)
	if err != nil {
		t.Fatal(err)
	}
	store := &fakeUserStore{user: model.User{
		ID: "user-1", Name: "Administrador", Email: "admin@example.com",
		Role: "ADMIN", Active: true, Password: string(passwordHash),
	}}
	manager := security.NewJWTManager("test-secret")
	router := NewRouter(store, manager)
	request := httptest.NewRequest(http.MethodPost, "/auth/login", strings.NewReader(
		`{"email":"ADMIN@example.com","password":"secret-password","ignored":"value"}`,
	))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()

	router.ServeHTTP(response, request)

	if response.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", response.Code, response.Body.String())
	}
	var body model.AuthResponse
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if body.User.ID != store.user.ID || body.User.Email != store.user.Email || body.AccessToken == "" {
		t.Fatalf("unexpected login response: %+v", body)
	}
	claims, err := manager.Verify(body.AccessToken)
	if err != nil || claims.Subject != store.user.ID {
		t.Fatalf("expected valid user token, claims=%+v err=%v", claims, err)
	}
}

func TestLoginRejectsMissingPasswordAsValidationError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := NewRouter(&fakeUserStore{}, security.NewJWTManager("test-secret"))
	request := httptest.NewRequest(http.MethodPost, "/auth/login", strings.NewReader(`{"email":"admin@example.com"}`))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()

	router.ServeHTTP(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for missing password, got %d", response.Code)
	}
}

func TestRegisterNormalizesFieldsAndHashesPassword(t *testing.T) {
	gin.SetMode(gin.TestMode)
	store := &fakeUserStore{}
	router := NewRouter(store, security.NewJWTManager("test-secret"))
	request := httptest.NewRequest(http.MethodPost, "/auth/register", strings.NewReader(
		`{"name":"  Maria Silva  ","email":"MARIA@example.com","password":"secure-pass"}`,
	))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()

	router.ServeHTTP(response, request)

	if response.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", response.Code, response.Body.String())
	}
	if store.createArgs.Name != "Maria Silva" || store.createArgs.Email != "maria@example.com" {
		t.Fatalf("fields were not normalized: %+v", store.createArgs)
	}
	if err := bcrypt.CompareHashAndPassword([]byte(store.createArgs.PasswordHash), []byte("secure-pass")); err != nil {
		t.Fatalf("password was not stored as a compatible bcrypt hash: %v", err)
	}
	if strings.Contains(response.Body.String(), "password") {
		t.Fatalf("response leaked a password field: %s", response.Body.String())
	}
	if strings.Contains(response.Body.String(), "createdAt") || strings.Contains(response.Body.String(), "updatedAt") {
		t.Fatalf("registration response must match the NestJS field set: %s", response.Body.String())
	}
	assertJSONFields(t, response.Body.Bytes(), "id", "name", "email", "role", "active")
}

func TestRegisterMapsDuplicateEmailToConflict(t *testing.T) {
	gin.SetMode(gin.TestMode)
	store := &fakeUserStore{createError: &pgconn.PgError{Code: "23505"}}
	router := NewRouter(store, security.NewJWTManager("test-secret"))
	request := httptest.NewRequest(http.MethodPost, "/auth/register", strings.NewReader(
		`{"name":"Maria","email":"maria@example.com","password":"secure-pass"}`,
	))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()

	router.ServeHTTP(response, request)

	if response.Code != http.StatusConflict {
		t.Fatalf("expected 409 for duplicate email, got %d: %s", response.Code, response.Body.String())
	}
}

func TestUsersRequireBearerTokenAndDeleteDeactivates(t *testing.T) {
	gin.SetMode(gin.TestMode)
	store := &fakeUserStore{user: model.User{
		ID: "user-1", Name: "Maria", Active: true,
		CreatedAt: time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC),
		UpdatedAt: time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC),
	}}
	manager := security.NewJWTManager("test-secret")
	router := NewRouter(store, manager)

	unauthenticated := httptest.NewRecorder()
	router.ServeHTTP(unauthenticated, httptest.NewRequest(http.MethodGet, "/users", nil))
	if unauthenticated.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 without bearer token, got %d", unauthenticated.Code)
	}

	token, err := manager.Issue("user-1", "maria@example.com", "INVESTIDOR")
	if err != nil {
		t.Fatal(err)
	}
	lowercaseScheme := httptest.NewRecorder()
	lowercaseRequest := httptest.NewRequest(http.MethodGet, "/users", nil)
	lowercaseRequest.Header.Set("Authorization", "bearer "+token)
	router.ServeHTTP(lowercaseScheme, lowercaseRequest)
	if lowercaseScheme.Code != http.StatusUnauthorized {
		t.Fatalf("expected Nest-compatible case-sensitive bearer scheme, got %d", lowercaseScheme.Code)
	}

	request := httptest.NewRequest(http.MethodDelete, "/users/user-1", nil)
	request.Header.Set("Authorization", "Bearer "+token)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	if response.Code != http.StatusOK || store.updateArgs.Active == nil || *store.updateArgs.Active {
		t.Fatalf("delete must soft-deactivate the user: status=%d params=%+v", response.Code, store.updateArgs)
	}
	if strings.Contains(response.Body.String(), "createdAt") || strings.Contains(response.Body.String(), "updatedAt") {
		t.Fatalf("user mutation response must match the NestJS field set: %s", response.Body.String())
	}
	assertJSONFields(t, response.Body.Bytes(), "id", "name", "email", "role", "active")
}

func assertJSONFields(t *testing.T, body []byte, expected ...string) {
	t.Helper()
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(body, &fields); err != nil {
		t.Fatalf("decode JSON response fields: %v", err)
	}
	if len(fields) != len(expected) {
		t.Fatalf("expected fields %v, got %v", expected, fields)
	}
	for _, name := range expected {
		if _, exists := fields[name]; !exists {
			t.Errorf("expected response field %q", name)
		}
	}
}
