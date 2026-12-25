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
	"gofinance/internal/timezone"
)

// SessionService manages daily allowance sessions and daily transactions.
type SessionService struct {
	db              *sql.DB
	walletRepo      *repository.WalletRepository
	sessionRepo     *repository.SessionRepository
	txRepo          *repository.TransactionRepository
	closeService    *CloseService
	defaultTimezone string
	now             func() time.Time
}

// NewSessionService constructs a SessionService.
func NewSessionService(
	db *sql.DB,
	walletRepo *repository.WalletRepository,
	sessionRepo *repository.SessionRepository,
	txRepo *repository.TransactionRepository,
	defaultTimezone string,
) *SessionService {
	_, resolvedTZ := timezone.Resolve(defaultTimezone)
	return &SessionService{
		db:              db,
		walletRepo:      walletRepo,
		sessionRepo:     sessionRepo,
		txRepo:          txRepo,
		closeService:    NewCloseService(db, walletRepo, sessionRepo, resolvedTZ),
		defaultTimezone: resolvedTZ,
		now:             time.Now,
	}
}

// TakeAllowance draws the initial daily allowance (1x per day) from main_balance to open today's session.
func (s *SessionService) TakeAllowance(ctx context.Context, idUsers uint64, req model.TakeAllowanceRequest, rawTimezone string) (*model.TakeAllowanceResponseData, error) {
	loc, tzName := timezone.ResolveWithDefault(rawTimezone, s.defaultTimezone)
	now := s.now().UTC()
	todayDate := timezone.LocalDate(now, loc)
	note := strings.TrimSpace(req.Note)

	var resp *model.TakeAllowanceResponseData
	err := database.WithTx(ctx, s.db, func(tx *sql.Tx) error {
		wallet, err := s.walletRepo.FindByUserIDForUpdate(ctx, tx, idUsers)
		if err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				return ErrWalletNotFound
			}
			return err
		}

		// Catch up any overdue OPEN sessions before operating on today's session.
		if err := s.catchUpOpenSessionsTx(ctx, tx, wallet, now); err != nil {
			return err
		}

		session, err := s.sessionRepo.FindByUserAndDateForUpdate(ctx, tx, idUsers, todayDate)
		if err != nil && !errors.Is(err, repository.ErrNotFound) {
			return err
		}

		if session != nil {
			if session.Status != model.SessionStatusOpen {
				return ErrSessionAlreadyClosed
			}
			existingEntries, err := s.sessionRepo.ListAllowanceEntriesBySession(ctx, tx, session.IDDailySessions)
			if err != nil {
				return err
			}
			if len(existingEntries) > 0 {
				return ErrAllowanceAlreadyTaken
			}
		} else {
			newSession := &repository.DailySession{
				IDUsers:           idUsers,
				SessionDate:       todayDate,
				Timezone:          tzName,
				Status:            model.SessionStatusOpen,
				TotalAllowance:    0,
				TotalExpense:      0,
				TotalManualSaving: 0,
				SweptToSavings:    0,
				CreatedAt:         now,
				UpdatedAt:         now,
			}
			sessionID, err := s.sessionRepo.CreateSession(ctx, tx, newSession)
			if err != nil {
				return err
			}
			newSession.IDDailySessions = sessionID
			session = newSession
		}

		if wallet.MainBalance < req.Amount {
			return &InsufficientMainBalanceError{
				MainBalance:     wallet.MainBalance,
				RequestedAmount: req.Amount,
			}
		}

		newMainBalance := wallet.MainBalance - req.Amount
		if err := s.walletRepo.UpdateMainBalance(ctx, tx, idUsers, newMainBalance, now); err != nil {
			return err
		}

		newTotalAllowance := session.TotalAllowance + req.Amount
		if err := s.sessionRepo.UpdateTotals(
			ctx,
			tx,
			session.IDDailySessions,
			newTotalAllowance,
			session.TotalExpense,
			session.TotalManualSaving,
			now,
		); err != nil {
			return err
		}

		entryID, err := s.sessionRepo.InsertAllowanceEntry(ctx, tx, &repository.AllowanceEntry{
			IDDailySessions: session.IDDailySessions,
			IDUsers:         idUsers,
			Amount:          req.Amount,
			Note:            note,
			OccurredAt:      now,
			CreatedAt:       now,
			UpdatedAt:       now,
		})
		if err != nil {
			return err
		}

		mutNote := note
		if mutNote == "" {
			mutNote = "Jatah harian"
		}
		if _, err := s.walletRepo.InsertMutation(ctx, tx, &repository.WalletMutationRecord{
			IDUsers:         idUsers,
			IDDailySessions: &session.IDDailySessions,
			Type:            model.MutationTypeAllowanceOut,
			Amount:          req.Amount,
			BalanceAfter:    newMainBalance,
			Note:            mutNote,
			OccurredAt:      now,
			CreatedAt:       now,
		}); err != nil {
			return err
		}

		session.TotalAllowance = newTotalAllowance
		resp = &model.TakeAllowanceResponseData{
			MainBalance: newMainBalance,
			Entry: model.AllowanceEntryDTO{
				IDAllowanceEntries: entryID,
				Amount:             req.Amount,
				Note:               note,
				OccurredAt:         now,
			},
			Session: toSessionSummaryDTO(session),
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	return resp, nil
}

// RecordTransaction records an EXPENSE or MANUAL_SAVING transaction against today's OPEN session.
func (s *SessionService) RecordTransaction(ctx context.Context, idUsers uint64, req model.CreateTransactionRequest, rawTimezone string) (*model.RecordTransactionResponseData, error) {
	loc, _ := timezone.ResolveWithDefault(rawTimezone, s.defaultTimezone)
	now := s.now().UTC()
	todayDate := timezone.LocalDate(now, loc)
	note := strings.TrimSpace(req.Note)

	var resp *model.RecordTransactionResponseData
	err := database.WithTx(ctx, s.db, func(tx *sql.Tx) error {
		wallet, err := s.walletRepo.FindByUserIDForUpdate(ctx, tx, idUsers)
		if err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				return ErrWalletNotFound
			}
			return err
		}

		if err := s.catchUpOpenSessionsTx(ctx, tx, wallet, now); err != nil {
			return err
		}

		session, err := s.sessionRepo.FindByUserAndDateForUpdate(ctx, tx, idUsers, todayDate)
		if err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				return ErrNoActiveSession
			}
			return err
		}
		if session.Status != model.SessionStatusOpen {
			return ErrSessionAlreadyClosed
		}

		remaining := session.RemainingAllowance()
		if req.Amount > remaining {
			return &InsufficientAllowanceError{
				RemainingAllowance: remaining,
				RequestedAmount:    req.Amount,
				Shortfall:          req.Amount - remaining,
			}
		}

		switch req.Type {
		case model.TxTypeExpense:
			session.TotalExpense += req.Amount
		case model.TxTypeManualSaving:
			session.TotalManualSaving += req.Amount
		default:
			return fmt.Errorf("unsupported transaction type %q", req.Type)
		}

		if err := s.sessionRepo.UpdateTotals(
			ctx,
			tx,
			session.IDDailySessions,
			session.TotalAllowance,
			session.TotalExpense,
			session.TotalManualSaving,
			now,
		); err != nil {
			return err
		}

		txID, err := s.txRepo.InsertTransaction(ctx, tx, &repository.DailyTransaction{
			IDDailySessions: session.IDDailySessions,
			IDUsers:         idUsers,
			Type:            req.Type,
			Amount:          req.Amount,
			Note:            note,
			OccurredAt:      now,
			CreatedAt:       now,
			UpdatedAt:       now,
		})
		if err != nil {
			return err
		}

		if req.Type == model.TxTypeManualSaving {
			wallet.SavingsBalance += req.Amount
			if err := s.walletRepo.UpdateSavingsBalance(ctx, tx, idUsers, wallet.SavingsBalance, now); err != nil {
				return err
			}

			ledgerNote := note
			if ledgerNote == "" {
				ledgerNote = "Nabung manual"
			}
			if _, err := s.walletRepo.InsertSavingsLedger(ctx, tx, &repository.SavingsLedgerRecord{
				IDUsers:             idUsers,
				IDDailySessions:     session.IDDailySessions,
				IDDailyTransactions: &txID,
				Source:              model.SavingsSourceManual,
				Amount:              req.Amount,
				BalanceAfter:        wallet.SavingsBalance,
				Note:                ledgerNote,
				OccurredAt:          now,
				CreatedAt:           now,
			}); err != nil {
				return err
			}
		}

		resp = &model.RecordTransactionResponseData{
			SavingsBalance: wallet.SavingsBalance,
			Transaction: model.DailyTransactionDTO{
				IDDailyTransactions: txID,
				Type:                req.Type,
				Amount:              req.Amount,
				Note:                note,
				OccurredAt:          now,
			},
			Session: toSessionSummaryDTO(session),
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	return resp, nil
}

