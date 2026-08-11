package pkg

import (
	"encoding/binary"
	"fmt"
	"image/color"
	"io"
)

const (
	dt1HeaderSize   = 276
	tileHeaderSize  = 96
	blockHeaderSize = 20
)

// File is a lazy, random-access DT1 file.
//
// Open reads the file header and compact tile metadata. Block headers and
// encoded pixels are fetched only when DecodeTile is called.
type File struct {
	source  io.ReaderAt
	size    int64
	tiles   []tileMetadata
	palette color.Palette
}

type tileMetadata struct {
	direction          int32
	roofHeight         int16
	materials          uint16
	height             int32
	width              int32
	tileType           int32
	style              int32
	sequence           int32
	rarityFrameIndex   int32
	subTileFlags       [25]byte
	blockHeaderPointer int32
	blockHeaderSize    int32
	numBlocks          int32
}

// Open reads DT1 metadata from source without loading block pixel data.
func Open(source io.ReaderAt, size int64) (*File, error) {
	if source == nil {
		return nil, fmt.Errorf("DT1 source is nil")
	}
	headerInfo, err := Probe(source, size)
	if err != nil {
		return nil, err
	}
	if headerInfo.Layout != LayoutModern {
		return nil, &UnsupportedLayoutError{Header: headerInfo}
	}
	if size < dt1HeaderSize {
		return nil, fmt.Errorf("DT1 data is truncated: got %d bytes, need at least %d", size, dt1HeaderSize)
	}
	header := make([]byte, dt1HeaderSize)
	if _, err := source.ReadAt(header, 0); err != nil {
		return nil, fmt.Errorf("read DT1 header: %w", err)
	}
	numTiles := int32(binary.LittleEndian.Uint32(header[268:272]))
	tileDataStart := int64(int32(binary.LittleEndian.Uint32(header[272:276])))
	if numTiles < 0 || numTiles > maxTiles {
		return nil, fmt.Errorf("invalid tile count %d", numTiles)
	}
	metadataSize := int64(numTiles) * tileHeaderSize
	if tileDataStart < 0 || tileDataStart+metadataSize > size {
		return nil, fmt.Errorf("invalid tile metadata offset/size %d/%d", tileDataStart, metadataSize)
	}

	metadataBytes := make([]byte, metadataSize)
	if len(metadataBytes) > 0 {
		if _, err := source.ReadAt(metadataBytes, tileDataStart); err != nil {
			return nil, fmt.Errorf("read DT1 tile metadata: %w", err)
		}
	}
	tiles := make([]tileMetadata, numTiles)
	for index := range tiles {
		data := metadataBytes[index*tileHeaderSize : (index+1)*tileHeaderSize]
		metadata := &tiles[index]
		metadata.direction = int32(binary.LittleEndian.Uint32(data[0:4]))
		metadata.roofHeight = int16(binary.LittleEndian.Uint16(data[4:6]))
		metadata.materials = binary.LittleEndian.Uint16(data[6:8])
		metadata.height = int32(binary.LittleEndian.Uint32(data[8:12]))
		metadata.width = int32(binary.LittleEndian.Uint32(data[12:16]))
		metadata.tileType = int32(binary.LittleEndian.Uint32(data[20:24]))
		metadata.style = int32(binary.LittleEndian.Uint32(data[24:28]))
		metadata.sequence = int32(binary.LittleEndian.Uint32(data[28:32]))
		metadata.rarityFrameIndex = int32(binary.LittleEndian.Uint32(data[32:36]))
		copy(metadata.subTileFlags[:], data[40:65])
		metadata.blockHeaderPointer = int32(binary.LittleEndian.Uint32(data[72:76]))
		metadata.blockHeaderSize = int32(binary.LittleEndian.Uint32(data[76:80]))
		metadata.numBlocks = int32(binary.LittleEndian.Uint32(data[80:84]))
		if metadata.numBlocks < 0 || metadata.numBlocks > maxBlocksPerTile {
			return nil, fmt.Errorf("tile %d has invalid block count %d", index, metadata.numBlocks)
		}
		headerBytes := int64(metadata.numBlocks) * blockHeaderSize
		if metadata.blockHeaderPointer < 0 || int64(metadata.blockHeaderPointer)+headerBytes > size {
			return nil, fmt.Errorf("tile %d has invalid block header offset %d", index, metadata.blockHeaderPointer)
		}
	}
	return &File{source: source, size: size, tiles: tiles, palette: defaultPalette()}, nil
}

// OpenBytes provides the lazy API for an in-memory DT1 file.
func OpenBytes(data []byte) (*File, error) {
	return Open(dt1BytesReaderAt(data), int64(len(data)))
}

// NumTiles reports the number of independently decodable tiles.
func (f *File) NumTiles() int { return len(f.tiles) }

// SetPalette sets the palette copied into subsequently decoded tiles.
func (f *File) SetPalette(p color.Palette) {
	f.palette = append(color.Palette(nil), p...)
}

