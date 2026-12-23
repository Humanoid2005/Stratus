package controller

import (
	"net/http"
	"strings"

	"github.com/humanoid/mini-cloud-store/coordinator/internal/model"
	"github.com/humanoid/mini-cloud-store/coordinator/internal/service"
)

// BucketController handles buckets, quotas and permissions.
type BucketController struct {
	buckets     *service.BucketService
	permissions *service.PermissionService
}

func NewBucketController(buckets *service.BucketService, permissions *service.PermissionService) *BucketController {
	return &BucketController{buckets: buckets, permissions: permissions}
}

func (c *BucketController) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /coord/buckets", c.list)
	mux.HandleFunc("PUT /coord/buckets/{name}", c.create)
	mux.HandleFunc("GET /coord/buckets/{name}", c.details)
	mux.HandleFunc("DELETE /coord/buckets/{name}", c.delete)
	mux.HandleFunc("PATCH /coord/buckets/{name}", c.setQuota)
	mux.HandleFunc("PUT /coord/buckets/{name}/permissions/{userId}", c.grant)
	mux.HandleFunc("DELETE /coord/buckets/{name}/permissions/{userId}", c.revoke)
}

func (c *BucketController) list(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	buckets, err := c.buckets.List(r.Context(), q.Get("user_id"))
	if buckets == nil {
		buckets = []model.BucketResponse{}
	}
	respond(w, http.StatusOK, buckets, err)
}

func (c *BucketController) create(w http.ResponseWriter, r *http.Request) {
	bucket, err := c.buckets.Create(r.Context(), r.PathValue("name"), r.URL.Query().Get("owner_id"))
	respond(w, http.StatusCreated, bucket, err)
}

func (c *BucketController) details(w http.ResponseWriter, r *http.Request) {
	bucket, err := c.buckets.Details(r.Context(), r.PathValue("name"), r.URL.Query().Get("user_id"))
	respond(w, http.StatusOK, bucket, err)
}

func (c *BucketController) delete(w http.ResponseWriter, r *http.Request) {
	err := c.buckets.Delete(r.Context(), r.PathValue("name"))
	respond(w, http.StatusNoContent, nil, err)
}

func (c *BucketController) setQuota(w http.ResponseWriter, r *http.Request) {
	var req model.QuotaRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, err)
		return
	}
	bucket, err := c.buckets.SetQuota(r.Context(), r.PathValue("name"), req.QuotaBytes, r.URL.Query().Get("user_id"))
	respond(w, http.StatusOK, bucket, err)
}

func (c *BucketController) grant(w http.ResponseWriter, r *http.Request) {
	var req model.PermissionRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, err)
		return
	}
	bucket, userID := r.PathValue("name"), r.PathValue("userId")
	err := c.permissions.Grant(r.Context(), bucket, userID, req.Permission)
	result := map[string]string{"bucket": bucket, "user_id": userID, "permission": strings.ToUpper(req.Permission)}
	respond(w, http.StatusOK, result, err)
}

func (c *BucketController) revoke(w http.ResponseWriter, r *http.Request) {
	err := c.permissions.Revoke(r.Context(), r.PathValue("name"), r.PathValue("userId"))
	respond(w, http.StatusNoContent, nil, err)
}
