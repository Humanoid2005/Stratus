package repository

import (
	"context"

	"github.com/humanoid/mini-cloud-store/coordinator/internal/model"
)

const locationSelect = `
	SELECT r.chunk_id, r.worker_id, w.address, w.status AS worker_status, w.used_bytes AS worker_used_bytes,
	       r.version, r.status
	FROM replicas r JOIN workers w ON w.id = r.worker_id`

type ReplicaRepository struct{ db DBTX }

func (r *ReplicaRepository) Upsert(ctx context.Context, chunkID, workerID string, version int64, status model.ReplicaStatus) error {
	_, err := exec(ctx, r.db, `
		INSERT INTO replicas (chunk_id, worker_id, version, status) VALUES ($1, $2, $3, $4)
		ON CONFLICT (chunk_id, worker_id) DO UPDATE
		SET version = EXCLUDED.version, status = EXCLUDED.status, updated_at = now()`,
		chunkID, workerID, version, status)
	return err
}

func (r *ReplicaRepository) UpdateStatus(ctx context.Context, chunkID, workerID string, status model.ReplicaStatus) error {
	_, err := exec(ctx, r.db, `
		UPDATE replicas SET status = $1, updated_at = now() WHERE chunk_id = $2 AND worker_id = $3`,
		status, chunkID, workerID)
	return err
}

func (r *ReplicaRepository) Delete(ctx context.Context, chunkID, workerID string) error {
	_, err := exec(ctx, r.db, `DELETE FROM replicas WHERE chunk_id = $1 AND worker_id = $2`, chunkID, workerID)
	return err
}

func (r *ReplicaRepository) FindByWorker(ctx context.Context, workerID string) ([]model.Replica, error) {
	return queryAll[model.Replica](ctx, r.db, `SELECT * FROM replicas WHERE worker_id = $1`, workerID)
}

func (r *ReplicaRepository) LocationsForChunk(ctx context.Context, chunkID string) ([]model.ReplicaLocation, error) {
	return queryAll[model.ReplicaLocation](ctx, r.db, locationSelect+` WHERE r.chunk_id = $1`, chunkID)
}

func (r *ReplicaRepository) LocationsForObject(ctx context.Context, objectID string) ([]model.ReplicaLocation, error) {
	return queryAll[model.ReplicaLocation](ctx, r.db,
		locationSelect+` JOIN chunks c ON c.id = r.chunk_id WHERE c.object_id = $1`, objectID)
}

// FindForScrub returns the next batch of OK replicas on ALIVE workers after a position (FR-S39).
func (r *ReplicaRepository) FindForScrub(ctx context.Context, afterChunk, afterWorker string, limit int) ([]model.ReplicaLocation, error) {
	return queryAll[model.ReplicaLocation](ctx, r.db, locationSelect+`
		WHERE r.status = 'OK' AND w.status = 'ALIVE' AND (r.chunk_id, r.worker_id) > ($1, $2)
		ORDER BY r.chunk_id, r.worker_id LIMIT $3`, afterChunk, afterWorker, limit)
}

func (r *ReplicaRepository) CountByStatus(ctx context.Context, status model.ReplicaStatus) (int64, error) {
	return queryValue[int64](ctx, r.db, `SELECT COUNT(*) FROM replicas WHERE status = $1`, status)
}
