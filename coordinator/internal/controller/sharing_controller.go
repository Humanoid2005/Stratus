package controller

import (
	"net/http"

	"github.com/humanoid/mini-cloud-store/coordinator/internal/model"
	"github.com/humanoid/mini-cloud-store/coordinator/internal/service"
)

// SharingController lists and changes who can access a bucket or a single file.
type SharingController struct {
	sharing *service.SharingService
}

func NewSharingController(sharing *service.SharingService) *SharingController {
	return &SharingController{sharing: sharing}
}

func (c *SharingController) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /coord/buckets/{name}/permissions", c.bucketShares)
	mux.HandleFunc("POST /coord/buckets/{name}/permissions", c.shareBucket)
	mux.HandleFunc("GET /coord/objects/{id}/permissions", c.fileShares)
	mux.HandleFunc("POST /coord/objects/{id}/permissions", c.shareFile)
	mux.HandleFunc("DELETE /coord/objects/{id}/permissions/{userId}", c.unshareFile)
}

func (c *SharingController) bucketShares(w http.ResponseWriter, r *http.Request) {
	shares, err := c.sharing.BucketShares(r.Context(), r.PathValue("name"))
	respond(w, http.StatusOK, shares, err)
}

func (c *SharingController) shareBucket(w http.ResponseWriter, r *http.Request) {
	var req model.ShareRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, err)
		return
	}
	respond(w, http.StatusNoContent, nil, c.sharing.ShareBucket(r.Context(), r.PathValue("name"), req))
}

func (c *SharingController) fileShares(w http.ResponseWriter, r *http.Request) {
	shares, err := c.sharing.FileShares(r.Context(), actor(r), r.PathValue("id"))
	respond(w, http.StatusOK, shares, err)
}

func (c *SharingController) shareFile(w http.ResponseWriter, r *http.Request) {
	var req model.ShareRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, err)
		return
	}
	respond(w, http.StatusNoContent, nil, c.sharing.ShareFile(r.Context(), actor(r), r.PathValue("id"), req))
}

func (c *SharingController) unshareFile(w http.ResponseWriter, r *http.Request) {
	err := c.sharing.UnshareFile(r.Context(), actor(r), r.PathValue("id"), r.PathValue("userId"))
	respond(w, http.StatusNoContent, nil, err)
}

// actor reads the acting user that the Request Service passes along.
func actor(r *http.Request) model.Actor {
	q := r.URL.Query()
	return model.Actor{UserID: q.Get("acting_user_id"), Role: model.Role(q.Get("acting_role"))}
}
