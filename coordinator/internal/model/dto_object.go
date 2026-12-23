package model

import "time"

// ObjectSummary is one entry of the object listing (FR-U25).
type ObjectSummary struct {
	ObjectID    string    `db:"id" json:"object_id"`
	Name        string    `db:"name" json:"name"`
	Bucket      string    `db:"bucket" json:"bucket"`
	Size        int64     `db:"size" json:"size"`
	ContentType string    `db:"content_type" json:"content_type"`
	CreatedAt   time.Time `db:"created_at" json:"created_at"`
	// SharedBy and SharedAt are set only in the shared-with-me listing (FR-U34).
	SharedBy *string    `db:"shared_by" json:"shared_by,omitempty"`
	SharedAt *time.Time `db:"shared_at" json:"shared_at,omitempty"`
	// Permission is the caller's share on the file (shared-with-me listing only).
	Permission *Permission `db:"permission" json:"permission,omitempty"`
}

// ObjectPage is a page of objects with the cursor for the next page (FR-U26).
type ObjectPage struct {
	Items      []ObjectSummary `json:"items"`
	Count      int             `json:"count"`
	NextCursor *string         `json:"next_cursor"`
	HasMore    bool            `json:"has_more"`
}

// ObjectMetadataResponse is the system and custom metadata of an object (FR-U27).
type ObjectMetadataResponse struct {
	ObjectID    string            `json:"object_id"`
	Name        string            `json:"name"`
	Bucket      string            `json:"bucket"`
	Size        int64             `json:"size"`
	ContentType string            `json:"content_type"`
	Checksum    *string           `json:"checksum"`
	NumChunks   int               `json:"num_chunks"`
	UploadedBy  *string           `json:"uploaded_by"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
	Custom      map[string]string `json:"custom"`
}

// NewObjectMetadata combines an object row with its custom metadata.
func NewObjectMetadata(o StoredObject, custom map[string]string) ObjectMetadataResponse {
	return ObjectMetadataResponse{
		ObjectID: o.ID, Name: o.Name, Bucket: o.Bucket, Size: o.Size, ContentType: o.ContentType,
		Checksum: o.Checksum, NumChunks: o.NumChunks, UploadedBy: o.UploadedBy,
		CreatedAt: o.CreatedAt, UpdatedAt: o.UpdatedAt, Custom: custom,
	}
}
