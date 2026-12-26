package config

import (
	"errors"
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata"

	"github.com/go-sql-driver/mysql"
	"github.com/joho/godotenv"
)

const (
	defaultAppEnv      = "development"
	defaultAppPort     = "8080"
	defaultDBHost      = "127.0.0.1"
	defaultDBPort      = "3306"
	defaultDBUser      = "root"
	defaultJWTTTLHours = 168
	defaultTimezone    = "Asia/Jakarta"
	defaultCORSOrigin  = "http://localhost:5173"
	defaultUploadDir   = "uploads/avatars"
)

// Config holds application runtime settings loaded from environment variables.
type Config struct {
	AppEnv             string
	AppPort            string
	DBHost             string
	DBPort             string
	DBUser             string
	DBPassword         string
	DBName             string
	DBDSN              string
	JWTSecret          string
	JWTTTL             time.Duration
	DefaultTimezone    string
	CORSAllowedOrigins []string
	AutoMigrate        bool
	UploadDir          string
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

	appEnv := valueOrDefault(os.Getenv("APP_ENV"), defaultAppEnv)
	appPort := valueOrDefault(os.Getenv("APP_PORT"), valueOrDefault(os.Getenv("PORT"), defaultAppPort))

	dbHost := valueOrDefault(os.Getenv("DB_HOST"), defaultDBHost)
	dbPort := valueOrDefault(os.Getenv("DB_PORT"), defaultDBPort)
	dbUser := valueOrDefault(os.Getenv("DB_USER"), defaultDBUser)
	dbPassword := os.Getenv("DB_PASSWORD")
	dbName := strings.TrimSpace(os.Getenv("DB_NAME"))
	dbDSN := strings.TrimSpace(os.Getenv("DB_DSN"))

	if dbDSN == "" {
		if dbName == "" {
			return nil, errors.New("DB_NAME is required when DB_DSN is not set")
		}
		mc := mysql.NewConfig()
		mc.User = dbUser
		mc.Passwd = dbPassword
		mc.Net = "tcp"
		mc.Addr = net.JoinHostPort(dbHost, dbPort)
		mc.DBName = dbName
		mc.ParseTime = true
		mc.Loc = time.UTC
		dbDSN = mc.FormatDSN()
	}

	jwtSecret := strings.TrimSpace(os.Getenv("JWT_SECRET"))
	if jwtSecret == "" {
		return nil, errors.New("JWT_SECRET is required")
	}
	if strings.EqualFold(appEnv, "production") && len(jwtSecret) < 32 {
		return nil, errors.New("JWT_SECRET must be at least 32 characters in production")
	}

	ttlHours := defaultJWTTTLHours
	if rawTTL := strings.TrimSpace(os.Getenv("JWT_TTL_HOURS")); rawTTL != "" {
		parsed, err := strconv.Atoi(rawTTL)
		if err != nil || parsed <= 0 {
			return nil, fmt.Errorf("JWT_TTL_HOURS must be a positive integer, got %q", rawTTL)
		}
		ttlHours = parsed
	}

	defaultTZ := valueOrDefault(os.Getenv("DEFAULT_TIMEZONE"), defaultTimezone)
	if _, err := time.LoadLocation(defaultTZ); err != nil {
		return nil, fmt.Errorf("DEFAULT_TIMEZONE is invalid (%q): %w", defaultTZ, err)
	}

	origins := parseCSV(os.Getenv("CORS_ALLOWED_ORIGINS"))
	if len(origins) == 0 {
		origins = []string{defaultCORSOrigin}
	}

	autoMigrate := strings.EqualFold(strings.TrimSpace(os.Getenv("AUTO_MIGRATE")), "true")
	uploadDir := valueOrDefault(os.Getenv("UPLOAD_DIR"), defaultUploadDir)

	return &Config{
		AppEnv:             appEnv,
		AppPort:            appPort,
		DBHost:             dbHost,
		DBPort:             dbPort,
		DBUser:             dbUser,
		DBPassword:         dbPassword,
		DBName:             dbName,
		DBDSN:              dbDSN,
		JWTSecret:          jwtSecret,
		JWTTTL:             time.Duration(ttlHours) * time.Hour,
		DefaultTimezone:    defaultTZ,
		CORSAllowedOrigins: origins,
		AutoMigrate:        autoMigrate,
		UploadDir:          uploadDir,
	}, nil
}

func valueOrDefault(raw, fallback string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return fallback
	}
	return trimmed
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
