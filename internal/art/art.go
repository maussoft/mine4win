// Package art draws the tiles of the field and the face above it. The
// figures are the SVG files in svg/. They are black, with red for a second
// colour, and both are replaced by the colours that are asked for. They are embedded and drawn at the size
// of the window, so a tile is sharp at any size.
//
// There is no user interface in this package: it draws to images, on any
// platform.
package art

import (
	"bytes"
	"embed"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"math"

	"github.com/srwiley/oksvg"
	"github.com/srwiley/rasterx"
	"golang.org/x/image/math/fixed"
)

//go:embed svg/*.svg
var files embed.FS

// The colours of the figures in the files.
const (
	sourceInk    = "#000000"
	sourceAccent = "#ff0000"
)

// Palette holds the colours of the tiles.
type Palette struct {
	Closed   color.RGBA
	Edge     color.RGBA // the lower edge of a closed tile, which lifts it
	Hot      color.RGBA // a closed tile under the mouse
	Open     color.RGBA
	Exploded color.RGBA // under a mine that was opened
	Digits   [8]color.RGBA
	Flag     color.RGBA
	Pole     color.RGBA // of the flag
	Question color.RGBA
	Mine     color.RGBA
	Bed      color.RGBA // under a mine that is shown
	Glint    color.RGBA // the light on the mine
	Burst    color.RGBA // the mine that was opened
	Cross    color.RGBA // through a flag in the wrong place
	Cursor   color.RGBA // the ring around the cell of the keyboard
	Face     color.RGBA
	FaceHot  color.RGBA // under the mouse
	FaceInk  color.RGBA
}

// Light and Dark are the colours of the two modes of Windows.
var (
	Light = Palette{
		Closed: hex(0xB9D3EC), Edge: hex(0x8FB4D9), Hot: hex(0xA3C6E7), Open: hex(0xF1F4F7), Exploded: hex(0xE5484D),
		Digits: [8]color.RGBA{hex(0x1F6FD1), hex(0x2B8A3E), hex(0xD6333A), hex(0x1B2A80),
			hex(0x8E1B22), hex(0x0B7F8C), hex(0x30363D), hex(0x75808A)},
		Flag: hex(0xE0262E), Pole: hex(0x1F2933), Question: hex(0x0B4F9E), Mine: hex(0x22272C), Bed: hex(0xF1F4F7), Glint: hex(0xFFFFFF), Burst: hex(0xFFFFFF), Cross: hex(0xD6333A),
		Cursor: hex(0x0B4F9E), Face: hex(0xFFC83D), FaceHot: hex(0xFFD666), FaceInk: hex(0x4A3000),
	}
	Dark = Palette{
		Closed: hex(0x646464), Hot: hex(0x767676), Edge: hex(0x464646), Open: hex(0x2B2B2B), Exploded: hex(0xE5484D),
		Digits: [8]color.RGBA{hex(0x60CDFF), hex(0x6CCB5F), hex(0xFF7B7F), hex(0xB4A0FF),
			hex(0xFFA66B), hex(0x4FD8D0), hex(0xFFFFFF), hex(0xA8A8A8)},
		Flag: hex(0xFF5A5F), Pole: hex(0x000000), Question: hex(0xFFFFFF),
		// The mines are black in the dark too, so they lie on a lighter tile.
		Mine: hex(0x000000), Bed: hex(0x969696), Glint: hex(0xFFFFFF), Burst: hex(0x000000), Cross: hex(0xF0323A),
		Cursor: hex(0x60CDFF), Face: hex(0xFFC83D), FaceHot: hex(0xFFD666), FaceInk: hex(0x3A2600),
	}
)

func hex(v uint32) color.RGBA {
	return color.RGBA{R: uint8(v >> 16), G: uint8(v >> 8), B: uint8(v), A: 0xFF}
}

func hexOf(c color.RGBA) []byte { return fmt.Appendf(nil, "#%02x%02x%02x", c.R, c.G, c.B) }

// Tile is what a cell looks like.
type Tile int

