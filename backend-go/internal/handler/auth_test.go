package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
	"time"

	"controle-facil/backend-go/internal/documents"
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
	createCalls int
	updateCalls int
}

func testSessionVersion(s *fakeUserStore) int64 {
	if s.user.SessionVersion == 0 {
		s.user.SessionVersion = 1
	}
	return s.user.SessionVersion
}

func (s *fakeUserStore) ByEmail(_ context.Context, email string) (model.User, error) {
	testSessionVersion(s)
	if email != s.user.Email {
		return model.User{}, repository.ErrUserNotFound
	}
	return s.user, nil
}

func (s *fakeUserStore) ByID(_ context.Context, id string) (model.User, error) {
	testSessionVersion(s)
	if s.user.ID == "" {
		user := s.user
		user.ID = id
		user.Role = "INVESTIDOR"
		user.Active = true
		return user, nil
	}
	if id != s.user.ID {
		return model.User{}, repository.ErrUserNotFound
	}
	return s.user, nil
}

func (s *fakeUserStore) List(context.Context) ([]model.User, error) {
	return []model.User{s.user}, nil
}

func (s *fakeUserStore) Create(_ context.Context, params repository.CreateUserParams) (model.User, error) {
	s.createCalls++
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
	s.updateCalls++
	s.updateArgs = params
	if params.ID != s.user.ID {
		return model.User{}, repository.ErrUserNotFound
	}
	user := s.user
	if params.PasswordHash != nil ||
		(params.Active != nil && *params.Active != user.Active) ||
		(params.Role != nil && *params.Role != user.Role) {
		user.SessionVersion++
	}
	if params.Active != nil {
		user.Active = *params.Active
	}
	if params.Name != nil {
		user.Name = *params.Name
	}
	if params.Role != nil {
		user.Role = *params.Role
	}
	if params.PasswordHash != nil {
		user.Password = *params.PasswordHash
	}
	user.UpdatedAt = time.Now().UTC()
	s.user = user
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
	router := NewRouterWithStores(store, security.NewJWTManager("test-secret"), RouteStores{}, RouterOptions{
		PublicRegistrationEnabled: true,
	})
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
	router := NewRouterWithStores(store, security.NewJWTManager("test-secret"), RouteStores{}, RouterOptions{
		PublicRegistrationEnabled: true,
	})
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

func TestRegisterIsDisabledByDefault(t *testing.T) {
	gin.SetMode(gin.TestMode)
	store := &fakeUserStore{}
	router := NewRouter(store, security.NewJWTManager("test-secret"))
	request := httptest.NewRequest(http.MethodPost, "/auth/register", strings.NewReader(
		`{"name":"Maria","email":"maria@example.com","password":"secure-pass"}`,
	))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()

	router.ServeHTTP(response, request)

	if response.Code != http.StatusForbidden {
		t.Fatalf("expected 403 when public registration is disabled, got %d", response.Code)
	}
	if store.createCalls != 0 {
		t.Fatal("disabled registration must not create a user")
	}
}

func TestPublicRegistrationCannotCreateAdmin(t *testing.T) {
	gin.SetMode(gin.TestMode)
	store := &fakeUserStore{}
	router := NewRouterWithStores(store, security.NewJWTManager("test-secret"), RouteStores{}, RouterOptions{
		PublicRegistrationEnabled: true,
	})
	request := httptest.NewRequest(http.MethodPost, "/auth/register", strings.NewReader(
		`{"name":"Maria","email":"maria@example.com","password":"secure-pass","role":"ADMIN"}`,
	))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()

	router.ServeHTTP(response, request)

	if response.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", response.Code, response.Body.String())
	}
	var created model.UserResponse
	if err := json.Unmarshal(response.Body.Bytes(), &created); err != nil {
		t.Fatalf("decode created user: %v", err)
	}
	if created.Role != "INVESTIDOR" {
		t.Fatalf("public registration must create an investor, got role %q", created.Role)
	}
}

