package main

import (
	"context"
	"log"
	"net/http"
	"time"
	_ "time/tzdata"

	"github.com/julienschmidt/httprouter"

	"gofinance/internal/config"
	"gofinance/internal/database"
	"gofinance/internal/handler"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	db, err := database.NewMySQL(ctx, cfg.DBDSN)
	if err != nil {
		log.Fatalf("connect mysql: %v", err)
	}
	defer func() { _ = db.Close() }()

	router := newRouter(db)

	srv := &http.Server{
		Addr:              ":" + cfg.AppPort,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	log.Printf("GoFinance API listening on http://localhost:%s", cfg.AppPort)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server error: %v", err)
	}
}

func newRouter(db handler.DBPinger) *httprouter.Router {
	router := httprouter.New()
	router.NotFound = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		handler.WriteError(w, http.StatusNotFound, "Endpoint tidak ditemukan.", nil)
	})
	router.MethodNotAllowed = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		handler.WriteError(w, http.StatusMethodNotAllowed, "Metode HTTP tidak diizinkan.", nil)
	})

	healthHandler := handler.NewHealthHandler(db)
	router.GET("/api/v1/health", healthHandler.Check)

	return router
}
