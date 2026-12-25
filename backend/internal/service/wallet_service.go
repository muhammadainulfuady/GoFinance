package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"gofinance/internal/database"
	"gofinance/internal/model"
	"gofinance/internal/repository"
)

// WalletService manages main balance adjustments and read-only savings ledger queries.
type WalletService struct {
	db         *sql.DB
	walletRepo *repository.WalletRepository
	now        func() time.Time
}

// NewWalletService constructs a WalletService.
func NewWalletService(db *sql.DB, walletRepo *repository.WalletRepository) *WalletService {
	return &WalletService{
		db:         db,
		walletRepo: walletRepo,
		now:        time.Now,
	}
}

// AdjustMainBalance performs a manual TOPUP or DEDUCT on main_balance inside an ACID transaction.
func (s *WalletService) AdjustMainBalance(ctx context.Context, idUsers uint64, req model.AdjustWalletRequest) (*model.AdjustWalletResponseData, error) {
	now := s.now().UTC()
	note := strings.TrimSpace(req.Note)

	var resp *model.AdjustWalletResponseData
	err := database.WithTx(ctx, s.db, func(tx *sql.Tx) error {
		wallet, err := s.walletRepo.FindByUserIDForUpdate(ctx, tx, idUsers)
		if err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				return ErrWalletNotFound
			}
			return err
		}

		newBalance := wallet.MainBalance
		switch req.Type {
		case model.MutationTypeTopup:
			newBalance += req.Amount
		case model.MutationTypeDeduct:
			if wallet.MainBalance < req.Amount {
				return &InsufficientMainBalanceError{
					MainBalance:     wallet.MainBalance,
					RequestedAmount: req.Amount,
				}
			}
			newBalance -= req.Amount
		default:
			return fmt.Errorf("unsupported adjustment type %q", req.Type)
		}

		if err := s.walletRepo.UpdateMainBalance(ctx, tx, idUsers, newBalance, now); err != nil {
			return err
		}

		mutationID, err := s.walletRepo.InsertMutation(ctx, tx, &repository.WalletMutationRecord{
			IDUsers:      idUsers,
			Type:         req.Type,
			Amount:       req.Amount,
			BalanceAfter: newBalance,
			Note:         note,
			OccurredAt:   now,
			CreatedAt:    now,
		})
		if err != nil {
			return err
		}

		resp = &model.AdjustWalletResponseData{
			MainBalance: newBalance,
			Mutation: model.AdjustMutationDTO{
				IDWalletMutations: mutationID,
				Type:              req.Type,
				Amount:            req.Amount,
				BalanceAfter:      newBalance,
				Note:              note,
				OccurredAt:        now,
			},
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	return resp, nil
}

// GetMutations returns main_balance and all main wallet mutations ordered newest-first.
func (s *WalletService) GetMutations(ctx context.Context, idUsers uint64) (*model.WalletMutationsResponseData, error) {
	wallet, err := s.walletRepo.FindByUserID(ctx, nil, idUsers)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrWalletNotFound
		}
		return nil, err
	}

	items, err := s.walletRepo.ListMutationsByUser(ctx, idUsers)
	if err != nil {
		return nil, err
	}

	return &model.WalletMutationsResponseData{
		MainBalance: wallet.MainBalance,
		Items:       items,
	}, nil
}

// GetSavingsLedger returns savings_balance and all incoming savings ledger entries ordered newest-first.
func (s *WalletService) GetSavingsLedger(ctx context.Context, idUsers uint64) (*model.SavingsLedgerResponseData, error) {
	wallet, err := s.walletRepo.FindByUserID(ctx, nil, idUsers)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrWalletNotFound
		}
		return nil, err
	}

	items, err := s.walletRepo.ListSavingsLedgerByUser(ctx, idUsers)
	if err != nil {
		return nil, err
	}

	return &model.SavingsLedgerResponseData{
		SavingsBalance: wallet.SavingsBalance,
		Items:          items,
	}, nil
}
