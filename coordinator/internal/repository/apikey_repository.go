package repository

import (
	"context"
	"time"

	"github.com/humanoid/mini-cloud-store/coordinator/internal/model"
)

type APIKeyRepository struct{ db DBTX }

func (r *APIKeyRepository) Insert(ctx context.Context, id, userID, keyHash string) (time.Time, error) {
	return queryValue[time.Time](ctx, r.db,
		`INSERT INTO api_keys (id, user_id, key_hash) VALUES ($1, $2, $3) RETURNING created_at`, id, userID, keyHash)
}

// FindUserByActiveKeyHash returns the owner of a non-revoked key with this hash (AUTH step 3).
func (r *APIKeyRepository) FindUserByActiveKeyHash(ctx context.Context, keyHash string) (*model.User, error) {
	return queryOne[model.User](ctx, r.db, `
		SELECT u.* FROM api_keys k JOIN users u ON u.id = k.user_id
		WHERE k.key_hash = $1 AND k.revoked_at IS NULL`, keyHash)
}

func (r *APIKeyRepository) CountActive(ctx context.Context, userID string) (int64, error) {
	return queryValue[int64](ctx, r.db,
		`SELECT COUNT(*) FROM api_keys WHERE user_id = $1 AND revoked_at IS NULL`, userID)
}

func (r *APIKeyRepository) ListByUser(ctx context.Context, userID string) ([]model.APIKeyInfo, error) {
	return queryAll[model.APIKeyInfo](ctx, r.db,
		`SELECT id, created_at, revoked_at FROM api_keys WHERE user_id = $1 ORDER BY created_at`, userID)
}

// Revoke returns rows updated: 0 if the key is missing, someone else's, or already revoked.
func (r *APIKeyRepository) Revoke(ctx context.Context, keyID, userID string) (int64, error) {
	return exec(ctx, r.db, `
		UPDATE api_keys SET revoked_at = now()
		WHERE id = $1 AND user_id = $2 AND revoked_at IS NULL`, keyID, userID)
}
