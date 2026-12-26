package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"gofinance/internal/model"
)

// DailySession represents a row in the daily_sessions table.
type DailySession struct {
	IDDailySessions   uint64
	IDUsers           uint64
	SessionDate       string
	Timezone          string
	Status            string
	TotalAllowance    int64
	TotalExpense      int64
	TotalManualSaving int64
	SweptToSavings    int64
	ClosedAt          *time.Time
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

// RemainingAllowance returns total_allowance - total_expense - total_manual_saving.
func (s *DailySession) RemainingAllowance() int64 {
	return s.TotalAllowance - s.TotalExpense - s.TotalManualSaving
}

// AllowanceEntry represents a row in the allowance_entries table.
type AllowanceEntry struct {
	IDAllowanceEntries uint64
	IDDailySessions    uint64
	IDUsers            uint64
	Amount             int64
	Note               string
	OccurredAt         time.Time
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

// SessionRepository handles raw SQL persistence for daily_sessions and allowance_entries.
type SessionRepository struct {
	db *sql.DB
}

// NewSessionRepository creates a SessionRepository backed by db.
func NewSessionRepository(db *sql.DB) *SessionRepository {
	return &SessionRepository{db: db}
}

// FindByUserAndDate retrieves a user's session for sessionDate without locking.
func (r *SessionRepository) FindByUserAndDate(ctx context.Context, exec DBTX, idUsers uint64, sessionDate string) (*DailySession, error) {
	if exec == nil {
		exec = r.db
	}
	const query = `
		SELECT id_daily_sessions, id_users, session_date, timezone, status,
		       total_allowance, total_expense, total_manual_saving, swept_to_savings,
		       closed_at, created_at, updated_at
		FROM daily_sessions
		WHERE id_users = ? AND session_date = ?
		LIMIT 1
	`
	return scanSession(exec.QueryRowContext(ctx, query, idUsers, sessionDate))
}

// ListByUser returns all daily_sessions for idUsers ordered newest session_date first.
func (r *SessionRepository) ListByUser(ctx context.Context, idUsers uint64) ([]*DailySession, error) {
	const query = `
		SELECT id_daily_sessions, id_users, session_date, timezone, status,
		       total_allowance, total_expense, total_manual_saving, swept_to_savings,
		       closed_at, created_at, updated_at
		FROM daily_sessions
		WHERE id_users = ?
		ORDER BY session_date DESC, id_daily_sessions DESC
	`

	rows, err := r.db.QueryContext(ctx, query, idUsers)
	if err != nil {
		return nil, fmt.Errorf("list daily sessions: %w", err)
	}
	defer func() { _ = rows.Close() }()

	sessions := make([]*DailySession, 0)
	for rows.Next() {
		s, err := scanSessionRows(rows)
		if err != nil {
			return nil, err
		}
		sessions = append(sessions, s)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate daily sessions: %w", err)
	}
	return sessions, nil
}

// FindByIDAndUserForUpdate locks and retrieves a daily_sessions row by id_daily_sessions and id_users.
func (r *SessionRepository) FindByIDAndUserForUpdate(ctx context.Context, tx *sql.Tx, idDailySessions, idUsers uint64) (*DailySession, error) {
	const query = `
		SELECT id_daily_sessions, id_users, session_date, timezone, status,
		       total_allowance, total_expense, total_manual_saving, swept_to_savings,
		       closed_at, created_at, updated_at
		FROM daily_sessions
		WHERE id_daily_sessions = ? AND id_users = ?
		LIMIT 1
		FOR UPDATE
	`
	return scanSession(tx.QueryRowContext(ctx, query, idDailySessions, idUsers))
}

// FindByUserAndDateForUpdate locks and retrieves a user's session for sessionDate (YYYY-MM-DD).
func (r *SessionRepository) FindByUserAndDateForUpdate(ctx context.Context, tx *sql.Tx, idUsers uint64, sessionDate string) (*DailySession, error) {
	const query = `
		SELECT id_daily_sessions, id_users, session_date, timezone, status,
		       total_allowance, total_expense, total_manual_saving, swept_to_savings,
		       closed_at, created_at, updated_at
		FROM daily_sessions
		WHERE id_users = ? AND session_date = ?
		LIMIT 1
		FOR UPDATE
	`
	return scanSession(tx.QueryRowContext(ctx, query, idUsers, sessionDate))
}

// ListOpenSessionsByUser returns all OPEN sessions for idUsers without locking, ordered oldest first.
func (r *SessionRepository) ListOpenSessionsByUser(ctx context.Context, idUsers uint64) ([]*DailySession, error) {
	const query = `
		SELECT id_daily_sessions, id_users, session_date, timezone, status,
		       total_allowance, total_expense, total_manual_saving, swept_to_savings,
		       closed_at, created_at, updated_at
		FROM daily_sessions
		WHERE id_users = ? AND status = 'OPEN'
		ORDER BY session_date ASC
	`

	rows, err := r.db.QueryContext(ctx, query, idUsers)
	if err != nil {
		return nil, fmt.Errorf("list open sessions: %w", err)
	}
	defer func() { _ = rows.Close() }()

	sessions := make([]*DailySession, 0)
	for rows.Next() {
		s, err := scanSessionRows(rows)
		if err != nil {
			return nil, err
		}
		sessions = append(sessions, s)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate open sessions: %w", err)
	}
	return sessions, nil
}

// ListOpenSessionsByUserForUpdate locks and returns all OPEN sessions for idUsers ordered oldest first.
func (r *SessionRepository) ListOpenSessionsByUserForUpdate(ctx context.Context, tx *sql.Tx, idUsers uint64) ([]*DailySession, error) {
	const query = `
		SELECT id_daily_sessions, id_users, session_date, timezone, status,
		       total_allowance, total_expense, total_manual_saving, swept_to_savings,
		       closed_at, created_at, updated_at
		FROM daily_sessions
		WHERE id_users = ? AND status = 'OPEN'
		ORDER BY session_date ASC
		FOR UPDATE
	`

	rows, err := tx.QueryContext(ctx, query, idUsers)
	if err != nil {
		return nil, fmt.Errorf("list open sessions: %w", err)
	}
	defer func() { _ = rows.Close() }()

	sessions := make([]*DailySession, 0)
	for rows.Next() {
		s, err := scanSessionRows(rows)
		if err != nil {
			return nil, err
		}
		sessions = append(sessions, s)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate open sessions: %w", err)
	}
	return sessions, nil
}

// ListDistinctUsersWithOpenSessions returns distinct id_users that currently have an OPEN session.
func (r *SessionRepository) ListDistinctUsersWithOpenSessions(ctx context.Context) ([]uint64, error) {
	const query = `
		SELECT DISTINCT id_users
		FROM daily_sessions
		WHERE status = 'OPEN'
	`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list users with open sessions: %w", err)
	}
	defer func() { _ = rows.Close() }()

	userIDs := make([]uint64, 0)
	for rows.Next() {
		var id uint64
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("scan id_users with open session: %w", err)
		}
		userIDs = append(userIDs, id)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate users with open sessions: %w", err)
	}
	return userIDs, nil
}

