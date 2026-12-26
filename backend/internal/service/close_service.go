package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"gofinance/internal/database"
	"gofinance/internal/model"
	"gofinance/internal/repository"
	"gofinance/internal/timezone"
)

// CloseService handles manual end-of-day closing and 2-layer 00:00 auto-close reconciliation.
type CloseService struct {
	db              *sql.DB
	walletRepo      *repository.WalletRepository
	sessionRepo     *repository.SessionRepository
	defaultTimezone string
	now             func() time.Time
}

// NewCloseService constructs a CloseService.
func NewCloseService(
	db *sql.DB,
	walletRepo *repository.WalletRepository,
	sessionRepo *repository.SessionRepository,
	defaultTimezone string,
) *CloseService {
	_, resolvedTZ := timezone.Resolve(defaultTimezone)
	return &CloseService{
		db:              db,
		walletRepo:      walletRepo,
		sessionRepo:     sessionRepo,
		defaultTimezone: resolvedTZ,
		now:             time.Now,
	}
}

// CloseTodayManual closes today's OPEN session manually, sweeps remaining allowance to savings, and locks the date.
func (s *CloseService) CloseTodayManual(ctx context.Context, idUsers uint64, rawTimezone string) (*model.CloseTodayResponseData, error) {
	loc, _ := timezone.ResolveWithDefault(rawTimezone, s.defaultTimezone)
	now := s.now().UTC()
	todayDate := timezone.LocalDate(now, loc)

	var resp *model.CloseTodayResponseData
	err := database.WithTx(ctx, s.db, func(tx *sql.Tx) error {
		wallet, err := s.walletRepo.FindByUserIDForUpdate(ctx, tx, idUsers)
		if err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				return ErrWalletNotFound
			}
			return err
		}

		if _, err := s.catchUpOpenSessionsTx(ctx, tx, wallet, now); err != nil {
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

		swept, err := s.sweepAndCloseSessionTx(
			ctx,
			tx,
			wallet,
			session,
			model.SessionStatusClosedManual,
			now,
			now,
			"Sisa jatah otomatis (Selesai manual)",
		)
		if err != nil {
			return err
		}

		resp = &model.CloseTodayResponseData{
			SavingsBalance: wallet.SavingsBalance,
			Session: model.ClosedSessionDetailDTO{
				IDDailySessions:    session.IDDailySessions,
				SessionDate:        session.SessionDate,
				Timezone:           session.Timezone,
				Status:             model.SessionStatusClosedManual,
				TotalAllowance:     session.TotalAllowance,
				TotalExpense:       session.TotalExpense,
				TotalManualSaving:  session.TotalManualSaving,
				RemainingAllowance: 0,
				SweptToSavings:     swept,
				ClosedAt:           now,
			},
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	return resp, nil
}

// CatchUpOpenSessions closes all overdue OPEN sessions for idUsers as of nowUTC (Layer 1 catch-up).
func (s *CloseService) CatchUpOpenSessions(ctx context.Context, idUsers uint64, nowUTC time.Time) ([]model.AutoClosedNoticeDTO, error) {
	if nowUTC.IsZero() {
		nowUTC = s.now().UTC()
	}

	// Fast path: check lock-free if any OPEN session has actually passed 00:00 before opening a write transaction.
	openSessions, err := s.sessionRepo.ListOpenSessionsByUser(ctx, idUsers)
	if err != nil {
		return nil, err
	}
	hasOverdue := false
	for _, sess := range openSessions {
		sessLoc, _ := timezone.ResolveWithDefault(sess.Timezone, s.defaultTimezone)
		midnightUTC, err := timezone.NextMidnightUTC(sess.SessionDate, sessLoc)
		if err != nil {
			return nil, fmt.Errorf("compute midnight for session %d: %w", sess.IDDailySessions, err)
		}
		if !nowUTC.Before(midnightUTC) {
			hasOverdue = true
			break
		}
	}
	if !hasOverdue {
		return []model.AutoClosedNoticeDTO{}, nil
	}

	var notices []model.AutoClosedNoticeDTO
	err = database.WithTx(ctx, s.db, func(tx *sql.Tx) error {
		wallet, err := s.walletRepo.FindByUserIDForUpdate(ctx, tx, idUsers)
		if err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				return ErrWalletNotFound
			}
			return err
		}

		closed, err := s.catchUpOpenSessionsTx(ctx, tx, wallet, nowUTC)
		if err != nil {
			return err
		}
		notices = closed
		return nil
	})
	if err != nil {
		return nil, err
	}
	return notices, nil
}

