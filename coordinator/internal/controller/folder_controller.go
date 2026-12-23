package controller

import (
	"log/slog"
	"mime"
	"net/http"

	"github.com/humanoid/mini-cloud-store/coordinator/internal/model"
	"github.com/humanoid/mini-cloud-store/coordinator/internal/service"
)

// FolderController handles renaming and moving files and folders, deleting and zipping folders,
// and folder sharing. Folder paths travel as query params because they contain "/".
type FolderController struct {
	folders  *service.FolderService
	archiver *service.FolderArchiver
	sharing  *service.SharingService
	query    *service.ObjectQuery
}

func NewFolderController(folders *service.FolderService, archiver *service.FolderArchiver,
	sharing *service.SharingService, query *service.ObjectQuery) *FolderController {
	return &FolderController{folders: folders, archiver: archiver, sharing: sharing, query: query}
}

func (c *FolderController) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /coord/objects/{id}/move", c.moveObject)
	mux.HandleFunc("POST /coord/folders/move", c.moveFolder)
	mux.HandleFunc("DELETE /coord/folders", c.deleteFolder)
	mux.HandleFunc("GET /coord/folders/archive", c.archive)
	mux.HandleFunc("GET /coord/folders/shared", c.sharedFolders)
	mux.HandleFunc("GET /coord/folders/permissions", c.folderShares)
	mux.HandleFunc("POST /coord/folders/permissions", c.shareFolder)
	mux.HandleFunc("DELETE /coord/folders/permissions/{userId}", c.unshareFolder)
}

func (c *FolderController) moveObject(w http.ResponseWriter, r *http.Request) {
	var req model.MoveObjectRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, err)
		return
	}
	if err := c.folders.MoveObject(r.Context(), r.PathValue("id"), req); err != nil {
		writeError(w, err)
		return
	}
	result, err := c.query.Metadata(r.Context(), r.PathValue("id"))
	respond(w, http.StatusOK, result, err)
}

func (c *FolderController) moveFolder(w http.ResponseWriter, r *http.Request) {
	var req model.MoveFolderRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, err)
		return
	}
	result, err := c.folders.MoveFolder(r.Context(), req)
	respond(w, http.StatusOK, result, err)
}

func (c *FolderController) deleteFolder(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	result, err := c.folders.DeleteFolder(r.Context(), q.Get("bucket"), q.Get("path"))
	respond(w, http.StatusOK, result, err)
}

// archive checks every file before writing headers, then streams the zip (no Content-Length).
func (c *FolderController) archive(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	plan, err := c.archiver.Plan(r.Context(), q.Get("bucket"), q.Get("path"))
	if err != nil {
		writeError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": plan.FileName}))
	w.WriteHeader(http.StatusOK)
	if err := c.archiver.Stream(r.Context(), plan, w); err != nil {
		slog.Error("folder download aborted mid-stream", "folder", q.Get("path"), "error", err)
		panic(http.ErrAbortHandler)
	}
}

func (c *FolderController) sharedFolders(w http.ResponseWriter, r *http.Request) {
	folders, err := c.sharing.SharedFolders(r.Context(), r.URL.Query().Get("user_id"))
	respond(w, http.StatusOK, folders, err)
}

func (c *FolderController) folderShares(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	shares, err := c.sharing.FolderShares(r.Context(), actor(r), q.Get("bucket"), q.Get("path"))
	respond(w, http.StatusOK, shares, err)
}

func (c *FolderController) shareFolder(w http.ResponseWriter, r *http.Request) {
	var req model.ShareRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, err)
		return
	}
	q := r.URL.Query()
	respond(w, http.StatusNoContent, nil, c.sharing.ShareFolder(r.Context(), actor(r), q.Get("bucket"), q.Get("path"), req))
}

func (c *FolderController) unshareFolder(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	err := c.sharing.UnshareFolder(r.Context(), actor(r), q.Get("bucket"), q.Get("path"), r.PathValue("userId"))
	respond(w, http.StatusNoContent, nil, err)
}