const (
	Open   Tile = 0        // and the numbers 1 to 8 after it
	Closed Tile = iota + 8 // 9
	ClosedHot
	Flag
	FlagHot
	Question
	QuestionHot
	QuestionDown // pressed
	Mine
	Exploded
	Wrong  // a flag without a mine
	Cursor // a ring to draw over a tile
	tiles
)

// Face is the look of the face.
type Face int

const (
	Smile Face = iota
	Wow        // while a tile is pressed
	Dead
	Cool
	faces
)

var faceFiles = [faces]string{"face-smile", "face-wow", "face-dead", "face-cool"}

// canvas is an image that is drawn on.
type canvas struct {
	img *image.RGBA
	d   *rasterx.Dasher
}

func newCanvas(size int) *canvas {
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	return &canvas{img, rasterx.NewDasher(size, size, rasterx.NewScannerGV(size, size, img, img.Bounds()))}
}

// figure draws a file over the whole image, in two colours.
func (c *canvas) figure(name string, ink, accent color.RGBA) error {
	data, err := files.ReadFile("svg/" + name + ".svg")
	if err != nil {
		return err
	}
	data = bytes.ReplaceAll(data, []byte(sourceInk), hexOf(ink))
	data = bytes.ReplaceAll(data, []byte(sourceAccent), hexOf(accent))
	icon, err := oksvg.ReadIconStream(bytes.NewReader(data), oksvg.StrictErrorMode)
	if err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	size := float64(c.img.Rect.Dx())
	icon.SetTarget(0, 0, size, size)
	// oksvg draws a line as wide as the file says, whatever the size of the
	// drawing.
	for i := range icon.SVGPaths {
		icon.SVGPaths[i].LineWidth *= size / icon.ViewBox.W
	}
	icon.Draw(c.d, 1)
	c.d.Clear()
	return nil
}

// gap is the room between two tiles.
func gap(size int) float64 { return float64(max(1, (size+8)/16)) }

// bounds returns the edges of the tile in a cell: half a gap inside it. An
// odd gap has its extra pixel at the right and the bottom, so that the edges
// are sharp.
func (c *canvas) bounds() (from, to, radius float64) {
	size := float64(c.img.Rect.Dx())
	gap := math.Max(1, math.Round(size/16))
	from = math.Floor(gap / 2)
	return from, size - (gap - from), size * 0.14
}

// tile draws the shape of a tile: a square with round corners.
func (c *canvas) tile(fill color.RGBA) { c.shape(fill, 0) }

// raised draws a tile that lies a little higher: its lower edge shows.
func (c *canvas) raised(fill, edge color.RGBA) {
	c.shape(edge, 0)
	c.shape(fill, math.Max(1, math.Round(float64(c.img.Rect.Dx())/18)))
}

// shape draws a tile that ends a number of pixels above the bottom.
func (c *canvas) shape(fill color.RGBA, above float64) {
	from, to, r := c.bounds()
	f := &c.d.Filler
	f.Clear()
	f.SetColor(fill)
	rasterx.AddRoundRect(from, from, to, to-above, r, r, 0, rasterx.RoundGap, f)
	f.Draw()
	f.Clear()
}

// ring draws a line along the inside of a tile.
func (c *canvas) ring(ink color.RGBA) {
	from, to, r := c.bounds()
	pen := max(2, float64(c.img.Rect.Dx())/14)
	from, to, r = from+pen/2, to-pen/2, max(0.5, r-pen/2)
	c.d.Clear()
	c.d.SetStroke(fixed.Int26_6(pen*64), 0, nil, nil, nil, rasterx.Round, nil, 0)
	c.d.SetColor(ink)
	rasterx.AddRoundRect(from, from, to, to, r, r, 0, rasterx.RoundGap, c.d)
	c.d.Draw()
	c.d.Clear()
}

