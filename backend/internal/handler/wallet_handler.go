package handler

import (
	"context"
	"errors"
	"net/http"

	"github.com/julienschmidt/httprouter"

	"gofinance/internal/middleware"
	"gofinance/internal/model"
	"gofinance/internal/service"
)

// WalletUseCase defines wallet & savings ledger operations used by WalletHandler.
type WalletUseCase interface {
	AdjustMainBalance(ctx context.Context, idUsers uint64, req model.AdjustWalletRequest) (*model.AdjustWalletResponseData, error)
	GetMutations(ctx context.Context, idUsers uint64) (*model.WalletMutationsResponseData, error)
	GetSavingsLedger(ctx context.Context, idUsers uint64) (*model.SavingsLedgerResponseData, error)
}

// WalletHandler handles /api/v1/wallet/* and /api/v1/savings/* HTTP requests.
type WalletHandler struct {
	walletService WalletUseCase
}

// NewWalletHandler creates a WalletHandler.
func NewWalletHandler(walletService WalletUseCase) *WalletHandler {
	return &WalletHandler{walletService: walletService}
}

// Adjust handles POST /api/v1/wallet/adjust.
func (h *WalletHandler) Adjust(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	idUsers, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "Token autentikasi tidak valid.", nil)
		return
	}

	var req model.AdjustWalletRequest
	if err := DecodeJSON(r, &req); err != nil {
		WriteError(w, http.StatusBadRequest, "Format JSON tidak valid.", nil)
		return
	}

	if fieldErrors := model.ValidateStruct(req); fieldErrors != nil {
		WriteError(w, http.StatusUnprocessableEntity, "Data penyesuaian saldo belum valid.", ErrorData("VALIDATION_ERROR", fieldErrors))
		return
	}

	data, err := h.walletService.AdjustMainBalance(r.Context(), idUsers, req)
	if err != nil {
		var balErr *service.InsufficientMainBalanceError
		if errors.As(err, &balErr) {
			WriteError(w, http.StatusUnprocessableEntity, "Saldo utama tidak mencukupi.", ErrorData("INSUFFICIENT_MAIN_BALANCE", map[string]any{
				"main_balance":     balErr.MainBalance,
				"requested_amount": balErr.RequestedAmount,
			}))
			return
		}
		if errors.Is(err, service.ErrWalletNotFound) {
			WriteError(w, http.StatusNotFound, "Dompet pengguna tidak ditemukan.", nil)
			return
		}
		WriteError(w, http.StatusInternalServerError, "Gagal memperbarui saldo utama.", nil)
		return
	}

	WriteSuccess(w, http.StatusOK, "Saldo utama berhasil diperbarui.", data)
}

// ListMutations handles GET /api/v1/wallet/mutations.
func (h *WalletHandler) ListMutations(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	idUsers, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "Token autentikasi tidak valid.", nil)
		return
	}

	data, err := h.walletService.GetMutations(r.Context(), idUsers)
	if err != nil {
		if errors.Is(err, service.ErrWalletNotFound) {
			WriteError(w, http.StatusNotFound, "Dompet pengguna tidak ditemukan.", nil)
			return
		}
		WriteError(w, http.StatusInternalServerError, "Gagal memuat riwayat mutasi saldo.", nil)
		return
	}

	WriteSuccess(w, http.StatusOK, "Berhasil memuat riwayat mutasi saldo.", data)
}

// ListSavingsLedger handles GET /api/v1/savings/ledger.
func (h *WalletHandler) ListSavingsLedger(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	idUsers, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "Token autentikasi tidak valid.", nil)
		return
	}

	data, err := h.walletService.GetSavingsLedger(r.Context(), idUsers)
	if err != nil {
		if errors.Is(err, service.ErrWalletNotFound) {
			WriteError(w, http.StatusNotFound, "Dompet pengguna tidak ditemukan.", nil)
			return
		}
		WriteError(w, http.StatusInternalServerError, "Gagal memuat buku besar tabungan.", nil)
		return
	}

	WriteSuccess(w, http.StatusOK, "Berhasil memuat buku besar tabungan.", data)
}
