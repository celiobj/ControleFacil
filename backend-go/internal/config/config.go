package config

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	Environment                     string
	Host                            string
	Port                            int
	DatabaseURL                     string
	JWTSecret                       string
	UploadDir                       string
	MigrationsDir                   string
	AuthRegistrationEnabled         bool
	ExpiredNegotiationWorkerEnabled bool
	AdditionalCORSOrigins           []string
	TrustedProxies                  []string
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
		return Config{}, errors.New("APP_ENV must be explicitly configured")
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

	authRegistrationEnabled, err := envBool("AUTH_REGISTRATION_ENABLED", false)
	if err != nil {
		return Config{}, err
	}
	expiredNegotiationWorkerEnabled, err := envBool("EXPIRED_NEGOTIATION_WORKER_ENABLED", false)
	if err != nil {
		return Config{}, err
	}
	additionalCORSOrigins, err := corsOrigins(environment, os.Getenv("CORS_ADDITIONAL_ORIGINS"))
	if err != nil {
		return Config{}, err
	}
	trustedProxies, err := parseTrustedProxies(os.Getenv("TRUSTED_PROXIES"))
	if err != nil {
		return Config{}, err
	}

	migrationsDir, err := findMigrationsDir()
	if err != nil {
		return Config{}, err
	}

	return Config{
		Environment:                     environment,
		Host:                            envOr("GO_HOST", "127.0.0.1"),
		Port:                            port,
		DatabaseURL:                     databaseURL,
		JWTSecret:                       os.Getenv("JWT_SECRET"),
		UploadDir:                       envOr("UPLOAD_DIR", "uploads"),
		MigrationsDir:                   migrationsDir,
		AuthRegistrationEnabled:         authRegistrationEnabled,
		ExpiredNegotiationWorkerEnabled: expiredNegotiationWorkerEnabled,
		AdditionalCORSOrigins:           additionalCORSOrigins,
		TrustedProxies:                  trustedProxies,
	}, nil
}

func parseTrustedProxies(value string) ([]string, error) {
	if strings.TrimSpace(value) == "" {
		return nil, nil
	}
	var proxies []string
	for _, entry := range strings.Split(value, ",") {
		proxy := strings.TrimSpace(entry)
		if net.ParseIP(proxy) == nil {
			_, network, err := net.ParseCIDR(proxy)
			if err != nil {
				return nil, fmt.Errorf("invalid TRUSTED_PROXIES entry %q", proxy)
			}
			ones, _ := network.Mask.Size()
			if ones == 0 {
				return nil, errors.New("TRUSTED_PROXIES must not trust all addresses")
			}
		}
		proxies = append(proxies, proxy)
	}
	return proxies, nil
}

func corsOrigins(environment, value string) ([]string, error) {
	if strings.TrimSpace(value) == "" {
		return nil, nil
	}
	if environment != "local" {
		return nil, errors.New("CORS_ADDITIONAL_ORIGINS is allowed only in local environment")
	}
	var origins []string
	for _, entry := range strings.Split(value, ",") {
		origin := strings.TrimSpace(entry)
		parsed, err := url.Parse(origin)
		if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") ||
			parsed.User != nil || parsed.Path != "" || parsed.RawQuery != "" || parsed.Fragment != "" {
			return nil, fmt.Errorf("invalid CORS origin %q", origin)
		}
		origins = append(origins, origin)
	}
	return origins, nil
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

func envBool(name string, fallback bool) (bool, error) {
	value := os.Getenv(name)
	if value == "" {
		return fallback, nil
	}
	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return false, fmt.Errorf("%s must be a boolean: %w", name, err)
	}
	return parsed, nil
}
