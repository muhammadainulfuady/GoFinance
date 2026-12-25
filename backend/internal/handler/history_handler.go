package handler

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/julienschmidt/httprouter"

	"gofinance/internal/middleware"
	"gofinance/internal/model"
	"gofinance/internal/service"
)

// HistoryUseCase defines history read operations used by HistoryHandler.
type HistoryUseCase interface {
	GetHistory(ctx context.Context, idUsers uint64) (*model.HistoryListResponseData, error)
	GetHistoryDetail(ctx context.Context, idUsers uint64, sessionDate string) (*model.HistoryDetailResponseData, error)
}

// HistoryHandler handles /api/v1/history and /api/v1/history/:date.
type HistoryHandler struct {
	historyService HistoryUseCase
}

// NewHistoryHandler creates a HistoryHandler.
func NewHistoryHandler(historyService HistoryUseCase) *HistoryHandler {
	return &HistoryHandler{historyService: historyService}
}

// List handles GET /api/v1/history.
func (h *HistoryHandler) List(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	idUsers, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "Token autentikasi tidak valid.", nil)
		return
	}

	data, err := h.historyService.GetHistory(r.Context(), idUsers)
	if err != nil {
		if errors.Is(err, service.ErrWalletNotFound) {
			WriteError(w, http.StatusNotFound, "Dompet pengguna tidak ditemukan.", nil)
			return
		}
		WriteError(w, http.StatusInternalServerError, "Gagal memuat riwayat harian.", nil)
		return
	}

	WriteSuccess(w, http.StatusOK, "Berhasil memuat riwayat harian.", data)
}

// Detail handles GET /api/v1/history/:date.
func (h *HistoryHandler) Detail(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	idUsers, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "Token autentikasi tidak valid.", nil)
		return
	}

	dateStr := ps.ByName("date")
	if !isValidDateParam(dateStr) {
		WriteError(w, http.StatusBadRequest, "Format tanggal harus YYYY-MM-DD.", nil)
		return
	}

	data, err := h.historyService.GetHistoryDetail(r.Context(), idUsers, dateStr)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) || errors.Is(err, service.ErrWalletNotFound) {
			WriteError(w, http.StatusNotFound, "Riwayat untuk tanggal tersebut tidak ditemukan.", nil)
			return
		}
		WriteError(w, http.StatusInternalServerError, "Gagal memuat detail riwayat harian.", nil)
		return
	}

	WriteSuccess(w, http.StatusOK, "Berhasil memuat detail riwayat harian.", data)
}

func isValidDateParam(raw string) bool {
	if len(raw) != 10 {
		return false
	}
	parsed, err := time.Parse("2006-01-02", raw)
	if err != nil {
		return false
	}
	return parsed.Format("2006-01-02") == raw
}
