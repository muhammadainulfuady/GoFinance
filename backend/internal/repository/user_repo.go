package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"gofinance/internal/model"
)

// UserRepository handles raw SQL persistence for the users table.
type UserRepository struct {
	db *sql.DB
}

// NewUserRepository creates a UserRepository backed by db.
func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

// CreateUser inserts a new user row and returns its generated id_users.
func (r *UserRepository) CreateUser(ctx context.Context, exec DBTX, user *model.User) (uint64, error) {
	if exec == nil {
		exec = r.db
	}

	const query = `
		INSERT INTO users (name, email, password, timezone, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?)
	`

	res, err := exec.ExecContext(
		ctx,
		query,
		user.Name,
		user.Email,
		user.Password,
		user.Timezone,
		user.CreatedAt.UTC(),
		user.UpdatedAt.UTC(),
	)
	if err != nil {
		if isDuplicateEntryError(err) {
			return 0, ErrDuplicateEmail
		}
		return 0, fmt.Errorf("insert user: %w", err)
	}

	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("read inserted id_users: %w", err)
	}

	return uint64(id), nil
}

// FindByEmail retrieves a user by email or returns ErrNotFound.
func (r *UserRepository) FindByEmail(ctx context.Context, email string) (*model.User, error) {
	const query = `
		SELECT id_users, name, email, password, timezone, created_at, updated_at
		FROM users
		WHERE email = ?
		LIMIT 1
	`
	return r.scanOne(ctx, query, email)
}

// FindByID retrieves a user by id_users or returns ErrNotFound.
func (r *UserRepository) FindByID(ctx context.Context, idUsers uint64) (*model.User, error) {
	const query = `
		SELECT id_users, name, email, password, timezone, created_at, updated_at
		FROM users
		WHERE id_users = ?
		LIMIT 1
	`
	return r.scanOne(ctx, query, idUsers)
}

// UpdateTimezone updates the user's last detected timezone.
func (r *UserRepository) UpdateTimezone(ctx context.Context, idUsers uint64, tz string, updatedAt time.Time) error {
	const query = `
		UPDATE users
		SET timezone = ?, updated_at = ?
		WHERE id_users = ?
	`

	res, err := r.db.ExecContext(ctx, query, tz, updatedAt.UTC(), idUsers)
	if err != nil {
		return fmt.Errorf("update user timezone: %w", err)
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("check updated user rows: %w", err)
	}
	if affected == 0 {
		// MySQL reports 0 affected rows when values are unchanged; verify existence explicitly.
		if _, err := r.FindByID(ctx, idUsers); err != nil {
			return err
		}
	}
	return nil
}

func (r *UserRepository) scanOne(ctx context.Context, query string, arg any) (*model.User, error) {
	var u model.User
	err := r.db.QueryRowContext(ctx, query, arg).Scan(
		&u.IDUsers,
		&u.Name,
		&u.Email,
		&u.Password,
		&u.Timezone,
		&u.CreatedAt,
		&u.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("query user: %w", err)
	}
	return &u, nil
}
