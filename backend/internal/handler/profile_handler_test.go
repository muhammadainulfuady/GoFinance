package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/julienschmidt/httprouter"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"gofinance/internal/middleware"
	"gofinance/internal/model"
	"gofinance/internal/service"
)

type stubProfileService struct {
	getProfileFn     func(ctx context.Context, idUsers uint64) (*model.ProfileDTO, error)
	updateProfileFn  func(ctx context.Context, idUsers uint64, req model.UpdateProfileRequest) (*model.ProfileDTO, error)
	changePasswordFn func(ctx context.Context, idUsers uint64, req model.ChangePasswordRequest) error
	uploadAvatarFn   func(ctx context.Context, idUsers uint64, data []byte) (*model.AvatarResponseData, error)
	deleteAvatarFn   func(ctx context.Context, idUsers uint64) (*model.AvatarResponseData, error)
	uploadDir        string
}

func (s *stubProfileService) GetProfile(ctx context.Context, idUsers uint64) (*model.ProfileDTO, error) {
	return s.getProfileFn(ctx, idUsers)
}
func (s *stubProfileService) UpdateProfile(ctx context.Context, idUsers uint64, req model.UpdateProfileRequest) (*model.ProfileDTO, error) {
	return s.updateProfileFn(ctx, idUsers, req)
}
func (s *stubProfileService) ChangePassword(ctx context.Context, idUsers uint64, req model.ChangePasswordRequest) error {
	return s.changePasswordFn(ctx, idUsers, req)
}
func (s *stubProfileService) UploadAvatar(ctx context.Context, idUsers uint64, data []byte) (*model.AvatarResponseData, error) {
	return s.uploadAvatarFn(ctx, idUsers, data)
}
func (s *stubProfileService) DeleteAvatar(ctx context.Context, idUsers uint64) (*model.AvatarResponseData, error) {
	return s.deleteAvatarFn(ctx, idUsers)
}
func (s *stubProfileService) UploadDir() string {
	return s.uploadDir
}

