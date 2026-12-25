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

func TestWalletService_AdjustAndLedgers(t *testing.T) {
	db := openServiceTestDB(t)
	userRepo := repository.NewUserRepository(db)
	walletRepo := repository.NewWalletRepository(db)

	authSvc := NewAuthService(db, userRepo, walletRepo, "Asia/Jakarta", "jwt-secret", time.Hour)
	walletSvc := NewWalletService(db, walletRepo)

	t1 := time.Date(2026, 12, 25, 3, 0, 0, 0, time.UTC)
	t2 := t1.Add(10 * time.Minute)
	current := t1
	walletSvc.now = func() time.Time { return current }

	ctx := context.Background()
	userA, err := authSvc.Register(ctx, model.RegisterRequest{
		Name:     "User A",
		Email:    fmt.Sprintf("wallet_a_%d@example.com", time.Now().UnixNano()),
		Password: "password123",
	}, "Asia/Jakarta")
	require.NoError(t, err)

	userB, err := authSvc.Register(ctx, model.RegisterRequest{
		Name:     "User B",
		Email:    fmt.Sprintf("wallet_b_%d@example.com", time.Now().UnixNano()),
		Password: "password123",
	}, "Asia/Jakarta")
	require.NoError(t, err)

	t.Cleanup(func() {
		_, _ = db.Exec("DELETE FROM users WHERE id_users IN (?, ?)", userA.IDUsers, userB.IDUsers)
	})

	t.Run("TOPUP 1.000.000 then DEDUCT 200.000 updates main_balance and logs balance_after", func(t *testing.T) {
		topupRes, err := walletSvc.AdjustMainBalance(ctx, userA.IDUsers, model.AdjustWalletRequest{
			Type:   model.MutationTypeTopup,
			Amount: 1000000,
			Note:   "  Saldo awal gajian  ",
		})
		require.NoError(t, err)
		assert.Equal(t, int64(1000000), topupRes.MainBalance)
		assert.Equal(t, model.MutationTypeTopup, topupRes.Mutation.Type)
		assert.Equal(t, int64(1000000), topupRes.Mutation.BalanceAfter)
		assert.Equal(t, "Saldo awal gajian", topupRes.Mutation.Note)

		current = t2
		deductRes, err := walletSvc.AdjustMainBalance(ctx, userA.IDUsers, model.AdjustWalletRequest{
			Type:   model.MutationTypeDeduct,
			Amount: 200000,
			Note:   "Bayar cicilan",
		})
		require.NoError(t, err)
		assert.Equal(t, int64(800000), deductRes.MainBalance)
		assert.Equal(t, int64(800000), deductRes.Mutation.BalanceAfter)

		mutations, err := walletSvc.GetMutations(ctx, userA.IDUsers)
		require.NoError(t, err)
		assert.Equal(t, int64(800000), mutations.MainBalance)
		require.Len(t, mutations.Items, 2)
		assert.Equal(t, model.MutationTypeDeduct, mutations.Items[0].Type)
		assert.Equal(t, int64(800000), mutations.Items[0].BalanceAfter)
		assert.Equal(t, model.MutationTypeTopup, mutations.Items[1].Type)
		assert.Equal(t, int64(1000000), mutations.Items[1].BalanceAfter)
	})

	t.Run("DEDUCT exceeding main_balance is rejected with InsufficientMainBalanceError", func(t *testing.T) {
		res, err := walletSvc.AdjustMainBalance(ctx, userA.IDUsers, model.AdjustWalletRequest{
			Type:   model.MutationTypeDeduct,
			Amount: 900000,
			Note:   "Melebihi saldo",
		})
		require.ErrorIs(t, err, ErrInsufficientMainBalance)
		assert.Nil(t, res)

		var balErr *InsufficientMainBalanceError
		require.ErrorAs(t, err, &balErr)
		assert.Equal(t, int64(800000), balErr.MainBalance)
		assert.Equal(t, int64(900000), balErr.RequestedAmount)
	})

	t.Run("User B remains isolated with zero balance and empty ledgers", func(t *testing.T) {
		mutationsB, err := walletSvc.GetMutations(ctx, userB.IDUsers)
		require.NoError(t, err)
		assert.Equal(t, int64(0), mutationsB.MainBalance)
		assert.NotNil(t, mutationsB.Items)
		assert.Empty(t, mutationsB.Items)

		savingsB, err := walletSvc.GetSavingsLedger(ctx, userB.IDUsers)
		require.NoError(t, err)
		assert.Equal(t, int64(0), savingsB.SavingsBalance)
		assert.NotNil(t, savingsB.Items)
		assert.Empty(t, savingsB.Items)
	})
}
