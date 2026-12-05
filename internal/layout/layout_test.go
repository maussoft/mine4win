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

func TestZoom(t *testing.T) {
	for _, scale := range []int{100, 125, 150, 200} {
		m := ForDPI(func(px int) int { return px * scale / 100 })
		cell := m.Base
		for _, dir := range []int{1, -1} {
			seen := 0
			for m.Step(cell, dir) != cell {
				next := m.Step(cell, dir)
				if (next-cell)*dir <= 0 || next < m.MinCell || next > m.MaxCell {
					t.Fatalf("%d%%: from %d to %d", scale, cell, next)
				}
				cell = next
				seen++
			}
			if seen < len(steps)/2 {
				t.Errorf("%d%%: ends at %d after %d steps", scale, cell, seen)
			}
		}
		if m.Step(m.Step(m.Base, 1), -1) != m.Base {
			t.Errorf("%d%%: in and out again is another size", scale)
		}
	}
}
