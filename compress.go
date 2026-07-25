package nbt

import (
	"bytes"
	"compress/gzip"
	"compress/zlib"
	"fmt"
	"io"
)

// Compression identifies an NBT container compression format.
type Compression int

const (
	// Uncompressed is raw NBT with no compression wrapper.
	Uncompressed Compression = iota
	// Gzip is gzip-compressed NBT (common for level.dat, player data).
	Gzip
	// Zlib is zlib-compressed NBT (common in region/chunk payloads).
	Zlib
)

// DetectCompression inspects the first bytes of data.
func DetectCompression(data []byte) Compression {
	if len(data) >= 2 && data[0] == 0x1f && data[1] == 0x8b {
		return Gzip
	}
	if len(data) >= 2 && data[0] == 0x78 &&
		(data[1] == 0x01 || data[1] == 0x9c || data[1] == 0xda || data[1] == 0x5e) {
		return Zlib
	}
	return Uncompressed
}

// Decompress returns uncompressed NBT bytes, auto-detecting gzip/zlib.
func Decompress(data []byte) ([]byte, Compression, error) {
	switch DetectCompression(data) {
	case Gzip:
		r, err := gzip.NewReader(bytes.NewReader(data))
		if err != nil {
			return nil, Gzip, err
		}
		defer r.Close()
		out, err := io.ReadAll(r)
		return out, Gzip, err
	case Zlib:
		r, err := zlib.NewReader(bytes.NewReader(data))
		if err != nil {
			return nil, Zlib, err
		}
		defer r.Close()
		out, err := io.ReadAll(r)
		return out, Zlib, err
	default:
		return data, Uncompressed, nil
	}
}

// Compress encodes data with the given compression.
func Compress(data []byte, c Compression) ([]byte, error) {
	switch c {
	case Uncompressed:
		return data, nil
	case Gzip:
		var buf bytes.Buffer
		w := gzip.NewWriter(&buf)
		if _, err := w.Write(data); err != nil {
			_ = w.Close()
			return nil, err
		}
		if err := w.Close(); err != nil {
			return nil, err
		}
		return buf.Bytes(), nil
	case Zlib:
		var buf bytes.Buffer
		w := zlib.NewWriter(&buf)
		if _, err := w.Write(data); err != nil {
			_ = w.Close()
			return nil, err
		}
		if err := w.Close(); err != nil {
			return nil, err
		}
		return buf.Bytes(), nil
	default:
		return nil, fmt.Errorf("nbt: unknown compression %d", c)
	}
}

// MarshalCompress marshals v and compresses the result.
func MarshalCompress(v any, c Compression) ([]byte, error) {
	raw, err := Marshal(v)
	if err != nil {
		return nil, err
	}
	return Compress(raw, c)
}

// UnmarshalAuto decompresses data if needed, then unmarshals into v.
func UnmarshalAuto(data []byte, v any) error {
	raw, _, err := Decompress(data)
	if err != nil {
		return err
	}
	return Unmarshal(raw, v)
}

// DecodeCompoundAuto is DecodeCompound with automatic decompression.
func DecodeCompoundAuto(data []byte) (name string, c Compound, err error) {
	raw, _, err := Decompress(data)
	if err != nil {
		return "", nil, err
	}
	return DecodeCompound(raw)
}
