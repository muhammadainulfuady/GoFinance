package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"gofinance/internal/model"
	"gofinance/internal/repository"
	"gofinance/internal/timezone"
)

// DashboardService provides read views for the home dashboard and daily history/detail pages.
type DashboardService struct {
	db              *sql.DB
	userRepo        *repository.UserRepository
	walletRepo      *repository.WalletRepository
	sessionRepo     *repository.SessionRepository
	txRepo          *repository.TransactionRepository
	closeService    *CloseService
	defaultTimezone string
	now             func() time.Time
}

// NewDashboardService constructs a DashboardService.
func NewDashboardService(
	db *sql.DB,
	userRepo *repository.UserRepository,
	walletRepo *repository.WalletRepository,
	sessionRepo *repository.SessionRepository,
	txRepo *repository.TransactionRepository,
	closeService *CloseService,
	defaultTimezone string,
) *DashboardService {
	_, resolvedTZ := timezone.Resolve(defaultTimezone)
	return &DashboardService{
		db:              db,
		userRepo:        userRepo,
		walletRepo:      walletRepo,
		sessionRepo:     sessionRepo,
		txRepo:          txRepo,
		closeService:    closeService,
		defaultTimezone: resolvedTZ,
		now:             time.Now,
	}
}

// GetDashboard runs catch-up auto-close reconciliation, then returns wallet balances and today's session.
func (s *DashboardService) GetDashboard(ctx context.Context, idUsers uint64, rawTimezone string) (*model.DashboardResponseData, error) {
	now := s.now().UTC()
	loc, tzName := timezone.ResolveWithDefault(rawTimezone, s.defaultTimezone)

	if user, err := s.userRepo.FindByID(ctx, idUsers); err == nil {
		if _, ok := timezone.IsValid(rawTimezone); ok && tzName != user.Timezone {
			_ = s.userRepo.UpdateTimezone(ctx, idUsers, tzName, now)
		} else if !ok {
			loc, tzName = timezone.ResolveWithDefault(user.Timezone, s.defaultTimezone)
		}
	}

	notices, err := s.closeService.CatchUpOpenSessions(ctx, idUsers, now)
	if err != nil {
		return nil, err
	}

	var lastAutoClosed *model.AutoClosedNoticeDTO
	if len(notices) > 0 {
		latest := notices[len(notices)-1]
		lastAutoClosed = &latest
	}

	wallet, err := s.walletRepo.FindByUserID(ctx, nil, idUsers)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrWalletNotFound
		}
		return nil, err
	}

	todayDate := timezone.LocalDate(now, loc)
	var todaySessionDTO *model.DashboardSessionDTO

	sess, err := s.sessionRepo.FindByUserAndDate(ctx, nil, idUsers, todayDate)
	if err != nil && !errors.Is(err, repository.ErrNotFound) {
		return nil, err
	}
	if sess != nil {
		entries, err := s.sessionRepo.ListAllowanceEntriesBySession(ctx, nil, sess.IDDailySessions)
		if err != nil {
			return nil, err
		}
		txs, err := s.txRepo.ListTransactionsBySession(ctx, nil, sess.IDDailySessions)
		if err != nil {
			return nil, err
		}
		todaySessionDTO = &model.DashboardSessionDTO{
			IDDailySessions:    sess.IDDailySessions,
			SessionDate:        sess.SessionDate,
			Timezone:           sess.Timezone,
			Status:             sess.Status,
			TotalAllowance:     sess.TotalAllowance,
			TotalExpense:       sess.TotalExpense,
			TotalManualSaving:  sess.TotalManualSaving,
			RemainingAllowance: sess.RemainingAllowance(),
			SweptToSavings:     sess.SweptToSavings,
			ClosedAt:           sess.ClosedAt,
			AllowanceEntries:   entries,
			Transactions:       txs,
		}
	}

	return &model.DashboardResponseData{
		ActiveTimezone: tzName,
		TodayDate:      todayDate,
		ServerTimeUTC:  now,
		Wallet: model.WalletBalanceDTO{
			MainBalance:    wallet.MainBalance,
			SavingsBalance: wallet.SavingsBalance,
		},
		LastAutoClosed: lastAutoClosed,
		TodaySession:   todaySessionDTO,
	}, nil
}

// GetHistory returns compact daily session summaries ordered newest date first.
func (s *DashboardService) GetHistory(ctx context.Context, idUsers uint64) (*model.HistoryListResponseData, error) {
	if _, err := s.closeService.CatchUpOpenSessions(ctx, idUsers, s.now().UTC()); err != nil {
		return nil, err
	}

	sessions, err := s.sessionRepo.ListByUser(ctx, idUsers)
	if err != nil {
		return nil, err
	}

	items := make([]model.HistorySummaryItem, 0, len(sessions))
	for _, sess := range sessions {
		items = append(items, model.HistorySummaryItem{
			IDDailySessions:   sess.IDDailySessions,
			SessionDate:       sess.SessionDate,
			Timezone:          sess.Timezone,
			Status:            sess.Status,
			TotalAllowance:    sess.TotalAllowance,
			TotalExpense:      sess.TotalExpense,
			TotalManualSaving: sess.TotalManualSaving,
			SweptToSavings:    sess.SweptToSavings,
			TotalSavedToday:   sess.TotalManualSaving + sess.SweptToSavings,
			ClosedAt:          sess.ClosedAt,
		})
	}

	return &model.HistoryListResponseData{Items: items}, nil
}

// GetHistoryDetail returns full allowance entries, transactions, and savings ledger for a single YYYY-MM-DD date.
func (s *DashboardService) GetHistoryDetail(ctx context.Context, idUsers uint64, sessionDate string) (*model.HistoryDetailResponseData, error) {
	if _, err := s.closeService.CatchUpOpenSessions(ctx, idUsers, s.now().UTC()); err != nil {
		return nil, err
	}

	sess, err := s.sessionRepo.FindByUserAndDate(ctx, nil, idUsers, sessionDate)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("find history session %s: %w", sessionDate, err)
	}

	entries, err := s.sessionRepo.ListAllowanceEntriesBySession(ctx, nil, sess.IDDailySessions)
	if err != nil {
		return nil, err
	}
	txs, err := s.txRepo.ListTransactionsBySession(ctx, nil, sess.IDDailySessions)
	if err != nil {
		return nil, err
	}
	ledger, err := s.walletRepo.ListSavingsLedgerBySession(ctx, nil, sess.IDDailySessions, idUsers)
	if err != nil {
		return nil, err
	}

	return &model.HistoryDetailResponseData{
		Session: model.HistorySessionDetailDTO{
			IDDailySessions:    sess.IDDailySessions,
			SessionDate:        sess.SessionDate,
			Timezone:           sess.Timezone,
			Status:             sess.Status,
			TotalAllowance:     sess.TotalAllowance,
			TotalExpense:       sess.TotalExpense,
			TotalManualSaving:  sess.TotalManualSaving,
			RemainingAllowance: sess.RemainingAllowance(),
			SweptToSavings:     sess.SweptToSavings,
			TotalSavedToday:    sess.TotalManualSaving + sess.SweptToSavings,
			ClosedAt:           sess.ClosedAt,
		},
		AllowanceEntries: entries,
		Transactions:     txs,
		SavingsLedger:    ledger,
	}, nil
}
