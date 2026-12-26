package model

import "time"

const (
	SessionStatusOpen         = "OPEN"
	SessionStatusClosedManual = "CLOSED_MANUAL"
	SessionStatusClosedAuto   = "CLOSED_AUTO"

	TxTypeExpense      = "EXPENSE"
	TxTypeManualSaving = "MANUAL_SAVING"
)

// TakeAllowanceRequest holds payload for POST /api/v1/sessions/today/allowance and PUT /api/v1/sessions/today/allowance/:id.
type TakeAllowanceRequest struct {
	Amount int64  `json:"amount" validate:"required,gt=0,lte=1000000000000"`
	Note   string `json:"note" validate:"max=255"`
}

// AllowanceEntryDTO represents one allowance entry returned in JSON responses.
type AllowanceEntryDTO struct {
	IDAllowanceEntries uint64    `json:"id_allowance_entries"`
	Amount             int64     `json:"amount"`
	Note               string    `json:"note"`
	OccurredAt         time.Time `json:"occurred_at"`
}

// SessionSummaryDTO represents daily session totals and status.
type SessionSummaryDTO struct {
	IDDailySessions   uint64 `json:"id_daily_sessions"`
	SessionDate       string `json:"session_date"`
	Status            string `json:"status"`
	TotalAllowance    int64  `json:"total_allowance"`
	TotalExpense      int64  `json:"total_expense"`
	TotalManualSaving int64  `json:"total_manual_saving"`
	RemainingAllowance int64 `json:"remaining_allowance"`
}

// TakeAllowanceResponseData is returned by POST and PUT /api/v1/sessions/today/allowance.
type TakeAllowanceResponseData struct {
	MainBalance int64             `json:"main_balance"`
	Entry       AllowanceEntryDTO `json:"entry"`
	Session     SessionSummaryDTO `json:"session"`
}

// CreateTransactionRequest holds payload for POST /api/v1/sessions/today/transactions.
type CreateTransactionRequest struct {
	Type   string `json:"type" validate:"required,oneof=EXPENSE MANUAL_SAVING"`
	Amount int64  `json:"amount" validate:"required,gt=0,lte=1000000000000"`
	Note   string `json:"note" validate:"max=255"`
}

// DailyTransactionDTO represents one transaction entry returned in JSON responses.
type DailyTransactionDTO struct {
	IDDailyTransactions uint64    `json:"id_daily_transactions"`
	Type                string    `json:"type"`
	Amount              int64     `json:"amount"`
	Note                string    `json:"note"`
	OccurredAt          time.Time `json:"occurred_at"`
}

// RecordTransactionResponseData is returned by POST and PUT /api/v1/sessions/today/transactions.
type RecordTransactionResponseData struct {
	SavingsBalance int64               `json:"savings_balance"`
	Transaction    DailyTransactionDTO `json:"transaction"`
	Session        SessionSummaryDTO   `json:"session"`
}

// UpdateTransactionRequest holds payload for PUT /api/v1/sessions/today/transactions/:id.
type UpdateTransactionRequest struct {
	Amount int64  `json:"amount" validate:"required,gt=0,lte=1000000000000"`
	Note   string `json:"note" validate:"max=255"`
}

// DeleteAllowanceResponseData is returned by DELETE /api/v1/sessions/today/allowance/:id.
type DeleteAllowanceResponseData struct {
	DeletedID   uint64            `json:"deleted_id"`
	MainBalance int64             `json:"main_balance"`
	Session     SessionSummaryDTO `json:"session"`
}

// DeleteTransactionResponseData is returned by DELETE /api/v1/sessions/today/transactions/:id.
type DeleteTransactionResponseData struct {
	DeletedID      uint64            `json:"deleted_id"`
	SavingsBalance int64             `json:"savings_balance"`
	Session        SessionSummaryDTO `json:"session"`
}

// ClosedSessionDetailDTO represents a closed daily session returned by POST /api/v1/sessions/today/close.
type ClosedSessionDetailDTO struct {
	IDDailySessions    uint64    `json:"id_daily_sessions"`
	SessionDate        string    `json:"session_date"`
	Timezone           string    `json:"timezone"`
	Status             string    `json:"status"`
	TotalAllowance     int64     `json:"total_allowance"`
	TotalExpense       int64     `json:"total_expense"`
	TotalManualSaving  int64     `json:"total_manual_saving"`
	RemainingAllowance int64     `json:"remaining_allowance"`
	SweptToSavings     int64     `json:"swept_to_savings"`
	ClosedAt           time.Time `json:"closed_at"`
}

