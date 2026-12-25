package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/julienschmidt/httprouter"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"gofinance/internal/middleware"
	"gofinance/internal/model"
	"gofinance/internal/service"
)

type stubSessionService struct {
	takeAllowanceFn func(ctx context.Context, idUsers uint64, req model.TakeAllowanceRequest, rawTimezone string) (*model.TakeAllowanceResponseData, error)
	updateAllowFn   func(ctx context.Context, idUsers, idEntry uint64, req model.TakeAllowanceRequest) (*model.TakeAllowanceResponseData, error)
	deleteAllowFn   func(ctx context.Context, idUsers, idEntry uint64) (*model.DeleteAllowanceResponseData, error)
	recordTxFn      func(ctx context.Context, idUsers uint64, req model.CreateTransactionRequest, rawTimezone string) (*model.RecordTransactionResponseData, error)
	updateTxFn      func(ctx context.Context, idUsers, idTx uint64, req model.UpdateTransactionRequest) (*model.RecordTransactionResponseData, error)
	deleteTxFn      func(ctx context.Context, idUsers, idTx uint64) (*model.DeleteTransactionResponseData, error)
	closeTodayFn    func(ctx context.Context, idUsers uint64, rawTimezone string) (*model.CloseTodayResponseData, error)
}

func (s *stubSessionService) TakeAllowance(ctx context.Context, idUsers uint64, req model.TakeAllowanceRequest, rawTimezone string) (*model.TakeAllowanceResponseData, error) {
	return s.takeAllowanceFn(ctx, idUsers, req, rawTimezone)
}

func (s *stubSessionService) UpdateAllowance(ctx context.Context, idUsers, idEntry uint64, req model.TakeAllowanceRequest) (*model.TakeAllowanceResponseData, error) {
	return s.updateAllowFn(ctx, idUsers, idEntry, req)
}

func (s *stubSessionService) DeleteAllowance(ctx context.Context, idUsers, idEntry uint64) (*model.DeleteAllowanceResponseData, error) {
	return s.deleteAllowFn(ctx, idUsers, idEntry)
}

func (s *stubSessionService) RecordTransaction(ctx context.Context, idUsers uint64, req model.CreateTransactionRequest, rawTimezone string) (*model.RecordTransactionResponseData, error) {
	return s.recordTxFn(ctx, idUsers, req, rawTimezone)
}

func (s *stubSessionService) UpdateTransaction(ctx context.Context, idUsers, idTx uint64, req model.UpdateTransactionRequest) (*model.RecordTransactionResponseData, error) {
	return s.updateTxFn(ctx, idUsers, idTx, req)
}

func (s *stubSessionService) DeleteTransaction(ctx context.Context, idUsers, idTx uint64) (*model.DeleteTransactionResponseData, error) {
	return s.deleteTxFn(ctx, idUsers, idTx)
}

func (s *stubSessionService) CloseTodayManual(ctx context.Context, idUsers uint64, rawTimezone string) (*model.CloseTodayResponseData, error) {
	return s.closeTodayFn(ctx, idUsers, rawTimezone)
}

