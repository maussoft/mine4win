package layout

import (
	"image"
	"testing"
)

var metrics = ForDPI(func(px int) int { return px })

func TestLayout(t *testing.T) {
	for _, f := range []image.Point{{X: 9, Y: 9}, {X: 30, Y: 16}, {X: 5, Y: 40}, {X: 60, Y: 5}} {
		for _, cell := range []int{12, 20, 34, 77, 120} {
			size := metrics.Size(f.X, f.Y, cell)
			l := metrics.New(f.X, f.Y, size)
			window := image.Rectangle{Max: size}
			if l.Cell != cell {
				t.Errorf("%v with cells of %d: got %d", f, cell, l.Cell)
			}
			if !l.Field.In(window) || !l.Head.In(window) || !l.Face.In(l.Head) || l.Head.Overlaps(l.Field) {
				t.Errorf("%v with cells of %d: %+v", f, cell, l)
			}
			for i := range f.X * f.Y {
				r := l.At(i)
				if !r.In(l.Field) || l.Hit(r.Min) != i || l.Hit(r.Max.Sub(image.Pt(1, 1))) != i {
					t.Fatalf("%v: cell %d is at %v", f, i, r)
				}
			}
			if l.Hit(l.Field.Max) != -1 || l.Hit(l.Field.Min.Sub(image.Pt(1, 0))) != -1 {
				t.Error("a cell outside the field")
			}
		}
	}
	if l := metrics.New(9, 9, image.Pt(1, 1)); l.Cell != metrics.MinCell {
		t.Errorf("no room: %+v", l)
	}
}