// CreateSession inserts a new daily_sessions row and returns its id_daily_sessions.
func (r *SessionRepository) CreateSession(ctx context.Context, tx *sql.Tx, s *DailySession) (uint64, error) {
	const query = `
		INSERT INTO daily_sessions (
			id_users, session_date, timezone, status,
			total_allowance, total_expense, total_manual_saving, swept_to_savings,
			closed_at, created_at, updated_at
		)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, NULL, ?, ?)
	`

	res, err := tx.ExecContext(
		ctx,
		query,
		s.IDUsers,
		s.SessionDate,
		s.Timezone,
		s.Status,
		s.TotalAllowance,
		s.TotalExpense,
		s.TotalManualSaving,
		s.SweptToSavings,
		s.CreatedAt.UTC(),
		s.UpdatedAt.UTC(),
	)
	if err != nil {
		return 0, fmt.Errorf("insert daily session: %w", err)
	}

	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("read inserted id_daily_sessions: %w", err)
	}
	return uint64(id), nil
}

// UpdateTotals updates cached allowance/expense/manual_saving totals on a session.
func (r *SessionRepository) UpdateTotals(ctx context.Context, tx *sql.Tx, idDailySessions uint64, totalAllowance, totalExpense, totalManualSaving int64, updatedAt time.Time) error {
	const query = `
		UPDATE daily_sessions
		SET total_allowance = ?, total_expense = ?, total_manual_saving = ?, updated_at = ?
		WHERE id_daily_sessions = ?
	`
	if _, err := tx.ExecContext(ctx, query, totalAllowance, totalExpense, totalManualSaving, updatedAt.UTC(), idDailySessions); err != nil {
		return fmt.Errorf("update daily session totals: %w", err)
	}
	return nil
}

// MarkClosed marks a session as CLOSED_MANUAL or CLOSED_AUTO with swept_to_savings and closed_at.
func (r *SessionRepository) MarkClosed(ctx context.Context, tx *sql.Tx, idDailySessions uint64, status string, sweptToSavings int64, closedAt, updatedAt time.Time) error {
	const query = `
		UPDATE daily_sessions
		SET status = ?, swept_to_savings = ?, closed_at = ?, updated_at = ?
		WHERE id_daily_sessions = ?
	`
	if _, err := tx.ExecContext(ctx, query, status, sweptToSavings, closedAt.UTC(), updatedAt.UTC(), idDailySessions); err != nil {
		return fmt.Errorf("mark daily session closed: %w", err)
	}
	return nil
}

// InsertAllowanceEntry records one allowance draw/top-up entry.
func (r *SessionRepository) InsertAllowanceEntry(ctx context.Context, tx *sql.Tx, entry *AllowanceEntry) (uint64, error) {
	const query = `
		INSERT INTO allowance_entries (id_daily_sessions, id_users, amount, note, occurred_at, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`

	res, err := tx.ExecContext(
		ctx,
		query,
		entry.IDDailySessions,
		entry.IDUsers,
		entry.Amount,
		entry.Note,
		entry.OccurredAt.UTC(),
		entry.CreatedAt.UTC(),
		entry.UpdatedAt.UTC(),
	)
	if err != nil {
		return 0, fmt.Errorf("insert allowance entry: %w", err)
	}

	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("read inserted id_allowance_entries: %w", err)
	}
	return uint64(id), nil
}