func TestSessionHandler_TakeAllowance(t *testing.T) {
	setupRouter := func(svc SessionUseCase) *httprouter.Router {
		router := httprouter.New()
		h := NewSessionHandler(svc)
		auth := middleware.RequireAuth(staticVerifier(9))
		router.POST("/api/v1/sessions/today/allowance", auth(h.TakeAllowance))
		return router
	}

	t.Run("401 without JWT", func(t *testing.T) {
		router := setupRouter(&stubSessionService{})
		req := httptest.NewRequest(http.MethodPost, "/api/v1/sessions/today/allowance", strings.NewReader(`{"amount":20000}`))
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		assert.Equal(t, http.StatusUnauthorized, rec.Code)
	})

	t.Run("201 Created on valid allowance", func(t *testing.T) {
		router := setupRouter(&stubSessionService{
			takeAllowanceFn: func(ctx context.Context, idUsers uint64, req model.TakeAllowanceRequest, rawTimezone string) (*model.TakeAllowanceResponseData, error) {
				assert.Equal(t, uint64(9), idUsers)
				assert.Equal(t, "Asia/Jakarta", rawTimezone)
				return &model.TakeAllowanceResponseData{
					MainBalance: 980000,
					Entry: model.AllowanceEntryDTO{
						IDAllowanceEntries: 18,
						Amount:             req.Amount,
						Note:               req.Note,
						OccurredAt:         time.Date(2026, 12, 25, 3, 30, 0, 0, time.UTC),
					},
					Session: model.SessionSummaryDTO{
						IDDailySessions:    12,
						SessionDate:        "2026-12-25",
						Status:             model.SessionStatusOpen,
						TotalAllowance:     20000,
						RemainingAllowance: 20000,
					},
				}, nil
			},
		})

		req := httptest.NewRequest(http.MethodPost, "/api/v1/sessions/today/allowance", strings.NewReader(`{"amount":20000,"note":"Jatah harian"}`))
		req.Header.Set("Authorization", "Bearer valid")
		req.Header.Set("X-Timezone", "Asia/Jakarta")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusCreated, rec.Code)
		var resp APIResponse
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
		assert.Equal(t, 201, resp.Code)
		assert.Equal(t, "OK", resp.Status)
		data := resp.Data.(map[string]any)
		assert.Equal(t, float64(980000), data["main_balance"])
	})

	t.Run("409 ALLOWANCE_ALREADY_TAKEN when allowance already taken today", func(t *testing.T) {
		router := setupRouter(&stubSessionService{
			takeAllowanceFn: func(context.Context, uint64, model.TakeAllowanceRequest, string) (*model.TakeAllowanceResponseData, error) {
				return nil, service.ErrAllowanceAlreadyTaken
			},
		})

		req := httptest.NewRequest(http.MethodPost, "/api/v1/sessions/today/allowance", strings.NewReader(`{"amount":20000}`))
		req.Header.Set("Authorization", "Bearer valid")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusConflict, rec.Code)
	})

	t.Run("409 when session already closed", func(t *testing.T) {
		router := setupRouter(&stubSessionService{
			takeAllowanceFn: func(context.Context, uint64, model.TakeAllowanceRequest, string) (*model.TakeAllowanceResponseData, error) {
				return nil, service.ErrSessionAlreadyClosed
			},
		})

		req := httptest.NewRequest(http.MethodPost, "/api/v1/sessions/today/allowance", strings.NewReader(`{"amount":20000}`))
		req.Header.Set("Authorization", "Bearer valid")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusConflict, rec.Code)
	})

	t.Run("422 INSUFFICIENT_MAIN_BALANCE when main balance is too low", func(t *testing.T) {
		router := setupRouter(&stubSessionService{
			takeAllowanceFn: func(context.Context, uint64, model.TakeAllowanceRequest, string) (*model.TakeAllowanceResponseData, error) {
				return nil, &service.InsufficientMainBalanceError{
					MainBalance:     10000,
					RequestedAmount: 20000,
				}
			},
		})

		req := httptest.NewRequest(http.MethodPost, "/api/v1/sessions/today/allowance", strings.NewReader(`{"amount":20000}`))
		req.Header.Set("Authorization", "Bearer valid")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusUnprocessableEntity, rec.Code)
		var resp APIResponse
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
		data := resp.Data.(map[string]any)
		assert.Equal(t, "INSUFFICIENT_MAIN_BALANCE", data["error_code"])
	})
}

