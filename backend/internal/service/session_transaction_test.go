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

func TestSessionService_RecordTransaction(t *testing.T) {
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
	user, err := authSvc.Register(ctx, model.RegisterRequest{
		Name:     "Transaksi User",
		Email:    fmt.Sprintf("tx_%d@example.com", time.Now().UnixNano()),
		Password: "password123",
	}, "Asia/Jakarta")
	require.NoError(t, err)
	t.Cleanup(func() {
		_, _ = db.Exec("DELETE FROM users WHERE id_users = ?", user.IDUsers)
	})

	_, err = walletSvc.AdjustMainBalance(ctx, user.IDUsers, model.AdjustWalletRequest{
		Type:   model.MutationTypeTopup,
		Amount: 1000000,
		Note:   "Saldo awal",
	})
	require.NoError(t, err)

	t.Run("rejects transaction before any allowance is taken today", func(t *testing.T) {
		res, err := sessionSvc.RecordTransaction(ctx, user.IDUsers, model.CreateTransactionRequest{
			Type:   model.TxTypeExpense,
			Amount: 10000,
			Note:   "Makan",
		}, "Asia/Jakarta")
		require.ErrorIs(t, err, ErrNoActiveSession)
		assert.Nil(t, res)
	})

	allowRes, err := sessionSvc.TakeAllowance(ctx, user.IDUsers, model.TakeAllowanceRequest{
		Amount: 20000,
		Note:   "Jatah harian",
	}, "Asia/Jakarta")
	require.NoError(t, err)

	t.Run("EXPENSE reduces remaining_allowance without touching savings_balance", func(t *testing.T) {
		current = current.Add(90 * time.Minute) // 12:00 WIB
		res, err := sessionSvc.RecordTransaction(ctx, user.IDUsers, model.CreateTransactionRequest{
			Type:   model.TxTypeExpense,
			Amount: 10000,
			Note:   "Makan siang",
		}, "Asia/Jakarta")
		require.NoError(t, err)

		assert.Equal(t, int64(0), res.SavingsBalance)
		assert.Equal(t, model.TxTypeExpense, res.Transaction.Type)
		assert.Equal(t, int64(10000), res.Session.TotalExpense)
		assert.Equal(t, int64(10000), res.Session.RemainingAllowance)
	})

	t.Run("MANUAL_SAVING reduces remaining_allowance and immediately adds to savings_balance", func(t *testing.T) {
		current = current.Add(30 * time.Minute) // 12:30 WIB
		res, err := sessionSvc.RecordTransaction(ctx, user.IDUsers, model.CreateTransactionRequest{
			Type:   model.TxTypeManualSaving,
			Amount: 5000,
			Note:   "Nabung siang",
		}, "Asia/Jakarta")
		require.NoError(t, err)

		assert.Equal(t, int64(5000), res.SavingsBalance)
		assert.Equal(t, int64(5000), res.Session.TotalManualSaving)
		assert.Equal(t, int64(5000), res.Session.RemainingAllowance)

		savings, err := walletSvc.GetSavingsLedger(ctx, user.IDUsers)
		require.NoError(t, err)
		assert.Equal(t, int64(5000), savings.SavingsBalance)
		require.Len(t, savings.Items, 1)
		assert.Equal(t, model.SavingsSourceManual, savings.Items[0].Source)
		require.NotNil(t, savings.Items[0].IDDailyTransactions)
		assert.Equal(t, res.Transaction.IDDailyTransactions, *savings.Items[0].IDDailyTransactions)
	})

	t.Run("strict anti-minus rejects transaction exceeding remaining_allowance and includes shortfall", func(t *testing.T) {
		res, err := sessionSvc.RecordTransaction(ctx, user.IDUsers, model.CreateTransactionRequest{
			Type:   model.TxTypeExpense,
			Amount: 8000,
			Note:   "Jajan kopi",
		}, "Asia/Jakarta")
		require.ErrorIs(t, err, ErrInsufficientAllowance)
		assert.Nil(t, res)

		var allowErr *InsufficientAllowanceError
		require.ErrorAs(t, err, &allowErr)
		assert.Equal(t, int64(5000), allowErr.RemainingAllowance)
		assert.Equal(t, int64(8000), allowErr.RequestedAmount)
		assert.Equal(t, int64(3000), allowErr.Shortfall)
	})

	t.Run("adjust allowance shortcut allows subsequent transaction", func(t *testing.T) {
		_, err := sessionSvc.UpdateAllowance(ctx, user.IDUsers, allowRes.Entry.IDAllowanceEntries, model.TakeAllowanceRequest{
			Amount: 30000,
			Note:   "Sesuaikan jatah darurat",
		})
		require.NoError(t, err)

		res, err := sessionSvc.RecordTransaction(ctx, user.IDUsers, model.CreateTransactionRequest{
			Type:   model.TxTypeExpense,
			Amount: 8000,
			Note:   "Jajan kopi",
		}, "Asia/Jakarta")
		require.NoError(t, err)
		assert.Equal(t, int64(7000), res.Session.RemainingAllowance)
	})

	t.Run("rejects transaction once session is closed", func(t *testing.T) {
		_, err := db.Exec(
			"UPDATE daily_sessions SET status = 'CLOSED_MANUAL', closed_at = ? WHERE id_users = ? AND session_date = '2026-12-25'",
			current, user.IDUsers,
		)
		require.NoError(t, err)

		res, err := sessionSvc.RecordTransaction(ctx, user.IDUsers, model.CreateTransactionRequest{
			Type:   model.TxTypeExpense,
			Amount: 2000,
			Note:   "Setelah tutup",
		}, "Asia/Jakarta")
		require.ErrorIs(t, err, ErrSessionAlreadyClosed)
		assert.Nil(t, res)
	})
}
