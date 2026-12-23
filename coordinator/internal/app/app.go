// Package app wires the coordinator's components together and runs background jobs.
package app

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/humanoid/mini-cloud-store/coordinator/internal/client"
	"github.com/humanoid/mini-cloud-store/coordinator/internal/config"
	"github.com/humanoid/mini-cloud-store/coordinator/internal/controller"
	"github.com/humanoid/mini-cloud-store/coordinator/internal/repository"
	"github.com/humanoid/mini-cloud-store/coordinator/internal/service"
	"github.com/humanoid/mini-cloud-store/coordinator/migrations"
)

// App holds the HTTP handler and the background jobs.
type App struct {
	Handler  http.Handler
	cfg      config.Config
	registry *service.WorkerRegistry
	repairer *service.Repairer
	scrubber *service.Scrubber
	cleaner  *service.Cleaner
}

// New applies the schema, builds every component and creates the initial admin.
func New(ctx context.Context, cfg config.Config, pool *pgxpool.Pool) (*App, error) {
	if _, err := pool.Exec(ctx, migrations.Schema); err != nil {
		return nil, err
	}
	store := repository.NewStore(pool)
	workers := client.NewWorkerClient(cfg.InternalToken)
	codec, err := service.NewChunkCodec()
	if err != nil {
		return nil, err
	}

	buckets := service.NewBucketService(store)
	lifecycle := service.NewObjectLifecycle(store, workers)
	users := service.NewUserService(store, buckets, lifecycle)
	keys := service.NewAPIKeyService(store, cfg.MaxActiveKeys)
	writer := service.NewReplicaWriter(store, workers)
	fetcher := service.NewChunkFetcher(store, workers, codec)
	registry := service.NewWorkerRegistry(store, service.NewReconciler(store, workers), cfg.HeartbeatTimeout)

	mux := http.NewServeMux()
	controller.NewAccountController(service.NewAuthService(store), service.NewSessionService(store, cfg.SessionTTL),
		users, keys).Register(mux)
	permissions := service.NewPermissionService(store)
	controller.NewBucketController(buckets, permissions).Register(mux)
	sharing := service.NewSharingService(store, permissions)
	controller.NewSharingController(sharing).Register(mux)
	downloader := service.NewObjectDownloader(store, fetcher, cfg.ChunkSize)
	query := service.NewObjectQuery(store)
	controller.NewObjectController(
		service.NewObjectUploader(store, lifecycle, codec, writer, buckets, cfg.ReplicationFactor, cfg.ChunkSize),
		downloader, lifecycle, query).Register(mux)
	controller.NewFolderController(service.NewFolderService(store, lifecycle),
		service.NewFolderArchiver(store, downloader), sharing, query).Register(mux)
	controller.NewClusterController(registry, service.NewAdminService(store, cfg.ReplicationFactor)).Register(mux)

	if err := service.CreateInitialAdmin(ctx, cfg, store, users, keys); err != nil {
		return nil, err
	}
	return &App{
		Handler:  controller.RequireInternalToken(cfg.InternalToken, mux),
		cfg:      cfg,
		registry: registry,
		repairer: service.NewRepairer(store, workers, fetcher, writer, cfg.ReplicationFactor),
		scrubber: service.NewScrubber(store, workers),
		cleaner:  service.NewCleaner(store, lifecycle, cfg.PendingTimeout),
	}, nil
}

// RunBackground starts the reconciler, failure detector, repair loop, scrubber and cleanup job.
func (a *App) RunBackground(ctx context.Context) {
	go a.registry.RunReconciler(ctx)
	go every(ctx, "failure-detector", a.cfg.FailureCheckEvery, a.registry.DetectFailures)
	go every(ctx, "repair", a.cfg.RepairEvery, a.repairer.Run)
	go every(ctx, "scrubber", a.cfg.ScrubEvery, a.scrubber.Run)
	go every(ctx, "cleanup", a.cfg.CleanupEvery, a.cleaner.Run)
}

// every runs job on a fixed delay until ctx is cancelled, logging failures.
func every(ctx context.Context, name string, interval time.Duration, job func(context.Context) error) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := job(ctx); err != nil && ctx.Err() == nil {
				slog.Error("background job failed", "job", name, "error", err)
			}
		}
	}
}
