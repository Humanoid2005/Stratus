package repository

import (
	"context"

	"github.com/humanoid/mini-cloud-store/coordinator/internal/model"
)

type BucketRepository struct{ db DBTX }

func (r *BucketRepository) Insert(ctx context.Context, name, ownerID string) error {
	_, err := exec(ctx, r.db, `INSERT INTO buckets (name, owner_id) VALUES ($1, $2)`, name, ownerID)
	return err
}

func (r *BucketRepository) Find(ctx context.Context, name string) (*model.Bucket, error) {
	return queryOne[model.Bucket](ctx, r.db, `SELECT * FROM buckets WHERE name = $1`, name)
}

// FindForUpdate locks the bucket row for quota and usage updates (FR-S15).
func (r *BucketRepository) FindForUpdate(ctx context.Context, name string) (*model.Bucket, error) {
	return queryOne[model.Bucket](ctx, r.db, `SELECT * FROM buckets WHERE name = $1 FOR UPDATE`, name)
}

func (r *BucketRepository) Exists(ctx context.Context, name string) (bool, error) {
	return queryValue[bool](ctx, r.db, `SELECT EXISTS (SELECT 1 FROM buckets WHERE name = $1)`, name)
}

// ListForUser returns buckets userID has any permission on (FR-U11).
func (r *BucketRepository) ListForUser(ctx context.Context, userID string) ([]model.BucketResponse, error) {
	return queryAll[model.BucketResponse](ctx, r.db, `
		SELECT b.name, b.owner_id, b.created_at, b.quota_bytes, b.used_bytes, p.permission
		FROM buckets b JOIN bucket_permissions p ON p.bucket = b.name AND p.user_id = $1
		ORDER BY b.name`, userID)
}

func (r *BucketRepository) CountCompleteObjects(ctx context.Context, name string) (int64, error) {
	return queryValue[int64](ctx, r.db,
		`SELECT COUNT(*) FROM objects WHERE bucket = $1 AND status = 'COMPLETE'`, name)
}

func (r *BucketRepository) HasAnyObjects(ctx context.Context, name string) (bool, error) {
	return queryValue[bool](ctx, r.db, `SELECT EXISTS (SELECT 1 FROM objects WHERE bucket = $1)`, name)
}

func (r *BucketRepository) IsPersonalBucket(ctx context.Context, name string) (bool, error) {
	return queryValue[bool](ctx, r.db, `SELECT EXISTS (SELECT 1 FROM users WHERE personal_bucket = $1)`, name)
}

func (r *BucketRepository) Delete(ctx context.Context, name string) error {
	_, err := exec(ctx, r.db, `DELETE FROM buckets WHERE name = $1`, name)
	return err
}

func (r *BucketRepository) SetQuota(ctx context.Context, name string, quotaBytes *int64) error {
	_, err := exec(ctx, r.db, `UPDATE buckets SET quota_bytes = $1 WHERE name = $2`, quotaBytes, name)
	return err
}

func (r *BucketRepository) AddUsedBytes(ctx context.Context, name string, delta int64) error {
	_, err := exec(ctx, r.db,
		`UPDATE buckets SET used_bytes = GREATEST(0, used_bytes + $1) WHERE name = $2`, delta, name)
	return err
}

// ReassignOwner moves ownership of all buckets from one user to another and returns their names.
// ListOwnedBy returns the names of the buckets the user created.
func (r *BucketRepository) ListOwnedBy(ctx context.Context, userID string) ([]string, error) {
	return queryValues[string](ctx, r.db, `SELECT name FROM buckets WHERE owner_id = $1`, userID)
}

// ObjectIDs returns every object in the bucket, whatever its status.
func (r *BucketRepository) ObjectIDs(ctx context.Context, name string) ([]string, error) {
	return queryValues[string](ctx, r.db, `SELECT id FROM objects WHERE bucket = $1`, name)
}
