package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWriteSuccess_Envelope(t *testing.T) {
	rec := httptest.NewRecorder()
	WriteSuccess(rec, http.StatusCreated, "Berhasil dibuat.", map[string]any{"id": 1})

	assert.Equal(t, http.StatusCreated, rec.Code)
	assert.Equal(t, "application/json; charset=utf-8", rec.Header().Get("Content-Type"))

	var body map[string]any
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	assert.Len(t, body, 4)
	assert.Equal(t, float64(201), body["code"])
	assert.Equal(t, "OK", body["status"])
	assert.Equal(t, "Berhasil dibuat.", body["message"])
	assert.Equal(t, map[string]any{"id": float64(1)}, body["data"])
}

func TestWriteError_EnvelopeNullData(t *testing.T) {
	rec := httptest.NewRecorder()
	WriteError(rec, http.StatusNotFound, "Data tidak ditemukan.", nil)

	assert.Equal(t, http.StatusNotFound, rec.Code)

	var body map[string]any
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	assert.Len(t, body, 4)
	assert.Equal(t, float64(404), body["code"])
	assert.Equal(t, "error", body["status"])
	assert.Equal(t, "Data tidak ditemukan.", body["message"])
	_, hasDataKey := body["data"]
	assert.True(t, hasDataKey)
	assert.Nil(t, body["data"])
}

func TestWriteError_WithStructuredErrorData(t *testing.T) {
	rec := httptest.NewRecorder()
	WriteError(rec, http.StatusUnprocessableEntity, "Sisa jatah tidak cukup.", ErrorData("INSUFFICIENT_ALLOWANCE", map[string]any{
		"remaining_allowance": 5000,
	}))

	assert.Equal(t, http.StatusUnprocessableEntity, rec.Code)

	var body map[string]any
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	data := body["data"].(map[string]any)
	assert.Equal(t, "INSUFFICIENT_ALLOWANCE", data["error_code"])
	assert.Equal(t, map[string]any{"remaining_allowance": float64(5000)}, data["details"])
}

func TestDecodeJSON(t *testing.T) {
	type sampleReq struct {
		Amount int64 `json:"amount"`
	}

	t.Run("valid payload", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"amount":20000}`))
		var out sampleReq
		require.NoError(t, DecodeJSON(req, &out))
		assert.Equal(t, int64(20000), out.Amount)
	})

	t.Run("empty body rejected", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(""))
		var out sampleReq
		err := DecodeJSON(req, &out)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "empty")
	})

	t.Run("unknown field rejected", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"amount":20000,"extra":1}`))
		var out sampleReq
		err := DecodeJSON(req, &out)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "unknown field")
	})

	t.Run("trailing JSON object rejected", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"amount":20000}{"amount":1}`))
		var out sampleReq
		err := DecodeJSON(req, &out)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "single JSON object")
	})
}
