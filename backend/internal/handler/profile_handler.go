package handler

import (
	"context"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/julienschmidt/httprouter"

	"gofinance/internal/middleware"
	"gofinance/internal/model"
	"gofinance/internal/service"
)

// ProfileUseCase abstracts user profile operations for HTTP handlers and tests.
type ProfileUseCase interface {
	GetProfile(ctx context.Context, idUsers uint64) (*model.ProfileDTO, error)
	UpdateProfile(ctx context.Context, idUsers uint64, req model.UpdateProfileRequest) (*model.ProfileDTO, error)
	ChangePassword(ctx context.Context, idUsers uint64, req model.ChangePasswordRequest) error
	UploadAvatar(ctx context.Context, idUsers uint64, data []byte) (*model.AvatarResponseData, error)
	DeleteAvatar(ctx context.Context, idUsers uint64) (*model.AvatarResponseData, error)
	UploadDir() string
}

// ProfileHandler exposes profile and avatar endpoints.
type ProfileHandler struct {
	profileService ProfileUseCase
}

// NewProfileHandler constructs a ProfileHandler.
func NewProfileHandler(profileService ProfileUseCase) *ProfileHandler {
	return &ProfileHandler{profileService: profileService}
}

// Get handles GET /api/v1/profile.
func (h *ProfileHandler) Get(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	idUsers, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "Token autentikasi tidak valid.", nil)
		return
	}

	profile, err := h.profileService.GetProfile(r.Context(), idUsers)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			WriteError(w, http.StatusNotFound, "Profil pengguna tidak ditemukan.", nil)
			return
		}
		WriteError(w, http.StatusInternalServerError, "Gagal memuat profil pengguna.", nil)
		return
	}

	WriteSuccess(w, http.StatusOK, "Berhasil memuat profil pengguna.", profile)
}

// Update handles PUT /api/v1/profile.
func (h *ProfileHandler) Update(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	idUsers, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "Token autentikasi tidak valid.", nil)
		return
	}

	var req model.UpdateProfileRequest
	if err := DecodeJSON(r, &req); err != nil {
		WriteError(w, http.StatusBadRequest, "Format JSON tidak valid.", nil)
		return
	}

	if fieldErrors := model.ValidateStruct(req); fieldErrors != nil {
		WriteError(w, http.StatusUnprocessableEntity, "Data profil belum valid.", ErrorData("VALIDATION_ERROR", fieldErrors))
		return
	}

	profile, err := h.profileService.UpdateProfile(r.Context(), idUsers, req)
	if err != nil {
		if errors.Is(err, service.ErrEmailAlreadyExists) {
			WriteError(w, http.StatusConflict, "Email sudah terdaftar pada akun lain.", nil)
			return
		}
		if errors.Is(err, service.ErrNotFound) {
			WriteError(w, http.StatusNotFound, "Profil pengguna tidak ditemukan.", nil)
			return
		}
		WriteError(w, http.StatusInternalServerError, "Gagal memperbarui profil.", nil)
		return
	}

	WriteSuccess(w, http.StatusOK, "Profil berhasil diperbarui.", profile)
}

// ChangePassword handles PUT /api/v1/profile/password.
func (h *ProfileHandler) ChangePassword(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	idUsers, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "Token autentikasi tidak valid.", nil)
		return
	}

	var req model.ChangePasswordRequest
	if err := DecodeJSON(r, &req); err != nil {
		WriteError(w, http.StatusBadRequest, "Format JSON tidak valid.", nil)
		return
	}

	if fieldErrors := model.ValidateStruct(req); fieldErrors != nil {
		WriteError(w, http.StatusUnprocessableEntity, "Data password belum valid.", ErrorData("VALIDATION_ERROR", fieldErrors))
		return
	}

	if err := h.profileService.ChangePassword(r.Context(), idUsers, req); err != nil {
		if errors.Is(err, service.ErrInvalidCurrentPassword) {
			WriteError(w, http.StatusUnprocessableEntity, "Password lama tidak sesuai.", ErrorData("INVALID_CURRENT_PASSWORD", map[string]any{
				"current_password": "password lama tidak cocok",
			}))
			return
		}
		if errors.Is(err, service.ErrNotFound) {
			WriteError(w, http.StatusNotFound, "Profil pengguna tidak ditemukan.", nil)
			return
		}
		WriteError(w, http.StatusInternalServerError, "Gagal memperbarui password.", nil)
		return
	}

	WriteSuccess(w, http.StatusOK, "Password berhasil diperbarui.", nil)
}

