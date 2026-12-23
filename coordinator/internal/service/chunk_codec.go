package service

import (
	"fmt"
	"strconv"

	"github.com/klauspost/compress/zstd"

	"github.com/humanoid/mini-cloud-store/coordinator/internal/model"
	"github.com/humanoid/mini-cloud-store/coordinator/internal/util"
)

const minCompressionSaving = 0.10

// ChunkCodec turns raw chunk bytes into stored bytes and back: checksums plus adaptive zstd
// (FR-S08, FR-S09). EncodeAll/DecodeAll are safe for concurrent use.
type ChunkCodec struct {
	encoder *zstd.Encoder
	decoder *zstd.Decoder
}

func NewChunkCodec() (*ChunkCodec, error) {
	encoder, err := zstd.NewWriter(nil, zstd.WithEncoderLevel(zstd.SpeedDefault))
	if err != nil {
		return nil, err
	}
	decoder, err := zstd.NewReader(nil)
	if err != nil {
		return nil, err
	}
	return &ChunkCodec{encoder: encoder, decoder: decoder}, nil
}

// Prepare checksums the chunk and keeps a zstd copy only if it is at least 10% smaller.
func (c *ChunkCodec) Prepare(objectID string, idx int, original []byte, compressible bool) model.PreparedChunk {
	stored, codec := original, model.CodecNone
	if compressible && len(original) > 0 {
		compressed := c.encoder.EncodeAll(original, nil)
		if float64(len(compressed)) <= float64(len(original))*(1-minCompressionSaving) {
			stored, codec = compressed, model.CodecZstd
		}
	}
	chunk := model.Chunk{
		ID: objectID + "_" + strconv.Itoa(idx), ObjectID: objectID, Idx: idx, Version: 1,
		Size: len(original), StoredSize: len(stored), Codec: codec,
		Checksum: util.Sha256Hex(original), StoredChecksum: util.Sha256Hex(stored),
	}
	return model.PreparedChunk{Chunk: chunk, StoredBytes: stored}
}

// Restore checks the stored checksum, decompresses if needed and checks the original checksum.
// Any failure means the copy is corrupt (FR-S36).
func (c *ChunkCodec) Restore(chunk model.Chunk, stored []byte) ([]byte, error) {
	if util.Sha256Hex(stored) != chunk.StoredChecksum {
		return nil, fmt.Errorf("stored checksum mismatch for %s", chunk.ID)
	}
	original := stored
	if chunk.Codec == model.CodecZstd {
		decoded, err := c.decoder.DecodeAll(stored, make([]byte, 0, chunk.Size))
		if err != nil {
			return nil, fmt.Errorf("cannot decompress %s: %w", chunk.ID, err)
		}
		original = decoded
	}
	if util.Sha256Hex(original) != chunk.Checksum {
		return nil, fmt.Errorf("checksum mismatch after decoding %s", chunk.ID)
	}
	return original, nil
}
