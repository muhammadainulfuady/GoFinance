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

// DashboardUseCase defines dashboard read operations used by DashboardHandler.
type DashboardUseCase interface {
	GetDashboard(ctx context.Context, idUsers uint64, rawTimezone string) (*model.DashboardResponseData, error)
}

// DashboardHandler handles GET /api/v1/dashboard.
type DashboardHandler struct {
	dashboardService DashboardUseCase
}

// NewDashboardHandler creates a DashboardHandler.
func NewDashboardHandler(dashboardService DashboardUseCase) *DashboardHandler {
	return &DashboardHandler{dashboardService: dashboardService}
}

// Get handles GET /api/v1/dashboard.
func (h *DashboardHandler) Get(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	idUsers, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "Token autentikasi tidak valid.", nil)
		return
	}

	data, err := h.dashboardService.GetDashboard(r.Context(), idUsers, r.Header.Get("X-Timezone"))
	if err != nil {
		if errors.Is(err, service.ErrWalletNotFound) {
			WriteError(w, http.StatusNotFound, "Dompet pengguna tidak ditemukan.", nil)
			return
		}
		WriteError(w, http.StatusInternalServerError, "Gagal memuat dashboard.", nil)
		return
	}

	WriteSuccess(w, http.StatusOK, "Berhasil memuat dashboard.", data)
}
