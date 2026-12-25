package service

import (
	"context"
	"database/sql"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"

	"gofinance/internal/config"
	"gofinance/internal/database"
	"gofinance/internal/model"
	"gofinance/internal/repository"
)

func openServiceTestDB(t *testing.T) *sql.DB {
	t.Helper()
	cfg, err := config.Load("../../.env")
	require.NoError(t, err, "backend/.env is required to run service tests")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	db, err := database.NewMySQL(ctx, cfg.DBDSN)
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func TestAuth_Register(t *testing.T) {
	db := openServiceTestDB(t)
	userRepo := repository.NewUserRepository(db)
	walletRepo := repository.NewWalletRepository(db)
	svc := NewAuthService(db, userRepo, walletRepo, "Asia/Jakarta", "test-jwt-secret", 24*time.Hour)
	ctx := context.Background()

	uniqueEmail := fmt.Sprintf("auth_%d@example.com", time.Now().UnixNano())
	var createdUserIDs []uint64
	t.Cleanup(func() {
		for _, id := range createdUserIDs {
			_, _ = db.Exec("DELETE FROM users WHERE id_users = ?", id)
		}
	})

	t.Run("registers user with bcrypt password and zero-balance wallet", func(t *testing.T) {
		dto, err := svc.Register(ctx, model.RegisterRequest{
			Name:     "  Budi Santoso  ",
			Email:    "  " + uniqueEmail + "  ",
			Password: "password123",
		}, "Asia/Makassar")
		require.NoError(t, err)
		createdUserIDs = append(createdUserIDs, dto.IDUsers)

		assert.Greater(t, dto.IDUsers, uint64(0))
		assert.Equal(t, "Budi Santoso", dto.Name)
		assert.Equal(t, uniqueEmail, dto.Email)
		assert.Equal(t, "Asia/Makassar", dto.Timezone)

		savedUser, err := userRepo.FindByID(ctx, dto.IDUsers)
		require.NoError(t, err)
		assert.NotEqual(t, "password123", savedUser.Password)
		require.NoError(t, bcrypt.CompareHashAndPassword([]byte(savedUser.Password), []byte("password123")))

		wallet, err := walletRepo.FindByUserID(ctx, db, dto.IDUsers)
		require.NoError(t, err)
		assert.Equal(t, int64(0), wallet.MainBalance)
		assert.Equal(t, int64(0), wallet.SavingsBalance)
	})

	t.Run("rejects duplicate email case-insensitively", func(t *testing.T) {
		dto, err := svc.Register(ctx, model.RegisterRequest{
			Name:     "Budi Duplikat",
			Email:    "AUTH_" + uniqueEmail[5:],
			Password: "password123",
		}, "Asia/Jakarta")
		require.ErrorIs(t, err, ErrEmailAlreadyExists)
		assert.Nil(t, dto)
	})

	t.Run("invalid timezone falls back to default", func(t *testing.T) {
		otherEmail := fmt.Sprintf("auth_tz_%d@example.com", time.Now().UnixNano())
		dto, err := svc.Register(ctx, model.RegisterRequest{
			Name:     "Siti",
			Email:    otherEmail,
			Password: "password123",
		}, "Mars/Olympus")
		require.NoError(t, err)
		createdUserIDs = append(createdUserIDs, dto.IDUsers)

		assert.Equal(t, "Asia/Jakarta", dto.Timezone)
	})
}

func TestAuth_LoginAndJWT(t *testing.T) {
	db := openServiceTestDB(t)
	userRepo := repository.NewUserRepository(db)
	walletRepo := repository.NewWalletRepository(db)

	fixedNow := time.Date(2026, 12, 25, 3, 0, 0, 0, time.UTC)
	svc := NewAuthService(db, userRepo, walletRepo, "Asia/Jakarta", "super-secret-jwt-key", 2*time.Hour)
	svc.now = func() time.Time { return fixedNow }

	ctx := context.Background()
	uniqueEmail := fmt.Sprintf("login_%d@example.com", time.Now().UnixNano())

	registered, err := svc.Register(ctx, model.RegisterRequest{
		Name:     "Andi",
		Email:    uniqueEmail,
		Password: "password123",
	}, "Asia/Jakarta")
	require.NoError(t, err)
	t.Cleanup(func() {
		_, _ = db.Exec("DELETE FROM users WHERE id_users = ?", registered.IDUsers)
	})

	t.Run("valid login returns signed JWT and syncs timezone", func(t *testing.T) {
		loginData, err := svc.Login(ctx, model.LoginRequest{
			Email:    uniqueEmail,
			Password: "password123",
		}, "Asia/Jayapura")
		require.NoError(t, err)
		assert.Equal(t, "Bearer", loginData.TokenType)
		assert.Equal(t, fixedNow.Add(2*time.Hour), loginData.ExpiresAt)
		assert.Equal(t, registered.IDUsers, loginData.User.IDUsers)
		assert.Equal(t, "Asia/Jayapura", loginData.User.Timezone)

		claims, err := svc.ParseToken(loginData.Token)
		require.NoError(t, err)
		assert.Equal(t, registered.IDUsers, claims.IDUsers)
		assert.Equal(t, uniqueEmail, claims.Email)
		assert.Equal(t, fixedNow.Unix(), claims.IssuedAt.Unix())
		assert.Equal(t, fixedNow.Add(2*time.Hour).Unix(), claims.ExpiresAt.Unix())

		uid, err := svc.VerifyAccessToken(loginData.Token)
		require.NoError(t, err)
		assert.Equal(t, registered.IDUsers, uid)
	})

	t.Run("wrong password returns ErrInvalidCredentials", func(t *testing.T) {
		res, err := svc.Login(ctx, model.LoginRequest{
			Email:    uniqueEmail,
			Password: "wrong-password",
		}, "Asia/Jakarta")
		require.ErrorIs(t, err, ErrInvalidCredentials)
		assert.Nil(t, res)
	})

	t.Run("unknown email returns ErrInvalidCredentials", func(t *testing.T) {
		res, err := svc.Login(ctx, model.LoginRequest{
			Email:    "unknown@example.com",
			Password: "password123",
		}, "Asia/Jakarta")
		require.ErrorIs(t, err, ErrInvalidCredentials)
		assert.Nil(t, res)
	})

	t.Run("expired or tampered token is rejected", func(t *testing.T) {
		loginData, err := svc.Login(ctx, model.LoginRequest{
			Email:    uniqueEmail,
			Password: "password123",
		}, "Asia/Jakarta")
		require.NoError(t, err)

		// Tampered signature
		_, err = svc.ParseToken(loginData.Token + "tampered")
		require.ErrorIs(t, err, ErrUnauthorized)

		// Token verified with a different secret
		otherSvc := NewAuthService(db, userRepo, walletRepo, "Asia/Jakarta", "different-secret", 2*time.Hour)
		otherSvc.now = func() time.Time { return fixedNow }
		_, err = otherSvc.ParseToken(loginData.Token)
		require.ErrorIs(t, err, ErrUnauthorized)

		// Expired token (advance clock past TTL)
		svc.now = func() time.Time { return fixedNow.Add(3 * time.Hour) }
		_, err = svc.ParseToken(loginData.Token)
		require.ErrorIs(t, err, ErrUnauthorized)
	})
}
