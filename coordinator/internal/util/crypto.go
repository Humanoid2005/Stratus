// Package util holds small helpers shared across the coordinator.
package util

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
)

// APIKeyPrefix makes leaked keys easy to recognise.
const APIKeyPrefix = "mdcs_"

// Sha256Hex returns the lowercase hex SHA-256 of data.
func Sha256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// GenerateAPIKey returns 32 CSPRNG bytes, base64url-encoded, with the mdcs_ prefix (FR-S01).
func GenerateAPIKey() string {
	buf := make([]byte, 32)
	_, _ = rand.Read(buf)
	return APIKeyPrefix + base64.RawURLEncoding.EncodeToString(buf)
}

// SessionTokenPrefix distinguishes web login sessions from API keys.
const SessionTokenPrefix = "mdcss_"

// GenerateSessionToken returns 32 CSPRNG bytes for a login session.
func GenerateSessionToken() string {
	buf := make([]byte, 32)
	_, _ = rand.Read(buf)
	return SessionTokenPrefix + base64.RawURLEncoding.EncodeToString(buf)
}

// HashAPIKey (also used for session tokens) is the only form of a key that is stored. Keys are long and random,
// so a fast hash is enough.
func HashAPIKey(raw string) string {
	return Sha256Hex([]byte(raw))
}
