package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCORSOriginsRequireExplicitLocalOrigins(t *testing.T) {
	origins, err := corsOrigins("local", "http://localhost:5173, https://dev.example")
	if err != nil || len(origins) != 2 || origins[0] != "http://localhost:5173" {
		t.Fatalf("unexpected configured origins: %v, %v", origins, err)
	}
	for _, value := range []string{"*", "https://example.test/path", "http://user@example.test", "null"} {
		if _, err := corsOrigins("local", value); err == nil {
			t.Errorf("expected invalid origin %q to be rejected", value)
		}
	}
	if _, err := corsOrigins("prd", "https://example.test"); err == nil {
		t.Fatal("expected additional production origins to be rejected")
	}
}

func TestTrustedProxiesRequireExplicitAddresses(t *testing.T) {
	for _, invalid := range []string{"*", "0.0.0.0/0", "::/0", "not-an-address"} {
		if _, err := parseTrustedProxies(invalid); err == nil {
			t.Errorf("expected %q to be rejected", invalid)
		}
	}
	proxies, err := parseTrustedProxies("127.0.0.1,192.0.2.0/24")
	if err != nil || len(proxies) != 2 {
		t.Fatalf("unexpected proxies: %v, %v", proxies, err)
	}
}

func TestEnvIntValidatesAndParsesEnvironmentValue(t *testing.T) {
	t.Setenv("GO_TEST_PORT", "3003")
	value, err := envInt("GO_TEST_PORT", 3002)
	if err != nil {
		t.Fatalf("parse integer environment value: %v", err)
	}
	if value != 3003 {
		t.Fatalf("expected 3003, got %d", value)
	}

	t.Setenv("GO_TEST_PORT", "invalid")
	if _, err := envInt("GO_TEST_PORT", 3002); err == nil {
		t.Fatal("expected invalid integer environment value to fail")
	}
}

func TestEnvOrUsesFallbackForEmptyValues(t *testing.T) {
	t.Setenv("GO_TEST_HOST", "")
	if value := envOr("GO_TEST_HOST", "127.0.0.1"); value != "127.0.0.1" {
		t.Fatalf("expected fallback value, got %q", value)
	}

	t.Setenv("GO_TEST_HOST", "0.0.0.0")
	if value := envOr("GO_TEST_HOST", "127.0.0.1"); value != "0.0.0.0" {
		t.Fatalf("expected configured value, got %q", value)
	}
}

func TestEnvironmentFromFileReadsOnlyTheEnvironmentSelector(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".env")
	if err := os.WriteFile(path, []byte("APP_ENV=hml\nDATABASE_URL=postgresql://test-only\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("DATABASE_URL", "process-environment")

	environment, err := environmentFromFile(path)
	if err != nil {
		t.Fatalf("read APP_ENV from file: %v", err)
	}
	if environment != "hml" {
		t.Fatalf("expected hml environment, got %q", environment)
	}
	if os.Getenv("DATABASE_URL") != "process-environment" {
		t.Fatal("reading the environment selector must not load other file values")
	}
}

func TestLoadEnvironmentFilesSkipsFilesForLocalRuntime(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.Mkdir("backend", 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join("backend", ".env.local"), []byte("=invalid\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := loadEnvironmentFiles("local"); err != nil {
		t.Fatalf("local runtime must not read environment files: %v", err)
	}
}

func TestLoadRequiresAnExplicitEnvironment(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("APP_ENV", "")

	_, err := Load()
	if err == nil || !strings.Contains(err.Error(), "APP_ENV must be explicitly configured") {
		t.Fatalf("expected missing APP_ENV to fail closed, got %v", err)
	}
}

func TestEnvBoolDefaultsAndValidates(t *testing.T) {
	t.Setenv("GO_TEST_BOOL", "")
	if value, err := envBool("GO_TEST_BOOL", false); err != nil || value {
		t.Fatalf("expected false default, got value=%t err=%v", value, err)
	}

	t.Setenv("GO_TEST_BOOL", "true")
	if value, err := envBool("GO_TEST_BOOL", false); err != nil || !value {
		t.Fatalf("expected true configured value, got value=%t err=%v", value, err)
	}

	t.Setenv("GO_TEST_BOOL", "not-a-boolean")
	if _, err := envBool("GO_TEST_BOOL", false); err == nil {
		t.Fatal("expected invalid boolean environment value to fail")
	}
}

func TestLoadDisablesPublicRegistrationAndNegotiationWorkerByDefault(t *testing.T) {
	t.Setenv("APP_ENV", "local")
	t.Setenv("DATABASE_URL", "postgresql://local-test")
	t.Setenv("AUTH_REGISTRATION_ENABLED", "")
	t.Setenv("EXPIRED_NEGOTIATION_WORKER_ENABLED", "")

	config, err := Load()
	if err != nil {
		t.Fatalf("load local configuration: %v", err)
	}
	if config.AuthRegistrationEnabled {
		t.Fatal("public registration must be disabled by default")
	}
	if config.ExpiredNegotiationWorkerEnabled {
		t.Fatal("the database-writing worker must be disabled by default")
	}
}

func TestLoadAllowsExplicitRegistrationAndWorkerOptIn(t *testing.T) {
	t.Setenv("APP_ENV", "local")
	t.Setenv("DATABASE_URL", "postgresql://local-test")
	t.Setenv("AUTH_REGISTRATION_ENABLED", "true")
	t.Setenv("EXPIRED_NEGOTIATION_WORKER_ENABLED", "true")

	config, err := Load()
	if err != nil {
		t.Fatalf("load local configuration: %v", err)
	}
	if !config.AuthRegistrationEnabled || !config.ExpiredNegotiationWorkerEnabled {
		t.Fatalf("explicit opt-ins were not loaded: registration=%t worker=%t",
			config.AuthRegistrationEnabled, config.ExpiredNegotiationWorkerEnabled)
	}
}
