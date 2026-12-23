package repository

import (
	"context"

	"github.com/humanoid/mini-cloud-store/coordinator/internal/model"
)

type ChunkRepository struct{ db DBTX }

func (r *ChunkRepository) Insert(ctx context.Context, c model.Chunk) error {
	_, err := exec(ctx, r.db, `
		INSERT INTO chunks (id, object_id, idx, version, size, stored_size, codec, checksum, stored_checksum)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
		c.ID, c.ObjectID, c.Idx, c.Version, c.Size, c.StoredSize, c.Codec, c.Checksum, c.StoredChecksum)
	return err
}

func (r *ChunkRepository) Find(ctx context.Context, id string) (*model.Chunk, error) {
	return queryOne[model.Chunk](ctx, r.db, `SELECT * FROM chunks WHERE id = $1`, id)
}

// FindByObject returns an object's chunks in order (FR-S06).
func (r *ChunkRepository) FindByObject(ctx context.Context, objectID string) ([]model.Chunk, error) {
	return queryAll[model.Chunk](ctx, r.db, `SELECT * FROM chunks WHERE object_id = $1 ORDER BY idx`, objectID)
}

func (r *ChunkRepository) FindByIDs(ctx context.Context, ids []string) ([]model.Chunk, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	return queryAll[model.Chunk](ctx, r.db, `SELECT * FROM chunks WHERE id = ANY($1)`, ids)
}
