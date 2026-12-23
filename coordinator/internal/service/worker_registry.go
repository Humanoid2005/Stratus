package service

import (
	"context"
	"log/slog"
	"time"

	"github.com/humanoid/mini-cloud-store/coordinator/internal/apperror"
	"github.com/humanoid/mini-cloud-store/coordinator/internal/model"
	"github.com/humanoid/mini-cloud-store/coordinator/internal/repository"
)

// WorkerRegistry tracks worker membership: register, heartbeat and failure detection
// (FR-S23, FR-S24).
type WorkerRegistry struct {
	store          *repository.Store
	reconciler     *Reconciler
	timeout        time.Duration
	reconcileQueue chan model.RegisterWorkerRequest
}

func NewWorkerRegistry(store *repository.Store, reconciler *Reconciler, timeout time.Duration) *WorkerRegistry {
	return &WorkerRegistry{store: store, reconciler: reconciler, timeout: timeout,
		reconcileQueue: make(chan model.RegisterWorkerRequest, 64)}
}

// Register marks the worker ALIVE and queues reconciliation of the chunks it reports (FR-S25).
func (r *WorkerRegistry) Register(ctx context.Context, req model.RegisterWorkerRequest) error {
	if req.WorkerID == "" || req.Address == "" {
		return apperror.BadRequest("worker_id and address are required")
	}
	if err := r.store.Workers.UpsertAlive(ctx, req); err != nil {
		return err
	}
	slog.Info("worker registered", "worker", req.WorkerID, "chunks", len(req.Chunks))
	r.reconcileQueue <- req
	return nil
}

// Heartbeat refreshes a worker. Unknown or DEAD workers get 404 so they re-register and are
// reconciled before being used again.
func (r *WorkerRegistry) Heartbeat(ctx context.Context, req model.HeartbeatRequest) error {
	worker, err := r.store.Workers.Find(ctx, req.WorkerID)
	if err != nil {
		return err
	}
	if worker == nil || worker.Status == model.WorkerDead {
		return apperror.NotFound("unknown worker, please re-register")
	}
	return r.store.Workers.Heartbeat(ctx, req)
}

// RunReconciler processes queued registrations one at a time until ctx is cancelled.
func (r *WorkerRegistry) RunReconciler(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case req := <-r.reconcileQueue:
			if err := r.reconciler.Reconcile(ctx, req); err != nil {
				slog.Error("reconciliation failed", "worker", req.WorkerID, "error", err)
			}
		}
	}
}

// DetectFailures marks workers without a recent heartbeat as DEAD.
func (r *WorkerRegistry) DetectFailures(ctx context.Context) error {
	dead, err := r.store.Workers.MarkDeadOlderThan(ctx, time.Now().Add(-r.timeout))
	for _, id := range dead {
		slog.Warn("worker missed heartbeats, marked DEAD", "worker", id)
	}
	return err
}
