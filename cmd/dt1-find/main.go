package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"github.com/gravestench/dt1/pkg"
	"os"
)

func main() {
	typ := flag.Int("type", -1, "tile type")
	style := flag.Int("style", -1, "tile style")
	seq := flag.Int("sequence", -1, "tile sequence")
	flag.Parse()
	if flag.NArg() != 1 {
		fmt.Fprintf(os.Stderr, "usage: %s [filters] FILE.dt1\n", os.Args[0])
		os.Exit(2)
	}
	data, e := os.ReadFile(flag.Arg(0))
	if e != nil {
		fail(e)
	}
	d, e := pkg.FromBytes(data)
	if e != nil {
		fail(e)
	}
	type hit struct {
		Index                            int `json:"index"`
		Type, Style, Sequence, Direction int32
	}
	var hits []hit
	for i, t := range d.Tiles {
		if (*typ < 0 || int(t.Type) == *typ) && (*style < 0 || int(t.Style) == *style) && (*seq < 0 || int(t.Sequence) == *seq) {
			hits = append(hits, hit{i, t.Type, t.Style, t.Sequence, t.Direction})
		}
	}
	e = json.NewEncoder(os.Stdout).Encode(hits)
	if e != nil {
		fail(e)
	}
}
func fail(e error) { fmt.Fprintf(os.Stderr, "dt1-find: %v\n", e); os.Exit(1) }
