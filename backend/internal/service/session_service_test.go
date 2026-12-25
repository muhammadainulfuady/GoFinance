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

func TestSessionService_EndToEndSuite(t *testing.T) {
	db := openServiceTestDB(t)
	userRepo := repository.NewUserRepository(db)
	walletRepo := repository.NewWalletRepository(db)
	sessionRepo := repository.NewSessionRepository(db)
	txRepo := repository.NewTransactionRepository(db)

	authSvc := NewAuthService(db, userRepo, walletRepo, "Asia/Jakarta", "jwt-secret", time.Hour)
	walletSvc := NewWalletService(db, walletRepo)
	sessionSvc := NewSessionService(db, walletRepo, sessionRepo, txRepo, "Asia/Jakarta")
	closeSvc := NewCloseService(db, walletRepo, sessionRepo, "Asia/Jakarta")
	dashSvc := NewDashboardService(db, userRepo, walletRepo, sessionRepo, txRepo, closeSvc, "Asia/Jakarta")

	current := time.Date(2026, 12, 25, 3, 30, 0, 0, time.UTC) // 25 Des 2026 10:30 WIB
	setNow := func(ts time.Time) {
		current = ts
		walletSvc.now = func() time.Time { return current }
		sessionSvc.now = func() time.Time { return current }
		closeSvc.now = func() time.Time { return current }
		dashSvc.now = func() time.Time { return current }
	}
	setNow(current)

	ctx := context.Background()
	userA, err := authSvc.Register(ctx, model.RegisterRequest{
		Name:     "User A",
		Email:    fmt.Sprintf("e2e_a_%d@example.com", time.Now().UnixNano()),
		Password: "password123",
	}, "Asia/Jakarta")
	require.NoError(t, err)

	userB, err := authSvc.Register(ctx, model.RegisterRequest{
		Name:     "User B",
		Email:    fmt.Sprintf("e2e_b_%d@example.com", time.Now().UnixNano()),
		Password: "password123",
	}, "Asia/Jakarta")
	require.NoError(t, err)

	t.Cleanup(func() {
		_, _ = db.Exec("DELETE FROM users WHERE id_users IN (?, ?)", userA.IDUsers, userB.IDUsers)
	})

	t.Run("1. PRD reference case + dashboard + history detail", func(t *testing.T) {
		setNow(time.Date(2026, 12, 25, 3, 0, 0, 0, time.UTC))
		dashInitial, err := dashSvc.GetDashboard(ctx, userA.IDUsers, "Asia/Jakarta")
		require.NoError(t, err)
		assert.Nil(t, dashInitial.TodaySession)
		assert.Nil(t, dashInitial.LastAutoClosed)

		_, err = walletSvc.AdjustMainBalance(ctx, userA.IDUsers, model.AdjustWalletRequest{
			Type:   model.MutationTypeTopup,
			Amount: 1000000,
			Note:   "Saldo awal",
		})
		require.NoError(t, err)

		setNow(time.Date(2026, 12, 25, 3, 30, 0, 0, time.UTC)) // 10:30 WIB
		allowRes, err := sessionSvc.TakeAllowance(ctx, userA.IDUsers, model.TakeAllowanceRequest{
			Amount: 20000,
			Note:   "Jatah harian",
		}, "Asia/Jakarta")
		require.NoError(t, err)
		assert.Equal(t, int64(980000), allowRes.MainBalance)

		setNow(time.Date(2026, 12, 25, 5, 0, 0, 0, time.UTC)) // 12:00 WIB
		eatRes, err := sessionSvc.RecordTransaction(ctx, userA.IDUsers, model.CreateTransactionRequest{
			Type:   model.TxTypeExpense,
			Amount: 10000,
			Note:   "Makan siang",
		}, "Asia/Jakarta")
		require.NoError(t, err)
		assert.Equal(t, int64(10000), eatRes.Session.RemainingAllowance)

		setNow(time.Date(2026, 12, 25, 5, 10, 0, 0, time.UTC)) // 12:10 WIB
		saveRes, err := sessionSvc.RecordTransaction(ctx, userA.IDUsers, model.CreateTransactionRequest{
			Type:   model.TxTypeManualSaving,
			Amount: 5000,
			Note:   "Nabung siang",
		}, "Asia/Jakarta")
		require.NoError(t, err)
		assert.Equal(t, int64(5000), saveRes.SavingsBalance)
		assert.Equal(t, int64(5000), saveRes.Session.RemainingAllowance)

		setNow(time.Date(2026, 12, 25, 14, 30, 0, 0, time.UTC)) // 21:30 WIB
		closedRes, err := closeSvc.CloseTodayManual(ctx, userA.IDUsers, "Asia/Jakarta")
		require.NoError(t, err)
		assert.Equal(t, int64(10000), closedRes.SavingsBalance)
		assert.Equal(t, int64(5000), closedRes.Session.SweptToSavings)

		dashAfter, err := dashSvc.GetDashboard(ctx, userA.IDUsers, "Asia/Jakarta")
		require.NoError(t, err)
		assert.Equal(t, int64(980000), dashAfter.Wallet.MainBalance)
		assert.Equal(t, int64(10000), dashAfter.Wallet.SavingsBalance)
		require.NotNil(t, dashAfter.TodaySession)
		assert.Equal(t, model.SessionStatusClosedManual, dashAfter.TodaySession.Status)
		assert.Len(t, dashAfter.TodaySession.AllowanceEntries, 1)
		assert.Len(t, dashAfter.TodaySession.Transactions, 2)

		histList, err := dashSvc.GetHistory(ctx, userA.IDUsers)
		require.NoError(t, err)
		require.Len(t, histList.Items, 1)
		assert.Equal(t, "2026-12-25", histList.Items[0].SessionDate)
		assert.Equal(t, int64(10000), histList.Items[0].TotalSavedToday)

		detail, err := dashSvc.GetHistoryDetail(ctx, userA.IDUsers, "2026-12-25")
		require.NoError(t, err)
		assert.Equal(t, int64(20000), detail.Session.TotalAllowance)
		assert.Equal(t, int64(10000), detail.Session.TotalExpense)
		assert.Equal(t, int64(5000), detail.Session.TotalManualSaving)
		assert.Equal(t, int64(5000), detail.Session.SweptToSavings)
		assert.Equal(t, int64(10000), detail.Session.TotalSavedToday)
		require.Len(t, detail.SavingsLedger, 2)
		assert.Equal(t, model.SavingsSourceManual, detail.SavingsLedger[0].Source)
		assert.Equal(t, model.SavingsSourceAutoSweep, detail.SavingsLedger[1].Source)
	})

	t.Run("2. discipline lock after Selesai Hari Ini rejects extra allowance & edits", func(t *testing.T) {
		_, err := sessionSvc.TakeAllowance(ctx, userA.IDUsers, model.TakeAllowanceRequest{Amount: 10000}, "Asia/Jakarta")
		require.ErrorIs(t, err, ErrSessionAlreadyClosed)

		_, err = sessionSvc.RecordTransaction(ctx, userA.IDUsers, model.CreateTransactionRequest{
			Type:   model.TxTypeExpense,
			Amount: 1000,
		}, "Asia/Jakarta")
		require.ErrorIs(t, err, ErrSessionAlreadyClosed)
	})

	t.Run("3. anti-minus, edit/delete when OPEN, and auto-close catch-up across multi-day gap via GetDashboard", func(t *testing.T) {
		// Next day: 26 Des 2026 08:00 WIB (01:00 UTC)
		setNow(time.Date(2026, 12, 26, 1, 0, 0, 0, time.UTC))

		// Exceeding main balance fails
		_, err := sessionSvc.TakeAllowance(ctx, userA.IDUsers, model.TakeAllowanceRequest{Amount: 990000}, "Asia/Jakarta")
		require.ErrorIs(t, err, ErrInsufficientMainBalance)

		allow, err := sessionSvc.TakeAllowance(ctx, userA.IDUsers, model.TakeAllowanceRequest{Amount: 30000, Note: "Hari 2"}, "Asia/Jakarta")
		require.NoError(t, err)

		// Taking second allowance on same OPEN day fails with ErrAllowanceAlreadyTaken
		_, err = sessionSvc.TakeAllowance(ctx, userA.IDUsers, model.TakeAllowanceRequest{Amount: 5000}, "Asia/Jakarta")
		require.ErrorIs(t, err, ErrAllowanceAlreadyTaken)

		tx1, err := sessionSvc.RecordTransaction(ctx, userA.IDUsers, model.CreateTransactionRequest{
			Type:   model.TxTypeExpense,
			Amount: 9000,
			Note:   "Sarapan",
		}, "Asia/Jakarta")
		require.NoError(t, err)

		// Exceeding remaining allowance fails
		_, err = sessionSvc.RecordTransaction(ctx, userA.IDUsers, model.CreateTransactionRequest{
			Type:   model.TxTypeExpense,
			Amount: 25000,
			Note:   "Mahal",
		}, "Asia/Jakarta")
		require.ErrorIs(t, err, ErrInsufficientAllowance)

		// Edit 9.000 -> 10.000 succeeds
		upd, err := sessionSvc.UpdateTransaction(ctx, userA.IDUsers, tx1.Transaction.IDDailyTransactions, model.UpdateTransactionRequest{
			Amount: 10000,
			Note:   "Sarapan (edit)",
		})
		require.NoError(t, err)
		assert.Equal(t, int64(20000), upd.Session.RemainingAllowance)

		// Delete allowance below spent fails
		_, err = sessionSvc.DeleteAllowance(ctx, userA.IDUsers, allow.Entry.IDAllowanceEntries)
		require.ErrorIs(t, err, ErrAllowanceBelowSpent)

		// App closed for 3 days -> reopened on 29 Des 2026 10:00 WIB (03:00 UTC)
		setNow(time.Date(2026, 12, 29, 3, 0, 0, 0, time.UTC))
		dashCatchUp, err := dashSvc.GetDashboard(ctx, userA.IDUsers, "Asia/Jakarta")
		require.NoError(t, err)

		require.NotNil(t, dashCatchUp.LastAutoClosed)
		assert.Equal(t, "2026-12-26", dashCatchUp.LastAutoClosed.SessionDate)
		assert.Equal(t, int64(20000), dashCatchUp.LastAutoClosed.SweptToSavings)
		assert.Equal(t, time.Date(2026, 12, 26, 17, 0, 0, 0, time.UTC), dashCatchUp.LastAutoClosed.ClosedAt)
		assert.Equal(t, int64(30000), dashCatchUp.Wallet.SavingsBalance) // 10.000 (day1) + 20.000 (day2 auto-sweep)
		assert.Nil(t, dashCatchUp.TodaySession)                            // No fake session created for 27, 28, or 29 Des

		// Calling dashboard again clears last_auto_closed
		dashSecond, err := dashSvc.GetDashboard(ctx, userA.IDUsers, "Asia/Jakarta")
		require.NoError(t, err)
		assert.Nil(t, dashSecond.LastAutoClosed)
	})

	t.Run("4. multi-user isolation on dashboard, history, and detail", func(t *testing.T) {
		dashB, err := dashSvc.GetDashboard(ctx, userB.IDUsers, "Asia/Jakarta")
		require.NoError(t, err)
		assert.Equal(t, int64(0), dashB.Wallet.MainBalance)
		assert.Equal(t, int64(0), dashB.Wallet.SavingsBalance)

		histB, err := dashSvc.GetHistory(ctx, userB.IDUsers)
		require.NoError(t, err)
		assert.Empty(t, histB.Items)

		_, err = dashSvc.GetHistoryDetail(ctx, userB.IDUsers, "2026-12-25")
		require.ErrorIs(t, err, ErrNotFound)
	})
}
