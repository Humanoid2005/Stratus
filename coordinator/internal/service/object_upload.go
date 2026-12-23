package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math"
	"strings"

	"github.com/humanoid/mini-cloud-store/coordinator/internal/apperror"
	"github.com/humanoid/mini-cloud-store/coordinator/internal/model"
	"github.com/humanoid/mini-cloud-store/coordinator/internal/repository"
	"github.com/humanoid/mini-cloud-store/coordinator/internal/util"
)

// ObjectUploader streams an upload into 1 MB chunks, stores each on rf workers and then
// completes the object (FR-U16 to FR-U20, FR-S05 to FR-S12).
type ObjectUploader struct {
	store     *repository.Store
	lifecycle *ObjectLifecycle
	codec     *ChunkCodec
	writer    *ReplicaWriter
	buckets   *BucketService
	rf        int
	chunkSize int
}

func NewObjectUploader(store *repository.Store, lifecycle *ObjectLifecycle, codec *ChunkCodec,
	writer *ReplicaWriter, buckets *BucketService, rf, chunkSize int) *ObjectUploader {
	return &ObjectUploader{store: store, lifecycle: lifecycle, codec: codec, writer: writer,
		buckets: buckets, rf: rf, chunkSize: chunkSize}
}

// Upload stores the body and returns the new object's ID. On failure everything written is removed.
func (u *ObjectUploader) Upload(ctx context.Context, cmd model.UploadCommand, body io.Reader) (string, error) {
	if err := util.RequireObjectName(cmd.Name); err != nil {
		return "", err
	}
	remainingQuota, err := u.buckets.RemainingQuota(ctx, cmd.Bucket)
	if err != nil {
		return "", err
	}
	if cmd.Replace { // the old file's bytes are freed when the new one completes
		if old, err := u.store.Objects.FindCompleteByName(ctx, cmd.Bucket, cmd.Name); err != nil {
			return "", err
		} else if old != nil && remainingQuota <= math.MaxInt64-old.Size { // unlimited stays unlimited
			remainingQuota += old.Size
		}
	}
	first, err := u.readPiece(body)
	if err != nil {
		return "", err
	}
	if strings.HasSuffix(cmd.Name, "/") && len(first) > 0 {
		return "", apperror.BadRequest("a name ending in '/' is a folder and must be uploaded empty")
	}
	contentType := ResolveContentType(cmd.ContentType, cmd.Name, first)
	id, err := u.lifecycle.CreatePending(ctx, cmd, contentType)
	if err != nil {
		return "", err
	}
	if err := u.storeAll(ctx, id, cmd, contentType, first, body, remainingQuota); err != nil {
		slog.Warn("upload failed, cleaning up", "object", id, "error", err)
		if purgeErr := u.lifecycle.Purge(context.WithoutCancel(ctx), id); purgeErr != nil {
			slog.Error("cleanup failed; pending cleanup will retry", "object", id, "error", purgeErr)
		}
		return "", err
	}
	return id, nil
}

func (u *ObjectUploader) storeAll(ctx context.Context, id string, cmd model.UploadCommand, contentType string,
	piece []byte, body io.Reader, remainingQuota int64) error {
	compressible := IsCompressible(contentType)
	digest := sha256.New()
	var size int64
	idx := 0
	for len(piece) > 0 {
		size += int64(len(piece))
		if size > remainingQuota {
			return apperror.Conflict("upload exceeds the bucket quota")
		}
		digest.Write(piece)
		if err := u.storeChunk(ctx, u.codec.Prepare(id, idx, piece, compressible)); err != nil {
			return err
		}
		idx++
		var err error
		if piece, err = u.readPiece(body); err != nil {
			return err
		}
	}
	replaced, err := u.lifecycle.Complete(ctx, id, cmd, size, hex.EncodeToString(digest.Sum(nil)), idx)
	if err == nil && replaced != "" {
		if purgeErr := u.lifecycle.Purge(context.WithoutCancel(ctx), replaced); purgeErr != nil {
			slog.Error("purging replaced object failed; cleanup will retry", "object", replaced, "error", purgeErr)
		}
	}
	return err
}

// storeChunk writes one chunk to rf distinct workers or fails with 503.
func (u *ObjectUploader) storeChunk(ctx context.Context, prepared model.PreparedChunk) error {
	if err := u.store.Chunks.Insert(ctx, prepared.Chunk); err != nil {
		return err
	}
	written, err := u.writer.Write(ctx, prepared.Payload(), u.rf, nil)
	if err != nil {
		return err
	}
	if len(written) < u.rf {
		return apperror.Unavailable(fmt.Sprintf("could not store %d copies of chunk %d; not enough workers available",
			u.rf, prepared.Chunk.Idx))
	}
	return nil
}

// readPiece reads up to one chunk; an empty slice means the stream ended.
func (u *ObjectUploader) readPiece(body io.Reader) ([]byte, error) {
	buf := make([]byte, u.chunkSize)
	n, err := io.ReadFull(body, buf)
	if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) {
		return nil, apperror.BadRequest("upload stream interrupted: " + err.Error())
	}
	return buf[:n], nil
}
