package repository

import (
	"context"

	"github.com/humanoid/mini-cloud-store/coordinator/internal/model"
)

// FolderRepository works on all objects under a folder path. Folders are only name prefixes, so
// moving one rewrites the names of the objects inside it; their chunks are untouched.
type FolderRepository struct{ db DBTX }

// ListUnder returns the COMPLETE objects whose name starts with path, ordered by name.
func (r *FolderRepository) ListUnder(ctx context.Context, bucket, path string) ([]model.StoredObject, error) {
	return queryAll[model.StoredObject](ctx, r.db, `
		SELECT * FROM objects WHERE bucket = $1 AND starts_with(name, $2) AND status = 'COMPLETE' ORDER BY name`,
		bucket, path)
}

// MoveUnder renames every COMPLETE object under fromPath to the same name under toPath. A name
// already taken at the target fails with a unique violation.
func (r *FolderRepository) MoveUnder(ctx context.Context, fromBucket, fromPath, toBucket, toPath string) (int64, error) {
	return exec(ctx, r.db, `
		UPDATE objects SET bucket = $3, name = $4 || substr(name, length($2) + 1), updated_at = now()
		WHERE bucket = $1 AND starts_with(name, $2) AND status = 'COMPLETE'`, fromBucket, fromPath, toBucket, toPath)
}

// MoveObject gives one object a new bucket and name.
func (r *FolderRepository) MoveObject(ctx context.Context, id, bucket, name string) error {
	_, err := exec(ctx, r.db, `UPDATE objects SET bucket = $2, name = $3, updated_at = now() WHERE id = $1`,
		id, bucket, name)
	return err
}