// SweepAllOverdueSessions scans all users with OPEN sessions and closes those past 00:00 (Layer 2 background ticker).
func (s *CloseService) SweepAllOverdueSessions(ctx context.Context, nowUTC time.Time) (int, error) {
	if nowUTC.IsZero() {
		nowUTC = s.now().UTC()
	}

	userIDs, err := s.sessionRepo.ListDistinctUsersWithOpenSessions(ctx)
	if err != nil {
		return 0, err
	}

	totalClosed := 0
	for _, idUsers := range userIDs {
		if ctx.Err() != nil {
			return totalClosed, ctx.Err()
		}
		notices, err := s.CatchUpOpenSessions(ctx, idUsers, nowUTC)
		if err != nil {
			return totalClosed, fmt.Errorf("sweep user %d: %w", idUsers, err)
		}
		totalClosed += len(notices)
	}

	return totalClosed, nil
}

func (s *CloseService) catchUpOpenSessionsTx(ctx context.Context, tx *sql.Tx, wallet *repository.Wallet, nowUTC time.Time) ([]model.AutoClosedNoticeDTO, error) {
	openSessions, err := s.sessionRepo.ListOpenSessionsByUserForUpdate(ctx, tx, wallet.IDUsers)
	if err != nil {
		return nil, err
	}

	notices := make([]model.AutoClosedNoticeDTO, 0)
	for _, sess := range openSessions {
		sessLoc, _ := timezone.ResolveWithDefault(sess.Timezone, s.defaultTimezone)
		midnightUTC, err := timezone.NextMidnightUTC(sess.SessionDate, sessLoc)
		if err != nil {
			return nil, fmt.Errorf("compute midnight for session %d: %w", sess.IDDailySessions, err)
		}

		if nowUTC.Before(midnightUTC) {
			continue
		}

		swept, err := s.sweepAndCloseSessionTx(
			ctx,
			tx,
			wallet,
			sess,
			model.SessionStatusClosedAuto,
			midnightUTC,
			nowUTC,
			fmt.Sprintf("Sisa jatah otomatis (Auto 00:00 %s)", sess.SessionDate),
		)
		if err != nil {
			return nil, err
		}

		notices = append(notices, model.AutoClosedNoticeDTO{
			SessionDate:    sess.SessionDate,
			SweptToSavings: swept,
			ClosedAt:       midnightUTC,
		})
	}

	return notices, nil
}

func (s *CloseService) sweepAndCloseSessionTx(
	ctx context.Context,
	tx *sql.Tx,
	wallet *repository.Wallet,
	sess *repository.DailySession,
	closeStatus string,
	closedAtUTC time.Time,
	nowUTC time.Time,
	ledgerNote string,
) (int64, error) {
	remaining := sess.RemainingAllowance()
	if remaining < 0 {
		remaining = 0
	}

	if remaining > 0 {
		wallet.SavingsBalance += remaining
		if err := s.walletRepo.UpdateSavingsBalance(ctx, tx, wallet.IDUsers, wallet.SavingsBalance, nowUTC); err != nil {
			return 0, err
		}
		if _, err := s.walletRepo.InsertSavingsLedger(ctx, tx, &repository.SavingsLedgerRecord{
			IDUsers:         wallet.IDUsers,
			IDDailySessions: sess.IDDailySessions,
			Source:          model.SavingsSourceAutoSweep,
			Amount:          remaining,
			BalanceAfter:    wallet.SavingsBalance,
			Note:            ledgerNote,
			OccurredAt:      closedAtUTC,
			CreatedAt:       nowUTC,
		}); err != nil {
			return 0, err
		}
	}

	if err := s.sessionRepo.MarkClosed(ctx, tx, sess.IDDailySessions, closeStatus, remaining, closedAtUTC, nowUTC); err != nil {
		return 0, err
	}

	return remaining, nil
}
