package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"gofinance/internal/model"
)

// DailyTransaction represents a row in the daily_transactions table.
type DailyTransaction struct {
	IDDailyTransactions uint64
	IDDailySessions     uint64
	IDUsers             uint64
	Type                string
	Amount              int64
	Note                string
	OccurredAt          time.Time
	CreatedAt           time.Time
	UpdatedAt           time.Time
}

// TransactionRepository handles raw SQL persistence for daily_transactions.
type TransactionRepository struct {
	db *sql.DB
}

// NewTransactionRepository creates a TransactionRepository backed by db.
func NewTransactionRepository(db *sql.DB) *TransactionRepository {
	return &TransactionRepository{db: db}
}

// InsertTransaction records an EXPENSE or MANUAL_SAVING transaction inside an active tx.
func (r *TransactionRepository) InsertTransaction(ctx context.Context, tx *sql.Tx, rec *DailyTransaction) (uint64, error) {
	const query = `
		INSERT INTO daily_transactions (id_daily_sessions, id_users, type, amount, note, occurred_at, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`

	res, err := tx.ExecContext(
		ctx,
		query,
		rec.IDDailySessions,
		rec.IDUsers,
		rec.Type,
		rec.Amount,
		rec.Note,
		rec.OccurredAt.UTC(),
		rec.CreatedAt.UTC(),
		rec.UpdatedAt.UTC(),
	)
	if err != nil {
		return 0, fmt.Errorf("insert daily transaction: %w", err)
	}

	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("read inserted id_daily_transactions: %w", err)
	}
	return uint64(id), nil
}

// FindTransactionByIDAndUserForUpdate locks and retrieves a transaction owned by idUsers.
func (r *TransactionRepository) FindTransactionByIDAndUserForUpdate(ctx context.Context, tx *sql.Tx, idTx, idUsers uint64) (*DailyTransaction, error) {
	const query = `
		SELECT id_daily_transactions, id_daily_sessions, id_users, type, amount, note, occurred_at, created_at, updated_at
		FROM daily_transactions
		WHERE id_daily_transactions = ? AND id_users = ?
		LIMIT 1
		FOR UPDATE
	`

	var item DailyTransaction
	err := tx.QueryRowContext(ctx, query, idTx, idUsers).Scan(
		&item.IDDailyTransactions,
		&item.IDDailySessions,
		&item.IDUsers,
		&item.Type,
		&item.Amount,
		&item.Note,
		&item.OccurredAt,
		&item.CreatedAt,
		&item.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("query daily transaction: %w", err)
	}
	return &item, nil
}

// UpdateTransaction updates amount and note on a daily transaction.
func (r *TransactionRepository) UpdateTransaction(ctx context.Context, tx *sql.Tx, idTx, idUsers uint64, amount int64, note string, updatedAt time.Time) error {
	const query = `
		UPDATE daily_transactions
		SET amount = ?, note = ?, updated_at = ?
		WHERE id_daily_transactions = ? AND id_users = ?
	`
	if _, err := tx.ExecContext(ctx, query, amount, note, updatedAt.UTC(), idTx, idUsers); err != nil {
		return fmt.Errorf("update daily transaction: %w", err)
	}
	return nil
}

// DeleteTransaction deletes a daily transaction owned by idUsers.
func (r *TransactionRepository) DeleteTransaction(ctx context.Context, tx *sql.Tx, idTx, idUsers uint64) error {
	const query = `
		DELETE FROM daily_transactions
		WHERE id_daily_transactions = ? AND id_users = ?
	`
	res, err := tx.ExecContext(ctx, query, idTx, idUsers)
	if err != nil {
		return fmt.Errorf("delete daily transaction: %w", err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("check deleted daily transaction: %w", err)
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

// ListTransactionsBySession lists all transactions for a session ordered chronologically.
func (r *TransactionRepository) ListTransactionsBySession(ctx context.Context, exec DBTX, idDailySessions uint64) ([]model.DailyTransactionDTO, error) {
	if exec == nil {
		exec = r.db
	}

	const query = `
		SELECT id_daily_transactions, type, amount, note, occurred_at
		FROM daily_transactions
		WHERE id_daily_sessions = ?
		ORDER BY occurred_at ASC, id_daily_transactions ASC
	`

	rows, err := exec.QueryContext(ctx, query, idDailySessions)
	if err != nil {
		return nil, fmt.Errorf("list daily transactions: %w", err)
	}
	defer func() { _ = rows.Close() }()

	items := make([]model.DailyTransactionDTO, 0)
	for rows.Next() {
		var item model.DailyTransactionDTO
		if err := rows.Scan(&item.IDDailyTransactions, &item.Type, &item.Amount, &item.Note, &item.OccurredAt); err != nil {
			return nil, fmt.Errorf("scan daily transaction: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate daily transactions: %w", err)
	}
	return items, nil
}
