package middleware

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/julienschmidt/httprouter"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type stubTokenVerifier struct {
	id  uint64
	err error
}

func (s stubTokenVerifier) VerifyAccessToken(tokenString string) (uint64, error) {
	if s.err != nil {
		return 0, s.err
	}
	if tokenString != "valid-token" {
		return 0, errors.New("invalid token")
	}
	return s.id, nil
}

func TestRequireAuth(t *testing.T) {
	protected := func(verifier TokenVerifier, onAllowed func(uint64)) *httprouter.Router {
		router := httprouter.New()
		auth := RequireAuth(verifier)
		router.GET("/api/v1/protected", auth(func(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
			uid, ok := UserIDFromContext(r.Context())
			require.True(t, ok)
			onAllowed(uid)
			w.WriteHeader(http.StatusOK)
		}))
		return router
	}

	t.Run("allows valid Bearer token and injects id_users", func(t *testing.T) {
		var gotUserID uint64
		router := protected(stubTokenVerifier{id: 42}, func(uid uint64) { gotUserID = uid })

		req := httptest.NewRequest(http.MethodGet, "/api/v1/protected", nil)
		req.Header.Set("Authorization", "Bearer valid-token")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, uint64(42), gotUserID)
	})

	t.Run("rejects missing or invalid Authorization headers with 401", func(t *testing.T) {
		cases := []string{
			"",
			"Basic abc123",
			"Bearer",
			"Bearer wrong-token",
		}

		for _, header := range cases {
			called := false
			router := protected(stubTokenVerifier{id: 42}, func(uint64) { called = true })

			req := httptest.NewRequest(http.MethodGet, "/api/v1/protected", nil)
			if header != "" {
				req.Header.Set("Authorization", header)
			}
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)

			assert.False(t, called)
			assert.Equal(t, http.StatusUnauthorized, rec.Code)

			var body map[string]any
			require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
			assert.Equal(t, float64(401), body["code"])
			assert.Equal(t, "error", body["status"])
			assert.Nil(t, body["data"])
		}
	})
}