// FindAllowanceEntryByIDAndUserForUpdate locks and retrieves one allowance entry owned by idUsers.
func (r *SessionRepository) FindAllowanceEntryByIDAndUserForUpdate(ctx context.Context, tx *sql.Tx, idEntry, idUsers uint64) (*AllowanceEntry, error) {
	const query = `
		SELECT id_allowance_entries, id_daily_sessions, id_users, amount, note, occurred_at, created_at, updated_at
		FROM allowance_entries
		WHERE id_allowance_entries = ? AND id_users = ?
		LIMIT 1
		FOR UPDATE
	`

	var e AllowanceEntry
	err := tx.QueryRowContext(ctx, query, idEntry, idUsers).Scan(
		&e.IDAllowanceEntries,
		&e.IDDailySessions,
		&e.IDUsers,
		&e.Amount,
		&e.Note,
		&e.OccurredAt,
		&e.CreatedAt,
		&e.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("query allowance entry: %w", err)
	}
	return &e, nil
}

// UpdateAllowanceEntry updates amount and note on an allowance entry.
func (r *SessionRepository) UpdateAllowanceEntry(ctx context.Context, tx *sql.Tx, idEntry, idUsers uint64, amount int64, note string, updatedAt time.Time) error {
	const query = `
		UPDATE allowance_entries
		SET amount = ?, note = ?, updated_at = ?
		WHERE id_allowance_entries = ? AND id_users = ?
	`
	if _, err := tx.ExecContext(ctx, query, amount, note, updatedAt.UTC(), idEntry, idUsers); err != nil {
		return fmt.Errorf("update allowance entry: %w", err)
	}
	return nil
}

// DeleteAllowanceEntry deletes an allowance entry owned by idUsers.
func (r *SessionRepository) DeleteAllowanceEntry(ctx context.Context, tx *sql.Tx, idEntry, idUsers uint64) error {
	const query = `
		DELETE FROM allowance_entries
		WHERE id_allowance_entries = ? AND id_users = ?
	`
	res, err := tx.ExecContext(ctx, query, idEntry, idUsers)
	if err != nil {
		return fmt.Errorf("delete allowance entry: %w", err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("check deleted allowance entry: %w", err)
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

// ListAllowanceEntriesBySession lists allowance entries for a session ordered chronologically.
func (r *SessionRepository) ListAllowanceEntriesBySession(ctx context.Context, exec DBTX, idDailySessions uint64) ([]model.AllowanceEntryDTO, error) {
	if exec == nil {
		exec = r.db
	}

	const query = `
		SELECT id_allowance_entries, amount, note, occurred_at
		FROM allowance_entries
		WHERE id_daily_sessions = ?
		ORDER BY occurred_at ASC, id_allowance_entries ASC
	`

	rows, err := exec.QueryContext(ctx, query, idDailySessions)
	if err != nil {
		return nil, fmt.Errorf("list allowance entries: %w", err)
	}
	defer func() { _ = rows.Close() }()

	items := make([]model.AllowanceEntryDTO, 0)
	for rows.Next() {
		var item model.AllowanceEntryDTO
		if err := rows.Scan(&item.IDAllowanceEntries, &item.Amount, &item.Note, &item.OccurredAt); err != nil {
			return nil, fmt.Errorf("scan allowance entry: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate allowance entries: %w", err)
	}
	return items, nil
}

func scanSession(row *sql.Row) (*DailySession, error) {
	var (
		s           DailySession
		sessionDate time.Time
		closedAt    sql.NullTime
	)
	err := row.Scan(
		&s.IDDailySessions,
		&s.IDUsers,
		&sessionDate,
		&s.Timezone,
		&s.Status,
		&s.TotalAllowance,
		&s.TotalExpense,
		&s.TotalManualSaving,
		&s.SweptToSavings,
		&closedAt,
		&s.CreatedAt,
		&s.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("query daily session: %w", err)
	}
	s.SessionDate = sessionDate.Format("2006-01-02")
	if closedAt.Valid {
		t := closedAt.Time.UTC()
		s.ClosedAt = &t
	}
	return &s, nil
}

func scanSessionRows(rows *sql.Rows) (*DailySession, error) {
	var (
		s           DailySession
		sessionDate time.Time
		closedAt    sql.NullTime
	)
	err := rows.Scan(
		&s.IDDailySessions,
		&s.IDUsers,
		&sessionDate,
		&s.Timezone,
		&s.Status,
		&s.TotalAllowance,
		&s.TotalExpense,
		&s.TotalManualSaving,
		&s.SweptToSavings,
		&closedAt,
		&s.CreatedAt,
		&s.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("scan daily session: %w", err)
	}
	s.SessionDate = sessionDate.Format("2006-01-02")
	if closedAt.Valid {
		t := closedAt.Time.UTC()
		s.ClosedAt = &t
	}
	return &s, nil
}
