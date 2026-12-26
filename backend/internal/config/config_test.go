package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/go-sql-driver/mysql"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var allConfigKeys = []string{
	"APP_ENV",
	"APP_PORT",
	"PORT",
	"DB_HOST",
	"DB_PORT",
	"DB_USER",
	"DB_PASSWORD",
	"DB_NAME",
	"DB_DSN",
	"JWT_SECRET",
	"JWT_TTL_HOURS",
	"DEFAULT_TIMEZONE",
	"CORS_ALLOWED_ORIGINS",
	"AUTO_MIGRATE",
	"UPLOAD_DIR",
}

func unsetForTest(t *testing.T, keys ...string) {
	t.Helper()
	for _, k := range keys {
		prev, existed := os.LookupEnv(k)
		require.NoError(t, os.Unsetenv(k))
		t.Cleanup(func() {
			if existed {
				_ = os.Setenv(k, prev)
			} else {
				_ = os.Unsetenv(k)
			}
		})
	}
}

func TestLoad_SuccessWithDefaults(t *testing.T) {
	unsetForTest(t, allConfigKeys...)
	t.Setenv("DB_NAME", "gofinance")
	t.Setenv("JWT_SECRET", "super-secret-key")

	cfg, err := Load()
	require.NoError(t, err)
	assert.Equal(t, "development", cfg.AppEnv)
	assert.Equal(t, "8080", cfg.AppPort)
	assert.Equal(t, "127.0.0.1", cfg.DBHost)
	assert.Equal(t, "3306", cfg.DBPort)
	assert.Equal(t, "root", cfg.DBUser)
	assert.Equal(t, "gofinance", cfg.DBName)
	assert.Equal(t, "root@tcp(127.0.0.1:3306)/gofinance?parseTime=true", cfg.DBDSN)
	parsedDSN, err := mysql.ParseDSN(cfg.DBDSN)
	require.NoError(t, err)
	assert.True(t, parsedDSN.ParseTime)
	assert.Equal(t, time.UTC, parsedDSN.Loc)
	assert.Equal(t, "super-secret-key", cfg.JWTSecret)
	assert.Equal(t, 168*time.Hour, cfg.JWTTTL)
	assert.Equal(t, "Asia/Jakarta", cfg.DefaultTimezone)
	assert.Equal(t, []string{"http://localhost:5173"}, cfg.CORSAllowedOrigins)
}

func TestLoad_CustomValuesFromEnvFile(t *testing.T) {
	unsetForTest(t, allConfigKeys...)

	envContent := "" +
		"APP_ENV=production\n" +
		"APP_PORT=9090\n" +
		"DB_HOST=127.0.0.1\n" +
		"DB_PORT=3307\n" +
		"DB_USER=gofin\n" +
		"DB_PASSWORD=rahasia\n" +
		"DB_NAME=gofinance_prod\n" +
		"JWT_SECRET=custom-production-jwt-secret-32chars-min\n" +
		"JWT_TTL_HOURS=24\n" +
		"DEFAULT_TIMEZONE=Asia/Makassar\n" +
		"CORS_ALLOWED_ORIGINS=http://localhost:5173, http://127.0.0.1:5173\n"

	envPath := filepath.Join(t.TempDir(), ".env")
	require.NoError(t, os.WriteFile(envPath, []byte(envContent), 0o600))

	cfg, err := Load(envPath)
	require.NoError(t, err)
	assert.Equal(t, "production", cfg.AppEnv)
	assert.Equal(t, "9090", cfg.AppPort)
	assert.Equal(t, "gofin:rahasia@tcp(127.0.0.1:3307)/gofinance_prod?parseTime=true", cfg.DBDSN)
	assert.Equal(t, "custom-production-jwt-secret-32chars-min", cfg.JWTSecret)
	assert.Equal(t, 24*time.Hour, cfg.JWTTTL)
	assert.Equal(t, "Asia/Makassar", cfg.DefaultTimezone)
	assert.Equal(t, []string{"http://localhost:5173", "http://127.0.0.1:5173"}, cfg.CORSAllowedOrigins)
}

func TestLoad_CustomDSNOverride(t *testing.T) {
	unsetForTest(t, allConfigKeys...)
	t.Setenv("PORT", "4000")
	t.Setenv("AUTO_MIGRATE", "true")
	t.Setenv("UPLOAD_DIR", "/app/uploads/avatars")
	t.Setenv("DB_DSN", "user:pass@tcp(localhost:3306)/custom_db?parseTime=true&loc=UTC")
	t.Setenv("JWT_SECRET", "super-secret-key")

	cfg, err := Load()
	require.NoError(t, err)
	assert.Equal(t, "4000", cfg.AppPort)
	assert.True(t, cfg.AutoMigrate)
	assert.Equal(t, "/app/uploads/avatars", cfg.UploadDir)
	assert.Equal(t, "user:pass@tcp(localhost:3306)/custom_db?parseTime=true&loc=UTC", cfg.DBDSN)
}

func TestLoad_ValidationErrors(t *testing.T) {
	tests := []struct {
		name        string
		env         map[string]string
		errContains string
	}{
		{
			name:        "missing DB_NAME and DB_DSN",
			env:         map[string]string{"JWT_SECRET": "secret"},
			errContains: "DB_NAME is required",
		},
		{
			name:        "missing JWT_SECRET",
			env:         map[string]string{"DB_NAME": "gofinance"},
			errContains: "JWT_SECRET is required",
		},
		{
			name: "short JWT_SECRET in production",
			env: map[string]string{
				"APP_ENV":    "production",
				"DB_NAME":    "gofinance",
				"JWT_SECRET": "too-short-secret",
			},
			errContains: "at least 32 characters in production",
		},
		{
			name: "invalid JWT_TTL_HOURS non-numeric",
			env: map[string]string{
				"DB_NAME":       "gofinance",
				"JWT_SECRET":    "secret",
				"JWT_TTL_HOURS": "abc",
			},
			errContains: "JWT_TTL_HOURS must be a positive integer",
		},
		{
			name: "invalid JWT_TTL_HOURS zero",
			env: map[string]string{
				"DB_NAME":       "gofinance",
				"JWT_SECRET":    "secret",
				"JWT_TTL_HOURS": "0",
			},
			errContains: "JWT_TTL_HOURS must be a positive integer",
		},
		{
			name: "invalid DEFAULT_TIMEZONE",
			env: map[string]string{
				"DB_NAME":          "gofinance",
				"JWT_SECRET":       "secret",
				"DEFAULT_TIMEZONE": "Mars/Olympus",
			},
			errContains: "DEFAULT_TIMEZONE is invalid",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			unsetForTest(t, allConfigKeys...)
			for k, v := range tc.env {
				t.Setenv(k, v)
			}

			cfg, err := Load()
			require.Error(t, err)
			assert.Nil(t, cfg)
			assert.Contains(t, err.Error(), tc.errContains)
		})
	}
}
