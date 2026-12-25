package service

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"gofinance/internal/model"
	"gofinance/internal/repository"
)

func TestSessionService_EditAndDeleteItems(t *testing.T) {
	db := openServiceTestDB(t)
	userRepo := repository.NewUserRepository(db)
	walletRepo := repository.NewWalletRepository(db)
	sessionRepo := repository.NewSessionRepository(db)
	txRepo := repository.NewTransactionRepository(db)

	authSvc := NewAuthService(db, userRepo, walletRepo, "Asia/Jakarta", "jwt-secret", time.Hour)
	walletSvc := NewWalletService(db, walletRepo)
	sessionSvc := NewSessionService(db, walletRepo, sessionRepo, txRepo, "Asia/Jakarta")

	current := time.Date(2026, 12, 25, 3, 30, 0, 0, time.UTC)
	walletSvc.now = func() time.Time { return current }
	sessionSvc.now = func() time.Time { return current }

	ctx := context.Background()
	userA, err := authSvc.Register(ctx, model.RegisterRequest{
		Name:     "Owner User",
		Email:    fmt.Sprintf("edit_a_%d@example.com", time.Now().UnixNano()),
		Password: "password123",
	}, "Asia/Jakarta")
	require.NoError(t, err)

	userB, err := authSvc.Register(ctx, model.RegisterRequest{
		Name:     "Other User",
		Email:    fmt.Sprintf("edit_b_%d@example.com", time.Now().UnixNano()),
		Password: "password123",
	}, "Asia/Jakarta")
	require.NoError(t, err)

	t.Cleanup(func() {
		_, _ = db.Exec("DELETE FROM users WHERE id_users IN (?, ?)", userA.IDUsers, userB.IDUsers)
	})

	_, err = walletSvc.AdjustMainBalance(ctx, userA.IDUsers, model.AdjustWalletRequest{
		Type:   model.MutationTypeTopup,
		Amount: 1000000,
		Note:   "Modal awal",
	})
	require.NoError(t, err)

	allow1, err := sessionSvc.TakeAllowance(ctx, userA.IDUsers, model.TakeAllowanceRequest{
		Amount: 30000,
		Note:   "Jatah harian",
	}, "Asia/Jakarta")
	require.NoError(t, err)
	// main_balance=970.000, total_allowance=30.000

	txEat, err := sessionSvc.RecordTransaction(ctx, userA.IDUsers, model.CreateTransactionRequest{
		Type:   model.TxTypeExpense,
		Amount: 9000,
		Note:   "Makan",
	}, "Asia/Jakarta")
	require.NoError(t, err)

	txSave, err := sessionSvc.RecordTransaction(ctx, userA.IDUsers, model.CreateTransactionRequest{
		Type:   model.TxTypeManualSaving,
		Amount: 5000,
		Note:   "Nabung",
	}, "Asia/Jakarta")
	require.NoError(t, err)
	// spent=14.000, remaining=16.000, savings=5.000

	t.Run("edit mistaken EXPENSE 9.000 -> 10.000 updates remaining_allowance", func(t *testing.T) {
		res, err := sessionSvc.UpdateTransaction(ctx, userA.IDUsers, txEat.Transaction.IDDailyTransactions, model.UpdateTransactionRequest{
			Amount: 10000,
			Note:   "Makan (koreksi)",
		})
		require.NoError(t, err)
		assert.Equal(t, int64(10000), res.Transaction.Amount)
		assert.Equal(t, int64(10000), res.Session.TotalExpense)
		assert.Equal(t, int64(15000), res.Session.RemainingAllowance)
	})

	t.Run("edit EXPENSE beyond remaining_allowance is rejected", func(t *testing.T) {
		res, err := sessionSvc.UpdateTransaction(ctx, userA.IDUsers, txEat.Transaction.IDDailyTransactions, model.UpdateTransactionRequest{
			Amount: 30000, // delta +20.000 > remaining 15.000
			Note:   "Makan mahal",
		})
		require.ErrorIs(t, err, ErrInsufficientAllowance)
		assert.Nil(t, res)
	})

	t.Run("edit MANUAL_SAVING up and down synchronizes savings_balance and savings_ledger", func(t *testing.T) {
		upRes, err := sessionSvc.UpdateTransaction(ctx, userA.IDUsers, txSave.Transaction.IDDailyTransactions, model.UpdateTransactionRequest{
			Amount: 7000,
			Note:   "Nabung tambah",
		})
		require.NoError(t, err)
		assert.Equal(t, int64(7000), upRes.SavingsBalance)
		assert.Equal(t, int64(13000), upRes.Session.RemainingAllowance)

		downRes, err := sessionSvc.UpdateTransaction(ctx, userA.IDUsers, txSave.Transaction.IDDailyTransactions, model.UpdateTransactionRequest{
			Amount: 3000,
			Note:   "Nabung turun",
		})
		require.NoError(t, err)
		assert.Equal(t, int64(3000), downRes.SavingsBalance)
		assert.Equal(t, int64(17000), downRes.Session.RemainingAllowance)
	})

	t.Run("delete MANUAL_SAVING reverts savings_balance and restores remaining_allowance", func(t *testing.T) {
		delRes, err := sessionSvc.DeleteTransaction(ctx, userA.IDUsers, txSave.Transaction.IDDailyTransactions)
		require.NoError(t, err)
		assert.Equal(t, txSave.Transaction.IDDailyTransactions, delRes.DeletedID)
		assert.Equal(t, int64(0), delRes.SavingsBalance)
		assert.Equal(t, int64(0), delRes.Session.TotalManualSaving)
		assert.Equal(t, int64(20000), delRes.Session.RemainingAllowance)
	})

	t.Run("edit allowance up and down adjusts main_balance and rejects below spent", func(t *testing.T) {
		// Currently total_allowance=30.000, total_expense=10.000, main_balance=970.000
		upRes, err := sessionSvc.UpdateAllowance(ctx, userA.IDUsers, allow1.Entry.IDAllowanceEntries, model.TakeAllowanceRequest{
			Amount: 35000,
			Note:   "Sesuaikan jatah naik",
		})
		require.NoError(t, err)
		assert.Equal(t, int64(965000), upRes.MainBalance)
		assert.Equal(t, int64(35000), upRes.Session.TotalAllowance)

		downRes, err := sessionSvc.UpdateAllowance(ctx, userA.IDUsers, allow1.Entry.IDAllowanceEntries, model.TakeAllowanceRequest{
			Amount: 25000,
			Note:   "Sesuaikan jatah turun",
		})
		require.NoError(t, err)
		assert.Equal(t, int64(975000), downRes.MainBalance)
		assert.Equal(t, int64(25000), downRes.Session.TotalAllowance)

		// Lowering allowance below spent (10.000) or deleting while spent > 0 must be rejected.
		_, err = sessionSvc.UpdateAllowance(ctx, userA.IDUsers, allow1.Entry.IDAllowanceEntries, model.TakeAllowanceRequest{
			Amount: 5000,
			Note:   "Jatah kekecilan",
		})
		require.ErrorIs(t, err, ErrAllowanceBelowSpent)

		_, err = sessionSvc.DeleteAllowance(ctx, userA.IDUsers, allow1.Entry.IDAllowanceEntries)
		require.ErrorIs(t, err, ErrAllowanceBelowSpent)

		// Delete the expense so spent = 0, then DeleteAllowance succeeds and allows re-taking once.
		_, err = sessionSvc.DeleteTransaction(ctx, userA.IDUsers, txEat.Transaction.IDDailyTransactions)
		require.NoError(t, err)

		delAllow1, err := sessionSvc.DeleteAllowance(ctx, userA.IDUsers, allow1.Entry.IDAllowanceEntries)
		require.NoError(t, err)
		assert.Equal(t, int64(1000000), delAllow1.MainBalance)
		assert.Equal(t, int64(0), delAllow1.Session.TotalAllowance)

		allow1, err = sessionSvc.TakeAllowance(ctx, userA.IDUsers, model.TakeAllowanceRequest{
			Amount: 20000,
			Note:   "Ambil jatah ulang",
		}, "Asia/Jakarta")
		require.NoError(t, err)

		txEat, err = sessionSvc.RecordTransaction(ctx, userA.IDUsers, model.CreateTransactionRequest{
			Type:   model.TxTypeExpense,
			Amount: 10000,
			Note:   "Makan",
		}, "Asia/Jakarta")
		require.NoError(t, err)
	})

	t.Run("cross-user IDOR returns ErrNotFound", func(t *testing.T) {
		_, err := sessionSvc.UpdateTransaction(ctx, userB.IDUsers, txEat.Transaction.IDDailyTransactions, model.UpdateTransactionRequest{
			Amount: 5000,
		})
		require.ErrorIs(t, err, ErrNotFound)

		_, err = sessionSvc.DeleteAllowance(ctx, userB.IDUsers, allow1.Entry.IDAllowanceEntries)
		require.ErrorIs(t, err, ErrNotFound)
	})

	t.Run("edit or delete fails once session is closed", func(t *testing.T) {
		_, err := db.Exec(
			"UPDATE daily_sessions SET status = 'CLOSED_MANUAL', closed_at = ? WHERE id_users = ? AND session_date = '2026-12-25'",
			current, userA.IDUsers,
		)
		require.NoError(t, err)

		_, err = sessionSvc.UpdateTransaction(ctx, userA.IDUsers, txEat.Transaction.IDDailyTransactions, model.UpdateTransactionRequest{
			Amount: 8000,
		})
		require.ErrorIs(t, err, ErrSessionAlreadyClosed)

		_, err = sessionSvc.DeleteTransaction(ctx, userA.IDUsers, txEat.Transaction.IDDailyTransactions)
		require.ErrorIs(t, err, ErrSessionAlreadyClosed)

		_, err = sessionSvc.UpdateAllowance(ctx, userA.IDUsers, allow1.Entry.IDAllowanceEntries, model.TakeAllowanceRequest{
			Amount: 12000,
		})
		require.ErrorIs(t, err, ErrSessionAlreadyClosed)

		_, err = sessionSvc.DeleteAllowance(ctx, userA.IDUsers, allow1.Entry.IDAllowanceEntries)
		require.ErrorIs(t, err, ErrSessionAlreadyClosed)
	})
}