// UploadAvatar handles POST /api/v1/profile/avatar (multipart/form-data field "avatar").
func (h *ProfileHandler) UploadAvatar(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	idUsers, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "Token autentikasi tidak valid.", nil)
		return
	}

	const maxMultipartBody = service.MaxAvatarSizeBytes + 64*1024
	r.Body = http.MaxBytesReader(w, r.Body, maxMultipartBody)

	if err := r.ParseMultipartForm(service.MaxAvatarSizeBytes); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			WriteError(w, http.StatusRequestEntityTooLarge, "Ukuran foto profil maksimal 2 MB.", ErrorData("FILE_TOO_LARGE", map[string]any{
				"max_bytes": service.MaxAvatarSizeBytes,
			}))
			return
		}
		WriteError(w, http.StatusBadRequest, "Format unggahan multipart tidak valid.", nil)
		return
	}

	file, _, err := r.FormFile("avatar")
	if err != nil {
		WriteError(w, http.StatusBadRequest, "File foto (field avatar) wajib disertakan.", nil)
		return
	}
	defer func() { _ = file.Close() }()

	data, err := io.ReadAll(io.LimitReader(file, service.MaxAvatarSizeBytes+1))
	if err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			WriteError(w, http.StatusRequestEntityTooLarge, "Ukuran foto profil maksimal 2 MB.", ErrorData("FILE_TOO_LARGE", map[string]any{
				"max_bytes": service.MaxAvatarSizeBytes,
			}))
			return
		}
		WriteError(w, http.StatusInternalServerError, "Gagal membaca file foto profil.", nil)
		return
	}

	res, err := h.profileService.UploadAvatar(r.Context(), idUsers, data)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrFileTooLarge):
			WriteError(w, http.StatusRequestEntityTooLarge, "Ukuran foto profil maksimal 2 MB.", ErrorData("FILE_TOO_LARGE", map[string]any{
				"max_bytes": service.MaxAvatarSizeBytes,
			}))
		case errors.Is(err, service.ErrInvalidFileType):
			WriteError(w, http.StatusUnprocessableEntity, "Format foto harus berupa JPEG, PNG, atau WebP.", ErrorData("INVALID_FILE_TYPE", map[string]any{
				"allowed_types": []string{"image/jpeg", "image/png", "image/webp"},
			}))
		case errors.Is(err, service.ErrNotFound):
			WriteError(w, http.StatusNotFound, "Profil pengguna tidak ditemukan.", nil)
		default:
			WriteError(w, http.StatusInternalServerError, "Gagal menyimpan foto profil.", nil)
		}
		return
	}

	WriteSuccess(w, http.StatusOK, "Foto profil berhasil diperbarui.", res)
}

// DeleteAvatar handles DELETE /api/v1/profile/avatar.
func (h *ProfileHandler) DeleteAvatar(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	idUsers, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "Token autentikasi tidak valid.", nil)
		return
	}

	res, err := h.profileService.DeleteAvatar(r.Context(), idUsers)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			WriteError(w, http.StatusNotFound, "Profil pengguna tidak ditemukan.", nil)
			return
		}
		WriteError(w, http.StatusInternalServerError, "Gagal menghapus foto profil.", nil)
		return
	}

	WriteSuccess(w, http.StatusOK, "Foto profil berhasil dihapus.", res)
}

// ServeAvatar handles GET /uploads/avatars/*filepath safely without directory traversal.
func (h *ProfileHandler) ServeAvatar(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	rawPath := strings.TrimPrefix(ps.ByName("filepath"), "/")
	if rawPath == "" || strings.Contains(rawPath, "/") || strings.Contains(rawPath, "\\") || strings.Contains(rawPath, "..") {
		WriteError(w, http.StatusNotFound, "Foto profil tidak ditemukan.", nil)
		return
	}

	filename := filepath.Base(rawPath)
	if filename == "." || filename == ".." || filename == "" {
		WriteError(w, http.StatusNotFound, "Foto profil tidak ditemukan.", nil)
		return
	}

	fullPath := filepath.Join(h.profileService.UploadDir(), filename)
	info, err := os.Stat(fullPath)
	if err != nil || info.IsDir() {
		WriteError(w, http.StatusNotFound, "Foto profil tidak ditemukan.", nil)
		return
	}

	w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	http.ServeFile(w, r, fullPath)
}
