package art

import (
	"image"
	"testing"
)

// cut returns the pixels of a part of an image.
func cut(img *image.RGBA, r image.Rectangle) string {
	var pix []byte
	for y := r.Min.Y; y < r.Max.Y; y++ {
		pix = append(pix, img.Pix[img.PixOffset(r.Min.X, y):img.PixOffset(r.Max.X, y)]...)
	}
	return string(pix)
}

func TestSheets(t *testing.T) {
	for name, p := range map[string]*Palette{"light": &Light, "dark": &Dark} {
		for _, size := range []int{12, 33, 64} {
			s, err := Tiles(size, p)
			if err != nil {
				t.Fatal(err)
			}
			seen := map[string]Tile{}
			for tile := range tiles {
				r := s.Tile(tile)
				if a := s.Image.RGBAAt(r.Min.X, r.Min.Y).A; a > 200 {
					t.Errorf("%s %d: the corner of tile %d is not see-through", name, size, tile)
				}
				if tile != Cursor && s.Image.RGBAAt(r.Min.X+size/2, r.Min.Y+size/2).A != 0xFF {
					t.Errorf("%s %d: tile %d has a hole", name, size, tile)
				}
				pix := cut(s.Image, r)
				if other, ok := seen[pix]; ok {
					t.Errorf("%s %d: tiles %d and %d look the same", name, size, tile, other)
				}
				seen[pix] = tile
			}
			f, err := Faces(size, p)
			if err != nil {
				t.Fatal(err)
			}
			looks := map[string]bool{}
			for face := range faces {
				looks[cut(f.Image, f.Face(face, false))] = true
				looks[cut(f.Image, f.Face(face, true))] = true
			}
			if len(looks) != 2*int(faces) {
				t.Errorf("%s %d: %d faces", name, size, len(looks))
			}
		}
	}
	if _, err := DrawTile(tiles, 20, &Light); err == nil {
		t.Error("a tile that is not there")
	}
	if _, err := DrawFace(faces, false, 20, &Light); err == nil {
		t.Error("a face that is not there")
	}
}

func TestLook(t *testing.T) {
	for _, c := range []struct {
		open, mine, flag, question, lost bool
		near                             int
		want                             Tile
	}{
		{want: Closed},
		{mine: true, near: 2, want: Closed},
		{open: true, want: Open},
		{open: true, near: 8, want: Open + 8},
		{open: true, mine: true, lost: true, want: Exploded},
		{flag: true, want: Flag},
		{flag: true, mine: true, lost: true, want: Flag},
		{flag: true, lost: true, want: Wrong},
		{mine: true, question: true, lost: true, want: Mine},
		{question: true, want: Question},
	} {
		if got := Look(c.open, c.mine, c.flag, c.question, c.lost, c.near); got != c.want {
			t.Errorf("%+v: got %d", c, got)
		}
	}
}

func BenchmarkTiles(b *testing.B) {
	for b.Loop() {
		Tiles(120, &Light)
	}
}
