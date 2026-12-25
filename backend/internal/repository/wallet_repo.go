package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"gofinance/internal/model"
)

// Wallet represents a row in the wallets table.
type Wallet struct {
	IDWallets      uint64
	IDUsers        uint64
	MainBalance    int64
	SavingsBalance int64
	UpdatedAt      time.Time
}

// WalletMutationRecord represents a row to insert into wallet_mutations.
type WalletMutationRecord struct {
	IDUsers         uint64
	IDDailySessions *uint64
	Type            string
	Amount          int64
	BalanceAfter    int64
	Note            string
	OccurredAt      time.Time
	CreatedAt       time.Time
}

// SavingsLedgerRecord represents a row to insert into savings_ledger.
type SavingsLedgerRecord struct {
	IDUsers             uint64
	IDDailySessions     uint64
	IDDailyTransactions *uint64
	Source              string
	Amount              int64
	BalanceAfter        int64
	Note                string
	OccurredAt          time.Time
	CreatedAt           time.Time
}

// WalletRepository handles raw SQL operations for wallets, wallet_mutations, and savings_ledger.
type WalletRepository struct {
	db *sql.DB
}

// NewWalletRepository creates a WalletRepository backed by db.
func NewWalletRepository(db *sql.DB) *WalletRepository {
	return &WalletRepository{db: db}
}

// CreateInitialWallet creates the user's zero-balance wallet row inside a registration transaction.
func (r *WalletRepository) CreateInitialWallet(ctx context.Context, exec DBTX, idUsers uint64, updatedAt time.Time) (uint64, error) {
	if exec == nil {
		exec = r.db
	}

	const query = `
		INSERT INTO wallets (id_users, main_balance, savings_balance, updated_at)
		VALUES (?, 0, 0, ?)
	`

	res, err := exec.ExecContext(ctx, query, idUsers, updatedAt.UTC())
	if err != nil {
		return 0, fmt.Errorf("insert initial wallet: %w", err)
	}

	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("read inserted id_wallets: %w", err)
	}

	return uint64(id), nil
}

// FindByUserID retrieves a user's wallet or returns ErrNotFound.
func (r *WalletRepository) FindByUserID(ctx context.Context, exec DBTX, idUsers uint64) (*Wallet, error) {
	if exec == nil {
		exec = r.db
	}

	const query = `
		SELECT id_wallets, id_users, main_balance, savings_balance, updated_at
		FROM wallets
		WHERE id_users = ?
		LIMIT 1
	`
	return scanWallet(exec.QueryRowContext(ctx, query, idUsers))
}

// FindByUserIDForUpdate locks and retrieves a user's wallet row inside an active transaction.
func (r *WalletRepository) FindByUserIDForUpdate(ctx context.Context, tx *sql.Tx, idUsers uint64) (*Wallet, error) {
	const query = `
		SELECT id_wallets, id_users, main_balance, savings_balance, updated_at
		FROM wallets
		WHERE id_users = ?
		LIMIT 1
		FOR UPDATE
	`
	return scanWallet(tx.QueryRowContext(ctx, query, idUsers))
}

func scanWallet(row *sql.Row) (*Wallet, error) {
	var w Wallet
	err := row.Scan(
		&w.IDWallets,
		&w.IDUsers,
		&w.MainBalance,
		&w.SavingsBalance,
		&w.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("query wallet by user: %w", err)
	}
	return &w, nil
}

// UpdateMainBalance updates main_balance for idUsers within a transaction.
func (r *WalletRepository) UpdateMainBalance(ctx context.Context, tx *sql.Tx, idUsers uint64, mainBalance int64, updatedAt time.Time) error {
	const query = `
		UPDATE wallets
		SET main_balance = ?, updated_at = ?
		WHERE id_users = ?
	`
	if _, err := tx.ExecContext(ctx, query, mainBalance, updatedAt.UTC(), idUsers); err != nil {
		return fmt.Errorf("update main_balance: %w", err)
	}
	return nil
}

// UpdateSavingsBalance updates savings_balance for idUsers within a transaction.
func (r *WalletRepository) UpdateSavingsBalance(ctx context.Context, tx *sql.Tx, idUsers uint64, savingsBalance int64, updatedAt time.Time) error {
	const query = `
		UPDATE wallets
		SET savings_balance = ?, updated_at = ?
		WHERE id_users = ?
	`
	if _, err := tx.ExecContext(ctx, query, savingsBalance, updatedAt.UTC(), idUsers); err != nil {
		return fmt.Errorf("update savings_balance: %w", err)
	}
	return nil
}

// InsertMutation records a main balance movement into wallet_mutations.
func (r *WalletRepository) InsertMutation(ctx context.Context, exec DBTX, rec *WalletMutationRecord) (uint64, error) {
	if exec == nil {
		exec = r.db
	}

	const query = `
		INSERT INTO wallet_mutations (id_users, id_daily_sessions, type, amount, balance_after, note, occurred_at, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`

	var sessionID any
	if rec.IDDailySessions != nil {
		sessionID = *rec.IDDailySessions
	}

	res, err := exec.ExecContext(
		ctx,
		query,
		rec.IDUsers,
		sessionID,
		rec.Type,
		rec.Amount,
		rec.BalanceAfter,
		rec.Note,
		rec.OccurredAt.UTC(),
		rec.CreatedAt.UTC(),
	)
	if err != nil {
		return 0, fmt.Errorf("insert wallet mutation: %w", err)
	}

	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("read inserted id_wallet_mutations: %w", err)
	}
	return uint64(id), nil
}