// CloseTodayResponseData is returned by POST /api/v1/sessions/today/close.
type CloseTodayResponseData struct {
	SavingsBalance int64                  `json:"savings_balance"`
	Session        ClosedSessionDetailDTO `json:"session"`
}

// AutoClosedNoticeDTO summarizes a past session auto-closed during catch-up reconciliation.
type AutoClosedNoticeDTO struct {
	SessionDate    string    `json:"session_date"`
	SweptToSavings int64     `json:"swept_to_savings"`
	ClosedAt       time.Time `json:"closed_at"`
}

// WalletBalanceDTO represents wallet balances shown on the dashboard.
type WalletBalanceDTO struct {
	MainBalance    int64 `json:"main_balance"`
	SavingsBalance int64 `json:"savings_balance"`
}

// DashboardSessionDTO represents today_session inside GET /api/v1/dashboard.
type DashboardSessionDTO struct {
	IDDailySessions    uint64                `json:"id_daily_sessions"`
	SessionDate        string                `json:"session_date"`
	Timezone           string                `json:"timezone"`
	Status             string                `json:"status"`
	TotalAllowance     int64                 `json:"total_allowance"`
	TotalExpense       int64                 `json:"total_expense"`
	TotalManualSaving  int64                 `json:"total_manual_saving"`
	RemainingAllowance int64                 `json:"remaining_allowance"`
	SweptToSavings     int64                 `json:"swept_to_savings"`
	ClosedAt           *time.Time            `json:"closed_at"`
	AllowanceEntries   []AllowanceEntryDTO   `json:"allowance_entries"`
	Transactions       []DailyTransactionDTO `json:"transactions"`
}

// DashboardResponseData is returned by GET /api/v1/dashboard.
type DashboardResponseData struct {
	ActiveTimezone string               `json:"active_timezone"`
	TodayDate      string               `json:"today_date"`
	ServerTimeUTC  time.Time            `json:"server_time_utc"`
	Wallet         WalletBalanceDTO     `json:"wallet"`
	LastAutoClosed *AutoClosedNoticeDTO `json:"last_auto_closed"`
	TodaySession   *DashboardSessionDTO `json:"today_session"`
}

// HistorySummaryItem represents one day summary row in GET /api/v1/history.
type HistorySummaryItem struct {
	IDDailySessions   uint64     `json:"id_daily_sessions"`
	SessionDate       string     `json:"session_date"`
	Timezone          string     `json:"timezone"`
	Status            string     `json:"status"`
	TotalAllowance    int64      `json:"total_allowance"`
	TotalExpense      int64      `json:"total_expense"`
	TotalManualSaving int64      `json:"total_manual_saving"`
	SweptToSavings    int64      `json:"swept_to_savings"`
	TotalSavedToday   int64      `json:"total_saved_today"`
	ClosedAt          *time.Time `json:"closed_at"`
}

// HistoryListResponseData is returned by GET /api/v1/history.
type HistoryListResponseData struct {
	Items []HistorySummaryItem `json:"items"`
}

// HistorySessionDetailDTO represents the session summary inside GET /api/v1/history/:date.
type HistorySessionDetailDTO struct {
	IDDailySessions    uint64     `json:"id_daily_sessions"`
	SessionDate        string     `json:"session_date"`
	Timezone           string     `json:"timezone"`
	Status             string     `json:"status"`
	TotalAllowance     int64      `json:"total_allowance"`
	TotalExpense       int64      `json:"total_expense"`
	TotalManualSaving  int64      `json:"total_manual_saving"`
	RemainingAllowance int64      `json:"remaining_allowance"`
	SweptToSavings     int64      `json:"swept_to_savings"`
	TotalSavedToday    int64      `json:"total_saved_today"`
	ClosedAt           *time.Time `json:"closed_at"`
}

// HistorySavingsLedgerItem represents a savings ledger entry inside GET /api/v1/history/:date.
type HistorySavingsLedgerItem struct {
	IDSavingsLedger uint64    `json:"id_savings_ledger"`
	Source          string    `json:"source"`
	Amount          int64     `json:"amount"`
	BalanceAfter    int64     `json:"balance_after"`
	Note            string    `json:"note"`
	OccurredAt      time.Time `json:"occurred_at"`
}

// HistoryDetailResponseData is returned by GET /api/v1/history/:date.
type HistoryDetailResponseData struct {
	Session          HistorySessionDetailDTO    `json:"session"`
	AllowanceEntries []AllowanceEntryDTO        `json:"allowance_entries"`
	Transactions     []DailyTransactionDTO      `json:"transactions"`
	SavingsLedger    []HistorySavingsLedgerItem `json:"savings_ledger"`
}
