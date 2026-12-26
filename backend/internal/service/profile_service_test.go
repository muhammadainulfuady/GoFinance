package service

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"gofinance/internal/model"
	"gofinance/internal/repository"
)

func makeTinyPNG(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	img.Set(0, 0, color.RGBA{R: 14, G: 116, B: 144, A: 255})
	var buf bytes.Buffer
	require.NoError(t, png.Encode(&buf, img))
	return buf.Bytes()
}

func TestProfileService_FullLifecycle(t *testing.T) {
	db := openServiceTestDB(t)
	userRepo := repository.NewUserRepository(db)
	walletRepo := repository.NewWalletRepository(db)

	authSvc := NewAuthService(db, userRepo, walletRepo, "Asia/Jakarta", "jwt-secret", time.Hour)
	uploadDir := t.TempDir()
	profileSvc := NewProfileService(userRepo, uploadDir)

	ctx := context.Background()
	stamp := time.Now().UnixNano()
	emailA := fmt.Sprintf("profile_a_%d@example.com", stamp)
	emailB := fmt.Sprintf("profile_b_%d@example.com", stamp)

	userA, err := authSvc.Register(ctx, model.RegisterRequest{
		Name:     "Budi Awal",
		Email:    emailA,
		Password: "password123",
	}, "Asia/Jakarta")
	require.NoError(t, err)

	userB, err := authSvc.Register(ctx, model.RegisterRequest{
		Name:     "Siti Lain",
		Email:    emailB,
		Password: "password123",
	}, "Asia/Jakarta")
	require.NoError(t, err)

	t.Cleanup(func() {
		_, _ = db.Exec("DELETE FROM users WHERE id_users IN (?, ?)", userA.IDUsers, userB.IDUsers)
	})

	t.Run("GetProfile returns initial profile with nil avatar_url", func(t *testing.T) {
		prof, err := profileSvc.GetProfile(ctx, userA.IDUsers)
		require.NoError(t, err)
		assert.Equal(t, userA.IDUsers, prof.IDUsers)
		assert.Equal(t, "Budi Awal", prof.Name)
		assert.Equal(t, emailA, prof.Email)
		assert.Nil(t, prof.AvatarURL)
	})

	t.Run("UpdateProfile updates name & email and rejects another user's email", func(t *testing.T) {
		_, err := profileSvc.UpdateProfile(ctx, userA.IDUsers, model.UpdateProfileRequest{
			Name:  "Budi Duplikat",
			Email: emailB,
		})
		require.ErrorIs(t, err, ErrEmailAlreadyExists)

		newEmail := fmt.Sprintf("profile_a_new_%d@example.com", stamp)
		updated, err := profileSvc.UpdateProfile(ctx, userA.IDUsers, model.UpdateProfileRequest{
			Name:  "Budi Pratama",
			Email: newEmail,
		})
		require.NoError(t, err)
		assert.Equal(t, "Budi Pratama", updated.Name)
		assert.Equal(t, newEmail, updated.Email)
		emailA = newEmail
	})

	t.Run("ChangePassword validates current_password and allows login with new password", func(t *testing.T) {
		err := profileSvc.ChangePassword(ctx, userA.IDUsers, model.ChangePasswordRequest{
			CurrentPassword: "wrongpassword",
			NewPassword:     "newpassword456",
		})
		require.ErrorIs(t, err, ErrInvalidCurrentPassword)

		err = profileSvc.ChangePassword(ctx, userA.IDUsers, model.ChangePasswordRequest{
			CurrentPassword: "password123",
			NewPassword:     "newpassword456",
		})
		require.NoError(t, err)

		_, err = authSvc.Login(ctx, model.LoginRequest{
			Email:    emailA,
			Password: "password123",
		}, "Asia/Jakarta")
		require.ErrorIs(t, err, ErrInvalidCredentials)

		loginRes, err := authSvc.Login(ctx, model.LoginRequest{
			Email:    emailA,
			Password: "newpassword456",
		}, "Asia/Jakarta")
		require.NoError(t, err)
		assert.Equal(t, "Budi Pratama", loginRes.User.Name)
	})

	t.Run("UploadAvatar validates MIME & size, replaces old file, and DeleteAvatar cleans up", func(t *testing.T) {
		// Reject non-image payload
		_, err := profileSvc.UploadAvatar(ctx, userA.IDUsers, []byte("plain text not an image"))
		require.ErrorIs(t, err, ErrInvalidFileType)

		// Reject > 2 MB payload
		oversized := make([]byte, MaxAvatarSizeBytes+1)
		_, err = profileSvc.UploadAvatar(ctx, userA.IDUsers, oversized)
		require.ErrorIs(t, err, ErrFileTooLarge)

		// Upload first PNG
		pngBytes := makeTinyPNG(t)
		t1 := time.Date(2026, 12, 26, 6, 30, 0, 0, time.UTC)
		profileSvc.now = func() time.Time { return t1 }

		firstRes, err := profileSvc.UploadAvatar(ctx, userA.IDUsers, pngBytes)
		require.NoError(t, err)
		require.NotNil(t, firstRes.AvatarURL)
		assert.True(t, strings.HasPrefix(*firstRes.AvatarURL, "/uploads/avatars/"))
		firstFile := filepath.Join(uploadDir, filepath.Base(*firstRes.AvatarURL))
		_, statErr := os.Stat(firstFile)
		require.NoError(t, statErr)

		// Login response now includes avatar_url
		loginRes, err := authSvc.Login(ctx, model.LoginRequest{
			Email:    emailA,
			Password: "newpassword456",
		}, "Asia/Jakarta")
		require.NoError(t, err)
		require.NotNil(t, loginRes.User.AvatarURL)
		assert.Equal(t, *firstRes.AvatarURL, *loginRes.User.AvatarURL)

		// Upload second PNG replaces and removes the first file
		profileSvc.now = func() time.Time { return t1.Add(time.Second) }
		secondRes, err := profileSvc.UploadAvatar(ctx, userA.IDUsers, pngBytes)
		require.NoError(t, err)
		require.NotNil(t, secondRes.AvatarURL)
		assert.NotEqual(t, *firstRes.AvatarURL, *secondRes.AvatarURL)

		_, firstStatErr := os.Stat(firstFile)
		assert.True(t, os.IsNotExist(firstStatErr), "old avatar file should be deleted on replace")

		secondFile := filepath.Join(uploadDir, filepath.Base(*secondRes.AvatarURL))
		_, secondStatErr := os.Stat(secondFile)
		require.NoError(t, secondStatErr)

		// DeleteAvatar clears DB and removes second file
		delRes, err := profileSvc.DeleteAvatar(ctx, userA.IDUsers)
		require.NoError(t, err)
		assert.Nil(t, delRes.AvatarURL)

		_, afterDelStatErr := os.Stat(secondFile)
		assert.True(t, os.IsNotExist(afterDelStatErr), "avatar file should be removed on delete")
	})
}
