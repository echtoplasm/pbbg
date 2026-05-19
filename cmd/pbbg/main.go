package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/echtoplasm/pbbg/internal/config"
	"github.com/echtoplasm/pbbg/internal/db"
	"github.com/echtoplasm/pbbg/internal/game"
	"github.com/echtoplasm/pbbg/internal/handler"
	"github.com/echtoplasm/pbbg/internal/middleware"
	"github.com/echtoplasm/pbbg/internal/model"
)

func main() {
	// ── Logger ────────────────────────────────────────────────────────────────
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	}))
	slog.SetDefault(logger)

	// ── Config ────────────────────────────────────────────────────────────────
	cfg, err := config.Load()
	if err != nil {
		slog.Error("failed to load config", "err", err)
		os.Exit(1)
	}
	slog.Info("config loaded", "env", cfg.Env, "port", cfg.AppPort)

	// ── Context (graceful shutdown) ───────────────────────────────────────────
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// ── Database ──────────────────────────────────────────────────────────────
	pool, err := db.New(ctx, cfg.DatabaseURL)
	if err != nil {
		slog.Error("failed to connect to database", "err", err)
		os.Exit(1)
	}
	defer pool.Close()
	slog.Info("database connected")

	// ── Stores ────────────────────────────────────────────────────────────────
	players := model.NewPlayerStore(pool)

	// ── Game engine ───────────────────────────────────────────────────────────
	engine := game.NewEngine(cfg.TickRateMs)
	go engine.Run(ctx)

	// ── Handlers ──────────────────────────────────────────────────────────────
	playerHandler := handler.NewPlayerHandler(players, cfg.AppSecret)
	wsHandler := handler.NewWSHandler(engine)
	authMiddleware := middleware.Auth(cfg.AppSecret)

	// ── Router ────────────────────────────────────────────────────────────────
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", handler.Health)
	mux.HandleFunc("POST /api/register", playerHandler.Register)
	mux.HandleFunc("POST /api/login", playerHandler.Login)

	// WebSocket endpoint — requires auth
	mux.Handle("GET /ws", authMiddleware(wsHandler))

	// ── Server ────────────────────────────────────────────────────────────────
	srv := &http.Server{
		Addr:         ":" + cfg.AppPort,
		Handler:      mux,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	go func() {
		slog.Info("server listening", "addr", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("server error", "err", err)
			os.Exit(1)
		}
	}()

	// ── Graceful shutdown ─────────────────────────────────────────────────────
	<-ctx.Done()
	slog.Info("shutdown signal received")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		slog.Error("shutdown error", "err", err)
	}
	slog.Info("server stopped")
}
