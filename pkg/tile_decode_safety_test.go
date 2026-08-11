package pkg

import (
	"strings"
	"testing"
)

func TestDecodeTileGfxDataERejectsDestinationOverflow(t *testing.T) {
	pixels := make([]byte, 16)
	block := &Block{
		X: 20, format: BlockFormatRLE,
		EncodedData: []byte{0, 1, 7}, Length: 3,
	}
	err := DecodeTileGfxDataE([]*Block{block}, &pixels, 0, 4)
	if err == nil || !strings.Contains(err.Error(), "destination offset") {
		t.Fatalf("error = %v, want destination bounds failure", err)
	}
}

func TestDecodeTileGfxDataERejectsTruncatedStreams(t *testing.T) {
	pixels := make([]byte, 160*80)
	for name, block := range map[string]*Block{
		"isometric": {format: BlockFormatIsometric, EncodedData: make([]byte, 255), Length: 255},
		"rle":       {format: BlockFormatRLE, EncodedData: []byte{0, 4, 1}, Length: 3},
	} {
		t.Run(name, func(t *testing.T) {
			if err := DecodeTileGfxDataE([]*Block{block}, &pixels, 0, 160); err == nil {
				t.Fatal("truncated stream was accepted")
			}
		})
	}
}

func TestTileImageEReportsMalformedBlockWithoutPanicking(t *testing.T) {
	tile := &Tile{
		dt1: &DT1{}, Width: 4, Height: 4,
		Blocks: []*Block{{X: 20, format: BlockFormatRLE, EncodedData: []byte{0, 1, 7}, Length: 3}},
	}
	if image, err := tile.ImageE(); err == nil || image != nil {
		t.Fatalf("ImageE() = %v, %v; want nil decode error", image, err)
	}
	if image := tile.Image(); image != nil {
		t.Fatalf("legacy Image() = %v, want nil for malformed data", image)
	}
}
