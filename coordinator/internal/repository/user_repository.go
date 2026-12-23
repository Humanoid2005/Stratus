package repository

import (
	"context"

	"github.com/humanoid/mini-cloud-store/coordinator/internal/model"
)

type UserRepository struct{ db DBTX }

// NewUser is what is stored for a new account; empty email/phone are stored as NULL.
type NewUser struct {
	ID, Username, PasswordHash, Email, Phone string
	Role                                     model.Role
}

func (r *UserRepository) Insert(ctx context.Context, u NewUser) error {
	_, err := exec(ctx, r.db, `
		INSERT INTO users (id, username, password_hash, role, email, phone)
		VALUES ($1, $2, $3, $4, NULLIF($5, ''), NULLIF($6, ''))`,
		u.ID, u.Username, u.PasswordHash, u.Role, u.Email, u.Phone)
	return err
}

// FindByLogin finds a user by username or (case-insensitive) email.
func (r *UserRepository) FindByLogin(ctx context.Context, login string) (*model.User, error) {
	return queryOne[model.User](ctx, r.db,
		`SELECT * FROM users WHERE username = $1 OR lower(email) = lower($1) LIMIT 1`, login)
}

func (r *UserRepository) FindByID(ctx context.Context, id string) (*model.User, error) {
	return queryOne[model.User](ctx, r.db, `SELECT * FROM users WHERE id = $1`, id)
}

// FindByIDForUpdate locks the user row so concurrent key creation is serialised (FR-U07).
func (r *UserRepository) FindByIDForUpdate(ctx context.Context, id string) (*model.User, error) {
	return queryOne[model.User](ctx, r.db, `SELECT * FROM users WHERE id = $1 FOR UPDATE`, id)
}

func (r *UserRepository) FindByUsername(ctx context.Context, username string) (*model.User, error) {
	return queryOne[model.User](ctx, r.db, `SELECT * FROM users WHERE username = $1`, username)
}

func (r *UserRepository) Count(ctx context.Context) (int64, error) {
	return queryValue[int64](ctx, r.db, `SELECT COUNT(*) FROM users`)
}

func (r *UserRepository) SetPersonalBucket(ctx context.Context, userID, bucket string) error {
	_, err := exec(ctx, r.db, `UPDATE users SET personal_bucket = $1 WHERE id = $2`, bucket, userID)
	return err
}

func (r *UserRepository) List(ctx context.Context, limit, offset int) ([]model.UserResponse, error) {
	return queryAll[model.UserResponse](ctx, r.db, `
		SELECT u.id, u.username, u.email, u.phone, u.role, u.personal_bucket, u.created_at,
		       (SELECT COUNT(*) FROM api_keys k WHERE k.user_id = u.id AND k.revoked_at IS NULL) AS active_keys
		FROM users u ORDER BY u.created_at, u.id LIMIT $1 OFFSET $2`, limit, offset)
}

func (r *UserRepository) Delete(ctx context.Context, id string) error {
	_, err := exec(ctx, r.db, `DELETE FROM users WHERE id = $1`, id)
	return err
}
