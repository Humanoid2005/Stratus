// Package controller exposes the worker's internal HTTP API.
package controller

import (
	"crypto/subtle"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/humanoid/mini-cloud-store/worker-node/internal/apperror"
)

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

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

// RequireInternalToken rejects /internal/ calls without the shared secret (FR-S04).
func RequireInternalToken(token string, next http.Handler) http.Handler {
	expected := []byte(token)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/internal/") &&
			subtle.ConstantTimeCompare(expected, []byte(r.Header.Get("X-Internal-Token"))) != 1 {
			writeJSON(w, http.StatusUnauthorized,
				map[string]string{"error": "unauthorized", "message": "invalid internal token"})
			return
		}
		next.ServeHTTP(w, r)
	})
}
