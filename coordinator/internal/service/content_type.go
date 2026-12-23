package service

import (
	"mime"
	"net/http"
	"path/filepath"
	"strings"
)

const defaultContentType = "application/octet-stream"

var alreadyCompressed = map[string]bool{
	"image/jpeg": true, "image/png": true, "image/gif": true, "image/webp": true, "image/avif": true,
	"application/zip": true, "application/gzip": true, "application/x-gzip": true,
	"application/x-7z-compressed": true, "application/x-rar-compressed": true, "application/vnd.rar": true,
	"application/x-bzip2": true, "application/x-xz": true, "application/zstd": true,
}

var uncompressedAudio = map[string]bool{"audio/wav": true, "audio/x-wav": true, "audio/wave": true}

// ResolveContentType uses the uploaded type if specific, else guesses from the file name and then
// from the first bytes, else falls back to application/octet-stream (FR-S10).
func ResolveContentType(provided, fileName string, firstBytes []byte) string {
	if provided != "" && !strings.EqualFold(provided, defaultContentType) {
		return provided
	}
	if byName := mime.TypeByExtension(filepath.Ext(fileName)); byName != "" {
		return byName
	}
	if len(firstBytes) > 0 {
		return http.DetectContentType(firstBytes)
	}
	return defaultContentType
}

// IsCompressible skips media and archive formats that are already compressed (FR-S08 step 1).
func IsCompressible(contentType string) bool {
	mediaType, _, _ := strings.Cut(strings.ToLower(contentType), ";")
	mediaType = strings.TrimSpace(mediaType)
	if alreadyCompressed[mediaType] || strings.HasPrefix(mediaType, "video/") {
		return false
	}
	return !strings.HasPrefix(mediaType, "audio/") || uncompressedAudio[mediaType]
}
