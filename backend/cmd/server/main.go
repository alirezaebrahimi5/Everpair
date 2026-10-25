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

	"everpair/internal/api"
	"everpair/internal/db"
	"everpair/internal/seed"
)

func main() {
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stdout, nil)))

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := db.Connect(ctx, env("DATABASE_URL", "postgres://everpair:everpair@localhost:5432/everpair?sslmode=disable"))
	if err != nil {
		slog.Error("connect", "err", err)
		os.Exit(1)
	}
	defer pool.Close()

	if err := db.Migrate(ctx, pool); err != nil {
		slog.Error("migrate", "err", err)
		os.Exit(1)
	}

	uploadDir := env("UPLOAD_DIR", "./data/uploads")
	if err := os.MkdirAll(uploadDir, 0o755); err != nil {
		slog.Error("upload dir", "err", err)
		os.Exit(1)
	}

	if os.Getenv("SEED_DEMO") == "true" {
		if err := seed.Demo(ctx, pool, uploadDir); err != nil {
			slog.Error("seed", "err", err)
			os.Exit(1)
		}
	}

	srv := &http.Server{
		Addr: ":" + env("PORT", "8081"),
		Handler: api.New(pool, api.Config{
			UploadDir:    uploadDir,
			CookieSecure: os.Getenv("COOKIE_SECURE") == "true",
			BillingMode:  env("BILLING_MODE", "mock"),
		}).Routes(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	go func() {
		slog.Info("everpair api listening", "addr", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("listen", "err", err)
			stop()
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	srv.Shutdown(shutdownCtx)
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
