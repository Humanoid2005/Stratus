package service

import (
	"archive/zip"
	"context"
	"io"
	"strings"
	"time"

	"github.com/humanoid/mini-cloud-store/coordinator/internal/apperror"
	"github.com/humanoid/mini-cloud-store/coordinator/internal/repository"
	"github.com/humanoid/mini-cloud-store/coordinator/internal/util"
)

// ArchivePlan is a folder ready to be streamed as a zip; every file's chunks were checked first.
type ArchivePlan struct {
	// FileName is the zip's download name, e.g. "reports.zip".
	FileName string
	root     string
	path     string
	entries  []archiveEntry
}

type archiveEntry struct {
	name     string
	modified time.Time
	plan     *DownloadPlan // nil for a folder marker
	store    bool          // already-compressed content is stored, not deflated again
}

// FolderArchiver downloads a folder as one zip file (FR-U41).
type FolderArchiver struct {
	store      *repository.Store
	downloader *ObjectDownloader
}

func NewFolderArchiver(store *repository.Store, downloader *ObjectDownloader) *FolderArchiver {
	return &FolderArchiver{store: store, downloader: downloader}
}

// Plan returns 404 for an empty or unknown folder and 503 if any file has no readable copy, so the
// status is right before the zip starts streaming.
func (a *FolderArchiver) Plan(ctx context.Context, bucket, path string) (*ArchivePlan, error) {
	path, err := util.FolderPath(path)
	if err != nil {
		return nil, err
	}
	objects, err := a.store.Folders.ListUnder(ctx, bucket, path)
	if err != nil {
		return nil, err
	}
	if len(objects) == 0 {
		return nil, apperror.NotFound("folder not found: " + bucket + "/" + path)
	}
	root := path[strings.LastIndex(strings.TrimSuffix(path, "/"), "/")+1:] // "a/b/" → "b/"
	plan := &ArchivePlan{FileName: strings.TrimSuffix(root, "/") + ".zip", root: root, path: path}
	for _, object := range objects {
		entry := archiveEntry{name: root + strings.TrimPrefix(object.Name, path), modified: object.UpdatedAt}
		if !strings.HasSuffix(object.Name, "/") {
			if entry.plan, err = a.downloader.Plan(ctx, object.ID, ""); err != nil {
				return nil, err
			}
			entry.store = !IsCompressible(object.ContentType)
		}
		plan.entries = append(plan.entries, entry)
	}
	return plan, nil
}

// Stream writes the zip. Folder markers become directory entries so empty folders survive.
func (a *FolderArchiver) Stream(ctx context.Context, plan *ArchivePlan, out io.Writer) error {
	archive := zip.NewWriter(out)
	for _, entry := range plan.entries {
		header := &zip.FileHeader{Name: entry.name, Method: zip.Deflate, Modified: entry.modified}
		if entry.plan == nil || entry.store {
			header.Method = zip.Store
		}
		writer, err := archive.CreateHeader(header)
		if err != nil {
			return err
		}
		if entry.plan != nil {
			if err := a.downloader.Stream(ctx, entry.plan, writer); err != nil {
				return err
			}
		}
	}
	return archive.Close()
}
