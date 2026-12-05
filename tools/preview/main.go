// Command preview draws a field to a PNG file, to look at the art and the
// layout without Windows. All tiles are in the first rows of the field.
//
//	go run ./tools/preview out.png [light|dark [cell]]
package main

import (
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"log"
	"os"
	"strconv"

	"github.com/mevdschee/mine4win/internal/art"
	"github.com/mevdschee/mine4win/internal/layout"
)

func main() {
	if len(os.Args) < 2 {
		log.Fatal("usage: preview out.png [light|dark [cell]]")
	}
	colors, back := &art.Light, color.RGBA{0xFF, 0xFF, 0xFF, 0xFF}
	if len(os.Args) > 2 && os.Args[2] == "dark" {
		colors, back = &art.Dark, color.RGBA{0x15, 0x1A, 0x23, 0xFF}
	}
	cell := 34
	if len(os.Args) > 3 {
		if n, err := strconv.Atoi(os.Args[3]); err == nil && n > 0 {
			cell = n
		}
	}
	m := layout.ForDPI(func(px int) int { return px })
	size := m.Size(9, 9, cell)
	l := m.New(9, 9, size)
	img := image.NewRGBA(image.Rectangle{Max: size})
	draw.Draw(img, img.Rect, image.NewUniform(back), image.Point{}, draw.Src)
	tiles, err := art.Tiles(l.Cell, colors)
	if err != nil {
		log.Fatal(err)
	}
	for i := range 81 {
		t := art.Closed
		if i <= int(art.Cursor) {
			t = art.Tile(i)
		}
		draw.Draw(img, l.At(i), tiles.Image, tiles.Tile(t).Min, draw.Over)
	}
	faces, err := art.Faces(l.Face.Dx(), colors)
	if err != nil {
		log.Fatal(err)
	}
	for f := art.Smile; f <= art.Cool; f++ {
		at := l.Face.Add(image.Pt((int(f)*2-3)*l.Face.Dx()*5/8, 0))
		draw.Draw(img, at, faces.Image, faces.Face(f, false).Min, draw.Over)
	}
	out, err := os.Create(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	if err := png.Encode(out, img); err != nil {
		log.Fatal(err)
	}
	if err := out.Close(); err != nil {
		log.Fatal(err)
	}
}
