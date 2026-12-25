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

func TestSessionService_TakeAllowance(t *testing.T) {
	db := openServiceTestDB(t)
	userRepo := repository.NewUserRepository(db)
	walletRepo := repository.NewWalletRepository(db)
	sessionRepo := repository.NewSessionRepository(db)
	txRepo := repository.NewTransactionRepository(db)

	authSvc := NewAuthService(db, userRepo, walletRepo, "Asia/Jakarta", "jwt-secret", time.Hour)
	walletSvc := NewWalletService(db, walletRepo)
	sessionSvc := NewSessionService(db, walletRepo, sessionRepo, txRepo, "Asia/Jakarta")

	// 25 Des 2026 10:30 WIB == 2026-12-25T03:30:00Z
	day1Morning := time.Date(2026, 12, 25, 3, 30, 0, 0, time.UTC)
	current := day1Morning
	walletSvc.now = func() time.Time { return current }
	sessionSvc.now = func() time.Time { return current }

	ctx := context.Background()
	user, err := authSvc.Register(ctx, model.RegisterRequest{
		Name:     "Disiplin User",
		Email:    fmt.Sprintf("allowance_%d@example.com", time.Now().UnixNano()),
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

	t.Run("first allowance creates OPEN session and deducts main_balance", func(t *testing.T) {
		res, err := sessionSvc.TakeAllowance(ctx, user.IDUsers, model.TakeAllowanceRequest{
			Amount: 20000,
			Note:   "Jatah harian",
		}, "Asia/Jakarta")
		require.NoError(t, err)

		assert.Equal(t, int64(980000), res.MainBalance)
		assert.Equal(t, int64(20000), res.Entry.Amount)
		assert.Equal(t, day1Morning, res.Entry.OccurredAt)
		assert.Equal(t, "2026-12-25", res.Session.SessionDate)
		assert.Equal(t, model.SessionStatusOpen, res.Session.Status)
		assert.Equal(t, int64(20000), res.Session.TotalAllowance)
		assert.Equal(t, int64(20000), res.Session.RemainingAllowance)

		mutations, err := walletSvc.GetMutations(ctx, user.IDUsers)
		require.NoError(t, err)
		require.Len(t, mutations.Items, 2)
		assert.Equal(t, model.MutationTypeAllowanceOut, mutations.Items[0].Type)
		assert.Equal(t, int64(980000), mutations.Items[0].BalanceAfter)
	})

	t.Run("emergency top-up allowance on same OPEN day appends entry", func(t *testing.T) {
		current = day1Morning.Add(4 * time.Hour) // 14:30 WIB
		res, err := sessionSvc.TakeAllowance(ctx, user.IDUsers, model.TakeAllowanceRequest{
			Amount: 15000,
			Note:   "Darurat bensin",
		}, "Asia/Jakarta")
		require.NoError(t, err)

		assert.Equal(t, int64(965000), res.MainBalance)
		assert.Equal(t, int64(35000), res.Session.TotalAllowance)
		assert.Equal(t, int64(35000), res.Session.RemainingAllowance)

		entries, err := sessionRepo.ListAllowanceEntriesBySession(ctx, db, res.Session.IDDailySessions)
		require.NoError(t, err)
		require.Len(t, entries, 2)
		assert.Equal(t, int64(20000), entries[0].Amount)
		assert.Equal(t, int64(15000), entries[1].Amount)
	})

	t.Run("rejects allowance exceeding main_balance", func(t *testing.T) {
		res, err := sessionSvc.TakeAllowance(ctx, user.IDUsers, model.TakeAllowanceRequest{
			Amount: 970000,
			Note:   "Kebanyakan",
		}, "Asia/Jakarta")
		require.ErrorIs(t, err, ErrInsufficientMainBalance)
		assert.Nil(t, res)
	})

	t.Run("catches up overdue OPEN session from previous day before creating today's session", func(t *testing.T) {
		// Advance clock to 26 Des 2026 09:00 WIB (02:00 UTC) while 25 Des still has 35.000 OPEN.
		current = time.Date(2026, 12, 26, 2, 0, 0, 0, time.UTC)
		res, err := sessionSvc.TakeAllowance(ctx, user.IDUsers, model.TakeAllowanceRequest{
			Amount: 25000,
			Note:   "Jatah hari kedua",
		}, "Asia/Jakarta")
		require.NoError(t, err)

		assert.Equal(t, "2026-12-26", res.Session.SessionDate)
		assert.Equal(t, int64(940000), res.MainBalance)
		assert.Equal(t, int64(25000), res.Session.TotalAllowance)

		// Previous day's 35.000 should have been swept into savings at 26 Des 00:00 WIB (25 Des 17:00 UTC).
		savings, err := walletSvc.GetSavingsLedger(ctx, user.IDUsers)
		require.NoError(t, err)
		assert.Equal(t, int64(35000), savings.SavingsBalance)
		require.Len(t, savings.Items, 1)
		assert.Equal(t, model.SavingsSourceAutoSweep, savings.Items[0].Source)
		assert.Equal(t, time.Date(2026, 12, 25, 17, 0, 0, 0, time.UTC), savings.Items[0].OccurredAt)
	})

	t.Run("rejects taking allowance on same date once session is closed", func(t *testing.T) {
		// Force today's (2026-12-26) session to CLOSED_MANUAL directly to verify discipline lock.
		_, err := db.Exec(
			"UPDATE daily_sessions SET status = 'CLOSED_MANUAL', closed_at = ? WHERE id_users = ? AND session_date = '2026-12-26'",
			current, user.IDUsers,
		)
		require.NoError(t, err)

		res, err := sessionSvc.TakeAllowance(ctx, user.IDUsers, model.TakeAllowanceRequest{
			Amount: 10000,
			Note:   "Coba ambil lagi setelah selesai",
		}, "Asia/Jakarta")
		require.ErrorIs(t, err, ErrSessionAlreadyClosed)
		assert.Nil(t, res)
	})
}
