package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	Environment   string
	Host          string
	Port          int
	DatabaseURL   string
	JWTSecret     string
	UploadDir     string
	MigrationsDir string
}

func Load() (Config, error) {
	environment := os.Getenv("APP_ENV")
	if environment == "" {
		for _, root := range []string{"", ".."} {
			value, err := environmentFromFile(filepath.Join(root, "backend", ".env"))
			if err != nil {
				return Config{}, err
			}
			if value != "" {
				environment = value
				break
			}
		}
	}
	if environment == "" {
		environment = "prd"
	}
	if environment != "prd" && environment != "hml" && environment != "local" {
		return Config{}, fmt.Errorf("APP_ENV must be prd, hml or local")
	}
	if err := loadEnvironmentFiles(environment); err != nil {
		return Config{}, err
	}

	portDefault := 3002
	if environment == "hml" {
		portDefault = 3003
	} else if environment == "local" {
		portDefault = 3004
	}
	port, err := envInt("GO_PORT", portDefault)
	if err != nil {
		return Config{}, err
	}
	if port < 1 || port > 65535 {
		return Config{}, errors.New("GO_PORT must be between 1 and 65535")
	}

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		return Config{}, errors.New("DATABASE_URL must be configured")
	}

	migrationsDir, err := findMigrationsDir()
	if err != nil {
		return Config{}, err
	}

	return Config{
		Environment:   environment,
		Host:          envOr("GO_HOST", "127.0.0.1"),
		Port:          port,
		DatabaseURL:   databaseURL,
		JWTSecret:     os.Getenv("JWT_SECRET"),
		UploadDir:     envOr("UPLOAD_DIR", "uploads"),
		MigrationsDir: migrationsDir,
	}, nil
}

func environmentFromFile(path string) (string, error) {
	values, err := godotenv.Read(path)
	if errors.Is(err, os.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("read environment selector from %q: %w", path, err)
	}
	return values["APP_ENV"], nil
}

func loadEnvironmentFiles(environment string) error {
	if environment == "local" {
		return nil
	}

	var paths []string
	for _, root := range []string{"", ".."} {
		for _, name := range []string{".env." + environment, ".env"} {
			path := filepath.Join(root, "backend", name)
			if _, err := os.Stat(path); err == nil {
				paths = append(paths, path)
			} else if !errors.Is(err, os.ErrNotExist) {
				return fmt.Errorf("inspect environment file %q: %w", path, err)
			}
		}
	}
	if len(paths) == 0 {
		return nil
	}
	if err := godotenv.Load(paths...); err != nil {
		return fmt.Errorf("load environment files: %w", err)
	}
	return nil
}

func findMigrationsDir() (string, error) {
	current, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("get working directory: %w", err)
	}
	for range 6 {
		path := filepath.Join(current, "backend", "prisma", "migrations")
		info, err := os.Stat(path)
		if err == nil && info.IsDir() {
			absolute, err := filepath.Abs(path)
			if err != nil {
				return "", fmt.Errorf("resolve migration directory: %w", err)
			}
			return absolute, nil
		}
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return "", fmt.Errorf("inspect migration directory %q: %w", path, err)
		}
		parent := filepath.Dir(current)
		if parent == current {
			break
		}
		current = parent
	}
	return "", errors.New("could not locate backend/prisma/migrations")
}

func envOr(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}

func envInt(name string, fallback int) (int, error) {
	value := os.Getenv(name)
	if value == "" {
		return fallback, nil
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("%s must be an integer: %w", name, err)
	}
	return parsed, nil
}
