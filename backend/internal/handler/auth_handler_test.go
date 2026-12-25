package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/julienschmidt/httprouter"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"gofinance/internal/model"
	"gofinance/internal/service"
)

type stubAuthService struct {
	registerFn func(ctx context.Context, req model.RegisterRequest, rawTimezone string) (*model.RegisterUserDTO, error)
	loginFn    func(ctx context.Context, req model.LoginRequest, rawTimezone string) (*model.LoginResponseData, error)
}

func (s *stubAuthService) Register(ctx context.Context, req model.RegisterRequest, rawTimezone string) (*model.RegisterUserDTO, error) {
	return s.registerFn(ctx, req, rawTimezone)
}

func (s *stubAuthService) Login(ctx context.Context, req model.LoginRequest, rawTimezone string) (*model.LoginResponseData, error) {
	return s.loginFn(ctx, req, rawTimezone)
}

func TestAuthHandler_Register(t *testing.T) {
	t.Run("201 Created on valid payload", func(t *testing.T) {
		h := NewAuthHandler(&stubAuthService{
			registerFn: func(ctx context.Context, req model.RegisterRequest, rawTimezone string) (*model.RegisterUserDTO, error) {
				assert.Equal(t, "Asia/Jakarta", rawTimezone)
				return &model.RegisterUserDTO{
					IDUsers:   1,
					Name:      req.Name,
					Email:     req.Email,
					Timezone:  "Asia/Jakarta",
					CreatedAt: time.Date(2026, 12, 25, 3, 0, 0, 0, time.UTC),
				}, nil
			},
		})

		router := httprouter.New()
		router.POST("/api/v1/auth/register", h.Register)

		body := `{"name":"Budi Santoso","email":"budi@example.com","password":"password123"}`
		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", strings.NewReader(body))
		req.Header.Set("X-Timezone", "Asia/Jakarta")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusCreated, rec.Code)

		var resp APIResponse
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
		assert.Equal(t, 201, resp.Code)
		assert.Equal(t, "OK", resp.Status)
		data := resp.Data.(map[string]any)
		user := data["user"].(map[string]any)
		assert.Equal(t, "budi@example.com", user["email"])
	})

	t.Run("422 VALIDATION_ERROR on invalid fields", func(t *testing.T) {
		h := NewAuthHandler(&stubAuthService{})
		router := httprouter.New()
		router.POST("/api/v1/auth/register", h.Register)

		body := `{"name":"B","email":"invalid","password":"123"}`
		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", strings.NewReader(body))
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusUnprocessableEntity, rec.Code)

		var resp APIResponse
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
		assert.Equal(t, 422, resp.Code)
		assert.Equal(t, "error", resp.Status)
		data := resp.Data.(map[string]any)
		assert.Equal(t, "VALIDATION_ERROR", data["error_code"])
		details := data["details"].(map[string]any)
		assert.Contains(t, details, "email")
		assert.Contains(t, details, "password")
	})

	t.Run("409 on duplicate email", func(t *testing.T) {
		h := NewAuthHandler(&stubAuthService{
			registerFn: func(context.Context, model.RegisterRequest, string) (*model.RegisterUserDTO, error) {
				return nil, service.ErrEmailAlreadyExists
			},
		})
		router := httprouter.New()
		router.POST("/api/v1/auth/register", h.Register)

		body := `{"name":"Budi Santoso","email":"budi@example.com","password":"password123"}`
		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", strings.NewReader(body))
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusConflict, rec.Code)

		var resp APIResponse
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
		assert.Equal(t, 409, resp.Code)
		assert.Equal(t, "error", resp.Status)
		assert.Nil(t, resp.Data)
	})
}

func TestAuthHandler_Login(t *testing.T) {
	t.Run("200 OK returns JWT payload", func(t *testing.T) {
		h := NewAuthHandler(&stubAuthService{
			loginFn: func(ctx context.Context, req model.LoginRequest, rawTimezone string) (*model.LoginResponseData, error) {
				assert.Equal(t, "budi@example.com", req.Email)
				return &model.LoginResponseData{
					Token:     "jwt-token-value",
					TokenType: "Bearer",
					ExpiresAt: time.Date(2027, 1, 1, 3, 0, 0, 0, time.UTC),
					User: model.AuthUserDTO{
						IDUsers:  1,
						Name:     "Budi",
						Email:    "budi@example.com",
						Timezone: "Asia/Jakarta",
					},
				}, nil
			},
		})

		router := httprouter.New()
		router.POST("/api/v1/auth/login", h.Login)

		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(`{"email":"budi@example.com","password":"password123"}`))
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)
		var resp APIResponse
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
		assert.Equal(t, 200, resp.Code)
		assert.Equal(t, "OK", resp.Status)
		data := resp.Data.(map[string]any)
		assert.Equal(t, "jwt-token-value", data["token"])
		assert.Equal(t, "Bearer", data["token_type"])
	})

	t.Run("401 on invalid credentials", func(t *testing.T) {
		h := NewAuthHandler(&stubAuthService{
			loginFn: func(context.Context, model.LoginRequest, string) (*model.LoginResponseData, error) {
				return nil, service.ErrInvalidCredentials
			},
		})

		router := httprouter.New()
		router.POST("/api/v1/auth/login", h.Login)

		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(`{"email":"budi@example.com","password":"wrong"}`))
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusUnauthorized, rec.Code)
		var resp APIResponse
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
		assert.Equal(t, 401, resp.Code)
		assert.Equal(t, "error", resp.Status)
		assert.Nil(t, resp.Data)
	})
}
