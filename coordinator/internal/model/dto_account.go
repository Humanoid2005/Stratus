package model

import "time"

// SignUpRequest creates an account (FR-U01).
type SignUpRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Email    string `json:"email"`
	Phone    string `json:"phone"`
}

// LoginRequest starts a session; Login is a username or an email address.
type LoginRequest struct {
	Login    string `json:"login"`
	Password string `json:"password"`
}

// SessionCreated is returned on login. The raw token is only in this response.
type SessionCreated struct {
	Token     string       `json:"token"`
	ExpiresAt time.Time    `json:"expires_at"`
	User      UserResponse `json:"user"`
}

// CreateKeyRequest asks for a new API key; the password is re-checked.
type CreateKeyRequest struct {
	Password string `json:"password"`
}

// UserResponse describes a user. ActiveKeys is only set in admin listings.
type UserResponse struct {
	UserID         string    `db:"id" json:"user_id"`
	Username       string    `db:"username" json:"username"`
	Email          *string   `db:"email" json:"email"`
	Phone          *string   `db:"phone" json:"phone"`
	Role           Role      `db:"role" json:"role"`
	PersonalBucket *string   `db:"personal_bucket" json:"personal_bucket"`
	CreatedAt      time.Time `db:"created_at" json:"created_at"`
	ActiveKeys     *int64    `db:"active_keys" json:"active_keys,omitempty"`
}

// ToResponse converts a user without exposing the password hash.
func (u User) ToResponse() UserResponse {
	return UserResponse{UserID: u.ID, Username: u.Username, Email: u.Email, Phone: u.Phone, Role: u.Role,
		PersonalBucket: u.PersonalBucket, CreatedAt: u.CreatedAt}
}

// APIKeyCreated is returned only when a key is created; the raw key is never shown again (FR-U04).
type APIKeyCreated struct {
	KeyID     string    `json:"key_id"`
	APIKey    string    `json:"api_key"`
	CreatedAt time.Time `json:"created_at"`
}

// APIKeyInfo is a key listing entry: never the key or its hash (FR-U05).
type APIKeyInfo struct {
	KeyID     string     `db:"id" json:"key_id"`
	CreatedAt time.Time  `db:"created_at" json:"created_at"`
	RevokedAt *time.Time `db:"revoked_at" json:"revoked_at"`
}

// TokenRequest carries a session token or API key to verify or revoke.
type TokenRequest struct {
	Token string `json:"token"`
}

// AuthUser is the identity behind a valid session token or API key.
type AuthUser struct {
	UserID   string  `json:"user_id"`
	Username string  `json:"username"`
	Email    *string `json:"email"`
	Role     Role    `json:"role"`
}

// AccessResponse is the bucket a request targets and the caller's permission on it (nil if none).
type AccessResponse struct {
	Bucket     string      `json:"bucket"`
	Permission *Permission `json:"permission"`
}

// BucketResponse describes a bucket, with the caller's permission when known.
type BucketResponse struct {
	Name        string      `db:"name" json:"name"`
	OwnerID     *string     `db:"owner_id" json:"owner_id"`
	CreatedAt   time.Time   `db:"created_at" json:"created_at"`
	QuotaBytes  *int64      `db:"quota_bytes" json:"quota_bytes"`
	UsedBytes   int64       `db:"used_bytes" json:"used_bytes"`
	Permission  *Permission `db:"permission" json:"permission"`
	ObjectCount *int64      `db:"-" json:"object_count,omitempty"`
}

// QuotaRequest: a null quota_bytes means unlimited.
type QuotaRequest struct {
	QuotaBytes *int64 `json:"quota_bytes"`
}

type PermissionRequest struct {
	Permission string `json:"permission"`
}