// ListMutationsByUser lists main balance mutations for idUsers ordered newest-first.
func (r *WalletRepository) ListMutationsByUser(ctx context.Context, idUsers uint64) ([]model.WalletMutationItem, error) {
	const query = `
		SELECT id_wallet_mutations, id_daily_sessions, type, amount, balance_after, note, occurred_at
		FROM wallet_mutations
		WHERE id_users = ?
		ORDER BY occurred_at DESC, id_wallet_mutations DESC
	`

	rows, err := r.db.QueryContext(ctx, query, idUsers)
	if err != nil {
		return nil, fmt.Errorf("list wallet mutations: %w", err)
	}
	defer func() { _ = rows.Close() }()

	items := make([]model.WalletMutationItem, 0)
	for rows.Next() {
		var (
			item      model.WalletMutationItem
			sessionID sql.NullInt64
		)
		if err := rows.Scan(
			&item.IDWalletMutations,
			&sessionID,
			&item.Type,
			&item.Amount,
			&item.BalanceAfter,
			&item.Note,
			&item.OccurredAt,
		); err != nil {
			return nil, fmt.Errorf("scan wallet mutation: %w", err)
		}
		if sessionID.Valid {
			v := uint64(sessionID.Int64)
			item.IDDailySessions = &v
		}
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate wallet mutations: %w", err)
	}

	return items, nil
}

// InsertSavingsLedger records a savings balance movement into savings_ledger.
func (r *WalletRepository) InsertSavingsLedger(ctx context.Context, exec DBTX, rec *SavingsLedgerRecord) (uint64, error) {
	if exec == nil {
		exec = r.db
	}

	const query = `
		INSERT INTO savings_ledger (id_users, id_daily_sessions, id_daily_transactions, source, amount, balance_after, note, occurred_at, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`

	var txID any
	if rec.IDDailyTransactions != nil {
		txID = *rec.IDDailyTransactions
	}

	res, err := exec.ExecContext(
		ctx,
		query,
		rec.IDUsers,
		rec.IDDailySessions,
		txID,
		rec.Source,
		rec.Amount,
		rec.BalanceAfter,
		rec.Note,
		rec.OccurredAt.UTC(),
		rec.CreatedAt.UTC(),
	)
	if err != nil {
		return 0, fmt.Errorf("insert savings ledger: %w", err)
	}

	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("read inserted id_savings_ledger: %w", err)
	}
	return uint64(id), nil
}

// ListSavingsLedgerByUser lists savings movements for idUsers ordered newest-first.
func (r *WalletRepository) ListSavingsLedgerByUser(ctx context.Context, idUsers uint64) ([]model.SavingsLedgerItem, error) {
	const query = `
		SELECT id_savings_ledger, id_daily_sessions, id_daily_transactions, source, amount, balance_after, note, occurred_at
		FROM savings_ledger
		WHERE id_users = ?
		ORDER BY occurred_at DESC, id_savings_ledger DESC
	`

	rows, err := r.db.QueryContext(ctx, query, idUsers)
	if err != nil {
		return nil, fmt.Errorf("list savings ledger: %w", err)
	}
	defer func() { _ = rows.Close() }()

	items := make([]model.SavingsLedgerItem, 0)
	for rows.Next() {
		var (
			item model.SavingsLedgerItem
			txID sql.NullInt64
		)
		if err := rows.Scan(
			&item.IDSavingsLedger,
			&item.IDDailySessions,
			&txID,
			&item.Source,
			&item.Amount,
			&item.BalanceAfter,
			&item.Note,
			&item.OccurredAt,
		); err != nil {
			return nil, fmt.Errorf("scan savings ledger: %w", err)
		}
		if txID.Valid {
			v := uint64(txID.Int64)
			item.IDDailyTransactions = &v
		}
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate savings ledger: %w", err)
	}

	return items, nil
}

// ListSavingsLedgerBySession lists savings ledger entries belonging to a specific daily session chronologically.
func (r *WalletRepository) ListSavingsLedgerBySession(ctx context.Context, exec DBTX, idDailySessions, idUsers uint64) ([]model.HistorySavingsLedgerItem, error) {
	if exec == nil {
		exec = r.db
	}

	const query = `
		SELECT id_savings_ledger, source, amount, balance_after, note, occurred_at
		FROM savings_ledger
		WHERE id_daily_sessions = ? AND id_users = ?
		ORDER BY occurred_at ASC, id_savings_ledger ASC
	`

	rows, err := exec.QueryContext(ctx, query, idDailySessions, idUsers)
	if err != nil {
		return nil, fmt.Errorf("list savings ledger by session: %w", err)
	}
	defer func() { _ = rows.Close() }()

	items := make([]model.HistorySavingsLedgerItem, 0)
	for rows.Next() {
		var item model.HistorySavingsLedgerItem
		if err := rows.Scan(
			&item.IDSavingsLedger,
			&item.Source,
			&item.Amount,
			&item.BalanceAfter,
			&item.Note,
			&item.OccurredAt,
		); err != nil {
			return nil, fmt.Errorf("scan history savings ledger: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate history savings ledger: %w", err)
	}
	return items, nil
}
