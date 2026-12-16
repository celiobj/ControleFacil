package handler

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"controle-facil/backend-go/internal/model"
	"controle-facil/backend-go/internal/security"
)

func TestCORSAndSecurityHeaders(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(securityHeaders(true), corsMiddleware([]string{"http://localhost:5173"}))
	router.GET("/test", func(c *gin.Context) { c.Status(http.StatusOK) })

	for _, test := range []struct {
		name, method, origin string
		status               int
		allowOrigin          string
	}{
		{"production origin", "GET", "https://controlefacil.bragancasystems.com.br", 200, "https://controlefacil.bragancasystems.com.br"},
		{"local origin", "OPTIONS", "http://localhost:5173", 204, "http://localhost:5173"},
		{"preflight production", "OPTIONS", "https://controlefacil.bragancasystems.com.br", 204, "https://controlefacil.bragancasystems.com.br"},
		{"untrusted preflight", "OPTIONS", "https://attacker.example", 403, ""},
		{"untrusted request", "GET", "https://attacker.example", 200, ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			request := httptest.NewRequest(test.method, "/test", nil)
			request.Header.Set("Origin", test.origin)
			request.Header.Set("Access-Control-Request-Method", "POST")
			request.Header.Set("Access-Control-Request-Headers", "authorization,content-type")
			response := httptest.NewRecorder()
			router.ServeHTTP(response, request)
			if response.Code != test.status || response.Header().Get("Access-Control-Allow-Origin") != test.allowOrigin {
				t.Fatalf("unexpected CORS response: status=%d headers=%v", response.Code, response.Header())
			}

			if response.Header().Get("Access-Control-Allow-Credentials") != "" ||
				response.Header().Get("X-Content-Type-Options") != "nosniff" ||
				response.Header().Get("X-Frame-Options") != "DENY" ||
				response.Header().Get("Content-Security-Policy") != "frame-ancestors 'none'" ||
				response.Header().Get("Referrer-Policy") == "" ||
				response.Header().Get("Strict-Transport-Security") == "" {
				t.Fatalf("unexpected security headers: %v", response.Header())
			}
			if test.allowOrigin != "" &&
				(response.Header().Get("Access-Control-Allow-Methods") != "GET,POST,PATCH,DELETE,OPTIONS" ||
					response.Header().Get("Access-Control-Allow-Headers") != "Authorization,Content-Type") {
				t.Fatalf("unexpected preflight permissions: %v", response.Header())
			}
		})
	}
}

func TestLoginLimitIsIdenticalForKnownAndUnknownAccounts(t *testing.T) {
	gin.SetMode(gin.TestMode)
	store := &fakeUserStore{user: model.User{Email: "known@example.test", Active: true, Password: "invalid-hash"}}
	router := NewRouter(store, security.NewJWTManager("test-secret"))
	for _, email := range []string{"known@example.test", "unknown@example.test"} {
		for i := 0; i <= 10; i++ {
			body := fmt.Sprintf(`{"email":%q,"password":"wrong"}`, email)
			request := httptest.NewRequest(http.MethodPost, "/auth/login", strings.NewReader(body))
			request.Header.Set("Content-Type", "application/json")
			request.RemoteAddr = "192.0.2.1:1234"
			response := httptest.NewRecorder()
			router.ServeHTTP(response, request)
			want := http.StatusUnauthorized
			if i == 10 {
				want = http.StatusTooManyRequests
				if response.Header().Get("Retry-After") == "" {
					t.Fatal("missing Retry-After")
				}
			}
			if response.Code != want {
				t.Fatalf("attempt %d for %s returned %d, want %d", i, email, response.Code, want)
			}
		}
	}
}

func TestRouterIgnoresUntrustedForwardedIP(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := NewRouter(&fakeUserStore{}, security.NewJWTManager("test-secret"))
	router.GET("/client-ip", func(c *gin.Context) { c.String(http.StatusOK, c.ClientIP()) })
	request := httptest.NewRequest(http.MethodGet, "/client-ip", nil)
	request.RemoteAddr = "192.0.2.10:1234"
	request.Header.Set("X-Forwarded-For", "203.0.113.1")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Body.String() != "192.0.2.10" {
		t.Fatalf("trusted client-supplied forwarding header: %s", response.Body.String())
	}
}

func TestRouterAcceptsForwardedIPFromExplicitTrustedProxy(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := NewRouterWithStores(&fakeUserStore{}, security.NewJWTManager("test-secret"), RouteStores{},
		RouterOptions{TrustedProxies: []string{"192.0.2.10"}})
	router.GET("/client-ip", func(c *gin.Context) { c.String(http.StatusOK, c.ClientIP()) })
	request := httptest.NewRequest(http.MethodGet, "/client-ip", nil)
	request.RemoteAddr = "192.0.2.10:1234"
	request.Header.Set("X-Forwarded-For", "203.0.113.1")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Body.String() != "203.0.113.1" {
		t.Fatalf("did not use forwarding header from trusted proxy: %s", response.Body.String())
	}
}