// UpdateAllowance edits an allowance entry while its session is OPEN and synchronizes main_balance.
func (s *SessionService) UpdateAllowance(ctx context.Context, idUsers, idEntry uint64, req model.TakeAllowanceRequest) (*model.TakeAllowanceResponseData, error) {
	now := s.now().UTC()
	note := strings.TrimSpace(req.Note)

	var resp *model.TakeAllowanceResponseData
	err := database.WithTx(ctx, s.db, func(tx *sql.Tx) error {
		wallet, err := s.walletRepo.FindByUserIDForUpdate(ctx, tx, idUsers)
		if err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				return ErrWalletNotFound
			}
			return err
		}

		if err := s.catchUpOpenSessionsTx(ctx, tx, wallet, now); err != nil {
			return err
		}

		entry, err := s.sessionRepo.FindAllowanceEntryByIDAndUserForUpdate(ctx, tx, idEntry, idUsers)
		if err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				return ErrNotFound
			}
			return err
		}

		session, err := s.sessionRepo.FindByIDAndUserForUpdate(ctx, tx, entry.IDDailySessions, idUsers)
		if err != nil {
			return err
		}
		if session.Status != model.SessionStatusOpen {
			return ErrSessionAlreadyClosed
		}

		delta := req.Amount - entry.Amount
		spent := session.TotalExpense + session.TotalManualSaving
		newTotalAllowance := session.TotalAllowance + delta
		if newTotalAllowance < spent {
			return &AllowanceBelowSpentError{
				TotalAllowance:          session.TotalAllowance,
				TotalSpent:              spent,
				RequestedTotalAllowance: newTotalAllowance,
			}
		}
		if delta > 0 && wallet.MainBalance < delta {
			return &InsufficientMainBalanceError{
				MainBalance:     wallet.MainBalance,
				RequestedAmount: delta,
			}
		}

		newMainBalance := wallet.MainBalance - delta
		if delta != 0 {
			if err := s.walletRepo.UpdateMainBalance(ctx, tx, idUsers, newMainBalance, now); err != nil {
				return err
			}

			mutType := model.MutationTypeAllowanceOut
			mutAmount := delta
			mutNote := fmt.Sprintf("Edit naik jatah: %s", noteOrFallback(note, "Jatah harian"))
			if delta < 0 {
				mutType = model.MutationTypeAllowanceRefund
				mutAmount = -delta
				mutNote = fmt.Sprintf("Edit turun jatah: %s", noteOrFallback(note, "Jatah harian"))
			}

			if _, err := s.walletRepo.InsertMutation(ctx, tx, &repository.WalletMutationRecord{
				IDUsers:         idUsers,
				IDDailySessions: &session.IDDailySessions,
				Type:            mutType,
				Amount:          mutAmount,
				BalanceAfter:    newMainBalance,
				Note:            mutNote,
				OccurredAt:      now,
				CreatedAt:       now,
			}); err != nil {
				return err
			}
		}

		session.TotalAllowance = newTotalAllowance
		if err := s.sessionRepo.UpdateTotals(ctx, tx, session.IDDailySessions, session.TotalAllowance, session.TotalExpense, session.TotalManualSaving, now); err != nil {
			return err
		}
		if err := s.sessionRepo.UpdateAllowanceEntry(ctx, tx, entry.IDAllowanceEntries, idUsers, req.Amount, note, now); err != nil {
			return err
		}

		resp = &model.TakeAllowanceResponseData{
			MainBalance: newMainBalance,
			Entry: model.AllowanceEntryDTO{
				IDAllowanceEntries: entry.IDAllowanceEntries,
				Amount:             req.Amount,
				Note:               note,
				OccurredAt:         entry.OccurredAt,
			},
			Session: toSessionSummaryDTO(session),
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// DeleteAllowance deletes an allowance entry while its session is OPEN and refunds main_balance.
func (s *SessionService) DeleteAllowance(ctx context.Context, idUsers, idEntry uint64) (*model.DeleteAllowanceResponseData, error) {
	now := s.now().UTC()

	var resp *model.DeleteAllowanceResponseData
	err := database.WithTx(ctx, s.db, func(tx *sql.Tx) error {
		wallet, err := s.walletRepo.FindByUserIDForUpdate(ctx, tx, idUsers)
		if err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				return ErrWalletNotFound
			}
			return err
		}

		if err := s.catchUpOpenSessionsTx(ctx, tx, wallet, now); err != nil {
			return err
		}

		entry, err := s.sessionRepo.FindAllowanceEntryByIDAndUserForUpdate(ctx, tx, idEntry, idUsers)
		if err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				return ErrNotFound
			}
			return err
		}

		session, err := s.sessionRepo.FindByIDAndUserForUpdate(ctx, tx, entry.IDDailySessions, idUsers)
		if err != nil {
			return err
		}
		if session.Status != model.SessionStatusOpen {
			return ErrSessionAlreadyClosed
		}

		spent := session.TotalExpense + session.TotalManualSaving
		newTotalAllowance := session.TotalAllowance - entry.Amount
		if newTotalAllowance < spent {
			return &AllowanceBelowSpentError{
				TotalAllowance:          session.TotalAllowance,
				TotalSpent:              spent,
				RequestedTotalAllowance: newTotalAllowance,
			}
		}

		newMainBalance := wallet.MainBalance + entry.Amount
		if err := s.walletRepo.UpdateMainBalance(ctx, tx, idUsers, newMainBalance, now); err != nil {
			return err
		}

		session.TotalAllowance = newTotalAllowance
		if err := s.sessionRepo.UpdateTotals(ctx, tx, session.IDDailySessions, session.TotalAllowance, session.TotalExpense, session.TotalManualSaving, now); err != nil {
			return err
		}
		if err := s.sessionRepo.DeleteAllowanceEntry(ctx, tx, entry.IDAllowanceEntries, idUsers); err != nil {
			return err
		}

		if _, err := s.walletRepo.InsertMutation(ctx, tx, &repository.WalletMutationRecord{
			IDUsers:         idUsers,
			IDDailySessions: &session.IDDailySessions,
			Type:            model.MutationTypeAllowanceRefund,
			Amount:          entry.Amount,
			BalanceAfter:    newMainBalance,
			Note:            fmt.Sprintf("Hapus jatah: %s", noteOrFallback(entry.Note, "Jatah harian")),
			OccurredAt:      now,
			CreatedAt:       now,
		}); err != nil {
			return err
		}

		resp = &model.DeleteAllowanceResponseData{
			DeletedID:   entry.IDAllowanceEntries,
			MainBalance: newMainBalance,
			Session:     toSessionSummaryDTO(session),
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// UpdateTransaction edits an EXPENSE or MANUAL_SAVING transaction while its session is OPEN.
func (s *SessionService) UpdateTransaction(ctx context.Context, idUsers, idTx uint64, req model.UpdateTransactionRequest) (*model.RecordTransactionResponseData, error) {
	now := s.now().UTC()
	note := strings.TrimSpace(req.Note)

	var resp *model.RecordTransactionResponseData
	err := database.WithTx(ctx, s.db, func(tx *sql.Tx) error {
		wallet, err := s.walletRepo.FindByUserIDForUpdate(ctx, tx, idUsers)
		if err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				return ErrWalletNotFound
			}
			return err
		}

		if err := s.catchUpOpenSessionsTx(ctx, tx, wallet, now); err != nil {
			return err
		}

		existing, err := s.txRepo.FindTransactionByIDAndUserForUpdate(ctx, tx, idTx, idUsers)
		if err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				return ErrNotFound
			}
			return err
		}

		session, err := s.sessionRepo.FindByIDAndUserForUpdate(ctx, tx, existing.IDDailySessions, idUsers)
		if err != nil {
			return err
		}
		if session.Status != model.SessionStatusOpen {
			return ErrSessionAlreadyClosed
		}

		delta := req.Amount - existing.Amount
		remaining := session.RemainingAllowance()
		if delta > remaining {
			return &InsufficientAllowanceError{
				RemainingAllowance: remaining,
				RequestedAmount:    req.Amount,
				Shortfall:          delta - remaining,
			}
		}

		switch existing.Type {
		case model.TxTypeExpense:
			session.TotalExpense += delta
		case model.TxTypeManualSaving:
			session.TotalManualSaving += delta
		default:
			return fmt.Errorf("unsupported transaction type %q", existing.Type)
		}

		if err := s.sessionRepo.UpdateTotals(ctx, tx, session.IDDailySessions, session.TotalAllowance, session.TotalExpense, session.TotalManualSaving, now); err != nil {
			return err
		}
		if err := s.txRepo.UpdateTransaction(ctx, tx, existing.IDDailyTransactions, idUsers, req.Amount, note, now); err != nil {
			return err
		}

		if existing.Type == model.TxTypeManualSaving && delta != 0 {
			wallet.SavingsBalance += delta
			if err := s.walletRepo.UpdateSavingsBalance(ctx, tx, idUsers, wallet.SavingsBalance, now); err != nil {
				return err
			}
			if _, err := s.walletRepo.InsertSavingsLedger(ctx, tx, &repository.SavingsLedgerRecord{
				IDUsers:             idUsers,
				IDDailySessions:     session.IDDailySessions,
				IDDailyTransactions: &existing.IDDailyTransactions,
				Source:              model.SavingsSourceEditAdjustment,
				Amount:              delta,
				BalanceAfter:        wallet.SavingsBalance,
				Note:                fmt.Sprintf("Koreksi nabung manual: %s", noteOrFallback(note, "Nabung manual")),
				OccurredAt:          now,
				CreatedAt:           now,
			}); err != nil {
				return err
			}
		}

		resp = &model.RecordTransactionResponseData{
			SavingsBalance: wallet.SavingsBalance,
			Transaction: model.DailyTransactionDTO{
				IDDailyTransactions: existing.IDDailyTransactions,
				Type:                existing.Type,
				Amount:              req.Amount,
				Note:                note,
				OccurredAt:          existing.OccurredAt,
			},
			Session: toSessionSummaryDTO(session),
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// DeleteTransaction deletes a transaction while its session is OPEN and restores remaining_allowance (and savings_balance for MANUAL_SAVING).
func (s *SessionService) DeleteTransaction(ctx context.Context, idUsers, idTx uint64) (*model.DeleteTransactionResponseData, error) {
	now := s.now().UTC()

	var resp *model.DeleteTransactionResponseData
	err := database.WithTx(ctx, s.db, func(tx *sql.Tx) error {
		wallet, err := s.walletRepo.FindByUserIDForUpdate(ctx, tx, idUsers)
		if err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				return ErrWalletNotFound
			}
			return err
		}

		if err := s.catchUpOpenSessionsTx(ctx, tx, wallet, now); err != nil {
			return err
		}

		existing, err := s.txRepo.FindTransactionByIDAndUserForUpdate(ctx, tx, idTx, idUsers)
		if err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				return ErrNotFound
			}
			return err
		}

		session, err := s.sessionRepo.FindByIDAndUserForUpdate(ctx, tx, existing.IDDailySessions, idUsers)
		if err != nil {
			return err
		}
		if session.Status != model.SessionStatusOpen {
			return ErrSessionAlreadyClosed
		}

		switch existing.Type {
		case model.TxTypeExpense:
			session.TotalExpense -= existing.Amount
		case model.TxTypeManualSaving:
			session.TotalManualSaving -= existing.Amount
		default:
			return fmt.Errorf("unsupported transaction type %q", existing.Type)
		}

		if err := s.sessionRepo.UpdateTotals(ctx, tx, session.IDDailySessions, session.TotalAllowance, session.TotalExpense, session.TotalManualSaving, now); err != nil {
			return err
		}

		if existing.Type == model.TxTypeManualSaving {
			wallet.SavingsBalance -= existing.Amount
			if err := s.walletRepo.UpdateSavingsBalance(ctx, tx, idUsers, wallet.SavingsBalance, now); err != nil {
				return err
			}
			if _, err := s.walletRepo.InsertSavingsLedger(ctx, tx, &repository.SavingsLedgerRecord{
				IDUsers:             idUsers,
				IDDailySessions:     session.IDDailySessions,
				IDDailyTransactions: nil,
				Source:              model.SavingsSourceEditAdjustment,
				Amount:              -existing.Amount,
				BalanceAfter:        wallet.SavingsBalance,
				Note:                fmt.Sprintf("Hapus nabung manual: %s", noteOrFallback(existing.Note, "Nabung manual")),
				OccurredAt:          now,
				CreatedAt:           now,
			}); err != nil {
				return err
			}
		}

		if err := s.txRepo.DeleteTransaction(ctx, tx, existing.IDDailyTransactions, idUsers); err != nil {
			return err
		}

		resp = &model.DeleteTransactionResponseData{
			DeletedID:      existing.IDDailyTransactions,
			SavingsBalance: wallet.SavingsBalance,
			Session:        toSessionSummaryDTO(session),
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return resp, nil
}

