package security

import (
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestJWTRequiresAccountVersionForSessionRevocation(t *testing.T) {
	manager := NewJWTManager("test-secret")
	token, err := manager.Issue("user-1", "user@example.test", "INVESTIDOR", 123)
	if err != nil {
		t.Fatalf("issue token: %v", err)
	}
	claims, err := manager.Verify(token)
	if err != nil {
		t.Fatalf("verify token: %v", err)
	}
	if claims.SessionVersion == nil || *claims.SessionVersion != 123 {
		t.Fatalf("token did not preserve account version: %+v", claims.SessionVersion)
	}

	now := time.Now().UTC()
	legacy := jwt.NewWithClaims(jwt.SigningMethodHS256, Claims{
		Email: "user@example.test",
		Role:  "INVESTIDOR",
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   "user-1",
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(time.Hour)),
		},
	})
	legacyToken, err := legacy.SignedString([]byte("test-secret"))
	if err != nil {
		t.Fatalf("sign legacy token: %v", err)
	}
	if _, err := manager.Verify(legacyToken); err == nil {
		t.Fatal("token without an account version must be rejected")
	}
}

func TestJWTRejectsMissingRequiredClaims(t *testing.T) {
	manager := NewJWTManager("test-secret")
	now := time.Now().UTC()
	accountVersion := now.UnixNano()
	valid := Claims{
		Email:          "user@example.test",
		Role:           "INVESTIDOR",
		SessionVersion: &accountVersion,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   "user-1",
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(time.Hour)),
		},
	}
	tests := []struct {
		name   string
		claims Claims
	}{
		{
			name: "subject",
			claims: func() Claims {
				claims := valid
				claims.Subject = ""
				return claims
			}(),
		},
		{
			name: "issued at",
			claims: func() Claims {
				claims := valid
				claims.IssuedAt = nil
				return claims
			}(),
		},
		{
			name: "expiration",
			claims: func() Claims {
				claims := valid
				claims.ExpiresAt = nil
				return claims
			}(),
		},
		{
			name: "account version",
			claims: func() Claims {
				claims := valid
				claims.SessionVersion = nil
				return claims
			}(),
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			token := jwt.NewWithClaims(jwt.SigningMethodHS256, test.claims)
			signed, err := token.SignedString([]byte("test-secret"))
			if err != nil {
				t.Fatalf("sign token: %v", err)
			}
			if _, err := manager.Verify(signed); err == nil {
				t.Fatal("token without required claim must be rejected")
			}
		})
	}
}

func TestJWTRejectsExpiredInvalidAndTamperedTokens(t *testing.T) {
	manager := NewJWTManager("test-secret")
	now := time.Now().UTC()
	accountVersion := now.UnixNano()

	sign := func(method jwt.SigningMethod, key string, claims Claims) string {
		t.Helper()
		token := jwt.NewWithClaims(method, claims)
		signed, err := token.SignedString([]byte(key))
		if err != nil {
			t.Fatalf("sign token: %v", err)
		}
		return signed
	}
	claims := Claims{
		Email:          "user@example.test",
		Role:           "INVESTIDOR",
		SessionVersion: &accountVersion,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   "user-1",
			IssuedAt:  jwt.NewNumericDate(now.Add(-2 * time.Hour)),
			ExpiresAt: jwt.NewNumericDate(now.Add(time.Hour)),
		},
	}
	expiredClaims := claims
	expiredClaims.ExpiresAt = jwt.NewNumericDate(now.Add(-time.Hour))
	unsupportedMethodToken := sign(jwt.SigningMethodHS384, "test-secret", claims)
	wrongSignatureToken := sign(jwt.SigningMethodHS256, "wrong-secret", claims)
	expiredToken := sign(jwt.SigningMethodHS256, "test-secret", expiredClaims)
	validToken := sign(jwt.SigningMethodHS256, "test-secret", claims)
	tamperedParts := strings.Split(validToken, ".")
	tamperedParts[1] = "A" + tamperedParts[1][1:]
	tamperedToken := strings.Join(tamperedParts, ".")

	tests := []struct {
		name  string
		token string
	}{
		{name: "expired", token: expiredToken},
		{name: "unsupported algorithm", token: unsupportedMethodToken},
		{name: "invalid signature", token: wrongSignatureToken},
		{name: "tampered payload", token: tamperedToken},
		{name: "malformed", token: "not-a-jwt"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := manager.Verify(test.token); err == nil {
				t.Fatal("invalid token must be rejected")
			}
		})
	}

	futureClaims := claims
	futureClaims.IssuedAt = jwt.NewNumericDate(now.Add(time.Hour))
	futureToken := sign(jwt.SigningMethodHS256, "test-secret", futureClaims)
	if _, err := manager.Verify(futureToken); err == nil {
		t.Fatal("token issued in the future must be rejected")
	}
}
