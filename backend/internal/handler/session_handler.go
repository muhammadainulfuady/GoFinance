package handler

import (
	"context"
	"errors"
	"net/http"
	"strconv"

	"github.com/julienschmidt/httprouter"

	"gofinance/internal/middleware"
	"gofinance/internal/model"
	"gofinance/internal/service"
)

// SessionUseCase defines daily session, allowance, transaction, and closing operations used by SessionHandler.
type SessionUseCase interface {
	TakeAllowance(ctx context.Context, idUsers uint64, req model.TakeAllowanceRequest, rawTimezone string) (*model.TakeAllowanceResponseData, error)
	UpdateAllowance(ctx context.Context, idUsers, idEntry uint64, req model.TakeAllowanceRequest) (*model.TakeAllowanceResponseData, error)
	DeleteAllowance(ctx context.Context, idUsers, idEntry uint64) (*model.DeleteAllowanceResponseData, error)
	RecordTransaction(ctx context.Context, idUsers uint64, req model.CreateTransactionRequest, rawTimezone string) (*model.RecordTransactionResponseData, error)
	UpdateTransaction(ctx context.Context, idUsers, idTx uint64, req model.UpdateTransactionRequest) (*model.RecordTransactionResponseData, error)
	DeleteTransaction(ctx context.Context, idUsers, idTx uint64) (*model.DeleteTransactionResponseData, error)
	CloseTodayManual(ctx context.Context, idUsers uint64, rawTimezone string) (*model.CloseTodayResponseData, error)
}

// SessionHandler handles /api/v1/sessions/today/* HTTP requests.
type SessionHandler struct {
	sessionService SessionUseCase
	closeService   CloseUseCase
}

// CloseUseCase handles manual end-of-day closing.
type CloseUseCase interface {
	CloseTodayManual(ctx context.Context, idUsers uint64, rawTimezone string) (*model.CloseTodayResponseData, error)
}

// NewSessionHandler creates a SessionHandler.
func NewSessionHandler(sessionService SessionUseCase) *SessionHandler {
	return &SessionHandler{
		sessionService: sessionService,
		closeService:   sessionService,
	}
}

// CloseToday handles POST /api/v1/sessions/today/close.
func (h *SessionHandler) CloseToday(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	idUsers, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "Token autentikasi tidak valid.", nil)
		return
	}

	data, err := h.closeService.CloseTodayManual(r.Context(), idUsers, r.Header.Get("X-Timezone"))
	if err != nil {
		h.writeSessionMutationError(w, err, "Gagal menutup sesi hari ini.")
		return
	}

	WriteSuccess(w, http.StatusOK, "Sesi hari ini selesai. Sisa jatah dipindahkan ke tabungan.", data)
}

// TakeAllowance handles POST /api/v1/sessions/today/allowance.
func (h *SessionHandler) TakeAllowance(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	idUsers, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "Token autentikasi tidak valid.", nil)
		return
	}

	var req model.TakeAllowanceRequest
	if err := DecodeJSON(r, &req); err != nil {
		WriteError(w, http.StatusBadRequest, "Format JSON tidak valid.", nil)
		return
	}

	if fieldErrors := model.ValidateStruct(req); fieldErrors != nil {
		WriteError(w, http.StatusUnprocessableEntity, "Data pengambilan jatah belum valid.", ErrorData("VALIDATION_ERROR", fieldErrors))
		return
	}

	data, err := h.sessionService.TakeAllowance(r.Context(), idUsers, req, r.Header.Get("X-Timezone"))
	if err != nil {
		var balErr *service.InsufficientMainBalanceError
		if errors.As(err, &balErr) {
			WriteError(w, http.StatusUnprocessableEntity, "Saldo utama tidak mencukupi.", ErrorData("INSUFFICIENT_MAIN_BALANCE", map[string]any{
				"main_balance":     balErr.MainBalance,
				"requested_amount": balErr.RequestedAmount,
			}))
			return
		}
		if errors.Is(err, service.ErrAllowanceAlreadyTaken) {
			WriteError(w, http.StatusConflict, "Jatah hari ini sudah diambil. Gunakan Sesuaikan Jatah untuk mengubah nominal.", nil)
			return
		}
		if errors.Is(err, service.ErrSessionAlreadyClosed) {
			WriteError(w, http.StatusConflict, "Sesi hari ini sudah selesai dan terkunci hingga pergantian hari.", nil)
			return
		}
		if errors.Is(err, service.ErrWalletNotFound) {
			WriteError(w, http.StatusNotFound, "Dompet pengguna tidak ditemukan.", nil)
			return
		}
		WriteError(w, http.StatusInternalServerError, "Gagal mengambil jatah harian.", nil)
		return
	}

	WriteSuccess(w, http.StatusCreated, "Jatah harian berhasil diambil.", data)
}

