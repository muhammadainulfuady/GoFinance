package repository

import (
	"context"
	"database/sql"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"gofinance/internal/config"
	"gofinance/internal/database"
	"gofinance/internal/model"
)

func openTestMySQL(t *testing.T) *sql.DB {
	t.Helper()
	cfg, err := config.Load("../../.env")
	require.NoError(t, err, "backend/.env is required to run repository tests against MySQL")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	db, err := database.NewMySQL(ctx, cfg.DBDSN)
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func TestUserRepository_CRUDAndErrors(t *testing.T) {
	db := openTestMySQL(t)
	repo := NewUserRepository(db)
	ctx := context.Background()

	now := time.Now().UTC().Truncate(time.Millisecond)
	uniqueEmail := fmt.Sprintf("userrepo_%d@example.com", time.Now().UnixNano())

	var createdID uint64
	t.Cleanup(func() {
		if createdID > 0 {
			_, _ = db.Exec("DELETE FROM users WHERE id_users = ?", createdID)
		}
	})

	err := database.WithTx(ctx, db, func(tx *sql.Tx) error {
		id, err := repo.CreateUser(ctx, tx, &model.User{
			Name:      "Budi Test",
			Email:     uniqueEmail,
			Password:  "hashed-pw",
			Timezone:  "Asia/Jakarta",
			CreatedAt: now,
			UpdatedAt: now,
		})
		if err != nil {
			return err
		}
		createdID = id
		return nil
	})
	require.NoError(t, err)
	assert.Greater(t, createdID, uint64(0))

	t.Run("duplicate email returns ErrDuplicateEmail", func(t *testing.T) {
		_, err := repo.CreateUser(ctx, db, &model.User{
			Name:      "Duplicate",
			Email:     uniqueEmail,
			Password:  "hashed-pw",
			Timezone:  "Asia/Jakarta",
			CreatedAt: now,
			UpdatedAt: now,
		})
		require.ErrorIs(t, err, ErrDuplicateEmail)
	})

	t.Run("FindByEmail returns saved user", func(t *testing.T) {
		u, err := repo.FindByEmail(ctx, uniqueEmail)
		require.NoError(t, err)
		assert.Equal(t, createdID, u.IDUsers)
		assert.Equal(t, "Budi Test", u.Name)
		assert.Equal(t, "Asia/Jakarta", u.Timezone)
	})

	t.Run("FindByID returns saved user", func(t *testing.T) {
		u, err := repo.FindByID(ctx, createdID)
		require.NoError(t, err)
		assert.Equal(t, uniqueEmail, u.Email)
	})

	t.Run("UpdateTimezone updates timezone", func(t *testing.T) {
		later := now.Add(time.Minute)
		require.NoError(t, repo.UpdateTimezone(ctx, createdID, "Asia/Makassar", later))

		u, err := repo.FindByID(ctx, createdID)
		require.NoError(t, err)
		assert.Equal(t, "Asia/Makassar", u.Timezone)
	})

	t.Run("not found returns ErrNotFound", func(t *testing.T) {
		_, err := repo.FindByEmail(ctx, "does-not-exist@example.com")
		require.ErrorIs(t, err, ErrNotFound)

		_, err = repo.FindByID(ctx, 999999999)
		require.ErrorIs(t, err, ErrNotFound)

		err = repo.UpdateTimezone(ctx, 999999999, "Asia/Jakarta", now)
		require.ErrorIs(t, err, ErrNotFound)
	})
}
