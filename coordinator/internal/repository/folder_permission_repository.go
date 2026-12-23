package repository

import (
	"context"

	"github.com/humanoid/mini-cloud-store/coordinator/internal/model"
)

// FolderPermissionRepository stores folder shares (folder_permissions). A share on "a/" covers
// every object whose name starts with "a/", including those in sub-folders.
type FolderPermissionRepository struct{ db DBTX }

func (r *FolderPermissionRepository) Upsert(ctx context.Context, bucket, path, userID string,
	permission model.Permission, grantedBy string) error {
	_, err := exec(ctx, r.db, `
		INSERT INTO folder_permissions (bucket, path, user_id, permission, granted_by)
		VALUES ($1, $2, $3, $4, NULLIF($5, ''))
		ON CONFLICT (bucket, path, user_id) DO UPDATE SET permission = EXCLUDED.permission, granted_by = EXCLUDED.granted_by`,
		bucket, path, userID, permission, grantedBy)
	return err
}

// FindCovering returns the strongest permission the user has on any folder that contains name
// (an object name or a folder path), or nil.
func (r *FolderPermissionRepository) FindCovering(ctx context.Context, bucket, name, userID string) (*model.Permission, error) {
	values, err := queryValues[model.Permission](ctx, r.db, `
		SELECT permission FROM folder_permissions
		WHERE bucket = $1 AND user_id = $3 AND starts_with($2, path)`, bucket, name, userID)
	var best *model.Permission
	for i := range values {
		best = model.HigherPermission(best, &values[i])
	}
	return best, err
}

func (r *FolderPermissionRepository) Delete(ctx context.Context, bucket, path, userID string) (int64, error) {
	return exec(ctx, r.db, `DELETE FROM folder_permissions WHERE bucket = $1 AND path = $2 AND user_id = $3`,
		bucket, path, userID)
}

// List returns everyone the folder itself is shared with.
func (r *FolderPermissionRepository) List(ctx context.Context, bucket, path string) ([]model.ShareEntry, error) {
	return queryAll[model.ShareEntry](ctx, r.db, `
		SELECT p.user_id, u.username, u.email, p.permission, p.created_at
		FROM folder_permissions p JOIN users u ON u.id = p.user_id
		WHERE p.bucket = $1 AND p.path = $2 ORDER BY p.created_at`, bucket, path)
}

// ListSharedWith returns the folders shared with the user and who shared each one.
func (r *FolderPermissionRepository) ListSharedWith(ctx context.Context, userID string) ([]model.SharedFolder, error) {
	return queryAll[model.SharedFolder](ctx, r.db, `
		SELECT p.bucket, p.path, p.permission, u.username AS shared_by, p.created_at AS shared_at
		FROM folder_permissions p LEFT JOIN users u ON u.id = p.granted_by
		WHERE p.user_id = $1 ORDER BY p.created_at DESC`, userID)
}

// MoveUnder rewrites shares on fromPath and its sub-folders after the folder is moved.
func (r *FolderPermissionRepository) MoveUnder(ctx context.Context, fromBucket, fromPath, toBucket, toPath string) error {
	_, err := exec(ctx, r.db, `
		UPDATE folder_permissions SET bucket = $3, path = $4 || substr(path, length($2) + 1)
		WHERE bucket = $1 AND starts_with(path, $2)`, fromBucket, fromPath, toBucket, toPath)
	return err
}

// DeleteUnder removes shares on path and its sub-folders after the folder is deleted.
func (r *FolderPermissionRepository) DeleteUnder(ctx context.Context, bucket, path string) error {
	_, err := exec(ctx, r.db, `DELETE FROM folder_permissions WHERE bucket = $1 AND starts_with(path, $2)`, bucket, path)
	return err
}
