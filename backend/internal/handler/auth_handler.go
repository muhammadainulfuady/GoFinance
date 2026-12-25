package handler

import (
	"context"
	"errors"
	"net/http"

	"github.com/julienschmidt/httprouter"

	"gofinance/internal/model"
	"gofinance/internal/service"
)

// AuthUseCase defines authentication operations used by AuthHandler.
type AuthUseCase interface {
	Register(ctx context.Context, req model.RegisterRequest, rawTimezone string) (*model.RegisterUserDTO, error)
	Login(ctx context.Context, req model.LoginRequest, rawTimezone string) (*model.LoginResponseData, error)
}

// AuthHandler handles /api/v1/auth/* HTTP requests.
type AuthHandler struct {
	authService AuthUseCase
}

// NewAuthHandler creates an AuthHandler.
func NewAuthHandler(authService AuthUseCase) *AuthHandler {
	return &AuthHandler{authService: authService}
}

// Register handles POST /api/v1/auth/register.
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	var req model.RegisterRequest
	if err := DecodeJSON(r, &req); err != nil {
		WriteError(w, http.StatusBadRequest, "Format JSON tidak valid.", nil)
		return
	}

	if fieldErrors := model.ValidateStruct(req); fieldErrors != nil {
		WriteError(w, http.StatusUnprocessableEntity, "Data pendaftaran belum valid.", ErrorData("VALIDATION_ERROR", fieldErrors))
		return
	}

	userDTO, err := h.authService.Register(r.Context(), req, r.Header.Get("X-Timezone"))
	if err != nil {
		if errors.Is(err, service.ErrEmailAlreadyExists) {
			WriteError(w, http.StatusConflict, "Email sudah terdaftar.", nil)
			return
		}
		WriteError(w, http.StatusInternalServerError, "Gagal memproses pendaftaran.", nil)
		return
	}

	WriteSuccess(w, http.StatusCreated, "Pendaftaran berhasil. Silakan login.", map[string]any{
		"user": userDTO,
	})
}

// Login handles POST /api/v1/auth/login.
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	var req model.LoginRequest
	if err := DecodeJSON(r, &req); err != nil {
		WriteError(w, http.StatusBadRequest, "Format JSON tidak valid.", nil)
		return
	}

	if fieldErrors := model.ValidateStruct(req); fieldErrors != nil {
		WriteError(w, http.StatusUnprocessableEntity, "Data login belum valid.", ErrorData("VALIDATION_ERROR", fieldErrors))
		return
	}

	loginData, err := h.authService.Login(r.Context(), req, r.Header.Get("X-Timezone"))
	if err != nil {
		if errors.Is(err, service.ErrInvalidCredentials) {
			WriteError(w, http.StatusUnauthorized, "Email atau password salah.", nil)
			return
		}
		WriteError(w, http.StatusInternalServerError, "Gagal memproses login.", nil)
		return
	}

	WriteSuccess(w, http.StatusOK, "Login berhasil.", loginData)
}
