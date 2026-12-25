package handler

import (
	"context"
	"net/http"
	"time"

	"github.com/julienschmidt/httprouter"
)

const healthPingTimeout = 2 * time.Second

// DBPinger checks database connectivity; *sql.DB satisfies this interface.
type DBPinger interface {
	PingContext(ctx context.Context) error
}

// HealthHandler handles health check requests.
type HealthHandler struct {
	db  DBPinger
	now func() time.Time
}

// NewHealthHandler constructs a HealthHandler using the provided database pinger.
func NewHealthHandler(db DBPinger) *HealthHandler {
	return &HealthHandler{
		db:  db,
		now: time.Now,
	}
}

// Check handles GET /api/v1/health.
func (h *HealthHandler) Check(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	if h.db == nil {
		WriteError(w, http.StatusServiceUnavailable, "Koneksi database tidak tersedia.", nil)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), healthPingTimeout)
	defer cancel()

	if err := h.db.PingContext(ctx); err != nil {
		WriteError(w, http.StatusServiceUnavailable, "Koneksi database bermasalah.", nil)
		return
	}

	WriteSuccess(w, http.StatusOK, "Server GoFinance sehat.", map[string]any{
		"database":        "connected",
		"server_time_utc": h.now().UTC().Format(time.RFC3339),
	})
}
