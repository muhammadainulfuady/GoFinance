package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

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
	unsetForTest(t, "APP_PORT", "DB_DSN", "JWT_SECRET", "JWT_TTL_HOURS", "CORS_ALLOWED_ORIGINS")
	t.Setenv("DB_DSN", "root:@tcp(127.0.0.1:3306)/gofinance?parseTime=true&loc=UTC")
	t.Setenv("JWT_SECRET", "super-secret-key")

	cfg, err := Load()
	require.NoError(t, err)
	assert.Equal(t, "8080", cfg.AppPort)
	assert.Equal(t, "root:@tcp(127.0.0.1:3306)/gofinance?parseTime=true&loc=UTC", cfg.DBDSN)
	assert.Equal(t, "super-secret-key", cfg.JWTSecret)
	assert.Equal(t, 168*time.Hour, cfg.JWTTTL)
	assert.Equal(t, []string{"http://localhost:5173"}, cfg.CORSAllowedOrigins)
}

func TestLoad_CustomValuesFromEnvFile(t *testing.T) {
	unsetForTest(t, "APP_PORT", "DB_DSN", "JWT_SECRET", "JWT_TTL_HOURS", "CORS_ALLOWED_ORIGINS")

	envContent := "" +
		"APP_PORT=9090\n" +
		"DB_DSN=user:pass@tcp(127.0.0.1:3306)/gofinance?parseTime=true&loc=UTC\n" +
		"JWT_SECRET=custom-jwt-secret\n" +
		"JWT_TTL_HOURS=24\n" +
		"CORS_ALLOWED_ORIGINS=http://localhost:5173, http://127.0.0.1:5173\n"

	envPath := filepath.Join(t.TempDir(), ".env")
	require.NoError(t, os.WriteFile(envPath, []byte(envContent), 0o600))

	cfg, err := Load(envPath)
	require.NoError(t, err)
	assert.Equal(t, "9090", cfg.AppPort)
	assert.Equal(t, "user:pass@tcp(127.0.0.1:3306)/gofinance?parseTime=true&loc=UTC", cfg.DBDSN)
	assert.Equal(t, "custom-jwt-secret", cfg.JWTSecret)
	assert.Equal(t, 24*time.Hour, cfg.JWTTTL)
	assert.Equal(t, []string{"http://localhost:5173", "http://127.0.0.1:5173"}, cfg.CORSAllowedOrigins)
}

func TestLoad_ValidationErrors(t *testing.T) {
	tests := []struct {
		name        string
		env         map[string]string
		errContains string
	}{
		{
			name:        "missing DB_DSN",
			env:         map[string]string{"JWT_SECRET": "secret"},
			errContains: "DB_DSN is required",
		},
		{
			name:        "missing JWT_SECRET",
			env:         map[string]string{"DB_DSN": "root:@tcp(127.0.0.1:3306)/gofinance"},
			errContains: "JWT_SECRET is required",
		},
		{
			name: "invalid JWT_TTL_HOURS non-numeric",
			env: map[string]string{
				"DB_DSN":        "root:@tcp(127.0.0.1:3306)/gofinance",
				"JWT_SECRET":    "secret",
				"JWT_TTL_HOURS": "abc",
			},
			errContains: "JWT_TTL_HOURS must be a positive integer",
		},
		{
			name: "invalid JWT_TTL_HOURS zero",
			env: map[string]string{
				"DB_DSN":        "root:@tcp(127.0.0.1:3306)/gofinance",
				"JWT_SECRET":    "secret",
				"JWT_TTL_HOURS": "0",
			},
			errContains: "JWT_TTL_HOURS must be a positive integer",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			unsetForTest(t, "APP_PORT", "DB_DSN", "JWT_SECRET", "JWT_TTL_HOURS", "CORS_ALLOWED_ORIGINS")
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
