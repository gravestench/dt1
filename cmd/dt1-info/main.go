// Command dt1-info prints DT1 tile metadata as JSON.
package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/gravestench/dt1/pkg"
)

type tile struct {
	Index     int   `json:"index"`
	Direction int32 `json:"direction"`
	Width     int32 `json:"width"`
	Height    int32 `json:"height"`
	Type      int32 `json:"type"`
	Style     int32 `json:"style"`
	Sequence  int32 `json:"sequence"`
	Blocks    int   `json:"blocks"`
}

type summary struct {
	TileCount int    `json:"tile_count"`
	Tiles     []tile `json:"tiles"`
}

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintf(os.Stderr, "usage: %s FILE.dt1\n", os.Args[0])
		os.Exit(2)
	}
	data, err := os.ReadFile(os.Args[1])
	if err != nil {
		fail(err)
	}
	d, err := pkg.FromBytes(data)
	if err != nil {
		fail(err)
	}
	s := summary{TileCount: len(d.Tiles), Tiles: make([]tile, 0, len(d.Tiles))}
	for i, t := range d.Tiles {
		s.Tiles = append(s.Tiles, tile{i, t.Direction, t.Width, t.Height, t.Type, t.Style, t.Sequence, len(t.Blocks)})
	}
	if err := json.NewEncoder(os.Stdout).Encode(s); err != nil {
		fail(err)
	}
}

func fail(err error) { fmt.Fprintf(os.Stderr, "dt1-info: %v\n", err); os.Exit(1) }
