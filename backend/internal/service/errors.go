package service

import (
	"errors"
	"fmt"
)

var (
	ErrEmailAlreadyExists      = errors.New("email already exists")
	ErrInvalidCredentials      = errors.New("invalid email or password")
	ErrInvalidCurrentPassword  = errors.New("current password is incorrect")
	ErrInvalidFileType         = errors.New("unsupported file type")
	ErrFileTooLarge            = errors.New("file size exceeds maximum limit")
	ErrUnauthorized            = errors.New("unauthorized")
	ErrWalletNotFound          = errors.New("wallet not found")
	ErrNotFound                = errors.New("record not found")
	ErrInsufficientMainBalance = errors.New("insufficient main balance")
	ErrInsufficientAllowance   = errors.New("insufficient remaining allowance")
	ErrAllowanceBelowSpent     = errors.New("allowance cannot be less than recorded spent amount")
	ErrNoActiveSession         = errors.New("no active session")
	ErrAllowanceAlreadyTaken   = errors.New("allowance already taken for today")
	ErrSessionAlreadyClosed    = errors.New("session already closed")
)

// InsufficientMainBalanceError provides balance details when main_balance cannot cover a deduction or allowance.
type InsufficientMainBalanceError struct {
	MainBalance     int64
	RequestedAmount int64
}

func (e *InsufficientMainBalanceError) Error() string {
	return fmt.Sprintf("insufficient main balance: available=%d requested=%d", e.MainBalance, e.RequestedAmount)
}

func (e *InsufficientMainBalanceError) Unwrap() error {
	return ErrInsufficientMainBalance
}

// InsufficientAllowanceError provides remaining allowance and shortfall details for UI shortcut prompts.
type InsufficientAllowanceError struct {
	RemainingAllowance int64
	RequestedAmount    int64
	Shortfall          int64
}

func (e *InsufficientAllowanceError) Error() string {
	return fmt.Sprintf("insufficient allowance: remaining=%d requested=%d shortfall=%d", e.RemainingAllowance, e.RequestedAmount, e.Shortfall)
}

func (e *InsufficientAllowanceError) Unwrap() error {
	return ErrInsufficientAllowance
}

// AllowanceBelowSpentError occurs when reducing or deleting an allowance would make remaining_allowance negative.
type AllowanceBelowSpentError struct {
	TotalAllowance          int64
	TotalSpent              int64
	RequestedTotalAllowance int64
}

func (e *AllowanceBelowSpentError) Error() string {
	return fmt.Sprintf("allowance below spent: requested_total=%d spent=%d", e.RequestedTotalAllowance, e.TotalSpent)
}

func (e *AllowanceBelowSpentError) Unwrap() error {
	return ErrAllowanceBelowSpent
}
