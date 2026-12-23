// Command coordinator runs the metadata, replication and integrity service.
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

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/humanoid/mini-cloud-store/coordinator/internal/app"
	"github.com/humanoid/mini-cloud-store/coordinator/internal/config"
)

func main() {
	cfg := config.Load()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := connect(ctx, cfg.DatabaseURL)
	if err != nil {
		slog.Error("cannot connect to database", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	application, err := app.New(ctx, cfg, pool)
	if err != nil {
		slog.Error("startup failed", "error", err)
		os.Exit(1)
	}
	application.RunBackground(ctx)

	server := &http.Server{Addr: ":" + cfg.Port, Handler: application.Handler, ReadHeaderTimeout: 10 * time.Second}
	go func() {
		slog.Info("coordinator listening", "port", cfg.Port)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("server failed", "error", err)
			os.Exit(1)
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	_ = server.Shutdown(shutdownCtx)
}

// connect retries for a while so the coordinator can start before PostgreSQL is ready.
func connect(ctx context.Context, url string) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, err
	}
	for attempt := 1; ; attempt++ {
		if err = pool.Ping(ctx); err == nil {
			return pool, nil
		}
		if attempt == 30 {
			pool.Close()
			return nil, err
		}
		slog.Info("waiting for database", "attempt", attempt, "error", err)
		select {
		case <-ctx.Done():
			pool.Close()
			return nil, ctx.Err()
		case <-time.After(2 * time.Second):
		}
	}
}