func TestUsersRequireBearerTokenAndDeleteDeactivates(t *testing.T) {
	gin.SetMode(gin.TestMode)
	store := &fakeUserStore{user: model.User{
		ID: "user-1", Name: "Maria", Role: "ADMIN", Active: true,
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

	token, err := manager.Issue("user-1", "maria@example.com", "ADMIN", testSessionVersion(store))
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

func TestInvestorCannotCreateOrModifyUsers(t *testing.T) {
	gin.SetMode(gin.TestMode)
	store := &fakeUserStore{user: model.User{
		ID: "investor-1", Name: "Investidor", Role: "INVESTIDOR", Active: true,
	}}
	manager := security.NewJWTManager("test-secret")
	token, err := manager.Issue(store.user.ID, "investor@example.com", store.user.Role, testSessionVersion(store))
	if err != nil {
		t.Fatal(err)
	}
	router := NewRouter(store, manager)

	requests := []struct {
		method string
		path   string
		body   string
	}{
		{http.MethodGet, "/users", ""},
		{http.MethodPost, "/users", `{"name":"Novo","email":"novo@example.com","password":"secure-pass"}`},
		{http.MethodPatch, "/users/investor-1", `{"role":"ADMIN"}`},
		{http.MethodPatch, "/users/another-user", `{"role":"ADMIN"}`},
		{http.MethodPatch, "/users/investor-1/password", `{"password":"new-password"}`},
		{http.MethodDelete, "/users/investor-1", ""},
	}
	for _, test := range requests {
		request := httptest.NewRequest(test.method, test.path, strings.NewReader(test.body))
		request.Header.Set("Authorization", "Bearer "+token)
		request.Header.Set("Content-Type", "application/json")
		response := httptest.NewRecorder()

		router.ServeHTTP(response, request)

		if response.Code != http.StatusForbidden {
			t.Errorf("%s %s: expected 403, got %d: %s", test.method, test.path, response.Code, response.Body.String())
		}
	}
	if store.createCalls != 0 || store.updateCalls != 0 {
		t.Fatalf("investor requests reached user mutations: creates=%d updates=%d", store.createCalls, store.updateCalls)
	}
}

func TestConsultaCannotWriteOrManageUsers(t *testing.T) {
	gin.SetMode(gin.TestMode)
	store := &fakeUserStore{user: model.User{ID: "reader", Role: "CONSULTA", Active: true}}
	manager := security.NewJWTManager("test-secret")
	token, err := manager.Issue(store.user.ID, "", store.user.Role, testSessionVersion(store))
	if err != nil {
		t.Fatal(err)
	}
	router := NewRouter(store, manager, &fakePropertyStore{})
	for _, test := range []struct{ method, path string }{
		{http.MethodPost, "/properties"},
		{http.MethodPatch, "/properties/property-1"},
		{http.MethodDelete, "/properties/property-1"},
		{http.MethodPost, "/properties/import/caixa/text"},
		{http.MethodGet, "/users"},
		{http.MethodPost, "/users"},
		{http.MethodPatch, "/users/reader"},
		{http.MethodPatch, "/users/another/password"},
		{http.MethodDelete, "/users/another"},
	} {
		t.Run(test.method+" "+test.path, func(t *testing.T) {
			request := httptest.NewRequest(test.method, test.path, strings.NewReader(`{}`))
			request.Header.Set("Authorization", "Bearer "+token)
			response := httptest.NewRecorder()
			router.ServeHTTP(response, request)
			if response.Code != http.StatusForbidden {
				t.Fatalf("expected 403, got %d", response.Code)
			}
		})
	}
	request := httptest.NewRequest(http.MethodGet, "/properties", nil)
	request.Header.Set("Authorization", "Bearer "+token)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("read-only user should read properties, got %d", response.Code)
	}
}

type readOnlyChecklistStore struct {
	repository.ChecklistStore
	readCalls   int
	ensureCalls int
}

func (s *readOnlyChecklistStore) FindForProperty(context.Context, string) (json.RawMessage, error) {
	s.readCalls++
	return json.RawMessage("null"), nil
}

func (s *readOnlyChecklistStore) Ensure(context.Context, string) (json.RawMessage, error) {
	s.ensureCalls++
	return json.RawMessage(`{"items":[]}`), nil
}

func TestConsultaReadsChecklistWithoutCreatingIt(t *testing.T) {
	gin.SetMode(gin.TestMode)
	users := &fakeUserStore{user: model.User{ID: "reader", Role: "CONSULTA", Active: true}}
	checklists := &readOnlyChecklistStore{}
	manager := security.NewJWTManager("test-secret")
	token, err := manager.Issue(users.user.ID, "", users.user.Role, testSessionVersion(users))
	if err != nil {
		t.Fatal(err)
	}
	router := NewRouterWithStores(users, manager, RouteStores{Checklists: checklists})
	request := httptest.NewRequest(http.MethodGet, "/properties/property-1/checklist", nil)
	request.Header.Set("Authorization", "Bearer "+token)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusOK || response.Body.String() != "null" ||
		checklists.readCalls != 1 || checklists.ensureCalls != 0 {
		t.Fatalf("checklist must be read without initialization: status=%d reads=%d ensures=%d",
			response.Code, checklists.readCalls, checklists.ensureCalls)
	}
}

func TestConsultaCannotAccessAnyRegisteredWriteRoute(t *testing.T) {
	gin.SetMode(gin.TestMode)
	users := &fakeUserStore{user: model.User{ID: "reader", Role: "CONSULTA", Active: true}}
	manager := security.NewJWTManager("test-secret")
	token, err := manager.Issue(users.user.ID, "", users.user.Role, testSessionVersion(users))
	if err != nil {
		t.Fatal(err)
	}
	docs, err := documents.NewService(&handlerDocumentRepository{}, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	financial := repository.NewFinancialRepository(nil)
	router := NewRouterWithStores(users, manager, RouteStores{
		Properties:   repository.NewPropertyRepository(nil),
		Acquisitions: repository.NewAcquisitionRepository(nil),
		Partners:     repository.NewPartnerRepository(nil), Auctions: repository.NewAuctionRepository(nil),
		Expenses: repository.NewExpenseRepository(nil), Renovations: repository.NewRenovationRepository(nil),
		Sales: repository.NewSaleRepository(nil), Financial: financial,
		Scenarios: repository.NewScenarioRepository(nil, financial), Reports: repository.NewDashboardRepository(nil),
		Documents: docs, Events: repository.NewEventRepository(nil), Checklists: repository.NewChecklistRepository(nil),
		Regularization: repository.NewRegularizationRepository(nil), Possession: repository.NewPossessionRepository(nil),
	})
	params := regexp.MustCompile(`:[^/]+`)
	tested := 0
	for _, route := range router.Routes() {
		if route.Method == http.MethodGet || strings.HasPrefix(route.Path, "/auth/") {
			continue
		}
		tested++
		path := params.ReplaceAllString(route.Path, "test-id")
		t.Run(route.Method+" "+route.Path, func(t *testing.T) {
			request := httptest.NewRequest(route.Method, path, strings.NewReader(`{}`))
			request.Header.Set("Authorization", "Bearer "+token)
			response := httptest.NewRecorder()
			router.ServeHTTP(response, request)
			if response.Code != http.StatusForbidden {
				t.Fatalf("expected 403, got %d", response.Code)
			}
		})
	}
	if tested == 0 {
		t.Fatal("no write routes were tested")
	}
}

func TestInvestorCanListOnlyAssigneeDetails(t *testing.T) {
	gin.SetMode(gin.TestMode)
	store := &fakeUserStore{user: model.User{
		ID: "investor-1", Name: "Investidor", Email: "investor@example.com",
		Role: "INVESTIDOR", Active: true,
	}}
	manager := security.NewJWTManager("test-secret")
	token, err := manager.Issue(store.user.ID, store.user.Email, store.user.Role, testSessionVersion(store))
	if err != nil {
		t.Fatal(err)
	}
	router := NewRouter(store, manager)

	request := httptest.NewRequest(http.MethodGet, "/users/assignees", nil)
	request.Header.Set("Authorization", "Bearer "+token)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("expected assignee list to return 200, got %d: %s", response.Code, response.Body.String())
	}
	if strings.Contains(response.Body.String(), "investor@example.com") || strings.Contains(response.Body.String(), "INVESTIDOR") {
		t.Fatalf("assignee list leaked account details: %s", response.Body.String())
	}
}

func TestAdminCanCreateUsersThroughAuthenticatedEndpoint(t *testing.T) {
	gin.SetMode(gin.TestMode)
	store := &fakeUserStore{user: model.User{
		ID: "admin-1", Name: "Admin", Role: "ADMIN", Active: true,
	}}
	manager := security.NewJWTManager("test-secret")
	token, err := manager.Issue(store.user.ID, "admin@example.com", store.user.Role, testSessionVersion(store))
	if err != nil {
		t.Fatal(err)
	}
	router := NewRouter(store, manager)
	request := httptest.NewRequest(http.MethodPost, "/users", strings.NewReader(
		`{"name":"Novo","email":"novo@example.com","password":"secure-pass"}`,
	))
	request.Header.Set("Authorization", "Bearer "+token)
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()

	router.ServeHTTP(response, request)

	if response.Code != http.StatusCreated {
		t.Fatalf("expected admin user creation to return 201, got %d: %s", response.Code, response.Body.String())
	}
	if store.createCalls != 1 {
		t.Fatalf("expected one user creation, got %d", store.createCalls)
	}
}

func TestStaleAdminTokenCannotManageUsersAfterRoleChange(t *testing.T) {
	gin.SetMode(gin.TestMode)
	store := &fakeUserStore{user: model.User{
		ID: "user-1", Name: "Promoted no longer", Role: "INVESTIDOR", Active: true,
	}}
	manager := security.NewJWTManager("test-secret")
	token, err := manager.Issue(store.user.ID, "user@example.com", "ADMIN", testSessionVersion(store))
	if err != nil {
		t.Fatal(err)
	}
	router := NewRouter(store, manager)
	request := httptest.NewRequest(http.MethodDelete, "/users/user-2", nil)
	request.Header.Set("Authorization", "Bearer "+token)
	response := httptest.NewRecorder()

	router.ServeHTTP(response, request)

	if response.Code != http.StatusForbidden {
		t.Fatalf("expected current database role to deny stale admin token, got %d", response.Code)
	}
	if store.updateCalls != 0 {
		t.Fatal("stale admin token must not reach user mutation")
	}
}

func TestPasswordChangeInvalidatesExistingSession(t *testing.T) {
	gin.SetMode(gin.TestMode)
	store := &fakeUserStore{user: model.User{
		ID: "admin-1", Name: "Admin", Role: "ADMIN", Active: true,
		UpdatedAt: time.Now().UTC().Add(-time.Hour),
	}}
	manager := security.NewJWTManager("test-secret")
	token, err := manager.Issue(store.user.ID, "admin@example.com", store.user.Role, testSessionVersion(store))
	if err != nil {
		t.Fatal(err)
	}
	router := NewRouter(store, manager)

	resetRequest := httptest.NewRequest(http.MethodPatch, "/users/admin-1/password", strings.NewReader(
		`{"password":"new-secure-password"}`,
	))
	resetRequest.Header.Set("Authorization", "Bearer "+token)
	resetRequest.Header.Set("Content-Type", "application/json")
	resetResponse := httptest.NewRecorder()
	router.ServeHTTP(resetResponse, resetRequest)
	if resetResponse.Code != http.StatusOK {
		t.Fatalf("expected password reset to succeed, got %d: %s", resetResponse.Code, resetResponse.Body.String())
	}

	followupRequest := httptest.NewRequest(http.MethodGet, "/users/assignees", nil)
	followupRequest.Header.Set("Authorization", "Bearer "+token)
	followupResponse := httptest.NewRecorder()
	router.ServeHTTP(followupResponse, followupRequest)

	if followupResponse.Code != http.StatusUnauthorized {
		t.Fatalf("expected old session to be revoked after password change, got %d", followupResponse.Code)
	}
}

func TestSessionVersionChangesOnlyForSecurityUpdates(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, test := range []struct {
		name       string
		body       string
		wantStatus int
	}{
		{"name", `{"name":"Novo nome"}`, http.StatusOK},
		{"role", `{"role":"INVESTIDOR"}`, http.StatusUnauthorized},
		{"deactivated", `{"active":false}`, http.StatusUnauthorized},
	} {
		t.Run(test.name, func(t *testing.T) {
			store := &fakeUserStore{user: model.User{ID: "admin-1", Role: "ADMIN", Active: true}}
			manager := security.NewJWTManager("test-secret")
			token, err := manager.Issue(store.user.ID, "", store.user.Role, testSessionVersion(store))
			if err != nil {
				t.Fatal(err)
			}
			router := NewRouter(store, manager)
			change := httptest.NewRequest(http.MethodPatch, "/users/admin-1", strings.NewReader(test.body))
			change.Header.Set("Authorization", "Bearer "+token)
			change.Header.Set("Content-Type", "application/json")
			changed := httptest.NewRecorder()
			router.ServeHTTP(changed, change)
			if changed.Code != http.StatusOK {
				t.Fatalf("update returned %d", changed.Code)
			}
			request := httptest.NewRequest(http.MethodGet, "/users/assignees", nil)
			request.Header.Set("Authorization", "Bearer "+token)
			response := httptest.NewRecorder()
			router.ServeHTTP(response, request)
			if response.Code != test.wantStatus {
				t.Fatalf("session after %s: got %d, want %d", test.name, response.Code, test.wantStatus)
			}
		})
	}
}

func TestDeactivatedUserCannotAccessProtectedBusinessRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	store := &fakeUserStore{user: model.User{
		ID: "user-1", Name: "Desativado", Role: "ADMIN", Active: false,
	}}
	manager := security.NewJWTManager("test-secret")
	token, err := manager.Issue(store.user.ID, "user@example.com", store.user.Role, testSessionVersion(store))
	if err != nil {
		t.Fatal(err)
	}
	router := NewRouterWithStores(store, manager, RouteStores{Reports: &fakeReportStore{}})
	request := httptest.NewRequest(http.MethodGet, "/reports/profit", nil)
	request.Header.Set("Authorization", "Bearer "+token)
	response := httptest.NewRecorder()

	router.ServeHTTP(response, request)

	if response.Code != http.StatusUnauthorized {
		t.Fatalf("expected inactive user token to be rejected, got %d: %s", response.Code, response.Body.String())
	}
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
