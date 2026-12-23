package model

import "time"

// MoveObjectRequest renames a file and/or moves it to another bucket (FR-U37). Empty fields keep
// the current value.
type MoveObjectRequest struct {
	Bucket string `json:"bucket"`
	Name   string `json:"name"`
}

// MoveFolderRequest renames or moves every object under Path (FR-U38). Paths end in "/".
type MoveFolderRequest struct {
	Bucket       string `json:"bucket"`
	Path         string `json:"path"`
	TargetBucket string `json:"target_bucket"`
	TargetPath   string `json:"target_path"`
}

// FolderResult reports how many objects a folder operation touched.
type FolderResult struct {
	Bucket  string `json:"bucket"`
	Path    string `json:"path"`
	Objects int64  `json:"objects"`
}

// SharedFolder is a folder shared with the caller, for "Shared with me" (FR-U40).
type SharedFolder struct {
	Bucket     string     `db:"bucket" json:"bucket"`
	Path       string     `db:"path" json:"path"`
	Permission Permission `db:"permission" json:"permission"`
	SharedBy   *string    `db:"shared_by" json:"shared_by"`
	SharedAt   time.Time  `db:"shared_at" json:"shared_at"`
}
