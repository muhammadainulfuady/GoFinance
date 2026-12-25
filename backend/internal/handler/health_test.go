package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/julienschmidt/httprouter"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type stubPinger struct {
	err error
}

func (s stubPinger) PingContext(context.Context) error {
	return s.err
}

func TestHealthHandler_Check_Healthy(t *testing.T) {
	h := NewHealthHandler(stubPinger{})
	h.now = func() time.Time {
		return time.Date(2026, 12, 25, 5, 30, 0, 0, time.UTC)
	}

	router := httprouter.New()
	router.GET("/api/v1/health", h.Check)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)

	var body APIResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	assert.Equal(t, 200, body.Code)
	assert.Equal(t, "OK", body.Status)
	assert.Equal(t, "Server GoFinance sehat.", body.Message)

	data, ok := body.Data.(map[string]any)
	require.True(t, ok)
	assert.Equal(t, "connected", data["database"])
	assert.Equal(t, "2026-12-25T05:30:00Z", data["server_time_utc"])
}

func TestHealthHandler_Check_DBDown(t *testing.T) {
	h := NewHealthHandler(stubPinger{err: errors.New("connection refused")})

	router := httprouter.New()
	router.GET("/api/v1/health", h.Check)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusServiceUnavailable, rec.Code)

	var body APIResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	assert.Equal(t, 503, body.Code)
	assert.Equal(t, "error", body.Status)
	assert.Nil(t, body.Data)
}
