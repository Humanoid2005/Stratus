package util

import (
	"encoding/base64"
	"strings"
	"time"

	"github.com/humanoid/mini-cloud-store/coordinator/internal/apperror"
)

// PageCursor marks the last item of a page: base64url of "created_at|id" (FR-U26).
type PageCursor struct {
	CreatedAt time.Time
	ID        string
}

// Encode returns the opaque cursor string sent to clients.
func (c PageCursor) Encode() string {
	raw := c.CreatedAt.UTC().Format(time.RFC3339Nano) + "|" + c.ID
	return base64.RawURLEncoding.EncodeToString([]byte(raw))
}

// DecodeCursor parses a cursor string; empty input returns nil.
func DecodeCursor(value string) (*PageCursor, error) {
	if value == "" {
		return nil, nil
	}
	raw, err := base64.RawURLEncoding.DecodeString(value)
	if err != nil {
		return nil, apperror.BadRequest("invalid cursor")
	}
	at, id, found := strings.Cut(string(raw), "|")
	createdAt, err := time.Parse(time.RFC3339Nano, at)
	if !found || err != nil {
		return nil, apperror.BadRequest("invalid cursor")
	}
	return &PageCursor{CreatedAt: createdAt, ID: id}, nil
}
