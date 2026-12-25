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

type stubWalletService struct {
	adjustFn  func(ctx context.Context, idUsers uint64, req model.AdjustWalletRequest) (*model.AdjustWalletResponseData, error)
	mutFn     func(ctx context.Context, idUsers uint64) (*model.WalletMutationsResponseData, error)
	savingsFn func(ctx context.Context, idUsers uint64) (*model.SavingsLedgerResponseData, error)
}

func (s *stubWalletService) AdjustMainBalance(ctx context.Context, idUsers uint64, req model.AdjustWalletRequest) (*model.AdjustWalletResponseData, error) {
	return s.adjustFn(ctx, idUsers, req)
}

func (s *stubWalletService) GetMutations(ctx context.Context, idUsers uint64) (*model.WalletMutationsResponseData, error) {
	return s.mutFn(ctx, idUsers)
}

func (s *stubWalletService) GetSavingsLedger(ctx context.Context, idUsers uint64) (*model.SavingsLedgerResponseData, error) {
	return s.savingsFn(ctx, idUsers)
}

type staticVerifier uint64

func (v staticVerifier) VerifyAccessToken(string) (uint64, error) {
	return uint64(v), nil
}

func TestWalletHandler_Routes(t *testing.T) {
	setupRouter := func(svc WalletUseCase) *httprouter.Router {
		router := httprouter.New()
		h := NewWalletHandler(svc)
		auth := middleware.RequireAuth(staticVerifier(7))
		router.POST("/api/v1/wallet/adjust", auth(h.Adjust))
		router.GET("/api/v1/wallet/mutations", auth(h.ListMutations))
		router.GET("/api/v1/savings/ledger", auth(h.ListSavingsLedger))
		return router
	}

	t.Run("requires JWT token (401 without Authorization)", func(t *testing.T) {
		router := setupRouter(&stubWalletService{})
		req := httptest.NewRequest(http.MethodGet, "/api/v1/wallet/mutations", nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusUnauthorized, rec.Code)
	})

	t.Run("200 OK on POST /wallet/adjust", func(t *testing.T) {
		router := setupRouter(&stubWalletService{
			adjustFn: func(ctx context.Context, idUsers uint64, req model.AdjustWalletRequest) (*model.AdjustWalletResponseData, error) {
				assert.Equal(t, uint64(7), idUsers)
				return &model.AdjustWalletResponseData{
					MainBalance: 1000000,
					Mutation: model.AdjustMutationDTO{
						IDWalletMutations: 1,
						Type:              req.Type,
						Amount:            req.Amount,
						BalanceAfter:      1000000,
						Note:              req.Note,
						OccurredAt:        time.Date(2026, 12, 25, 3, 0, 0, 0, time.UTC),
					},
				}, nil
			},
		})

		req := httptest.NewRequest(http.MethodPost, "/api/v1/wallet/adjust", strings.NewReader(`{"type":"TOPUP","amount":1000000,"note":"Awal"}`))
		req.Header.Set("Authorization", "Bearer any-token")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)
		var resp APIResponse
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
		assert.Equal(t, 200, resp.Code)
		assert.Equal(t, "OK", resp.Status)
		data := resp.Data.(map[string]any)
		assert.Equal(t, float64(1000000), data["main_balance"])
	})

	t.Run("422 INSUFFICIENT_MAIN_BALANCE on over-deduct", func(t *testing.T) {
		router := setupRouter(&stubWalletService{
			adjustFn: func(context.Context, uint64, model.AdjustWalletRequest) (*model.AdjustWalletResponseData, error) {
				return nil, &service.InsufficientMainBalanceError{
					MainBalance:     5000,
					RequestedAmount: 20000,
				}
			},
		})

		req := httptest.NewRequest(http.MethodPost, "/api/v1/wallet/adjust", strings.NewReader(`{"type":"DEDUCT","amount":20000,"note":"Tarik"}`))
		req.Header.Set("Authorization", "Bearer any-token")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusUnprocessableEntity, rec.Code)
		var resp APIResponse
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
		data := resp.Data.(map[string]any)
		assert.Equal(t, "INSUFFICIENT_MAIN_BALANCE", data["error_code"])
		details := data["details"].(map[string]any)
		assert.Equal(t, float64(5000), details["main_balance"])
		assert.Equal(t, float64(20000), details["requested_amount"])
	})

	t.Run("422 VALIDATION_ERROR on invalid type or non-positive amount", func(t *testing.T) {
		router := setupRouter(&stubWalletService{})
		req := httptest.NewRequest(http.MethodPost, "/api/v1/wallet/adjust", strings.NewReader(`{"type":"INVALID","amount":0}`))
		req.Header.Set("Authorization", "Bearer any-token")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusUnprocessableEntity, rec.Code)
		var resp APIResponse
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
		data := resp.Data.(map[string]any)
		assert.Equal(t, "VALIDATION_ERROR", data["error_code"])
	})

	t.Run("200 OK on GET /wallet/mutations and GET /savings/ledger", func(t *testing.T) {
		router := setupRouter(&stubWalletService{
			mutFn: func(context.Context, uint64) (*model.WalletMutationsResponseData, error) {
				return &model.WalletMutationsResponseData{
					MainBalance: 980000,
					Items:       []model.WalletMutationItem{},
				}, nil
			},
			savingsFn: func(context.Context, uint64) (*model.SavingsLedgerResponseData, error) {
				return &model.SavingsLedgerResponseData{
					SavingsBalance: 10000,
					Items:          []model.SavingsLedgerItem{},
				}, nil
			},
		})

		req1 := httptest.NewRequest(http.MethodGet, "/api/v1/wallet/mutations", nil)
		req1.Header.Set("Authorization", "Bearer any-token")
		rec1 := httptest.NewRecorder()
		router.ServeHTTP(rec1, req1)
		assert.Equal(t, http.StatusOK, rec1.Code)

		req2 := httptest.NewRequest(http.MethodGet, "/api/v1/savings/ledger", nil)
		req2.Header.Set("Authorization", "Bearer any-token")
		rec2 := httptest.NewRecorder()
		router.ServeHTTP(rec2, req2)
		assert.Equal(t, http.StatusOK, rec2.Code)
	})
}
