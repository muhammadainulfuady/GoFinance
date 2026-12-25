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

func TestCloseService_ManualAndAutoClose(t *testing.T) {
	db := openServiceTestDB(t)
	userRepo := repository.NewUserRepository(db)
	walletRepo := repository.NewWalletRepository(db)
	sessionRepo := repository.NewSessionRepository(db)
	txRepo := repository.NewTransactionRepository(db)

	authSvc := NewAuthService(db, userRepo, walletRepo, "Asia/Jakarta", "jwt-secret", time.Hour)
	walletSvc := NewWalletService(db, walletRepo)
	sessionSvc := NewSessionService(db, walletRepo, sessionRepo, txRepo, "Asia/Jakarta")
	closeSvc := NewCloseService(db, walletRepo, sessionRepo, "Asia/Jakarta")

	current := time.Date(2026, 12, 25, 3, 30, 0, 0, time.UTC) // 25 Des 2026 10:30 WIB
	walletSvc.now = func() time.Time { return current }
	sessionSvc.now = func() time.Time { return current }
	closeSvc.now = func() time.Time { return current }

	ctx := context.Background()
	userManual, err := authSvc.Register(ctx, model.RegisterRequest{
		Name:     "Manual Close User",
		Email:    fmt.Sprintf("close_manual_%d@example.com", time.Now().UnixNano()),
		Password: "password123",
	}, "Asia/Jakarta")
	require.NoError(t, err)

	userZero, err := authSvc.Register(ctx, model.RegisterRequest{
		Name:     "Zero Remaining User",
		Email:    fmt.Sprintf("close_zero_%d@example.com", time.Now().UnixNano()),
		Password: "password123",
	}, "Asia/Jakarta")
	require.NoError(t, err)

	userWIB, err := authSvc.Register(ctx, model.RegisterRequest{
		Name:     "WIB Auto User",
		Email:    fmt.Sprintf("close_wib_%d@example.com", time.Now().UnixNano()),
		Password: "password123",
	}, "Asia/Jakarta")
	require.NoError(t, err)

	userWIT, err := authSvc.Register(ctx, model.RegisterRequest{
		Name:     "WIT Auto User",
		Email:    fmt.Sprintf("close_wit_%d@example.com", time.Now().UnixNano()),
		Password: "password123",
	}, "Asia/Jayapura")
	require.NoError(t, err)

	t.Cleanup(func() {
		_, _ = db.Exec(
			"DELETE FROM users WHERE id_users IN (?, ?, ?, ?)",
			userManual.IDUsers, userZero.IDUsers, userWIB.IDUsers, userWIT.IDUsers,
		)
	})

	t.Run("CloseTodayManual without session returns ErrNoActiveSession", func(t *testing.T) {
		res, err := closeSvc.CloseTodayManual(ctx, userManual.IDUsers, "Asia/Jakarta")
		require.ErrorIs(t, err, ErrNoActiveSession)
		assert.Nil(t, res)
	})

	t.Run("CloseTodayManual sweeps remaining 5.000 to savings and locks session", func(t *testing.T) {
		_, err := walletSvc.AdjustMainBalance(ctx, userManual.IDUsers, model.AdjustWalletRequest{
			Type:   model.MutationTypeTopup,
			Amount: 1000000,
		})
		require.NoError(t, err)

		_, err = sessionSvc.TakeAllowance(ctx, userManual.IDUsers, model.TakeAllowanceRequest{
			Amount: 20000,
			Note:   "Jatah harian",
		}, "Asia/Jakarta")
		require.NoError(t, err)

		_, err = sessionSvc.RecordTransaction(ctx, userManual.IDUsers, model.CreateTransactionRequest{
			Type:   model.TxTypeExpense,
			Amount: 10000,
			Note:   "Makan",
		}, "Asia/Jakarta")
		require.NoError(t, err)

		_, err = sessionSvc.RecordTransaction(ctx, userManual.IDUsers, model.CreateTransactionRequest{
			Type:   model.TxTypeManualSaving,
			Amount: 5000,
			Note:   "Nabung",
		}, "Asia/Jakarta")
		require.NoError(t, err)

		current = time.Date(2026, 12, 25, 14, 30, 0, 0, time.UTC) // 21:30 WIB
		closed, err := closeSvc.CloseTodayManual(ctx, userManual.IDUsers, "Asia/Jakarta")
		require.NoError(t, err)
		assert.Equal(t, int64(10000), closed.SavingsBalance)
		assert.Equal(t, model.SessionStatusClosedManual, closed.Session.Status)
		assert.Equal(t, int64(5000), closed.Session.SweptToSavings)
		assert.Equal(t, int64(0), closed.Session.RemainingAllowance)
		assert.Equal(t, current, closed.Session.ClosedAt)

		// Second close or taking allowance on same day is rejected.
		_, err = closeSvc.CloseTodayManual(ctx, userManual.IDUsers, "Asia/Jakarta")
		require.ErrorIs(t, err, ErrSessionAlreadyClosed)

		_, err = sessionSvc.TakeAllowance(ctx, userManual.IDUsers, model.TakeAllowanceRequest{Amount: 5000}, "Asia/Jakarta")
		require.ErrorIs(t, err, ErrSessionAlreadyClosed)
	})

	t.Run("CloseTodayManual with zero remaining creates no zero-amount savings_ledger row", func(t *testing.T) {
		current = time.Date(2026, 12, 25, 4, 0, 0, 0, time.UTC)
		_, err := walletSvc.AdjustMainBalance(ctx, userZero.IDUsers, model.AdjustWalletRequest{
			Type:   model.MutationTypeTopup,
			Amount: 50000,
		})
		require.NoError(t, err)

		_, err = sessionSvc.TakeAllowance(ctx, userZero.IDUsers, model.TakeAllowanceRequest{Amount: 10000}, "Asia/Jakarta")
		require.NoError(t, err)
		_, err = sessionSvc.RecordTransaction(ctx, userZero.IDUsers, model.CreateTransactionRequest{
			Type:   model.TxTypeExpense,
			Amount: 10000,
			Note:   "Habis pas",
		}, "Asia/Jakarta")
		require.NoError(t, err)

		closed, err := closeSvc.CloseTodayManual(ctx, userZero.IDUsers, "Asia/Jakarta")
		require.NoError(t, err)
		assert.Equal(t, int64(0), closed.SavingsBalance)
		assert.Equal(t, int64(0), closed.Session.SweptToSavings)
		assert.Equal(t, model.SessionStatusClosedManual, closed.Session.Status)

		ledger, err := walletSvc.GetSavingsLedger(ctx, userZero.IDUsers)
		require.NoError(t, err)
		assert.Empty(t, ledger.Items)
	})

	t.Run("CatchUpOpenSessions and SweepAllOverdueSessions respect each session timezone and multi-day gap", func(t *testing.T) {
		// Setup at 2026-12-25 10:00 UTC (17:00 WIB / 19:00 WIT)
		current = time.Date(2026, 12, 25, 10, 0, 0, 0, time.UTC)
		_, err := walletSvc.AdjustMainBalance(ctx, userWIB.IDUsers, model.AdjustWalletRequest{Type: model.MutationTypeTopup, Amount: 100000})
		require.NoError(t, err)
		_, err = walletSvc.AdjustMainBalance(ctx, userWIT.IDUsers, model.AdjustWalletRequest{Type: model.MutationTypeTopup, Amount: 100000})
		require.NoError(t, err)

		_, err = sessionSvc.TakeAllowance(ctx, userWIB.IDUsers, model.TakeAllowanceRequest{Amount: 20000}, "Asia/Jakarta")
		require.NoError(t, err)
		_, err = sessionSvc.TakeAllowance(ctx, userWIT.IDUsers, model.TakeAllowanceRequest{Amount: 30000}, "Asia/Jayapura")
		require.NoError(t, err)

		// At 2026-12-25 15:30 UTC: WIT (UTC+9) is 2026-12-26 00:30 (past midnight!), WIB (UTC+7) is 22:30 (still 25 Des).
		sweptAtWIT, err := closeSvc.SweepAllOverdueSessions(ctx, time.Date(2026, 12, 25, 15, 30, 0, 0, time.UTC))
		require.NoError(t, err)
		assert.GreaterOrEqual(t, sweptAtWIT, 1)

		savingsWIT, err := walletSvc.GetSavingsLedger(ctx, userWIT.IDUsers)
		require.NoError(t, err)
		assert.Equal(t, int64(30000), savingsWIT.SavingsBalance)
		require.Len(t, savingsWIT.Items, 1)
		assert.Equal(t, time.Date(2026, 12, 25, 15, 0, 0, 0, time.UTC), savingsWIT.Items[0].OccurredAt)

		savingsWIBBeforeMidnight, err := walletSvc.GetSavingsLedger(ctx, userWIB.IDUsers)
		require.NoError(t, err)
		assert.Equal(t, int64(0), savingsWIBBeforeMidnight.SavingsBalance)

		// Simulate app reopened 3 days later (2026-12-28 05:00 UTC): WIB 25 Des auto-closes per 26 Des 00:00 WIB (25 Des 17:00 UTC) with no fake intermediate sessions.
		notices, err := closeSvc.CatchUpOpenSessions(ctx, userWIB.IDUsers, time.Date(2026, 12, 28, 5, 0, 0, 0, time.UTC))
		require.NoError(t, err)
		require.Len(t, notices, 1)
		assert.Equal(t, "2026-12-25", notices[0].SessionDate)
		assert.Equal(t, int64(20000), notices[0].SweptToSavings)
		assert.Equal(t, time.Date(2026, 12, 25, 17, 0, 0, 0, time.UTC), notices[0].ClosedAt)

		// Calling catch-up again is idempotent (0 closed).
		noticesAgain, err := closeSvc.CatchUpOpenSessions(ctx, userWIB.IDUsers, time.Date(2026, 12, 28, 5, 1, 0, 0, time.UTC))
		require.NoError(t, err)
		assert.Empty(t, noticesAgain)
	})
}
