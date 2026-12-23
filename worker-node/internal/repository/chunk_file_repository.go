// Package repository stores chunk files on local disk.
package repository

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"

	"github.com/humanoid/mini-cloud-store/worker-node/internal/model"
)

const (
	metaSuffix = ".meta"
	tmpSuffix  = ".tmp"
)

// ChunkFileRepository keeps <data-dir>/chunks/<id> (bytes) and <id>.meta ("version:checksum").
type ChunkFileRepository struct {
	dir string
}

// NewChunkFileRepository creates the chunk directory if needed.
func NewChunkFileRepository(dataDir string) (*ChunkFileRepository, error) {
	dir, err := filepath.Abs(filepath.Join(dataDir, "chunks"))
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	return &ChunkFileRepository{dir: dir}, nil
}

// ReadData returns the chunk bytes, or ok=false if the chunk is absent.
func (r *ChunkFileRepository) ReadData(id string) ([]byte, bool, error) {
	data, err := os.ReadFile(r.path(id))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, false, nil
	}
	return data, err == nil, err
}

// ReadMeta returns the sidecar, or ok=false if it is missing or unreadable.
func (r *ChunkFileRepository) ReadMeta(id string) (model.ChunkMeta, bool) {
	raw, err := os.ReadFile(r.path(id) + metaSuffix)
	if err != nil {
		return model.ChunkMeta{}, false
	}
	version, checksum, found := strings.Cut(strings.TrimSpace(string(raw)), ":")
	parsed, err := strconv.ParseInt(version, 10, 64)
	if !found || err != nil {
		return model.ChunkMeta{}, false
	}
	return model.ChunkMeta{Version: parsed, StoredChecksum: checksum}, true
}

// Write stores data then metadata, each via temp file, fsync and atomic rename (FR-S33).
func (r *ChunkFileRepository) Write(id string, data []byte, meta model.ChunkMeta) error {
	if err := atomicWrite(r.path(id), data); err != nil {
		return err
	}
	line := fmt.Sprintf("%d:%s", meta.Version, meta.StoredChecksum)
	if err := atomicWrite(r.path(id)+metaSuffix, []byte(line)); err != nil {
		return err
	}
	syncDir(r.dir)
	return nil
}

// Delete removes a chunk and its sidecar; a missing chunk is not an error.
func (r *ChunkFileRepository) Delete(id string) error {
	for _, file := range []string{r.path(id), r.path(id) + metaSuffix} {
		if err := os.Remove(file); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
	}
	return nil
}

// SizeOf returns the chunk's size on disk, or 0 if absent.
func (r *ChunkFileRepository) SizeOf(id string) int64 {
	info, err := os.Stat(r.path(id))
	if err != nil {
		return 0
	}
	return info.Size()
}

// ListIDs returns the IDs of all stored chunks.
func (r *ChunkFileRepository) ListIDs() ([]string, error) {
	entries, err := os.ReadDir(r.dir)
	if err != nil {
		return nil, err
	}
	ids := make([]string, 0, len(entries))
	for _, entry := range entries {
		name := entry.Name()
		if !entry.IsDir() && !strings.HasSuffix(name, metaSuffix) && !strings.HasSuffix(name, tmpSuffix) {
			ids = append(ids, name)
		}
	}
	return ids, nil
}

// DeleteTempFiles removes temp files left behind by writes interrupted by a crash.
func (r *ChunkFileRepository) DeleteTempFiles() error {
	entries, err := os.ReadDir(r.dir)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if strings.HasSuffix(entry.Name(), tmpSuffix) {
			_ = os.Remove(filepath.Join(r.dir, entry.Name()))
		}
	}
	return nil
}

// DiskSpace returns the total and usable bytes of the file system holding the chunks.
func (r *ChunkFileRepository) DiskSpace() (total, usable int64) {
	var stat syscall.Statfs_t
	if err := syscall.Statfs(r.dir, &stat); err != nil {
		return 0, 0
	}
	blockSize := uint64(stat.Bsize)
	return int64(stat.Blocks * blockSize), int64(stat.Bavail * blockSize)
}

func (r *ChunkFileRepository) path(id string) string {
	return filepath.Join(r.dir, id)
}

func atomicWrite(target string, data []byte) error {
	tmp := target + tmpSuffix
	file, err := os.OpenFile(tmp, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	if _, err := file.Write(data); err != nil {
		file.Close()
		return err
	}
	if err := file.Sync(); err != nil {
		file.Close()
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	return os.Rename(tmp, target)
}

// syncDir makes the renames durable; some file systems do not support it, which is fine.
func syncDir(dir string) {
	if handle, err := os.Open(dir); err == nil {
		_ = handle.Sync()
		handle.Close()
	}
}
