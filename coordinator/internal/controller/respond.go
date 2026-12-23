// Package controller exposes the coordinator's HTTP API: /coord/* for the Request Service and
// /internal/* for workers.
package controller

import (
	"crypto/subtle"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/humanoid/mini-cloud-store/coordinator/internal/apperror"
)

const (
	maxJSONBody      = 1 << 20
	maxInventoryBody = 64 << 20
)

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

// writeError renders an apperror.Error as JSON; anything else becomes a 500 (FR-U30).
func writeError(w http.ResponseWriter, err error) {
	var appErr *apperror.Error
	if errors.As(err, &appErr) {
		writeJSON(w, appErr.Status, map[string]string{"error": appErr.Code, "message": appErr.Message})
		return
	}
	slog.Error("unhandled error", "error", err)
	writeJSON(w, http.StatusInternalServerError,
		map[string]string{"error": "internal_error", "message": "internal server error"})
}

// respond writes body with status, or the error if there is one.
func respond(w http.ResponseWriter, status int, body any, err error) {
	if err != nil {
		writeError(w, err)
		return
	}
	if body == nil {
		w.WriteHeader(status)
		return
	}
	writeJSON(w, status, body)
}

func decodeJSON(w http.ResponseWriter, r *http.Request, target any) error {
	return decodeJSONLimit(w, r, target, maxJSONBody)
}

// decodeJSONLarge allows big bodies such as a worker's full chunk inventory.
func decodeJSONLarge(w http.ResponseWriter, r *http.Request, target any) error {
	return decodeJSONLimit(w, r, target, maxInventoryBody)
}

func decodeJSONLimit(w http.ResponseWriter, r *http.Request, target any, limit int64) error {
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, limit)).Decode(target); err != nil {
		return apperror.BadRequest("invalid JSON body: " + err.Error())
	}
	return nil
}

func queryInt(r *http.Request, key string, fallback int) (int, error) {
	raw := r.URL.Query().Get(key)
	if raw == "" {
		return fallback, nil
	}
	value, err := strconv.Atoi(raw)
	if err != nil {
		return 0, apperror.BadRequest(key + " must be an integer")
	}
	return value, nil
}

// RequireInternalToken protects /coord/ and /internal/ with the shared secret (FR-S04).
func RequireInternalToken(token string, next http.Handler) http.Handler {
	expected := []byte(token)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		protected := strings.HasPrefix(r.URL.Path, "/coord/") || strings.HasPrefix(r.URL.Path, "/internal/")
		if protected && subtle.ConstantTimeCompare(expected, []byte(r.Header.Get("X-Internal-Token"))) != 1 {
			writeJSON(w, http.StatusUnauthorized,
				map[string]string{"error": "unauthorized", "message": "invalid internal token"})
			return
		}
		next.ServeHTTP(w, r)
	})
}
