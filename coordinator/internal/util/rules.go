package util

import (
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/humanoid/mini-cloud-store/coordinator/internal/apperror"
)

// Validation rules. The Request Service checks the same rules first; these are the final guard.
var (
	usernamePattern = regexp.MustCompile(`^[A-Za-z0-9_.-]{3,32}$`)
	bucketPattern   = regexp.MustCompile(`^[a-z0-9-]{3,63}$`)
	emailPattern    = regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]+$`)
	// Mobile numbers: optional leading +, then 7-15 digits (spaces and dashes are stripped first).
	phonePattern = regexp.MustCompile(`^\+?[0-9]{7,15}$`)
)

func RequireEmail(email string) error {
	if len(email) > 254 || !emailPattern.MatchString(email) {
		return apperror.BadRequest("a valid email address is required")
	}
	return nil
}

// NormalizePhone strips spaces, dashes and brackets and validates the result.
func NormalizePhone(phone string) (string, error) {
	cleaned := strings.NewReplacer(" ", "", "-", "", "(", "", ")", "").Replace(phone)
	if !phonePattern.MatchString(cleaned) {
		return "", apperror.BadRequest("a valid mobile number is required (7-15 digits, optional +)")
	}
	return cleaned, nil
}

const (
	maxMetadataKey   = 128
	maxMetadataValue = 1024
	maxObjectName    = 1024
)

func RequireUsername(username string) error {
	if !usernamePattern.MatchString(username) {
		return apperror.BadRequest("username must be 3-32 characters: letters, digits, '_', '.', '-'")
	}
	return nil
}

// Password limits: at least 8 characters, and at most 72 bytes because bcrypt only hashes the
// first 72 bytes (longer input is rejected by the bcrypt library).
const (
	minPasswordChars = 8
	maxPasswordBytes = 72
)

// RequirePassword checks the length rules and that the password is not one of the account's own
// identifiers (username, email), compared case-insensitively.
func RequirePassword(password string, identifiers ...string) error {
	if utf8.RuneCountInString(password) < minPasswordChars {
		return apperror.BadRequest(fmt.Sprintf("password must be at least %d characters", minPasswordChars))
	}
	if len(password) > maxPasswordBytes {
		return apperror.BadRequest(fmt.Sprintf("password must be at most %d bytes (about %d letters)", maxPasswordBytes, maxPasswordBytes))
	}
	for _, id := range identifiers {
		if id != "" && strings.EqualFold(strings.TrimSpace(id), password) {
			return apperror.BadRequest("password must not be your username or email")
		}
	}
	return nil
}

func RequireBucketName(name string) error {
	if !bucketPattern.MatchString(name) {
		return apperror.BadRequest("bucket name must be 3-63 characters: a-z, 0-9, '-'")
	}
	return nil
}

func RequireObjectName(name string) error {
	if strings.TrimSpace(name) == "" || len(name) > maxObjectName {
		return apperror.BadRequest("object name must be 1-1024 characters")
	}
	return nil
}

// FolderPath trims a leading "/" and adds the trailing "/", so "a/b" and "/a/b/" both become "a/b/".
// It fails for an empty path.
func FolderPath(path string) (string, error) {
	path = strings.TrimLeft(strings.TrimSpace(path), "/")
	if path == "" || strings.Contains(path, "//") || len(path) >= maxObjectName {
		return "", apperror.BadRequest("folder path must be a non-empty path like 'docs/reports/'")
	}
	if !strings.HasSuffix(path, "/") {
		path += "/"
	}
	return path, nil
}

// RequireMetadata checks that custom metadata is flat string-to-string pairs (FR-U29).
func RequireMetadata(metadata map[string]any) (map[string]string, error) {
	result := make(map[string]string, len(metadata))
	for key, value := range metadata {
		if strings.TrimSpace(key) == "" || len(key) > maxMetadataKey {
			return nil, apperror.BadRequest("metadata keys must be 1-128 characters")
		}
		text, ok := value.(string)
		if !ok || len(text) > maxMetadataValue {
			return nil, apperror.BadRequest("metadata value for '" + key + "' must be a string up to 1024 characters")
		}
		result[key] = text
	}
	return result, nil
}
