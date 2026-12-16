package handler

import (
	"errors"
	"net/http"
	"net/mail"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"controle-facil/backend-go/internal/model"
	"controle-facil/backend-go/internal/repository"
	"controle-facil/backend-go/internal/security"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgconn"
	"golang.org/x/crypto/bcrypt"
)

type AuthHandler struct {
	users   repository.UserStore
	tokens  *security.JWTManager
	limiter *security.LoginLimiter
}

var dummyPassword struct {
	once sync.Once
	hash []byte
	err  error
}

func NewAuthHandler(users repository.UserStore, tokens *security.JWTManager) *AuthHandler {
	dummyPassword.once.Do(func() {
		dummyPassword.hash, dummyPassword.err = bcrypt.GenerateFromPassword([]byte("dummy-login-password"), bcrypt.DefaultCost)
	})
	if dummyPassword.err != nil {
		panic(dummyPassword.err)
	}
	return &AuthHandler{users: users, tokens: tokens, limiter: security.NewLoginLimiter()}
}

func (h *AuthHandler) Login(c *gin.Context) {
	var request model.LoginRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		writeValidationError(c, []string{"email must be an email", "password must be a string"})
		return
	}
	var messages []string
	if request.Email == nil || !validEmail(*request.Email) {
		messages = append(messages, "email must be an email")
	}
	if request.Password == nil {
		messages = append(messages, "password must be a string")
	}
	if messages != nil {
		writeValidationError(c, messages)
		return
	}

	email := strings.ToLower(strings.TrimSpace(*request.Email))
	if retry := h.limiter.Allow(c.ClientIP(), email); retry > 0 {
		c.Header("Retry-After", strconv.FormatInt(int64((retry+time.Second-1)/time.Second), 10))
		writeNestError(c, http.StatusTooManyRequests, "Muitas tentativas. Tente novamente mais tarde.", "Too Many Requests")
		return
	}
	user, err := h.users.ByEmail(c.Request.Context(), email)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			_ = bcrypt.CompareHashAndPassword(dummyPassword.hash, []byte(*request.Password))
			writeNestError(c, http.StatusUnauthorized, "Credenciais inválidas", "Unauthorized")
			return
		}
		writeInternalError(c)
		return
	}
	passwordErr := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(*request.Password))
	if !user.Active || passwordErr != nil {
		writeNestError(c, http.StatusUnauthorized, "Credenciais inválidas", "Unauthorized")
		return
	}

	token, err := h.tokens.Issue(user.ID, user.Email, user.Role, user.SessionVersion)
	if err != nil {
		writeInternalError(c)
		return
	}
	c.JSON(http.StatusCreated, model.AuthResponse{
		AccessToken: token,
		User: model.AuthUser{
			ID: user.ID, Name: user.Name, Email: user.Email, Role: user.Role,
		},
	})
}

func (h *AuthHandler) Register(c *gin.Context) {
	var request model.RegisterRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		writeValidationError(c, []string{"name must be a string", "email must be an email", "password must be a string"})
		return
	}
	var messages []string
	if request.Name == nil {
		messages = append(messages, "name must be a string")
	} else if *request.Name == "" {
		messages = append(messages, "name should not be empty")
	}
	if request.Email == nil || !validEmail(*request.Email) {
		messages = append(messages, "email must be an email")
	}
	if request.Password == nil {
		messages = append(messages, "password must be a string")
	} else if !validPassword(*request.Password) {
		messages = append(messages, "password must contain at least 8 characters and at most 72 bytes")
	}
	if messages != nil {
		writeValidationError(c, messages)
		return
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(*request.Password), bcrypt.DefaultCost)
	if err != nil {
		writeInternalError(c)
		return
	}
	user, err := h.users.Create(c.Request.Context(), repository.CreateUserParams{
		Name:         strings.TrimSpace(*request.Name),
		Email:        strings.ToLower(strings.TrimSpace(*request.Email)),
		PasswordHash: string(passwordHash),
	})
	if err != nil {
		var postgresError *pgconn.PgError
		if errors.As(err, &postgresError) && postgresError.Code == "23505" {
			writeNestError(c, http.StatusConflict, "E-mail já cadastrado", "Conflict")
			return
		}
		writeInternalError(c)
		return
	}
	c.JSON(http.StatusCreated, user.Response())
}

func (h *AuthHandler) Create(c *gin.Context) {
	h.Register(c)
}

func validEmail(value string) bool {
	if strings.TrimSpace(value) != value || value == "" || len(value) > 254 {
		return false
	}

	address, err := mail.ParseAddress(value)
	return err == nil && address.Address == value
}

func validPassword(value string) bool {
	return utf8.RuneCountInString(value) >= 8 && len(value) <= 72
}