func TestSessionHandler_RecordTransaction(t *testing.T) {
	setupRouter := func(svc SessionUseCase) *httprouter.Router {
		router := httprouter.New()
		h := NewSessionHandler(svc)
		auth := middleware.RequireAuth(staticVerifier(9))
		router.POST("/api/v1/sessions/today/transactions", auth(h.RecordTransaction))
		return router
	}

	t.Run("201 Created on EXPENSE", func(t *testing.T) {
		router := setupRouter(&stubSessionService{
			recordTxFn: func(ctx context.Context, idUsers uint64, req model.CreateTransactionRequest, rawTimezone string) (*model.RecordTransactionResponseData, error) {
				assert.Equal(t, uint64(9), idUsers)
				return &model.RecordTransactionResponseData{
					SavingsBalance: 0,
					Transaction: model.DailyTransactionDTO{
						IDDailyTransactions: 41,
						Type:                req.Type,
						Amount:              req.Amount,
						Note:                req.Note,
						OccurredAt:          time.Date(2026, 12, 25, 5, 0, 0, 0, time.UTC),
					},
					Session: model.SessionSummaryDTO{
						IDDailySessions:    12,
						SessionDate:        "2026-12-25",
						Status:             model.SessionStatusOpen,
						TotalAllowance:     20000,
						TotalExpense:       10000,
						RemainingAllowance: 10000,
					},
				}, nil
			},
		})

		req := httptest.NewRequest(http.MethodPost, "/api/v1/sessions/today/transactions", strings.NewReader(`{"type":"EXPENSE","amount":10000,"note":"Makan siang"}`))
		req.Header.Set("Authorization", "Bearer valid")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusCreated, rec.Code)
		var resp APIResponse
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
		assert.Equal(t, 201, resp.Code)
		assert.Equal(t, "OK", resp.Status)
	})

	t.Run("422 INSUFFICIENT_ALLOWANCE returns shortfall details", func(t *testing.T) {
		router := setupRouter(&stubSessionService{
			recordTxFn: func(context.Context, uint64, model.CreateTransactionRequest, string) (*model.RecordTransactionResponseData, error) {
				return nil, &service.InsufficientAllowanceError{
					RemainingAllowance: 5000,
					RequestedAmount:    8000,
					Shortfall:          3000,
				}
			},
		})

		req := httptest.NewRequest(http.MethodPost, "/api/v1/sessions/today/transactions", strings.NewReader(`{"type":"EXPENSE","amount":8000,"note":"Kopi"}`))
		req.Header.Set("Authorization", "Bearer valid")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusUnprocessableEntity, rec.Code)
		var resp APIResponse
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
		data := resp.Data.(map[string]any)
		assert.Equal(t, "INSUFFICIENT_ALLOWANCE", data["error_code"])
		details := data["details"].(map[string]any)
		assert.Equal(t, float64(5000), details["remaining_allowance"])
		assert.Equal(t, float64(3000), details["shortfall"])
	})

	t.Run("409 NO_ACTIVE_SESSION when allowance not taken yet", func(t *testing.T) {
		router := setupRouter(&stubSessionService{
			recordTxFn: func(context.Context, uint64, model.CreateTransactionRequest, string) (*model.RecordTransactionResponseData, error) {
				return nil, service.ErrNoActiveSession
			},
		})

		req := httptest.NewRequest(http.MethodPost, "/api/v1/sessions/today/transactions", strings.NewReader(`{"type":"EXPENSE","amount":5000}`))
		req.Header.Set("Authorization", "Bearer valid")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusConflict, rec.Code)
	})
}

