package controller

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log/slog"
	"mime"
	"net/http"
	"path"
	"strconv"

	"github.com/humanoid/mini-cloud-store/coordinator/internal/apperror"
	"github.com/humanoid/mini-cloud-store/coordinator/internal/model"
	"github.com/humanoid/mini-cloud-store/coordinator/internal/service"
	"github.com/humanoid/mini-cloud-store/coordinator/internal/util"
)

// ObjectController handles upload, download, delete, listing and metadata.
type ObjectController struct {
	uploader   *service.ObjectUploader
	downloader *service.ObjectDownloader
	lifecycle  *service.ObjectLifecycle
	query      *service.ObjectQuery
}

func NewObjectController(uploader *service.ObjectUploader, downloader *service.ObjectDownloader,
	lifecycle *service.ObjectLifecycle, query *service.ObjectQuery) *ObjectController {
	return &ObjectController{uploader: uploader, downloader: downloader, lifecycle: lifecycle, query: query}
}

func (c *ObjectController) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /coord/objects", c.upload)
	mux.HandleFunc("GET /coord/objects", c.list)
	mux.HandleFunc("GET /coord/objects/{id}/data", c.download)
	mux.HandleFunc("DELETE /coord/objects/{id}", c.delete)
	mux.HandleFunc("GET /coord/objects/{id}/metadata", c.metadata)
	mux.HandleFunc("PATCH /coord/objects/{id}/metadata", c.patchMetadata)
}

// upload reads the raw body as the object; details come in query params and the
// X-Object-Metadata header (base64url JSON).
func (c *ObjectController) upload(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	metadata, err := decodeMetadataHeader(r.Header.Get("X-Object-Metadata"))
	if err != nil {
		writeError(w, err)
		return
	}
	cmd := model.UploadCommand{Bucket: q.Get("bucket"), Name: q.Get("name"), ContentType: q.Get("content_type"),
		UploadedBy: q.Get("uploaded_by"), Metadata: metadata, Replace: q.Get("replace") == "true"}
	id, err := c.uploader.Upload(r.Context(), cmd, r.Body)
	if err != nil {
		writeError(w, err)
		return
	}
	result, err := c.query.Metadata(r.Context(), id)
	respond(w, http.StatusCreated, result, err)
}

func (c *ObjectController) list(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit, err := queryInt(r, "limit", 0)
	if err != nil {
		writeError(w, err)
		return
	}
	page, err := c.query.List(r.Context(), service.ListRequest{UserID: q.Get("user_id"), Shared: q.Get("shared") == "true", Bucket: q.Get("bucket"), Prefix: q.Get("prefix"), Cursor: q.Get("cursor"),
		Limit: limit})
	respond(w, http.StatusOK, page, err)
}

// download checks everything before writing headers, then streams chunk by chunk (FR-S07).
// inline=true asks the browser to show the file (previews, FR-U44) instead of saving it.
func (c *ObjectController) download(w http.ResponseWriter, r *http.Request) {
	plan, err := c.downloader.Plan(r.Context(), r.PathValue("id"), r.Header.Get("Range"))
	if err != nil {
		writeError(w, err)
		return
	}
	h := w.Header()
	h.Set("Content-Type", plan.Object.ContentType)
	h.Set("Content-Length", strconv.FormatInt(plan.Length(), 10))
	disposition := "attachment"
	if r.URL.Query().Get("inline") == "true" {
		disposition = "inline"
	}
	h.Set("Content-Disposition", mime.FormatMediaType(disposition, map[string]string{"filename": path.Base(plan.Object.Name)}))
	h.Set("Accept-Ranges", "bytes")
	if plan.Object.Checksum != nil {
		h.Set("ETag", `"`+*plan.Object.Checksum+`"`) // FR-S40
	}
	status := http.StatusOK
	if plan.Range != nil {
		status = http.StatusPartialContent
		h.Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", plan.Range.Start, plan.Range.End, plan.Object.Size))
	}
	w.WriteHeader(status)
	if err := c.downloader.Stream(r.Context(), plan, w); err != nil {
		// Headers are already sent; aborting the connection tells the client the body is incomplete.
		slog.Error("download aborted mid-stream", "object", plan.Object.ID, "error", err)
		panic(http.ErrAbortHandler)
	}
}

func (c *ObjectController) delete(w http.ResponseWriter, r *http.Request) {
	err := c.lifecycle.Delete(r.Context(), r.PathValue("id"))
	respond(w, http.StatusNoContent, nil, err)
}

func (c *ObjectController) metadata(w http.ResponseWriter, r *http.Request) {
	result, err := c.query.Metadata(r.Context(), r.PathValue("id"))
	respond(w, http.StatusOK, result, err)
}

func (c *ObjectController) patchMetadata(w http.ResponseWriter, r *http.Request) {
	var raw map[string]any
	if err := decodeJSON(w, r, &raw); err != nil {
		writeError(w, err)
		return
	}
	result, err := c.query.PatchMetadata(r.Context(), r.PathValue("id"), raw)
	respond(w, http.StatusOK, result, err)
}

func decodeMetadataHeader(header string) (map[string]string, error) {
	if header == "" {
		return map[string]string{}, nil
	}
	raw, err := base64.RawURLEncoding.DecodeString(header)
	if err != nil {
		return nil, apperror.BadRequest("X-Object-Metadata must be base64url-encoded JSON")
	}
	var values map[string]any
	if err := json.Unmarshal(raw, &values); err != nil {
		return nil, apperror.BadRequest("metadata must be a JSON object")
	}
	return util.RequireMetadata(values)
}
