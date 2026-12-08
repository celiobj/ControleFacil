package config

import (
	"os"
	"path/filepath"
	"testing"
)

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
