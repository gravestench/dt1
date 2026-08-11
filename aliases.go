package dt1

import (
	"io"

	"github.com/gravestench/dt1/pkg"
)

type (
	DT1                    = pkg.DT1
	File                   = pkg.File
	Tile                   = pkg.Tile
	Block                  = pkg.Block
	MaterialFlags          = pkg.MaterialFlags
	SubTileFlags           = pkg.SubTileFlags
	BlockDataFormat        = pkg.BlockDataFormat
	Header                 = pkg.Header
	Layout                 = pkg.Layout
	UnsupportedLayoutError = pkg.UnsupportedLayoutError
)

const (
	LayoutModern      = pkg.LayoutModern
	LayoutPreliminary = pkg.LayoutPreliminary
	LayoutUnknown     = pkg.LayoutUnknown
)

func FromBytes(fileData []byte) (result *DT1, err error) {
	return pkg.FromBytes(fileData)
}

func Open(source io.ReaderAt, size int64) (*File, error) {
	return pkg.Open(source, size)
}

func OpenBytes(data []byte) (*File, error) {
	return pkg.OpenBytes(data)
}

func Probe(source io.ReaderAt, size int64) (Header, error) {
	return pkg.Probe(source, size)
}

func ProbeBytes(data []byte) (Header, error) {
	return pkg.ProbeBytes(data)
}

func NewSubTileFlags(data byte) SubTileFlags {
	return pkg.NewSubTileFlags(data)
}

func NewMaterialFlags(data uint16) MaterialFlags {
	return pkg.NewMaterialFlags(data)
}
