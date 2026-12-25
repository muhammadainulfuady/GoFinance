package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/julienschmidt/httprouter"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"gofinance/internal/middleware"
	"gofinance/internal/model"
	"gofinance/internal/service"
)

type stubDashboardService struct {
	getFn func(ctx context.Context, idUsers uint64, rawTimezone string) (*model.DashboardResponseData, error)
}

func (s *stubDashboardService) GetDashboard(ctx context.Context, idUsers uint64, rawTimezone string) (*model.DashboardResponseData, error) {
	return s.getFn(ctx, idUsers, rawTimezone)
}

func TestDashboardHandler_Get(t *testing.T) {
	setupRouter := func(svc DashboardUseCase) *httprouter.Router {
		router := httprouter.New()
		h := NewDashboardHandler(svc)
		auth := middleware.RequireAuth(staticVerifier(5))
		router.GET("/api/v1/dashboard", auth(h.Get))
		return router
	}

	t.Run("401 without JWT", func(t *testing.T) {
		router := setupRouter(&stubDashboardService{})
		req := httptest.NewRequest(http.MethodGet, "/api/v1/dashboard", nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		assert.Equal(t, http.StatusUnauthorized, rec.Code)
	})

	t.Run("200 OK returns dashboard payload", func(t *testing.T) {
		router := setupRouter(&stubDashboardService{
			getFn: func(ctx context.Context, idUsers uint64, rawTimezone string) (*model.DashboardResponseData, error) {
				assert.Equal(t, uint64(5), idUsers)
				assert.Equal(t, "Asia/Makassar", rawTimezone)
				return &model.DashboardResponseData{
					ActiveTimezone: "Asia/Makassar",
					TodayDate:      "2026-12-25",
					ServerTimeUTC:  time.Date(2026, 12, 25, 5, 30, 0, 0, time.UTC),
					Wallet: model.WalletBalanceDTO{
						MainBalance:    980000,
						SavingsBalance: 10000,
					},
					LastAutoClosed: nil,
					TodaySession:   nil,
				}, nil
			},
		})

		req := httptest.NewRequest(http.MethodGet, "/api/v1/dashboard", nil)
		req.Header.Set("Authorization", "Bearer valid")
		req.Header.Set("X-Timezone", "Asia/Makassar")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)
		var resp APIResponse
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
		assert.Equal(t, 200, resp.Code)
		assert.Equal(t, "OK", resp.Status)
		data := resp.Data.(map[string]any)
		assert.Equal(t, "Asia/Makassar", data["active_timezone"])
		wallet := data["wallet"].(map[string]any)
		assert.Equal(t, float64(980000), wallet["main_balance"])
	})

	t.Run("404 when wallet missing", func(t *testing.T) {
		router := setupRouter(&stubDashboardService{
			getFn: func(context.Context, uint64, string) (*model.DashboardResponseData, error) {
				return nil, service.ErrWalletNotFound
			},
		})

		req := httptest.NewRequest(http.MethodGet, "/api/v1/dashboard", nil)
		req.Header.Set("Authorization", "Bearer valid")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		assert.Equal(t, http.StatusNotFound, rec.Code)
	})
}
