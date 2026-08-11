package pkg

import (
	"encoding/binary"
	"io"
	"sync"
	"testing"
)

type recordingReaderAt struct {
	data []byte
	mu   sync.Mutex
	ends []int64
}

func (r *recordingReaderAt) ReadAt(p []byte, offset int64) (int, error) {
	r.mu.Lock()
	r.ends = append(r.ends, offset+int64(len(p)))
	r.mu.Unlock()
	if offset < 0 || offset >= int64(len(r.data)) {
		return 0, io.EOF
	}
	n := copy(p, r.data[offset:])
	if n != len(p) {
		return n, io.EOF
	}
	return n, nil
}

func minimalDT1() []byte {
	data := make([]byte, dt1HeaderSize+tileHeaderSize+64)
	binary.LittleEndian.PutUint32(data[0:4], 7)
	binary.LittleEndian.PutUint32(data[4:8], 6)
	binary.LittleEndian.PutUint32(data[268:272], 1)
	binary.LittleEndian.PutUint32(data[272:276], dt1HeaderSize)
	tile := data[dt1HeaderSize : dt1HeaderSize+tileHeaderSize]
	binary.LittleEndian.PutUint32(tile[12:16], 160)
	binary.LittleEndian.PutUint32(tile[72:76], dt1HeaderSize+tileHeaderSize)
	return data
}

func TestOpenDoesNotReadBlockPayload(t *testing.T) {
	data := minimalDT1()
	source := &recordingReaderAt{data: data}
	file, err := Open(source, int64(len(data)))
	if err != nil {
		t.Fatal(err)
	}
	if file.NumTiles() != 1 {
		t.Fatalf("got %d tiles, want 1", file.NumTiles())
	}
	metadataEnd := int64(dt1HeaderSize + tileHeaderSize)
	for _, end := range source.ends {
		if end > metadataEnd {
			t.Fatalf("Open read block data through byte %d", end)
		}
	}
}

func TestTileMetadataDoesNotReadBlockPayload(t *testing.T) {
	data := minimalDT1()
	tileBytes := data[dt1HeaderSize : dt1HeaderSize+tileHeaderSize]
	binary.LittleEndian.PutUint32(tileBytes[24:28], 7)
	binary.LittleEndian.PutUint32(tileBytes[28:32], 11)
	tileBytes[40] = 1
	source := &recordingReaderAt{data: data}
	file, err := Open(source, int64(len(data)))
	if err != nil {
		t.Fatal(err)
	}
	before := len(source.ends)
	tile, err := file.TileMetadata(0)
	if err != nil {
		t.Fatal(err)
	}
	if tile.Style != 7 || tile.Sequence != 11 || !tile.SubTileFlags[0].BlockWalk || len(tile.Blocks) != 0 {
		t.Fatalf("unexpected metadata tile: %#v", tile)
	}
	if got := len(source.ends); got != before {
		t.Fatalf("metadata lookup performed %d additional reads", got-before)
	}
}

func TestTileBlockYBoundsReadsHeadersWithoutPixelPayload(t *testing.T) {
	data := minimalDT1()
	tileBytes := data[dt1HeaderSize : dt1HeaderSize+tileHeaderSize]
	binary.LittleEndian.PutUint32(tileBytes[80:84], 1)
	headerOffset := dt1HeaderSize + tileHeaderSize
	negativeSixteen := int16(-16)
	binary.LittleEndian.PutUint16(data[headerOffset+2:headerOffset+4], uint16(negativeSixteen))
	source := &recordingReaderAt{data: data}
	file, err := Open(source, int64(len(data)))
	if err != nil {
		t.Fatal(err)
	}
	minimum, maximum, err := file.TileBlockYBounds(0)
	if err != nil {
		t.Fatal(err)
	}
	if minimum != -16 || maximum != 16 {
		t.Fatalf("y bounds = %d..%d", minimum, maximum)
	}
	for _, end := range source.ends {
		if end > int64(headerOffset+blockHeaderSize) {
			t.Fatalf("bounds lookup read encoded pixel payload through byte %d", end)
		}
	}
}

func TestDecodeTileCallsAreIndependent(t *testing.T) {
	file, err := OpenBytes(minimalDT1())
	if err != nil {
		t.Fatal(err)
	}
	var wait sync.WaitGroup
	for index := 0; index < 8; index++ {
		wait.Add(1)
		go func() {
			defer wait.Done()
			tile, err := file.DecodeTile(0)
			if err != nil {
				t.Error(err)
				return
			}
			if tile.Width != 160 || len(tile.Blocks) != 0 {
				t.Errorf("unexpected tile: width=%d blocks=%d", tile.Width, len(tile.Blocks))
			}
		}()
	}
	wait.Wait()
}
