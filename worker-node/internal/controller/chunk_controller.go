package controller

import (
	"io"
	"net/http"
	"strconv"

	"github.com/humanoid/mini-cloud-store/worker-node/internal/apperror"
	"github.com/humanoid/mini-cloud-store/worker-node/internal/service"
)

const maxChunkBody = 64 << 20

// ChunkController handles the internal chunk API called by the Coordinator.
type ChunkController struct {
	workerID string
	chunks   *service.ChunkService
}

func NewChunkController(workerID string, chunks *service.ChunkService) *ChunkController {
	return &ChunkController{workerID: workerID, chunks: chunks}
}

// Register adds the routes to mux.
func (c *ChunkController) Register(mux *http.ServeMux) {
	mux.HandleFunc("PUT /internal/chunks/{id}", c.store)
	mux.HandleFunc("GET /internal/chunks/{id}", c.read)
	mux.HandleFunc("DELETE /internal/chunks/{id}", c.delete)
	mux.HandleFunc("POST /internal/chunks/{id}/verify", c.verify)
	mux.HandleFunc("GET /internal/workers/{workerId}/chunks", c.inventory)
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
}

func (c *ChunkController) store(w http.ResponseWriter, r *http.Request) {
	version, err := strconv.ParseInt(r.Header.Get("X-Chunk-Version"), 10, 64)
	if err != nil {
		writeError(w, apperror.BadRequest("missing or invalid X-Chunk-Version"))
		return
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxChunkBody))
	if err != nil {
		writeError(w, apperror.BadRequest("could not read chunk body"))
		return
	}
	if err := c.chunks.Store(r.PathValue("id"), body, version, r.Header.Get("X-Stored-Checksum")); err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (c *ChunkController) read(w http.ResponseWriter, r *http.Request) {
	chunk, err := c.chunks.Read(r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Length", strconv.Itoa(len(chunk.Data)))
	w.Header().Set("X-Chunk-Version", strconv.FormatInt(chunk.Version, 10))
	_, _ = w.Write(chunk.Data)
}

func (c *ChunkController) delete(w http.ResponseWriter, r *http.Request) {
	if err := c.chunks.Delete(r.PathValue("id")); err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (c *ChunkController) verify(w http.ResponseWriter, r *http.Request) {
	result, err := c.chunks.Verify(r.PathValue("id"), r.URL.Query().Get("expected"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (c *ChunkController) inventory(w http.ResponseWriter, r *http.Request) {
	if r.PathValue("workerId") != c.workerID {
		writeError(w, apperror.NotFound("this is worker "+c.workerID))
		return
	}
	chunks, err := c.chunks.Inventory()
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, chunks)
}