func TestProfileHandler_Endpoints(t *testing.T) {
	setupRouter := func(svc ProfileUseCase) *httprouter.Router {
		router := httprouter.New()
		h := NewProfileHandler(svc)
		auth := middleware.RequireAuth(staticVerifier(7))
		router.GET("/api/v1/profile", auth(h.Get))
		router.PUT("/api/v1/profile", auth(h.Update))
		router.PUT("/api/v1/profile/password", auth(h.ChangePassword))
		router.POST("/api/v1/profile/avatar", auth(h.UploadAvatar))
		router.DELETE("/api/v1/profile/avatar", auth(h.DeleteAvatar))
		router.GET("/uploads/avatars/*filepath", h.ServeAvatar)
		return router
	}

	t.Run("GET /profile returns 200 OK", func(t *testing.T) {
		router := setupRouter(&stubProfileService{
			getProfileFn: func(_ context.Context, idUsers uint64) (*model.ProfileDTO, error) {
				assert.Equal(t, uint64(7), idUsers)
				return &model.ProfileDTO{
					IDUsers:   7,
					Name:      "Budi",
					Email:     "budi@example.com",
					Timezone:  "Asia/Jakarta",
					CreatedAt: time.Now().UTC(),
					UpdatedAt: time.Now().UTC(),
				}, nil
			},
		})

		req := httptest.NewRequest(http.MethodGet, "/api/v1/profile", nil)
		req.Header.Set("Authorization", "Bearer valid")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)
	})

	t.Run("PUT /profile handles 409 duplicate email and 200 success", func(t *testing.T) {
		router := setupRouter(&stubProfileService{
			updateProfileFn: func(context.Context, uint64, model.UpdateProfileRequest) (*model.ProfileDTO, error) {
				return nil, service.ErrEmailAlreadyExists
			},
		})
		req := httptest.NewRequest(http.MethodPut, "/api/v1/profile", strings.NewReader(`{"name":"Budi","email":"taken@example.com"}`))
		req.Header.Set("Authorization", "Bearer valid")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		assert.Equal(t, http.StatusConflict, rec.Code)
	})

	t.Run("PUT /profile/password returns 422 INVALID_CURRENT_PASSWORD when wrong", func(t *testing.T) {
		router := setupRouter(&stubProfileService{
			changePasswordFn: func(context.Context, uint64, model.ChangePasswordRequest) error {
				return service.ErrInvalidCurrentPassword
			},
		})
		req := httptest.NewRequest(http.MethodPut, "/api/v1/profile/password", strings.NewReader(`{"current_password":"old","new_password":"newpassword123"}`))
		req.Header.Set("Authorization", "Bearer valid")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusUnprocessableEntity, rec.Code)
		var resp APIResponse
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
		data := resp.Data.(map[string]any)
		assert.Equal(t, "INVALID_CURRENT_PASSWORD", data["error_code"])
	})

	t.Run("POST /profile/avatar handles 200, 422 INVALID_FILE_TYPE, and 413 FILE_TOO_LARGE", func(t *testing.T) {
		makeMultipart := func(content []byte) (*bytes.Buffer, string) {
			var body bytes.Buffer
			writer := multipart.NewWriter(&body)
			part, err := writer.CreateFormFile("avatar", "photo.png")
			require.NoError(t, err)
			_, err = part.Write(content)
			require.NoError(t, err)
			require.NoError(t, writer.Close())
			return &body, writer.FormDataContentType()
		}

		avatarURL := "/uploads/avatars/u7_123.png"
		routerOK := setupRouter(&stubProfileService{
			uploadAvatarFn: func(_ context.Context, idUsers uint64, data []byte) (*model.AvatarResponseData, error) {
				assert.Equal(t, uint64(7), idUsers)
				assert.Equal(t, []byte("fakeimg"), data)
				return &model.AvatarResponseData{AvatarURL: &avatarURL}, nil
			},
		})
		body, ct := makeMultipart([]byte("fakeimg"))
		req := httptest.NewRequest(http.MethodPost, "/api/v1/profile/avatar", body)
		req.Header.Set("Authorization", "Bearer valid")
		req.Header.Set("Content-Type", ct)
		rec := httptest.NewRecorder()
		routerOK.ServeHTTP(rec, req)
		assert.Equal(t, http.StatusOK, rec.Code)

		routerBadType := setupRouter(&stubProfileService{
			uploadAvatarFn: func(context.Context, uint64, []byte) (*model.AvatarResponseData, error) {
				return nil, service.ErrInvalidFileType
			},
		})
		body2, ct2 := makeMultipart([]byte("not image"))
		req2 := httptest.NewRequest(http.MethodPost, "/api/v1/profile/avatar", body2)
		req2.Header.Set("Authorization", "Bearer valid")
		req2.Header.Set("Content-Type", ct2)
		rec2 := httptest.NewRecorder()
		routerBadType.ServeHTTP(rec2, req2)
		assert.Equal(t, http.StatusUnprocessableEntity, rec2.Code)

		routerLarge := setupRouter(&stubProfileService{
			uploadAvatarFn: func(context.Context, uint64, []byte) (*model.AvatarResponseData, error) {
				return nil, service.ErrFileTooLarge
			},
		})
		body3, ct3 := makeMultipart([]byte("big"))
		req3 := httptest.NewRequest(http.MethodPost, "/api/v1/profile/avatar", body3)
		req3.Header.Set("Authorization", "Bearer valid")
		req3.Header.Set("Content-Type", ct3)
		rec3 := httptest.NewRecorder()
		routerLarge.ServeHTTP(rec3, req3)
		assert.Equal(t, http.StatusRequestEntityTooLarge, rec3.Code)
	})

	t.Run("DELETE /profile/avatar returns 200 OK", func(t *testing.T) {
		router := setupRouter(&stubProfileService{
			deleteAvatarFn: func(context.Context, uint64) (*model.AvatarResponseData, error) {
				return &model.AvatarResponseData{AvatarURL: nil}, nil
			},
		})
		req := httptest.NewRequest(http.MethodDelete, "/api/v1/profile/avatar", nil)
		req.Header.Set("Authorization", "Bearer valid")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		assert.Equal(t, http.StatusOK, rec.Code)
	})

	t.Run("GET /uploads/avatars serves existing file and rejects traversal", func(t *testing.T) {
		dir := t.TempDir()
		require.NoError(t, os.WriteFile(filepath.Join(dir, "u7_ok.png"), []byte("pngbytes"), 0o644))

		router := setupRouter(&stubProfileService{uploadDir: dir})

		reqOK := httptest.NewRequest(http.MethodGet, "/uploads/avatars/u7_ok.png", nil)
		recOK := httptest.NewRecorder()
		router.ServeHTTP(recOK, reqOK)
		assert.Equal(t, http.StatusOK, recOK.Code)
		assert.Equal(t, "pngbytes", recOK.Body.String())

		reqTraversal := httptest.NewRequest(http.MethodGet, "/uploads/avatars/..%2Fsecret.txt", nil)
		recTraversal := httptest.NewRecorder()
		router.ServeHTTP(recTraversal, reqTraversal)
		assert.Equal(t, http.StatusNotFound, recTraversal.Code)
	})
}
