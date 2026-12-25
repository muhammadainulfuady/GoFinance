package middleware

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLogger_RecordsRequestMetadata(t *testing.T) {
	var buf bytes.Buffer
	log := slog.New(slog.NewJSONHandler(&buf, nil))

	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
	})

	handler := Logger(log)(next)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/sessions/today/allowance", nil)
	req.Header.Set("X-Timezone", "Asia/Makassar")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusCreated, rec.Code)

	var entry map[string]any
	require.NoError(t, json.Unmarshal(buf.Bytes(), &entry))
	assert.Equal(t, "http_request", entry["msg"])
	assert.Equal(t, "POST", entry["method"])
	assert.Equal(t, "/api/v1/sessions/today/allowance", entry["path"])
	assert.Equal(t, float64(201), entry["status"])
	assert.Equal(t, "Asia/Makassar", entry["timezone"])
	_, hasDuration := entry["duration_ms"]
	assert.True(t, hasDuration)
}
