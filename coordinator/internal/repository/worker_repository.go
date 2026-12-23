package repository

import (
	"context"
	"time"

	"github.com/humanoid/mini-cloud-store/coordinator/internal/model"
)

type WorkerRepository struct{ db DBTX }

func (r *WorkerRepository) UpsertAlive(ctx context.Context, req model.RegisterWorkerRequest) error {
	_, err := exec(ctx, r.db, `
		INSERT INTO workers (id, address, status, last_heartbeat, used_bytes, capacity_bytes)
		VALUES ($1, $2, 'ALIVE', now(), $3, $4)
		ON CONFLICT (id) DO UPDATE SET address = EXCLUDED.address, status = 'ALIVE', last_heartbeat = now(),
		    used_bytes = EXCLUDED.used_bytes, capacity_bytes = EXCLUDED.capacity_bytes`,
		req.WorkerID, req.Address, req.UsedBytes, req.CapacityBytes)
	return err
}

func (r *WorkerRepository) Find(ctx context.Context, id string) (*model.Worker, error) {
	return queryOne[model.Worker](ctx, r.db, `SELECT * FROM workers WHERE id = $1`, id)
}

func (r *WorkerRepository) FindAll(ctx context.Context) ([]model.Worker, error) {
	return queryAll[model.Worker](ctx, r.db, `SELECT * FROM workers ORDER BY id`)
}

func (r *WorkerRepository) FindAlive(ctx context.Context) ([]model.Worker, error) {
	return queryAll[model.Worker](ctx, r.db, `SELECT * FROM workers WHERE status = 'ALIVE' ORDER BY used_bytes, id`)
}

func (r *WorkerRepository) Heartbeat(ctx context.Context, req model.HeartbeatRequest) error {
	_, err := exec(ctx, r.db, `
		UPDATE workers SET last_heartbeat = now(), used_bytes = $1, capacity_bytes = $2 WHERE id = $3`,
		req.UsedBytes, req.CapacityBytes, req.WorkerID)
	return err
}

// MarkDeadOlderThan marks ALIVE workers with no heartbeat since cutoff as DEAD (FR-S24).
func (r *WorkerRepository) MarkDeadOlderThan(ctx context.Context, cutoff time.Time) ([]string, error) {
	return queryValues[string](ctx, r.db, `
		UPDATE workers SET status = 'DEAD' WHERE status = 'ALIVE' AND last_heartbeat < $1 RETURNING id`, cutoff)
}

// AddUsedBytes keeps placement balanced between heartbeats, which report the real value (FR-S19).
func (r *WorkerRepository) AddUsedBytes(ctx context.Context, id string, delta int64) error {
	_, err := exec(ctx, r.db,
		`UPDATE workers SET used_bytes = GREATEST(0, used_bytes + $1) WHERE id = $2`, delta, id)
	return err
}