// RecordTransaction handles POST /api/v1/sessions/today/transactions.
func (h *SessionHandler) RecordTransaction(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	idUsers, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "Token autentikasi tidak valid.", nil)
		return
	}

	var req model.CreateTransactionRequest
	if err := DecodeJSON(r, &req); err != nil {
		WriteError(w, http.StatusBadRequest, "Format JSON tidak valid.", nil)
		return
	}

	if fieldErrors := model.ValidateStruct(req); fieldErrors != nil {
		WriteError(w, http.StatusUnprocessableEntity, "Data transaksi belum valid.", ErrorData("VALIDATION_ERROR", fieldErrors))
		return
	}

	data, err := h.sessionService.RecordTransaction(r.Context(), idUsers, req, r.Header.Get("X-Timezone"))
	if err != nil {
		var allowErr *service.InsufficientAllowanceError
		if errors.As(err, &allowErr) {
			WriteError(w, http.StatusUnprocessableEntity, "Sisa jatah hari ini tidak cukup. Sesuaikan jatah terlebih dahulu.", ErrorData("INSUFFICIENT_ALLOWANCE", map[string]any{
				"remaining_allowance": allowErr.RemainingAllowance,
				"requested_amount":    allowErr.RequestedAmount,
				"shortfall":           allowErr.Shortfall,
			}))
			return
		}
		if errors.Is(err, service.ErrNoActiveSession) {
			WriteError(w, http.StatusConflict, "Ambil jatah harian terlebih dahulu sebelum mencatat transaksi.", nil)
			return
		}
		if errors.Is(err, service.ErrAllowanceAlreadyTaken) {
			WriteError(w, http.StatusConflict, "Jatah hari ini sudah diambil. Gunakan Sesuaikan Jatah untuk mengubah nominal.", nil)
			return
		}
		if errors.Is(err, service.ErrSessionAlreadyClosed) {
			WriteError(w, http.StatusConflict, "Sesi hari ini sudah selesai dan terkunci hingga pergantian hari.", nil)
			return
		}
		if errors.Is(err, service.ErrWalletNotFound) {
			WriteError(w, http.StatusNotFound, "Dompet pengguna tidak ditemukan.", nil)
			return
		}
		WriteError(w, http.StatusInternalServerError, "Gagal mencatat transaksi harian.", nil)
		return
	}

	WriteSuccess(w, http.StatusCreated, "Transaksi berhasil dicatat.", data)
}

// UpdateAllowance handles PUT /api/v1/sessions/today/allowance/:id.
func (h *SessionHandler) UpdateAllowance(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	idUsers, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "Token autentikasi tidak valid.", nil)
		return
	}

	idEntry, ok := parsePositiveUint64(ps.ByName("id"))
	if !ok {
		WriteError(w, http.StatusBadRequest, "Parameter id tidak valid.", nil)
		return
	}

	var req model.TakeAllowanceRequest
	if err := DecodeJSON(r, &req); err != nil {
		WriteError(w, http.StatusBadRequest, "Format JSON tidak valid.", nil)
		return
	}

	if fieldErrors := model.ValidateStruct(req); fieldErrors != nil {
		WriteError(w, http.StatusUnprocessableEntity, "Data pengambilan jatah belum valid.", ErrorData("VALIDATION_ERROR", fieldErrors))
		return
	}

	data, err := h.sessionService.UpdateAllowance(r.Context(), idUsers, idEntry, req)
	if err != nil {
		h.writeSessionMutationError(w, err, "Gagal memperbarui pengambilan jatah.")
		return
	}

	WriteSuccess(w, http.StatusOK, "Pengambilan jatah berhasil diperbarui.", data)
}

// DeleteAllowance handles DELETE /api/v1/sessions/today/allowance/:id.
func (h *SessionHandler) DeleteAllowance(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	idUsers, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "Token autentikasi tidak valid.", nil)
		return
	}

	idEntry, ok := parsePositiveUint64(ps.ByName("id"))
	if !ok {
		WriteError(w, http.StatusBadRequest, "Parameter id tidak valid.", nil)
		return
	}

	data, err := h.sessionService.DeleteAllowance(r.Context(), idUsers, idEntry)
	if err != nil {
		h.writeSessionMutationError(w, err, "Gagal menghapus pengambilan jatah.")
		return
	}

	WriteSuccess(w, http.StatusOK, "Pengambilan jatah berhasil dihapus.", data)
}

