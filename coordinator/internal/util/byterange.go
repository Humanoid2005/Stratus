package util

import (
	"strconv"
	"strings"

	"github.com/humanoid/mini-cloud-store/coordinator/internal/apperror"
)

// ByteRange is an inclusive range from a "Range: bytes=..." header (FR-U22).
type ByteRange struct {
	Start int64
	End   int64
}

// Length is the number of bytes in the range.
func (r ByteRange) Length() int64 { return r.End - r.Start + 1 }

// ParseRange supports "bytes=a-b", "bytes=a-" and "bytes=-n". An empty header returns nil.
func ParseRange(header string, size int64) (*ByteRange, error) {
	if strings.TrimSpace(header) == "" {
		return nil, nil
	}
	spec, ok := strings.CutPrefix(header, "bytes=")
	if !ok || strings.Contains(spec, ",") {
		return nil, apperror.RangeNotSatisfiable("unsupported Range header")
	}
	first, last, found := strings.Cut(strings.TrimSpace(spec), "-")
	if !found {
		return nil, apperror.RangeNotSatisfiable("malformed Range header")
	}
	var start, end int64
	if first == "" {
		suffix, err := strconv.ParseInt(last, 10, 64)
		if err != nil {
			return nil, apperror.RangeNotSatisfiable("malformed Range header")
		}
		start, end = max(0, size-suffix), size-1
	} else {
		var err error
		if start, err = strconv.ParseInt(first, 10, 64); err != nil {
			return nil, apperror.RangeNotSatisfiable("malformed Range header")
		}
		end = size - 1
		if last != "" {
			parsed, err := strconv.ParseInt(last, 10, 64)
			if err != nil {
				return nil, apperror.RangeNotSatisfiable("malformed Range header")
			}
			end = min(parsed, size-1)
		}
	}
	if size == 0 || start > end || start >= size {
		return nil, apperror.RangeNotSatisfiable("range outside object size " + strconv.FormatInt(size, 10))
	}
	return &ByteRange{Start: start, End: end}, nil
}
