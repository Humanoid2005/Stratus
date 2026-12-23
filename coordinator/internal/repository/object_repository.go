package repository

import (
	"context"
	"time"

	"github.com/humanoid/mini-cloud-store/coordinator/internal/model"
)

type ObjectRepository struct{ db DBTX }

// InsertPending fails with a unique violation if the name is taken in the bucket (FR-U18).
func (r *ObjectRepository) InsertPending(ctx context.Context, id string, cmd model.UploadCommand, contentType string) error {
	_, err := exec(ctx, r.db, `
		INSERT INTO objects (id, bucket, name, content_type, status, uploaded_by)
		VALUES ($1, $2, $3, $4, 'PENDING', NULLIF($5, ''))`, id, cmd.Bucket, cmd.Name, contentType, cmd.UploadedBy)
	return err
}

func (r *ObjectRepository) FindByID(ctx context.Context, id string) (*model.StoredObject, error) {
	return queryOne[model.StoredObject](ctx, r.db, `SELECT * FROM objects WHERE id = $1`, id)
}

// FindComplete returns the object only if it is COMPLETE; others are invisible to clients.
func (r *ObjectRepository) FindComplete(ctx context.Context, id string) (*model.StoredObject, error) {
	return queryOne[model.StoredObject](ctx, r.db, `SELECT * FROM objects WHERE id = $1 AND status = 'COMPLETE'`, id)
}

// FindCompleteByName returns the visible object with this name in the bucket, or nil.
func (r *ObjectRepository) FindCompleteByName(ctx context.Context, bucket, name string) (*model.StoredObject, error) {
	return queryOne[model.StoredObject](ctx, r.db,
		`SELECT * FROM objects WHERE bucket = $1 AND name = $2 AND status = 'COMPLETE' FOR UPDATE`, bucket, name)
}

func (r *ObjectRepository) FindCompleteForUpdate(ctx context.Context, id string) (*model.StoredObject, error) {
	return queryOne[model.StoredObject](ctx, r.db,
		`SELECT * FROM objects WHERE id = $1 AND status = 'COMPLETE' FOR UPDATE`, id)
}

func (r *ObjectRepository) Complete(ctx context.Context, id string, size int64, checksum string, numChunks int) error {
	_, err := exec(ctx, r.db, `
		UPDATE objects SET size = $1, checksum = $2, num_chunks = $3, status = 'COMPLETE', updated_at = now()
		WHERE id = $4`, size, checksum, numChunks, id)
	return err
}

func (r *ObjectRepository) SetStatus(ctx context.Context, id string, status model.ObjectStatus) error {
	_, err := exec(ctx, r.db, `UPDATE objects SET status = $1, updated_at = now() WHERE id = $2`, status, id)
	return err
}

// Touch bumps updated_at (FR-S16).
func (r *ObjectRepository) Touch(ctx context.Context, id string) error {
	_, err := exec(ctx, r.db, `UPDATE objects SET updated_at = now() WHERE id = $1`, id)
	return err
}

func (r *ObjectRepository) Delete(ctx context.Context, id string) error {
	_, err := exec(ctx, r.db, `DELETE FROM objects WHERE id = $1`, id)
	return err
}

// FindStuck returns objects left in a status since before cutoff, e.g. abandoned uploads (FR-S13).
func (r *ObjectRepository) FindStuck(ctx context.Context, status model.ObjectStatus, cutoff time.Time) ([]string, error) {
	return queryValues[string](ctx, r.db,
		`SELECT id FROM objects WHERE status = $1 AND updated_at < $2`, status, cutoff)
}

func (r *ObjectRepository) CountComplete(ctx context.Context) (int64, error) {
	return queryValue[int64](ctx, r.db, `SELECT COUNT(*) FROM objects WHERE status = 'COMPLETE'`)
}

func (r *ObjectRepository) TotalCompleteBytes(ctx context.Context) (int64, error) {
	return queryValue[int64](ctx, r.db, `SELECT COALESCE(SUM(size), 0)::BIGINT FROM objects WHERE status = 'COMPLETE'`)
}
