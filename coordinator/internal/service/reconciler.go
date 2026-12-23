package service

import (
	"context"
	"log/slog"

	"github.com/humanoid/mini-cloud-store/coordinator/internal/client"
	"github.com/humanoid/mini-cloud-store/coordinator/internal/model"
	"github.com/humanoid/mini-cloud-store/coordinator/internal/repository"
)

// Reconciler compares a (re)registering worker's chunk list with the metadata (FR-S25 to FR-S27).
type Reconciler struct {
	store   *repository.Store
	workers *client.WorkerClient
}

func NewReconciler(store *repository.Store, workers *client.WorkerClient) *Reconciler {
	return &Reconciler{store: store, workers: workers}
}

// Reconcile re-marks valid copies OK, removes stale and orphan chunks, and drops replica rows for
// chunks the worker no longer has. The repair loop then fixes replica counts.
func (r *Reconciler) Reconcile(ctx context.Context, req model.RegisterWorkerRequest) error {
	existing, err := r.store.Replicas.FindByWorker(ctx, req.WorkerID)
	if err != nil {
		return err
	}
	rows := make(map[string]model.Replica, len(existing))
	for _, replica := range existing {
		rows[replica.ChunkID] = replica
	}
	chunks, err := r.knownChunks(ctx, req.Chunks)
	if err != nil {
		return err
	}
	reported := make(map[string]bool, len(req.Chunks))
	var orphans, stale int
	for _, report := range req.Chunks {
		reported[report.ChunkID] = true
		chunk, known := chunks[report.ChunkID]
		switch {
		case !known:
			orphans++
			r.workers.DeleteQuietly(ctx, req.Address, report.ChunkID)
		case report.Version < chunk.Version:
			stale++
			if err := r.removeStale(ctx, req, chunk.ID); err != nil {
				return err
			}
		case rows[chunk.ID].Status == model.ReplicaCorrupt:
			// Keep it marked corrupt; repair will overwrite it with a good copy.
		default:
			if err := r.store.Replicas.Upsert(ctx, chunk.ID, req.WorkerID, chunk.Version, model.ReplicaOK); err != nil {
				return err
			}
		}
	}
	for chunkID := range rows {
		if !reported[chunkID] {
			if err := r.store.Replicas.Delete(ctx, chunkID, req.WorkerID); err != nil {
				return err
			}
		}
	}
	slog.Info("worker reconciled", "worker", req.WorkerID, "reported", len(req.Chunks), "orphans", orphans, "stale", stale)
	return nil
}

// removeStale marks the copy STALE, deletes it from the worker and drops its row (FR-S26).
func (r *Reconciler) removeStale(ctx context.Context, req model.RegisterWorkerRequest, chunkID string) error {
	if err := r.store.Replicas.Upsert(ctx, chunkID, req.WorkerID, 0, model.ReplicaStale); err != nil {
		return err
	}
	if r.workers.DeleteQuietly(ctx, req.Address, chunkID) {
		return r.store.Replicas.Delete(ctx, chunkID, req.WorkerID)
	}
	return nil
}

func (r *Reconciler) knownChunks(ctx context.Context, reports []model.ChunkReport) (map[string]model.Chunk, error) {
	ids := make([]string, len(reports))
	for i, report := range reports {
		ids[i] = report.ChunkID
	}
	found, err := r.store.Chunks.FindByIDs(ctx, ids)
	result := make(map[string]model.Chunk, len(found))
	for _, chunk := range found {
		result[chunk.ID] = chunk
	}
	return result, err
}
