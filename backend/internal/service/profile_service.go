package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"

	"gofinance/internal/model"
	"gofinance/internal/repository"
)

const (
	// MaxAvatarSizeBytes limits uploaded profile images to 2 MB.
	MaxAvatarSizeBytes = 2 * 1024 * 1024
	avatarURLPrefix    = "/uploads/avatars/"
)

// ProfileService handles reading/updating user profile details, password changes, and avatar uploads.
type ProfileService struct {
	userRepo  *repository.UserRepository
	uploadDir string
	now       func() time.Time
}

// NewProfileService constructs a ProfileService storing avatars in uploadDir.
func NewProfileService(userRepo *repository.UserRepository, uploadDir string) *ProfileService {
	dir := strings.TrimSpace(uploadDir)
	if dir == "" {
		dir = filepath.Join("uploads", "avatars")
	}
	return &ProfileService{
		userRepo:  userRepo,
		uploadDir: dir,
		now:       time.Now,
	}
}

// UploadDir returns the filesystem directory where avatar files are stored.
func (s *ProfileService) UploadDir() string {
	return s.uploadDir
}

// GetProfile returns the authenticated user's profile.
func (s *ProfileService) GetProfile(ctx context.Context, idUsers uint64) (*model.ProfileDTO, error) {
	user, err := s.userRepo.FindByID(ctx, idUsers)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("find user profile: %w", err)
	}
	return toProfileDTO(user), nil
}

// UpdateProfile updates the user's name and email, enforcing email uniqueness.
func (s *ProfileService) UpdateProfile(ctx context.Context, idUsers uint64, req model.UpdateProfileRequest) (*model.ProfileDTO, error) {
	name := strings.TrimSpace(req.Name)
	email := strings.ToLower(strings.TrimSpace(req.Email))

	existing, err := s.userRepo.FindByEmail(ctx, email)
	if err != nil && !errors.Is(err, repository.ErrNotFound) {
		return nil, fmt.Errorf("check email availability: %w", err)
	}
	if existing != nil && existing.IDUsers != idUsers {
		return nil, ErrEmailAlreadyExists
	}

	now := s.now().UTC()
	if err := s.userRepo.UpdateProfile(ctx, idUsers, name, email, now); err != nil {
		if errors.Is(err, repository.ErrDuplicateEmail) {
			return nil, ErrEmailAlreadyExists
		}
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("update profile: %w", err)
	}

	return s.GetProfile(ctx, idUsers)
}

// ChangePassword verifies current_password against bcrypt and replaces it with new_password.
func (s *ProfileService) ChangePassword(ctx context.Context, idUsers uint64, req model.ChangePasswordRequest) error {
	user, err := s.userRepo.FindByID(ctx, idUsers)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return ErrNotFound
		}
		return fmt.Errorf("find user for password change: %w", err)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.CurrentPassword)); err != nil {
		return ErrInvalidCurrentPassword
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("hash new password: %w", err)
	}

	now := s.now().UTC()
	if err := s.userRepo.UpdatePassword(ctx, idUsers, string(hashed), now); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return ErrNotFound
		}
		return fmt.Errorf("update password: %w", err)
	}
	return nil
}

// UploadAvatar validates file size and image MIME bytes, writes the new file, updates DB, and removes any previous avatar.
func (s *ProfileService) UploadAvatar(ctx context.Context, idUsers uint64, data []byte) (*model.AvatarResponseData, error) {
	if len(data) == 0 {
		return nil, ErrInvalidFileType
	}
	if len(data) > MaxAvatarSizeBytes {
		return nil, ErrFileTooLarge
	}

	ext, ok := allowedAvatarExt(http.DetectContentType(data))
	if !ok {
		return nil, ErrInvalidFileType
	}

	user, err := s.userRepo.FindByID(ctx, idUsers)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("find user for avatar upload: %w", err)
	}

	if err := os.MkdirAll(s.uploadDir, 0o755); err != nil {
		return nil, fmt.Errorf("prepare avatar directory: %w", err)
	}

	now := s.now().UTC()
	filename, err := generateAvatarFilename(ext)
	if err != nil {
		return nil, fmt.Errorf("generate avatar filename: %w", err)
	}
	targetPath := filepath.Join(s.uploadDir, filename)

	if err := os.WriteFile(targetPath, data, 0o644); err != nil {
		return nil, fmt.Errorf("write avatar file: %w", err)
	}

	publicPath := avatarURLPrefix + filename
	if err := s.userRepo.UpdateAvatar(ctx, idUsers, &publicPath, now); err != nil {
		_ = os.Remove(targetPath)
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("save avatar url: %w", err)
	}

	s.removeOldAvatarFile(user.AvatarURL, filename)

	return &model.AvatarResponseData{
		AvatarURL: &publicPath,
	}, nil
}

// DeleteAvatar clears the user's avatar_url and removes the stored file from disk if present.
func (s *ProfileService) DeleteAvatar(ctx context.Context, idUsers uint64) (*model.AvatarResponseData, error) {
	user, err := s.userRepo.FindByID(ctx, idUsers)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("find user for avatar delete: %w", err)
	}

	now := s.now().UTC()
	if err := s.userRepo.UpdateAvatar(ctx, idUsers, nil, now); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("clear avatar url: %w", err)
	}

	s.removeOldAvatarFile(user.AvatarURL, "")

	return &model.AvatarResponseData{
		AvatarURL: nil,
	}, nil
}

func (s *ProfileService) removeOldAvatarFile(oldURL *string, keepFilename string) {
	if oldURL == nil || !strings.HasPrefix(*oldURL, avatarURLPrefix) {
		return
	}
	base := filepath.Base(strings.TrimPrefix(*oldURL, avatarURLPrefix))
	if base == "" || base == "." || base == ".." || base == keepFilename {
		return
	}
	_ = os.Remove(filepath.Join(s.uploadDir, base))
}

func generateAvatarFilename(ext string) (string, error) {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf) + ext, nil
}

func allowedAvatarExt(mimeType string) (string, bool) {
	switch mimeType {
	case "image/jpeg":
		return ".jpg", true
	case "image/png":
		return ".png", true
	case "image/webp":
		return ".webp", true
	default:
		return "", false
	}
}

func toProfileDTO(u *model.User) *model.ProfileDTO {
	return &model.ProfileDTO{
		IDUsers:   u.IDUsers,
		Name:      u.Name,
		Email:     u.Email,
		AvatarURL: u.AvatarURL,
		Timezone:  u.Timezone,
		CreatedAt: u.CreatedAt,
		UpdatedAt: u.UpdatedAt,
	}
}
