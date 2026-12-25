package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

const (
	defaultAppPort     = "8080"
	defaultJWTTTLHours = 168
	defaultCORSOrigin  = "http://localhost:5173"
)

// Config holds application runtime settings loaded from environment variables.
type Config struct {
	AppPort            string
	DBDSN              string
	JWTSecret          string
	JWTTTL             time.Duration
	CORSAllowedOrigins []string
}

// Load reads environment variables (optionally from given .env paths) and validates required settings.
func Load(envPaths ...string) (*Config, error) {
	if len(envPaths) > 0 {
		if err := godotenv.Load(envPaths...); err != nil {
			return nil, fmt.Errorf("load env file: %w", err)
		}
	} else {
		// Allow running directly from OS environment variables when .env is absent.
		if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("load .env file: %w", err)
		}
	}

	dbDSN := strings.TrimSpace(os.Getenv("DB_DSN"))
	if dbDSN == "" {
		return nil, errors.New("DB_DSN is required")
	}

	jwtSecret := strings.TrimSpace(os.Getenv("JWT_SECRET"))
	if jwtSecret == "" {
		return nil, errors.New("JWT_SECRET is required")
	}

	appPort := strings.TrimSpace(os.Getenv("APP_PORT"))
	if appPort == "" {
		appPort = defaultAppPort
	}

	ttlHours := defaultJWTTTLHours
	if rawTTL := strings.TrimSpace(os.Getenv("JWT_TTL_HOURS")); rawTTL != "" {
		parsed, err := strconv.Atoi(rawTTL)
		if err != nil || parsed <= 0 {
			return nil, fmt.Errorf("JWT_TTL_HOURS must be a positive integer, got %q", rawTTL)
		}
		ttlHours = parsed
	}

	origins := parseCSV(os.Getenv("CORS_ALLOWED_ORIGINS"))
	if len(origins) == 0 {
		origins = []string{defaultCORSOrigin}
	}

	return &Config{
		AppPort:            appPort,
		DBDSN:              dbDSN,
		JWTSecret:          jwtSecret,
		JWTTTL:             time.Duration(ttlHours) * time.Hour,
		CORSAllowedOrigins: origins,
	}, nil
}

func parseCSV(raw string) []string {
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}
