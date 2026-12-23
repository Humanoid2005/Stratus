package repository

import (
	"context"
	"time"

	"github.com/humanoid/mini-cloud-store/coordinator/internal/model"
)

// SessionRepository stores web login sessions; only the token's hash is kept.
type SessionRepository struct{ db DBTX }

func (r *SessionRepository) Insert(ctx context.Context, id, userID, tokenHash string, expiresAt time.Time) error {
	_, err := exec(ctx, r.db,
		`INSERT INTO sessions (id, user_id, token_hash, expires_at) VALUES ($1, $2, $3, $4)`,
		id, userID, tokenHash, expiresAt)
	return err
}

// FindUserByActiveToken returns the user of an unexpired session with this token hash.
func (r *SessionRepository) FindUserByActiveToken(ctx context.Context, tokenHash string) (*model.User, error) {
	return queryOne[model.User](ctx, r.db, `
		SELECT u.* FROM sessions s JOIN users u ON u.id = s.user_id
		WHERE s.token_hash = $1 AND s.expires_at > now()`, tokenHash)
}

func (r *SessionRepository) Delete(ctx context.Context, tokenHash string) error {
	_, err := exec(ctx, r.db, `DELETE FROM sessions WHERE token_hash = $1`, tokenHash)
	return err
}

func (r *SessionRepository) DeleteExpired(ctx context.Context) error {
	_, err := exec(ctx, r.db, `DELETE FROM sessions WHERE expires_at <= now()`)
	return err
}