// TileMetadata returns one tile's placement, rarity, material, and collision
// fields without reading block headers or encoded pixels. The returned Tile has
// an empty Blocks slice and is safe for callers that only need a DT1 index.
func (f *File) TileMetadata(index int) (*Tile, error) {
	if index < 0 || index >= len(f.tiles) {
		return nil, fmt.Errorf("tile index %d is outside [0,%d)", index, len(f.tiles))
	}
	metadata := f.tiles[index]
	tile := &Tile{
		Direction:        metadata.direction,
		RoofHeight:       metadata.roofHeight,
		MaterialFlags:    NewMaterialFlags(metadata.materials),
		Height:           metadata.height,
		Width:            metadata.width,
		Type:             metadata.tileType,
		Style:            metadata.style,
		Sequence:         metadata.sequence,
		RarityFrameIndex: metadata.rarityFrameIndex,
	}
	for flagIndex, value := range metadata.subTileFlags {
		tile.SubTileFlags[flagIndex] = NewSubTileFlags(value)
	}
	return tile, nil
}

// TileBlockYBounds returns the vertical extent described by one tile's block
// headers without reading any encoded pixel payload. Legacy map renderers use
// minimum+80 as the placement adjustment for non-roof wall/object graphics.
func (f *File) TileBlockYBounds(index int) (minimum, maximum int16, err error) {
	if index < 0 || index >= len(f.tiles) {
		return 0, 0, fmt.Errorf("tile index %d is outside [0,%d)", index, len(f.tiles))
	}
	metadata := f.tiles[index]
	headerBytes := make([]byte, int(metadata.numBlocks)*blockHeaderSize)
	if len(headerBytes) > 0 {
		if _, err := f.source.ReadAt(headerBytes, int64(metadata.blockHeaderPointer)); err != nil {
			return 0, 0, fmt.Errorf("read tile %d block headers: %w", index, err)
		}
	}
	for blockIndex := int32(0); blockIndex < metadata.numBlocks; blockIndex++ {
		data := headerBytes[int(blockIndex)*blockHeaderSize : (int(blockIndex)+1)*blockHeaderSize]
		y := int16(binary.LittleEndian.Uint16(data[2:4]))
		if y < minimum {
			minimum = y
		}
		if bottom := y + 32; bottom > maximum {
			maximum = bottom
		}
	}
	return minimum, maximum, nil
}

// DecodeTile loads one tile's block headers and encoded pixel data.
func (f *File) DecodeTile(index int) (*Tile, error) {
	tile, err := f.TileMetadata(index)
	if err != nil {
		return nil, err
	}
	metadata := f.tiles[index]
	dt1 := &DT1{palette: append(color.Palette(nil), f.palette...)}
	tile.dt1 = dt1
	tile.blockHeaderPointer = metadata.blockHeaderPointer
	tile.blockHeaderSize = metadata.blockHeaderSize
	tile.Blocks = make([]*Block, metadata.numBlocks)

	headerBytes := make([]byte, int(metadata.numBlocks)*blockHeaderSize)
	if len(headerBytes) > 0 {
		if _, err := f.source.ReadAt(headerBytes, int64(metadata.blockHeaderPointer)); err != nil {
			return nil, fmt.Errorf("read tile %d block headers: %w", index, err)
		}
	}
	for blockIndex := range tile.Blocks {
		data := headerBytes[blockIndex*blockHeaderSize : (blockIndex+1)*blockHeaderSize]
		format := BlockFormatRLE
		if int16(binary.LittleEndian.Uint16(data[8:10])) == 1 {
			format = BlockFormatIsometric
		}
		length := int32(binary.LittleEndian.Uint32(data[10:14]))
		fileOffset := int32(binary.LittleEndian.Uint32(data[16:20]))
		absoluteOffset := int64(metadata.blockHeaderPointer) + int64(fileOffset)
		if length < 0 || fileOffset < 0 || absoluteOffset+int64(length) > f.size {
			return nil, fmt.Errorf("tile %d block %d has invalid offset/length %d/%d", index, blockIndex, fileOffset, length)
		}
		encoded := make([]byte, length)
		if len(encoded) > 0 {
			if _, err := f.source.ReadAt(encoded, absoluteOffset); err != nil {
				return nil, fmt.Errorf("read tile %d block %d: %w", index, blockIndex, err)
			}
		}
		tile.Blocks[blockIndex] = &Block{
			tile:        tile,
			X:           int16(binary.LittleEndian.Uint16(data[0:2])),
			Y:           int16(binary.LittleEndian.Uint16(data[2:4])),
			GridX:       data[6],
			GridY:       data[7],
			format:      format,
			EncodedData: encoded,
			Length:      length,
			FileOffset:  fileOffset,
		}
	}
	dt1.Tiles = []*Tile{tile}
	return tile, nil
}

// Decode materializes the complete compatibility DT1 value.
func (f *File) Decode() (*DT1, error) {
	dt1 := &DT1{palette: append(color.Palette(nil), f.palette...), Tiles: make([]*Tile, len(f.tiles))}
	for index := range dt1.Tiles {
		tile, err := f.DecodeTile(index)
		if err != nil {
			return nil, err
		}
		tile.dt1 = dt1
		for _, block := range tile.Blocks {
			block.tile = tile
		}
		dt1.Tiles[index] = tile
	}
	return dt1, nil
}

type dt1BytesReaderAt []byte

func (b dt1BytesReaderAt) ReadAt(p []byte, offset int64) (int, error) {
	if offset < 0 || offset >= int64(len(b)) {
		return 0, io.EOF
	}
	n := copy(p, b[offset:])
	if n != len(p) {
		return n, io.EOF
	}
	return n, nil
}
