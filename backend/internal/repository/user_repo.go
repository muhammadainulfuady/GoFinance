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
		INSERT INTO users (name, email, password, avatar_url, timezone, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`

	var avatar sql.NullString
	if user.AvatarURL != nil {
		avatar = sql.NullString{String: *user.AvatarURL, Valid: true}
	}

	res, err := exec.ExecContext(
		ctx,
		query,
		user.Name,
		user.Email,
		user.Password,
		avatar,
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
		SELECT id_users, name, email, password, avatar_url, timezone, created_at, updated_at
		FROM users
		WHERE email = ?
		LIMIT 1
	`
	return r.scanOne(ctx, query, email)
}

// FindByID retrieves a user by id_users or returns ErrNotFound.
func (r *UserRepository) FindByID(ctx context.Context, idUsers uint64) (*model.User, error) {
	const query = `
		SELECT id_users, name, email, password, avatar_url, timezone, created_at, updated_at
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
		if _, err := r.FindByID(ctx, idUsers); err != nil {
			return err
		}
	}
	return nil
}

// UpdateProfile updates the user's name and email, mapping duplicate email errors to ErrDuplicateEmail.
func (r *UserRepository) UpdateProfile(ctx context.Context, idUsers uint64, name, email string, updatedAt time.Time) error {
	const query = `
		UPDATE users
		SET name = ?, email = ?, updated_at = ?
		WHERE id_users = ?
	`

	res, err := r.db.ExecContext(ctx, query, name, email, updatedAt.UTC(), idUsers)
	if err != nil {
		if isDuplicateEntryError(err) {
			return ErrDuplicateEmail
		}
		return fmt.Errorf("update user profile: %w", err)
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("check updated profile rows: %w", err)
	}
	if affected == 0 {
		if _, err := r.FindByID(ctx, idUsers); err != nil {
			return err
		}
	}
	return nil
}

// UpdatePassword updates the user's bcrypt password hash.
func (r *UserRepository) UpdatePassword(ctx context.Context, idUsers uint64, hashedPassword string, updatedAt time.Time) error {
	const query = `
		UPDATE users
		SET password = ?, updated_at = ?
		WHERE id_users = ?
	`

	res, err := r.db.ExecContext(ctx, query, hashedPassword, updatedAt.UTC(), idUsers)
	if err != nil {
		return fmt.Errorf("update user password: %w", err)
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("check updated password rows: %w", err)
	}
	if affected == 0 {
		if _, err := r.FindByID(ctx, idUsers); err != nil {
			return err
		}
	}
	return nil
}

// UpdateAvatar updates or clears (when nil) the user's avatar_url path.
func (r *UserRepository) UpdateAvatar(ctx context.Context, idUsers uint64, avatarURL *string, updatedAt time.Time) error {
	const query = `
		UPDATE users
		SET avatar_url = ?, updated_at = ?
		WHERE id_users = ?
	`

	var val sql.NullString
	if avatarURL != nil {
		val = sql.NullString{String: *avatarURL, Valid: true}
	}

	res, err := r.db.ExecContext(ctx, query, val, updatedAt.UTC(), idUsers)
	if err != nil {
		return fmt.Errorf("update user avatar: %w", err)
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("check updated avatar rows: %w", err)
	}
	if affected == 0 {
		if _, err := r.FindByID(ctx, idUsers); err != nil {
			return err
		}
	}
	return nil
}

func (r *UserRepository) scanOne(ctx context.Context, query string, arg any) (*model.User, error) {
	var u model.User
	var avatar sql.NullString
	err := r.db.QueryRowContext(ctx, query, arg).Scan(
		&u.IDUsers,
		&u.Name,
		&u.Email,
		&u.Password,
		&avatar,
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
	if avatar.Valid {
		v := avatar.String
		u.AvatarURL = &v
	}
	return &u, nil
}
