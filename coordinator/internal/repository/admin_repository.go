package repository

import (
	"context"

	"github.com/humanoid/mini-cloud-store/coordinator/internal/model"
)

// AdminRepository serves the admin's views, which never include file names or contents (FR-A02).
type AdminRepository struct{ db DBTX }

// BucketOverview lists every bucket with its owner, usage, quota and file count (folder markers
// excluded), for quota management (FR-A06).
func (r *AdminRepository) BucketOverview(ctx context.Context) ([]model.AdminBucket, error) {
	return queryAll[model.AdminBucket](ctx, r.db, `
		SELECT b.name, u.username AS owner, b.created_at, b.quota_bytes, b.used_bytes,
		       (SELECT count(*) FROM objects o
		        WHERE o.bucket = b.name AND o.status = 'COMPLETE' AND right(o.name, 1) <> '/') AS file_count
		FROM buckets b LEFT JOIN users u ON u.id = b.owner_id ORDER BY b.name`)
}

// MapChunks returns up to limit chunks of visible objects: those with fewer than rf healthy copies
// on live workers first, then the newest.
func (r *AdminRepository) MapChunks(ctx context.Context, limit, rf int) ([]model.Chunk, error) {
	return queryAll[model.Chunk](ctx, r.db, `
		SELECT c.* FROM chunks c JOIN objects o ON o.id = c.object_id
		WHERE o.status = 'COMPLETE'
		ORDER BY (SELECT count(*) FROM replicas r JOIN workers w ON w.id = r.worker_id
		          WHERE r.chunk_id = c.id AND r.status = 'OK' AND w.status = 'ALIVE') >= $2,
		         o.created_at DESC, c.object_id, c.idx
		LIMIT $1`, limit, rf)
}

// LocationsForChunks returns every copy of the given chunks.
func (r *AdminRepository) LocationsForChunks(ctx context.Context, ids []string) ([]model.ReplicaLocation, error) {
	return queryAll[model.ReplicaLocation](ctx, r.db, locationSelect+` WHERE r.chunk_id = ANY($1)`, ids)
}

// CountOnlyCopies counts chunks with a copy on the worker that lack rf healthy copies (OK, current
// version, ALIVE worker) elsewhere, i.e. chunks that removing the worker would leave short.
func (r *AdminRepository) CountOnlyCopies(ctx context.Context, workerID string, rf int) (int64, error) {
	return queryValue[int64](ctx, r.db, `
		SELECT count(*) FROM replicas r JOIN chunks c ON c.id = r.chunk_id
		WHERE r.worker_id = $1 AND (
			SELECT count(*) FROM replicas o JOIN workers w ON w.id = o.worker_id
			WHERE o.chunk_id = r.chunk_id AND o.worker_id <> $1 AND o.status = 'OK'
			  AND o.version = c.version AND w.status = 'ALIVE') < $2`, workerID, rf)
}

// RemoveDeadWorker deletes a DEAD worker and its replica rows; it returns false if the worker is
// unknown or not DEAD.
func (r *AdminRepository) RemoveDeadWorker(ctx context.Context, workerID string) (bool, error) {
	if _, err := exec(ctx, r.db, `DELETE FROM replicas WHERE worker_id = $1
		AND EXISTS (SELECT 1 FROM workers WHERE id = $1 AND status = 'DEAD')`, workerID); err != nil {
		return false, err
	}
	removed, err := exec(ctx, r.db, `DELETE FROM workers WHERE id = $1 AND status = 'DEAD'`, workerID)
	return removed > 0, err
}
