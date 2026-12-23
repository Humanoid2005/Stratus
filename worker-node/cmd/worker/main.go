// Command worker runs a storage node that keeps chunk files on local disk.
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

	"github.com/humanoid/mini-cloud-store/worker-node/internal/config"
	"github.com/humanoid/mini-cloud-store/worker-node/internal/controller"
	"github.com/humanoid/mini-cloud-store/worker-node/internal/repository"
	"github.com/humanoid/mini-cloud-store/worker-node/internal/service"
)

func main() {
	cfg := config.Load()

	repo, err := repository.NewChunkFileRepository(cfg.DataDir)
	if err != nil {
		slog.Error("cannot open data directory", "error", err)
		os.Exit(1)
	}
	chunks, err := service.NewChunkService(repo, cfg.CapacityBytes)
	if err != nil {
		slog.Error("cannot load chunks", "error", err)
		os.Exit(1)
	}

	mux := http.NewServeMux()
	controller.NewChunkController(cfg.WorkerID, chunks).Register(mux)
	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           controller.RequireInternalToken(cfg.InternalToken, mux),
		ReadHeaderTimeout: 5 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go service.NewRegistrationService(cfg, chunks).Run(ctx)

	go func() {
		slog.Info("worker listening", "id", cfg.WorkerID, "port", cfg.Port)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("server failed", "error", err)
			os.Exit(1)
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = server.Shutdown(shutdownCtx)
}
