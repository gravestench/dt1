package pkg

import (
	"encoding/binary"
	"fmt"
	"io"
)

const headerSignatureSize = 8

// Layout classifies the structural DT1 encoding selected by the two leading
// 32-bit words. A different pair is not a minor variation of the modern
// header: its offsets cannot be interpreted with the 7.6 decoder.
type Layout string

const (
	LayoutModern      Layout = "modern-7.6"
	LayoutPreliminary Layout = "preliminary-4.1"
	LayoutUnknown     Layout = "unknown"
)

// Header is the small, safe-to-probe part common to observed DT1 files.
type Header struct {
	Version    uint32
	SubVersion uint32
	Layout     Layout
}

// UnsupportedLayoutError reports a recognized DT1 signature whose body this
// package intentionally will not reinterpret as the modern format.
type UnsupportedLayoutError struct {
	Header Header
}

func (e *UnsupportedLayoutError) Error() string {
	if e.Header.Layout == LayoutPreliminary {
		return fmt.Sprintf("unsupported preliminary DT1 layout %d.%d", e.Header.Version, e.Header.SubVersion)
	}
	return fmt.Sprintf("unsupported DT1 layout %d.%d", e.Header.Version, e.Header.SubVersion)
}

// Probe reads only the two leading words and classifies the file layout.
func Probe(source io.ReaderAt, size int64) (Header, error) {
	if source == nil {
		return Header{}, fmt.Errorf("DT1 source is nil")
	}
	if size < headerSignatureSize {
		return Header{}, fmt.Errorf("DT1 data is truncated: got %d bytes, need at least %d", size, headerSignatureSize)
	}
	data := make([]byte, headerSignatureSize)
	if _, err := source.ReadAt(data, 0); err != nil {
		return Header{}, fmt.Errorf("read DT1 signature: %w", err)
	}
	header := Header{
		Version:    binary.LittleEndian.Uint32(data[0:4]),
		SubVersion: binary.LittleEndian.Uint32(data[4:8]),
		Layout:     LayoutUnknown,
	}
	switch {
	case header.Version == 7 && header.SubVersion == 6:
		header.Layout = LayoutModern
	case header.Version == 4 && header.SubVersion == 1:
		header.Layout = LayoutPreliminary
	}
	return header, nil
}

// ProbeBytes classifies an in-memory DT1 file without decoding tile data.
func ProbeBytes(data []byte) (Header, error) {
	return Probe(dt1BytesReaderAt(data), int64(len(data)))
}
