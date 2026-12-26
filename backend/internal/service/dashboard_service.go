package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sync"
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

	var (
		user    *model.User
		userErr error
		notices []model.AutoClosedNoticeDTO
		cuErr   error
		wg1     sync.WaitGroup
	)
	wg1.Add(2)
	go func() {
		defer wg1.Done()
		user, userErr = s.userRepo.FindByID(ctx, idUsers)
	}()
	go func() {
		defer wg1.Done()
		notices, cuErr = s.closeService.CatchUpOpenSessions(ctx, idUsers, now)
	}()
	wg1.Wait()

	if cuErr != nil {
		return nil, cuErr
	}

	if userErr == nil && user != nil {
		if _, ok := timezone.IsValid(rawTimezone); ok && tzName != user.Timezone {
			_ = s.userRepo.UpdateTimezone(ctx, idUsers, tzName, now)
		} else if !ok {
			loc, tzName = timezone.ResolveWithDefault(user.Timezone, s.defaultTimezone)
		}
	}

	var lastAutoClosed *model.AutoClosedNoticeDTO
	if len(notices) > 0 {
		latest := notices[len(notices)-1]
		lastAutoClosed = &latest
	}

	todayDate := timezone.LocalDate(now, loc)

	var (
		wallet    *repository.Wallet
		walletErr error
		sess      *repository.DailySession
		sessErr   error
		wg2       sync.WaitGroup
	)
	wg2.Add(2)
	go func() {
		defer wg2.Done()
		wallet, walletErr = s.walletRepo.FindByUserID(ctx, nil, idUsers)
	}()
	go func() {
		defer wg2.Done()
		sess, sessErr = s.sessionRepo.FindByUserAndDate(ctx, nil, idUsers, todayDate)
	}()
	wg2.Wait()

	if walletErr != nil {
		if errors.Is(walletErr, repository.ErrNotFound) {
			return nil, ErrWalletNotFound
		}
		return nil, walletErr
	}
	if sessErr != nil && !errors.Is(sessErr, repository.ErrNotFound) {
		return nil, sessErr
	}

	var todaySessionDTO *model.DashboardSessionDTO
	if sess != nil {
		var (
			entries    []model.AllowanceEntryDTO
			entriesErr error
			txs        []model.DailyTransactionDTO
			txsErr     error
			wg3        sync.WaitGroup
		)
		wg3.Add(2)
		go func() {
			defer wg3.Done()
			entries, entriesErr = s.sessionRepo.ListAllowanceEntriesBySession(ctx, nil, sess.IDDailySessions)
		}()
		go func() {
			defer wg3.Done()
			txs, txsErr = s.txRepo.ListTransactionsBySession(ctx, nil, sess.IDDailySessions)
		}()
		wg3.Wait()

		if entriesErr != nil {
			return nil, entriesErr
		}
		if txsErr != nil {
			return nil, txsErr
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

	var (
		entries    []model.AllowanceEntryDTO
		entriesErr error
		txs        []model.DailyTransactionDTO
		txsErr     error
		ledger     []model.HistorySavingsLedgerItem
		ledgerErr  error
		wg         sync.WaitGroup
	)
	wg.Add(3)
	go func() {
		defer wg.Done()
		entries, entriesErr = s.sessionRepo.ListAllowanceEntriesBySession(ctx, nil, sess.IDDailySessions)
	}()
	go func() {
		defer wg.Done()
		txs, txsErr = s.txRepo.ListTransactionsBySession(ctx, nil, sess.IDDailySessions)
	}()
	go func() {
		defer wg.Done()
		ledger, ledgerErr = s.walletRepo.ListSavingsLedgerBySession(ctx, nil, sess.IDDailySessions, idUsers)
	}()
	wg.Wait()

	if entriesErr != nil {
		return nil, entriesErr
	}
	if txsErr != nil {
		return nil, txsErr
	}
	if ledgerErr != nil {
		return nil, ledgerErr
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
