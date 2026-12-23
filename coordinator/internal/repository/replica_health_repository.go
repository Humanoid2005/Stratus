package repository

import (
	"context"
	"fmt"
)

// A usable replica is OK, at the chunk's current version, and on an ALIVE worker.
const usableCount = `COUNT(*) FILTER (WHERE r.status = 'OK' AND r.version = c.version AND w.status = 'ALIVE')`

var underReplicatedSQL = fmt.Sprintf(`
	SELECT c.id FROM chunks c
	JOIN objects o ON o.id = c.object_id AND o.status = 'COMPLETE'
	LEFT JOIN replicas r ON r.chunk_id = c.id
	LEFT JOIN workers w ON w.id = r.worker_id
	GROUP BY c.id
	HAVING %s < $1`, usableCount)

// ReplicaHealthRepository compares each chunk's usable replica count with the replication factor.
type ReplicaHealthRepository struct{ db DBTX }

// FindUnderReplicated returns chunks with fewer usable replicas than rf (FR-S20).
func (r *ReplicaHealthRepository) FindUnderReplicated(ctx context.Context, rf, limit int) ([]string, error) {
	return queryValues[string](ctx, r.db, underReplicatedSQL+` LIMIT $2`, rf, limit)
}

// CountChunks counts the chunks of COMPLETE objects.
func (r *ReplicaHealthRepository) CountChunks(ctx context.Context) (int64, error) {
	return queryValue[int64](ctx, r.db,
		`SELECT COUNT(*) FROM chunks c JOIN objects o ON o.id = c.object_id AND o.status = 'COMPLETE'`)
}

func (r *ReplicaHealthRepository) CountUnderReplicated(ctx context.Context, rf int) (int64, error) {
	return queryValue[int64](ctx, r.db, `SELECT COUNT(*) FROM (`+underReplicatedSQL+`) AS under`, rf)
}

// FindNeedingTrim returns chunks with more usable replicas than rf, or with enough usable replicas
// plus leftover corrupt/stale copies on ALIVE workers that can be removed (FR-S22).
func (r *ReplicaHealthRepository) FindNeedingTrim(ctx context.Context, rf, limit int) ([]string, error) {
	return queryValues[string](ctx, r.db, fmt.Sprintf(`
		SELECT c.id FROM chunks c
		JOIN objects o ON o.id = c.object_id AND o.status = 'COMPLETE'
		JOIN replicas r ON r.chunk_id = c.id
		JOIN workers w ON w.id = r.worker_id
		GROUP BY c.id
		HAVING %[1]s > $1
		    OR (%[1]s >= $1 AND COUNT(*) FILTER (
		        WHERE (r.status <> 'OK' OR r.version <> c.version) AND w.status = 'ALIVE') > 0)
		LIMIT $2`, usableCount), rf, limit)
}
