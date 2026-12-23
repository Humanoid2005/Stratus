package service

import (
	"context"
	"io"

	"github.com/humanoid/mini-cloud-store/coordinator/internal/apperror"
	"github.com/humanoid/mini-cloud-store/coordinator/internal/model"
	"github.com/humanoid/mini-cloud-store/coordinator/internal/repository"
	"github.com/humanoid/mini-cloud-store/coordinator/internal/util"
)

// DownloadPlan is everything needed to stream an object, checked before any byte is sent.
type DownloadPlan struct {
	Object    model.StoredObject
	Range     *util.ByteRange // nil for the whole object
	chunks    []model.Chunk
	locations map[string][]model.ReplicaLocation
	chunkSize int64
}

// Length is the number of bytes that will be sent.
func (p DownloadPlan) Length() int64 {
	if p.Range != nil {
		return p.Range.Length()
	}
	return p.Object.Size
}

// ObjectDownloader reads objects back from workers (FR-U21 to FR-U23, FR-S28, FR-S30).
type ObjectDownloader struct {
	store     *repository.Store
	fetcher   *ChunkFetcher
	chunkSize int64
}

func NewObjectDownloader(store *repository.Store, fetcher *ChunkFetcher, chunkSize int) *ObjectDownloader {
	return &ObjectDownloader{store: store, fetcher: fetcher, chunkSize: int64(chunkSize)}
}

// Plan returns 404 for unknown objects, 416 for bad ranges and 503 if any needed chunk has no
// copy that could be read, so the response status is right before streaming starts.
func (d *ObjectDownloader) Plan(ctx context.Context, objectID, rangeHeader string) (*DownloadPlan, error) {
	object, err := d.store.Objects.FindComplete(ctx, objectID)
	if err != nil || object == nil {
		return nil, firstErr(err, apperror.NotFound("object not found"))
	}
	byteRange, err := util.ParseRange(rangeHeader, object.Size)
	if err != nil {
		return nil, err
	}
	chunks, err := d.store.Chunks.FindByObject(ctx, objectID)
	if err != nil {
		return nil, err
	}
	locations, err := d.store.Replicas.LocationsForObject(ctx, objectID)
	if err != nil {
		return nil, err
	}
	plan := &DownloadPlan{Object: *object, Range: byteRange, locations: map[string][]model.ReplicaLocation{},
		chunkSize: d.chunkSize}
	for _, location := range locations {
		plan.locations[location.ChunkID] = append(plan.locations[location.ChunkID], location)
	}
	plan.chunks = plan.neededChunks(chunks)
	for _, chunk := range plan.chunks {
		if len(readOrder(chunk, plan.locations[chunk.ID])) == 0 {
			return nil, apperror.Unavailable("no valid replica available for chunk " + chunk.ID)
		}
	}
	return plan, nil
}

// Stream writes the planned bytes in order. A failure mid-stream aborts the response.
func (d *ObjectDownloader) Stream(ctx context.Context, plan *DownloadPlan, out io.Writer) error {
	for _, chunk := range plan.chunks {
		data, err := d.fetcher.Fetch(ctx, chunk, plan.locations[chunk.ID])
		if err != nil {
			return err
		}
		if _, err := out.Write(plan.slice(chunk, data)); err != nil {
			return err
		}
	}
	return nil
}

// neededChunks keeps only the chunks that overlap the requested range.
func (p DownloadPlan) neededChunks(chunks []model.Chunk) []model.Chunk {
	if p.Range == nil {
		return chunks
	}
	first, last := int(p.Range.Start/p.chunkSize), int(p.Range.End/p.chunkSize)
	var needed []model.Chunk
	for _, chunk := range chunks {
		if chunk.Idx >= first && chunk.Idx <= last {
			needed = append(needed, chunk)
		}
	}
	return needed
}

// slice trims the first and last chunk to the requested range.
func (p DownloadPlan) slice(chunk model.Chunk, data []byte) []byte {
	if p.Range == nil {
		return data
	}
	chunkStart := int64(chunk.Idx) * p.chunkSize
	from := max(0, p.Range.Start-chunkStart)
	to := min(int64(len(data)), p.Range.End-chunkStart+1)
	return data[from:to]
}
