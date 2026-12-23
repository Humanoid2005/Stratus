package controller

import (
	"net/http"

	"github.com/humanoid/mini-cloud-store/coordinator/internal/model"
	"github.com/humanoid/mini-cloud-store/coordinator/internal/service"
)

// ClusterController handles worker registration, heartbeats and admin views.
type ClusterController struct {
	registry *service.WorkerRegistry
	admin    *service.AdminService
}

func NewClusterController(registry *service.WorkerRegistry, admin *service.AdminService) *ClusterController {
	return &ClusterController{registry: registry, admin: admin}
}

func (c *ClusterController) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /internal/workers/register", c.registerWorker)
	mux.HandleFunc("POST /internal/workers/heartbeat", c.heartbeat)
	mux.HandleFunc("GET /coord/admin/status", c.status)
	mux.HandleFunc("GET /coord/admin/chunk-map", c.chunkMap)
	mux.HandleFunc("GET /coord/admin/buckets", c.buckets)
	mux.HandleFunc("POST /coord/admin/workers/{id}/decommission", c.decommission)
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
}

func (c *ClusterController) registerWorker(w http.ResponseWriter, r *http.Request) {
	var req model.RegisterWorkerRequest
	if err := decodeJSONLarge(w, r, &req); err != nil {
		writeError(w, err)
		return
	}
	respond(w, http.StatusNoContent, nil, c.registry.Register(r.Context(), req))
}

func (c *ClusterController) heartbeat(w http.ResponseWriter, r *http.Request) {
	var req model.HeartbeatRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, err)
		return
	}
	respond(w, http.StatusNoContent, nil, c.registry.Heartbeat(r.Context(), req))
}

func (c *ClusterController) status(w http.ResponseWriter, r *http.Request) {
	status, err := c.admin.Status(r.Context())
	respond(w, http.StatusOK, status, err)
}

func (c *ClusterController) chunkMap(w http.ResponseWriter, r *http.Request) {
	limit, err := queryInt(r, "limit", 200)
	if err != nil {
		writeError(w, err)
		return
	}
	chunks, err := c.admin.ChunkMap(r.Context(), limit)
	respond(w, http.StatusOK, chunks, err)
}

// decommission is called by compose_up.sh after draining a worker when scaling down.
func (c *ClusterController) decommission(w http.ResponseWriter, r *http.Request) {
	respond(w, http.StatusNoContent, nil, c.admin.Decommission(r.Context(), r.PathValue("id")))
}

func (c *ClusterController) buckets(w http.ResponseWriter, r *http.Request) {
	buckets, err := c.admin.BucketOverview(r.Context())
	respond(w, http.StatusOK, buckets, err)
}
