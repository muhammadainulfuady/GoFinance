package model

import "time"

const (
	MutationTypeTopup           = "TOPUP"
	MutationTypeDeduct          = "DEDUCT"
	MutationTypeAllowanceOut    = "ALLOWANCE_OUT"
	MutationTypeAllowanceRefund = "ALLOWANCE_REFUND"

	SavingsSourceManual         = "MANUAL_SAVING"
	SavingsSourceAutoSweep      = "AUTO_SWEEP"
	SavingsSourceEditAdjustment = "SAVING_EDIT_ADJUSTMENT"
)

// AdjustWalletRequest holds payload for POST /api/v1/wallet/adjust.
type AdjustWalletRequest struct {
	Type   string `json:"type" validate:"required,oneof=TOPUP DEDUCT"`
	Amount int64  `json:"amount" validate:"required,gt=0,lte=1000000000000"`
	Note   string `json:"note" validate:"max=255"`
}

// AdjustMutationDTO represents the mutation object returned right after adjusting main balance.
type AdjustMutationDTO struct {
	IDWalletMutations uint64    `json:"id_wallet_mutations"`
	Type              string    `json:"type"`
	Amount            int64     `json:"amount"`
	BalanceAfter      int64     `json:"balance_after"`
	Note              string    `json:"note"`
	OccurredAt        time.Time `json:"occurred_at"`
}

// AdjustWalletResponseData is returned by POST /api/v1/wallet/adjust.
type AdjustWalletResponseData struct {
	MainBalance int64             `json:"main_balance"`
	Mutation    AdjustMutationDTO `json:"mutation"`
}

// WalletMutationItem represents one row in GET /api/v1/wallet/mutations.
type WalletMutationItem struct {
	IDWalletMutations uint64    `json:"id_wallet_mutations"`
	IDDailySessions   *uint64   `json:"id_daily_sessions"`
	Type              string    `json:"type"`
	Amount            int64     `json:"amount"`
	BalanceAfter      int64     `json:"balance_after"`
	Note              string    `json:"note"`
	OccurredAt        time.Time `json:"occurred_at"`
}

// WalletMutationsResponseData is returned by GET /api/v1/wallet/mutations.
type WalletMutationsResponseData struct {
	MainBalance int64                `json:"main_balance"`
	Items       []WalletMutationItem `json:"items"`
}

// SavingsLedgerItem represents one row in GET /api/v1/savings/ledger.
type SavingsLedgerItem struct {
	IDSavingsLedger     uint64    `json:"id_savings_ledger"`
	IDDailySessions     uint64    `json:"id_daily_sessions"`
	IDDailyTransactions *uint64   `json:"id_daily_transactions"`
	Source              string    `json:"source"`
	Amount              int64     `json:"amount"`
	BalanceAfter        int64     `json:"balance_after"`
	Note                string    `json:"note"`
	OccurredAt          time.Time `json:"occurred_at"`
}

// SavingsLedgerResponseData is returned by GET /api/v1/savings/ledger.
type SavingsLedgerResponseData struct {
	SavingsBalance int64               `json:"savings_balance"`
	Items          []SavingsLedgerItem `json:"items"`
}
