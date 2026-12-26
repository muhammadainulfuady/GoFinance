package main

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
	_ "time/tzdata"

	"github.com/julienschmidt/httprouter"

	"gofinance/internal/config"
	"gofinance/internal/database"
	"gofinance/internal/handler"
	"gofinance/internal/middleware"
	"gofinance/internal/repository"
	"gofinance/internal/service"
)

const autoCloseTickerInterval = 1 * time.Minute

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	initCtx, cancelInit := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancelInit()

	appLogger := middleware.NewLogger(cfg.AppEnv)

	if cfg.AutoMigrate {
		appLogger.Info("Running automatic database migrations...")
		if err := database.RunMigrationsUp(initCtx, cfg.DBDSN); err != nil {
			log.Fatalf("auto migrate: %v", err)
		}
		appLogger.Info("Database migrations are up to date")
	}

	db, err := database.NewMySQL(initCtx, cfg.DBDSN)
	if err != nil {
		log.Fatalf("connect mysql: %v", err)
	}
	defer func() { _ = db.Close() }()

	router, closeService := newRouter(db, cfg)
	httpHandler := middleware.SecurityHeaders()(middleware.CORS(cfg.CORSAllowedOrigins)(middleware.Logger(appLogger)(router)))

	srv := &http.Server{
		Addr:              ":" + cfg.AppPort,
		Handler:           httpHandler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	signalCtx, stopSignals := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stopSignals()

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		runAutoCloseTicker(signalCtx, closeService, appLogger)
	}()

	serverErrCh := make(chan error, 1)
	go func() {
		appLogger.Info("GoFinance API listening",
			slog.String("addr", "http://localhost:"+cfg.AppPort),
			slog.String("env", cfg.AppEnv),
		)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErrCh <- err
		}
		close(serverErrCh)
	}()

	select {
	case err := <-serverErrCh:
		if err != nil {
			appLogger.Error("HTTP server stopped unexpectedly", slog.String("error", err.Error()))
		}
		stopSignals()
	case <-signalCtx.Done():
		appLogger.Info("Shutdown signal received, stopping server...")
	}

	shutdownCtx, cancelShutdown := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelShutdown()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		appLogger.Error("HTTP server shutdown error", slog.String("error", err.Error()))
	}

	wg.Wait()
	appLogger.Info("GoFinance API stopped cleanly")
}

func runAutoCloseTicker(ctx context.Context, closeService *service.CloseService, appLogger *slog.Logger) {
	ticker := time.NewTicker(autoCloseTickerInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case tickTime := <-ticker.C:
			sweepCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
			closedCount, err := closeService.SweepAllOverdueSessions(sweepCtx, tickTime.UTC())
			cancel()
			if err != nil && !errors.Is(err, context.Canceled) {
				appLogger.Error("auto-close ticker failed", slog.String("error", err.Error()))
				continue
			}
			if closedCount > 0 {
				appLogger.Info("auto-close ticker swept overdue sessions", slog.Int("closed_count", closedCount))
			}
		}
	}
}

func newRouter(db *sql.DB, cfg *config.Config) (*httprouter.Router, *service.CloseService) {
	router := httprouter.New()
	router.NotFound = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		handler.WriteError(w, http.StatusNotFound, "Endpoint tidak ditemukan.", nil)
	})
	router.MethodNotAllowed = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		handler.WriteError(w, http.StatusMethodNotAllowed, "Metode HTTP tidak diizinkan.", nil)
	})

	userRepo := repository.NewUserRepository(db)
	walletRepo := repository.NewWalletRepository(db)
	sessionRepo := repository.NewSessionRepository(db)
	txRepo := repository.NewTransactionRepository(db)

	authService := service.NewAuthService(db, userRepo, walletRepo, cfg.DefaultTimezone, cfg.JWTSecret, cfg.JWTTTL)
	walletService := service.NewWalletService(db, walletRepo)
	sessionService := service.NewSessionService(db, walletRepo, sessionRepo, txRepo, cfg.DefaultTimezone)
	closeService := service.NewCloseService(db, walletRepo, sessionRepo, cfg.DefaultTimezone)
	dashboardService := service.NewDashboardService(db, userRepo, walletRepo, sessionRepo, txRepo, closeService, cfg.DefaultTimezone)
	profileService := service.NewProfileService(userRepo, cfg.UploadDir)

	healthHandler := handler.NewHealthHandler(db)
	authHandler := handler.NewAuthHandler(authService)
	walletHandler := handler.NewWalletHandler(walletService)
	sessionHandler := handler.NewSessionHandler(sessionService)
	dashboardHandler := handler.NewDashboardHandler(dashboardService)
	historyHandler := handler.NewHistoryHandler(dashboardService)
	profileHandler := handler.NewProfileHandler(profileService)
	requireAuth := middleware.RequireAuth(authService)
	authRateLimit := middleware.NewRateLimiter(15, time.Minute).Wrap

	router.GET("/api/v1/health", healthHandler.Check)
	router.POST("/api/v1/auth/register", authRateLimit(authHandler.Register))
	router.POST("/api/v1/auth/login", authRateLimit(authHandler.Login))

	router.GET("/api/v1/dashboard", requireAuth(dashboardHandler.Get))
	router.POST("/api/v1/wallet/adjust", requireAuth(walletHandler.Adjust))
	router.GET("/api/v1/wallet/mutations", requireAuth(walletHandler.ListMutations))
	router.GET("/api/v1/savings/ledger", requireAuth(walletHandler.ListSavingsLedger))

	router.POST("/api/v1/sessions/today/allowance", requireAuth(sessionHandler.TakeAllowance))
	router.PUT("/api/v1/sessions/today/allowance/:id", requireAuth(sessionHandler.UpdateAllowance))
	router.DELETE("/api/v1/sessions/today/allowance/:id", requireAuth(sessionHandler.DeleteAllowance))
	router.POST("/api/v1/sessions/today/transactions", requireAuth(sessionHandler.RecordTransaction))
	router.PUT("/api/v1/sessions/today/transactions/:id", requireAuth(sessionHandler.UpdateTransaction))
	router.DELETE("/api/v1/sessions/today/transactions/:id", requireAuth(sessionHandler.DeleteTransaction))
	router.POST("/api/v1/sessions/today/close", requireAuth(sessionHandler.CloseToday))

	router.GET("/api/v1/history", requireAuth(historyHandler.List))
	router.GET("/api/v1/history/:date", requireAuth(historyHandler.Detail))

	router.GET("/api/v1/profile", requireAuth(profileHandler.Get))
	router.PUT("/api/v1/profile", requireAuth(profileHandler.Update))
	router.PUT("/api/v1/profile/password", authRateLimit(requireAuth(profileHandler.ChangePassword)))
	router.POST("/api/v1/profile/avatar", requireAuth(profileHandler.UploadAvatar))
	router.DELETE("/api/v1/profile/avatar", requireAuth(profileHandler.DeleteAvatar))
	router.GET("/uploads/avatars/*filepath", profileHandler.ServeAvatar)

	return router, closeService
}