func noteOrFallback(note, fallback string) string {
	if strings.TrimSpace(note) == "" {
		return fallback
	}
	return note
}

// CloseTodayManual delegates manual session closing to CloseService.
func (s *SessionService) CloseTodayManual(ctx context.Context, idUsers uint64, rawTimezone string) (*model.CloseTodayResponseData, error) {
	return s.closeService.CloseTodayManual(ctx, idUsers, rawTimezone)
}

// catchUpOpenSessionsTx delegates catch-up auto-close reconciliation to CloseService inside the active tx.
func (s *SessionService) catchUpOpenSessionsTx(ctx context.Context, tx *sql.Tx, wallet *repository.Wallet, nowUTC time.Time) error {
	_, err := s.closeService.catchUpOpenSessionsTx(ctx, tx, wallet, nowUTC)
	return err
}

func toSessionSummaryDTO(s *repository.DailySession) model.SessionSummaryDTO {
	return model.SessionSummaryDTO{
		IDDailySessions:    s.IDDailySessions,
		SessionDate:        s.SessionDate,
		Status:             s.Status,
		TotalAllowance:     s.TotalAllowance,
		TotalExpense:       s.TotalExpense,
		TotalManualSaving:  s.TotalManualSaving,
		RemainingAllowance: s.RemainingAllowance(),
	}
}
