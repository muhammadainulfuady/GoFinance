package middleware

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/julienschmidt/httprouter"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRateLimiter(t *testing.T) {
	now := time.Date(2026, 12, 26, 10, 0, 0, 0, time.UTC)
	rl := NewRateLimiter(2, time.Minute)
	rl.now = func() time.Time { return now }

	protected := rl.Wrap(func(w http.ResponseWriter, _ *http.Request, _ httprouter.Params) {
		w.WriteHeader(http.StatusOK)
	})

	for i := 0; i < 2; i++ {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", nil)
		req.RemoteAddr = "127.0.0.1:50000"
		rec := httptest.NewRecorder()
		protected(rec, req, nil)
		assert.Equal(t, http.StatusOK, rec.Code)
	}

	// 3rd request within the same window must return 429.
	req3 := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", nil)
	req3.RemoteAddr = "127.0.0.1:50001"
	rec3 := httptest.NewRecorder()
	protected(rec3, req3, nil)
	assert.Equal(t, http.StatusTooManyRequests, rec3.Code)
	assert.NotEmpty(t, rec3.Header().Get("Retry-After"))

	var payload map[string]any
	require.NoError(t, json.Unmarshal(rec3.Body.Bytes(), &payload))
	assert.Equal(t, float64(429), payload["code"])
	assert.Equal(t, "error", payload["status"])

	// Different IP is unaffected.
	reqOther := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", nil)
	reqOther.RemoteAddr = "10.0.0.5:41000"
	recOther := httptest.NewRecorder()
	protected(recOther, reqOther, nil)
	assert.Equal(t, http.StatusOK, recOther.Code)

	// After window passes, original IP is allowed again.
	now = now.Add(61 * time.Second)
	reqAfter := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", nil)
	reqAfter.RemoteAddr = "127.0.0.1:50002"
	recAfter := httptest.NewRecorder()
	protected(recAfter, reqAfter, nil)
	assert.Equal(t, http.StatusOK, recAfter.Code)
}
