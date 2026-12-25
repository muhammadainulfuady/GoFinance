package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/julienschmidt/httprouter"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"gofinance/internal/middleware"
	"gofinance/internal/model"
	"gofinance/internal/service"
)

type stubHistoryService struct {
	listFn   func(ctx context.Context, idUsers uint64) (*model.HistoryListResponseData, error)
	detailFn func(ctx context.Context, idUsers uint64, sessionDate string) (*model.HistoryDetailResponseData, error)
}

func (s *stubHistoryService) GetHistory(ctx context.Context, idUsers uint64) (*model.HistoryListResponseData, error) {
	return s.listFn(ctx, idUsers)
}

func (s *stubHistoryService) GetHistoryDetail(ctx context.Context, idUsers uint64, sessionDate string) (*model.HistoryDetailResponseData, error) {
	return s.detailFn(ctx, idUsers, sessionDate)
}

func TestHistoryHandler_Routes(t *testing.T) {
	setupRouter := func(svc HistoryUseCase) *httprouter.Router {
		router := httprouter.New()
		h := NewHistoryHandler(svc)
		auth := middleware.RequireAuth(staticVerifier(5))
		router.GET("/api/v1/history", auth(h.List))
		router.GET("/api/v1/history/:date", auth(h.Detail))
		return router
	}

	t.Run("200 OK on GET /history", func(t *testing.T) {
		router := setupRouter(&stubHistoryService{
			listFn: func(ctx context.Context, idUsers uint64) (*model.HistoryListResponseData, error) {
				assert.Equal(t, uint64(5), idUsers)
				return &model.HistoryListResponseData{
					Items: []model.HistorySummaryItem{
						{
							IDDailySessions: 12,
							SessionDate:     "2026-12-25",
							Status:          model.SessionStatusClosedManual,
							TotalSavedToday: 10000,
						},
					},
				}, nil
			},
		})

		req := httptest.NewRequest(http.MethodGet, "/api/v1/history", nil)
		req.Header.Set("Authorization", "Bearer valid")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)
		var resp APIResponse
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
		assert.Equal(t, 200, resp.Code)
		assert.Equal(t, "OK", resp.Status)
	})

	t.Run("400 on invalid :date format", func(t *testing.T) {
		router := setupRouter(&stubHistoryService{})

		req := httptest.NewRequest(http.MethodGet, "/api/v1/history/25-12-2026", nil)
		req.Header.Set("Authorization", "Bearer valid")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("404 when date has no session", func(t *testing.T) {
		router := setupRouter(&stubHistoryService{
			detailFn: func(context.Context, uint64, string) (*model.HistoryDetailResponseData, error) {
				return nil, service.ErrNotFound
			},
		})

		req := httptest.NewRequest(http.MethodGet, "/api/v1/history/2026-12-24", nil)
		req.Header.Set("Authorization", "Bearer valid")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusNotFound, rec.Code)
	})

	t.Run("200 OK on GET /history/2026-12-25", func(t *testing.T) {
		router := setupRouter(&stubHistoryService{
			detailFn: func(ctx context.Context, idUsers uint64, sessionDate string) (*model.HistoryDetailResponseData, error) {
				assert.Equal(t, "2026-12-25", sessionDate)
				return &model.HistoryDetailResponseData{
					Session:          model.HistorySessionDetailDTO{SessionDate: "2026-12-25", TotalSavedToday: 10000},
					AllowanceEntries: []model.AllowanceEntryDTO{},
					Transactions:     []model.DailyTransactionDTO{},
					SavingsLedger:    []model.HistorySavingsLedgerItem{},
				}, nil
			},
		})

		req := httptest.NewRequest(http.MethodGet, "/api/v1/history/2026-12-25", nil)
		req.Header.Set("Authorization", "Bearer valid")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)
	})
}