func TestSessionHandler_EditAndDeleteRoutes(t *testing.T) {
	setupRouter := func(svc SessionUseCase) *httprouter.Router {
		router := httprouter.New()
		h := NewSessionHandler(svc)
		auth := middleware.RequireAuth(staticVerifier(9))
		router.PUT("/api/v1/sessions/today/allowance/:id", auth(h.UpdateAllowance))
		router.DELETE("/api/v1/sessions/today/allowance/:id", auth(h.DeleteAllowance))
		router.PUT("/api/v1/sessions/today/transactions/:id", auth(h.UpdateTransaction))
		router.DELETE("/api/v1/sessions/today/transactions/:id", auth(h.DeleteTransaction))
		return router
	}

	t.Run("400 on invalid :id param", func(t *testing.T) {
		router := setupRouter(&stubSessionService{})
		req := httptest.NewRequest(http.MethodDelete, "/api/v1/sessions/today/transactions/abc", nil)
		req.Header.Set("Authorization", "Bearer valid")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("422 ALLOWANCE_BELOW_SPENT on deleting allowance below spent", func(t *testing.T) {
		router := setupRouter(&stubSessionService{
			deleteAllowFn: func(context.Context, uint64, uint64) (*model.DeleteAllowanceResponseData, error) {
				return nil, &service.AllowanceBelowSpentError{
					TotalAllowance:          20000,
					TotalSpent:              15000,
					RequestedTotalAllowance: 0,
				}
			},
		})
		req := httptest.NewRequest(http.MethodDelete, "/api/v1/sessions/today/allowance/18", nil)
		req.Header.Set("Authorization", "Bearer valid")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusUnprocessableEntity, rec.Code)
		var resp APIResponse
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
		data := resp.Data.(map[string]any)
		assert.Equal(t, "ALLOWANCE_BELOW_SPENT", data["error_code"])
	})

	t.Run("200 OK on PUT and DELETE transaction", func(t *testing.T) {
		router := setupRouter(&stubSessionService{
			updateTxFn: func(ctx context.Context, idUsers, idTx uint64, req model.UpdateTransactionRequest) (*model.RecordTransactionResponseData, error) {
				assert.Equal(t, uint64(41), idTx)
				return &model.RecordTransactionResponseData{
					SavingsBalance: 5000,
					Transaction:    model.DailyTransactionDTO{IDDailyTransactions: 41, Type: model.TxTypeExpense, Amount: req.Amount, Note: req.Note},
					Session:        model.SessionSummaryDTO{IDDailySessions: 12, Status: model.SessionStatusOpen, RemainingAllowance: 5000},
				}, nil
			},
			deleteTxFn: func(ctx context.Context, idUsers, idTx uint64) (*model.DeleteTransactionResponseData, error) {
				assert.Equal(t, uint64(42), idTx)
				return &model.DeleteTransactionResponseData{
					DeletedID:      42,
					SavingsBalance: 0,
					Session:        model.SessionSummaryDTO{IDDailySessions: 12, Status: model.SessionStatusOpen, RemainingAllowance: 10000},
				}, nil
			},
		})

		reqPut := httptest.NewRequest(http.MethodPut, "/api/v1/sessions/today/transactions/41", strings.NewReader(`{"amount":10000,"note":"Koreksi"}`))
		reqPut.Header.Set("Authorization", "Bearer valid")
		recPut := httptest.NewRecorder()
		router.ServeHTTP(recPut, reqPut)
		assert.Equal(t, http.StatusOK, recPut.Code)

		reqDel := httptest.NewRequest(http.MethodDelete, "/api/v1/sessions/today/transactions/42", nil)
		reqDel.Header.Set("Authorization", "Bearer valid")
		recDel := httptest.NewRecorder()
		router.ServeHTTP(recDel, reqDel)
		assert.Equal(t, http.StatusOK, recDel.Code)
	})
}

func TestSessionHandler_CloseToday(t *testing.T) {
	setupRouter := func(svc SessionUseCase) *httprouter.Router {
		router := httprouter.New()
		h := NewSessionHandler(svc)
		auth := middleware.RequireAuth(staticVerifier(9))
		router.POST("/api/v1/sessions/today/close", auth(h.CloseToday))
		return router
	}

	t.Run("200 OK closes today and returns swept savings", func(t *testing.T) {
		router := setupRouter(&stubSessionService{
			closeTodayFn: func(ctx context.Context, idUsers uint64, rawTimezone string) (*model.CloseTodayResponseData, error) {
				assert.Equal(t, uint64(9), idUsers)
				return &model.CloseTodayResponseData{
					SavingsBalance: 10000,
					Session: model.ClosedSessionDetailDTO{
						IDDailySessions: 12,
						SessionDate:     "2026-12-25",
						Status:          model.SessionStatusClosedManual,
						SweptToSavings:  5000,
						ClosedAt:        time.Date(2026, 12, 25, 14, 30, 0, 0, time.UTC),
					},
				}, nil
			},
		})

		req := httptest.NewRequest(http.MethodPost, "/api/v1/sessions/today/close", nil)
		req.Header.Set("Authorization", "Bearer valid")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)
		var resp APIResponse
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
		assert.Equal(t, 200, resp.Code)
		assert.Equal(t, "OK", resp.Status)
		data := resp.Data.(map[string]any)
		assert.Equal(t, float64(10000), data["savings_balance"])
	})

	t.Run("409 when no active session or already closed", func(t *testing.T) {
		router := setupRouter(&stubSessionService{
			closeTodayFn: func(context.Context, uint64, string) (*model.CloseTodayResponseData, error) {
				return nil, service.ErrSessionAlreadyClosed
			},
		})

		req := httptest.NewRequest(http.MethodPost, "/api/v1/sessions/today/close", nil)
		req.Header.Set("Authorization", "Bearer valid")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusConflict, rec.Code)
	})
}
