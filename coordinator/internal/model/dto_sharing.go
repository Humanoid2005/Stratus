package model

import "time"

// ShareRequest grants access to a user identified by username or email.
type ShareRequest struct {
	User       string `json:"user"`
	Permission string `json:"permission"`
}

// ShareEntry is one user's access to a bucket or a file.
type ShareEntry struct {
	UserID     string     `db:"user_id" json:"user_id"`
	Username   string     `db:"username" json:"username"`
	Email      *string    `db:"email" json:"email"`
	Permission Permission `db:"permission" json:"permission"`
	CreatedAt  *time.Time `db:"created_at" json:"created_at,omitempty"`
}

// Actor is the signed-in user performing a sharing action.
type Actor struct {
	UserID string
	Role   Role
}

// HigherPermission returns the stronger of two optional permissions.
func HigherPermission(a, b *Permission) *Permission {
	switch {
	case a == nil:
		return b
	case b == nil:
		return a
	case a.Allows(*b):
		return a
	default:
		return b
	}
}