// DrawTile draws a tile. The image has premultiplied alpha and is
// see-through between the tiles.
func DrawTile(t Tile, size int, p *Palette) (*image.RGBA, error) {
	c := newCanvas(size)
	switch t {
	case Closed:
		c.raised(p.Closed, p.Edge)
	case ClosedHot:
		c.raised(p.Hot, p.Edge)
	case Flag:
		c.raised(p.Closed, p.Edge)
		return c.img, c.figure("flag", p.Pole, p.Flag)
	case FlagHot:
		c.raised(p.Hot, p.Edge)
		return c.img, c.figure("flag", p.Pole, p.Flag)
	case Question:
		c.raised(p.Closed, p.Edge)
		return c.img, c.figure("question", p.Question, p.Question)
	case QuestionHot:
		c.raised(p.Hot, p.Edge)
		return c.img, c.figure("question", p.Question, p.Question)
	case QuestionDown:
		c.tile(p.Open)
		return c.img, c.figure("question", p.Question, p.Question)
	case Mine:
		c.tile(p.Bed)
		return c.img, c.figure("mine", p.Mine, p.Glint)
	case Exploded:
		c.tile(p.Exploded)
		return c.img, c.figure("mine", p.Burst, p.Exploded)
	case Wrong:
		c.tile(p.Bed)
		if err := c.figure("mine", p.Mine, p.Glint); err != nil {
			return nil, err
		}
		return c.img, c.figure("cross", p.Cross, p.Cross)
	case Cursor:
		c.ring(p.Cursor)
	case Open:
		c.tile(p.Open)
	default:
		if t < Open || t > Open+8 {
			return nil, fmt.Errorf("no tile %d", t)
		}
		c.tile(p.Open)
		return c.img, c.figure(fmt.Sprint(int(t-Open)), p.Digits[t-Open-1], p.Digits[t-Open-1])
	}
	return c.img, nil
}

// DrawFace draws a face: a disc with the figure on it.
func DrawFace(f Face, hot bool, size int, p *Palette) (*image.RGBA, error) {
	if f < 0 || f >= faces {
		return nil, fmt.Errorf("no face %d", f)
	}
	c := newCanvas(size)
	c.d.Filler.SetColor(p.Face)
	if hot {
		c.d.Filler.SetColor(p.FaceHot)
	}
	half := float64(size) / 2
	rasterx.AddCircle(half, half, half-0.5, &c.d.Filler)
	c.d.Filler.Draw()
	c.d.Filler.Clear()
	return c.img, c.figure(faceFiles[f], p.FaceInk, p.FaceInk)
}

// Sheet is one image with square pictures of a size next to each other.
type Sheet struct {
	Image *image.RGBA
	Size  int
}

func newSheet(count, size int) *Sheet {
	return &Sheet{image.NewRGBA(image.Rect(0, 0, count*size, size)), size}
}

func (s *Sheet) put(i int, img *image.RGBA, err error) error {
	if err == nil {
		draw.Draw(s.Image, s.cell(i), img, image.Point{}, draw.Src)
	}
	return err
}

func (s *Sheet) cell(i int) image.Rectangle { return image.Rect(i*s.Size, 0, (i+1)*s.Size, s.Size) }

// Tiles draws all tiles.
func Tiles(size int, p *Palette) (*Sheet, error) {
	s := newSheet(int(tiles), size)
	for t := range tiles {
		img, err := DrawTile(t, size, p)
		if err := s.put(int(t), img, err); err != nil {
			return nil, err
		}
	}
	return s, nil
}

// Tile returns where a tile is on the sheet of Tiles.
func (s *Sheet) Tile(t Tile) image.Rectangle { return s.cell(int(t)) }

// Faces draws all faces.
func Faces(size int, p *Palette) (*Sheet, error) {
	s := newSheet(int(faces)*2, size)
	for f := range faces {
		for i, hot := range []bool{false, true} {
			img, err := DrawFace(f, hot, size, p)
			if err := s.put(int(f)*2+i, img, err); err != nil {
				return nil, err
			}
		}
	}
	return s, nil
}

// Face returns where a face is on the sheet of Faces.
func (s *Sheet) Face(f Face, hot bool) image.Rectangle {
	if hot {
		return s.cell(int(f)*2 + 1)
	}
	return s.cell(int(f) * 2)
}

// Look returns the tile of a cell. When the game is lost the mines show.
func Look(open, mine, flag, question, lost bool, near int) Tile {
	switch {
	case open && mine:
		return Exploded
	case open:
		return Open + Tile(near)
	case lost && flag && !mine:
		return Wrong
	case lost && mine && !flag:
		return Mine
	case flag:
		return Flag
	case question:
		return Question
	}
	return Closed
}