// UpdateTransaction handles PUT /api/v1/sessions/today/transactions/:id.
func (h *SessionHandler) UpdateTransaction(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	idUsers, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "Token autentikasi tidak valid.", nil)
		return
	}

	idTx, ok := parsePositiveUint64(ps.ByName("id"))
	if !ok {
		WriteError(w, http.StatusBadRequest, "Parameter id tidak valid.", nil)
		return
	}

	var req model.UpdateTransactionRequest
	if err := DecodeJSON(r, &req); err != nil {
		WriteError(w, http.StatusBadRequest, "Format JSON tidak valid.", nil)
		return
	}

	if fieldErrors := model.ValidateStruct(req); fieldErrors != nil {
		WriteError(w, http.StatusUnprocessableEntity, "Data transaksi belum valid.", ErrorData("VALIDATION_ERROR", fieldErrors))
		return
	}

	data, err := h.sessionService.UpdateTransaction(r.Context(), idUsers, idTx, req)
	if err != nil {
		h.writeSessionMutationError(w, err, "Gagal memperbarui transaksi.")
		return
	}

	WriteSuccess(w, http.StatusOK, "Transaksi berhasil diperbarui.", data)
}

// DeleteTransaction handles DELETE /api/v1/sessions/today/transactions/:id.
func (h *SessionHandler) DeleteTransaction(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	idUsers, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "Token autentikasi tidak valid.", nil)
		return
	}

	idTx, ok := parsePositiveUint64(ps.ByName("id"))
	if !ok {
		WriteError(w, http.StatusBadRequest, "Parameter id tidak valid.", nil)
		return
	}

	data, err := h.sessionService.DeleteTransaction(r.Context(), idUsers, idTx)
	if err != nil {
		h.writeSessionMutationError(w, err, "Gagal menghapus transaksi.")
		return
	}

	WriteSuccess(w, http.StatusOK, "Transaksi berhasil dihapus.", data)
}

func (h *SessionHandler) writeSessionMutationError(w http.ResponseWriter, err error, fallbackMsg string) {
	var allowErr *service.InsufficientAllowanceError
	if errors.As(err, &allowErr) {
		WriteError(w, http.StatusUnprocessableEntity, "Sisa jatah hari ini tidak cukup. Sesuaikan jatah terlebih dahulu.", ErrorData("INSUFFICIENT_ALLOWANCE", map[string]any{
			"remaining_allowance": allowErr.RemainingAllowance,
			"requested_amount":    allowErr.RequestedAmount,
			"shortfall":           allowErr.Shortfall,
		}))
		return
	}

	var belowSpentErr *service.AllowanceBelowSpentError
	if errors.As(err, &belowSpentErr) {
		WriteError(w, http.StatusUnprocessableEntity, "Total jatah tidak boleh lebih kecil dari transaksi yang sudah tercatat.", ErrorData("ALLOWANCE_BELOW_SPENT", map[string]any{
			"total_allowance":           belowSpentErr.TotalAllowance,
			"total_spent":               belowSpentErr.TotalSpent,
			"requested_total_allowance": belowSpentErr.RequestedTotalAllowance,
		}))
		return
	}

	var balErr *service.InsufficientMainBalanceError
	if errors.As(err, &balErr) {
		WriteError(w, http.StatusUnprocessableEntity, "Saldo utama tidak mencukupi.", ErrorData("INSUFFICIENT_MAIN_BALANCE", map[string]any{
			"main_balance":     balErr.MainBalance,
			"requested_amount": balErr.RequestedAmount,
		}))
		return
	}

	switch {
	case errors.Is(err, service.ErrNotFound), errors.Is(err, service.ErrWalletNotFound):
		WriteError(w, http.StatusNotFound, "Data tidak ditemukan.", nil)
	case errors.Is(err, service.ErrNoActiveSession):
		WriteError(w, http.StatusConflict, "Ambil jatah harian terlebih dahulu sebelum mencatat transaksi.", nil)
	case errors.Is(err, service.ErrSessionAlreadyClosed):
		WriteError(w, http.StatusConflict, "Sesi hari ini sudah selesai dan terkunci hingga pergantian hari.", nil)
	default:
		WriteError(w, http.StatusInternalServerError, fallbackMsg, nil)
	}
}

func parsePositiveUint64(raw string) (uint64, bool) {
	v, err := strconv.ParseUint(raw, 10, 64)
	if err != nil || v == 0 {
		return 0, false
	}
	return v, true
}
