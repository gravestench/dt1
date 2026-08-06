package main

import (
	"flag"
	"fmt"
	"github.com/gravestench/dt1/pkg"
	"image/png"
	"os"
	"path/filepath"
)

func main() {
	out := flag.String("output", "tiles", "output directory")
	flag.Parse()
	if flag.NArg() != 1 {
		fmt.Fprintf(os.Stderr, "usage: %s [-output DIR] FILE.dt1\n", os.Args[0])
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
	if e = os.MkdirAll(*out, 0755); e != nil {
		fail(e)
	}
	for i, t := range d.Tiles {
		img := t.Image()
		if img == nil {
			continue
		}
		p := filepath.Join(*out, fmt.Sprintf("tile_%04d_t%d_s%d_q%d.png", i, t.Type, t.Style, t.Sequence))
		f, e := os.Create(p)
		if e != nil {
			fail(e)
		}
		e = png.Encode(f, img)
		ce := f.Close()
		if e != nil {
			fail(e)
		}
		if ce != nil {
			fail(ce)
		}
	}
}
func fail(e error) { fmt.Fprintf(os.Stderr, "dt1-extract: %v\n", e); os.Exit(1) }
