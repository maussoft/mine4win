// Package layout lays the field and the line above it out in a window of a
// size. There is no user interface in this package: it is tested on any
// platform.
package layout

import "image"

// headCells is the height of the line above the field, in cells.
const headCells = 1.5

// Metrics are the sizes that depend on the screen, in pixels.
type Metrics struct {
	Margin  int // around the field
	MinHead int // the least height of the line above the field
	MinWide int // the least width of that line
	MinCell int
	MaxCell int
	Base    int // the size of a cell at a zoom of 100%
}

// ForDPI returns the metrics of a screen. The function scales a number of
// pixels at 96 dpi.
func ForDPI(px func(int) int) Metrics {
	return Metrics{Margin: px(14), MinHead: px(48), MinWide: px(210), MinCell: px(12), MaxCell: px(120),
		Base: px(34)}
}

// Layout is where everything is in the window.
type Layout struct {
	Cols, Rows int
	Cell       int             // the width and the height of a cell
	Field      image.Rectangle // all cells
	Head       image.Rectangle // the mines that are left, the face and the time
	Face       image.Rectangle
}

// steps are the zooms that the menu goes through, in percent.
var steps = []int{50, 60, 75, 90, 100, 125, 150, 175, 200, 250, 300, 350}

// cell returns the size of a cell at a zoom.
func (m Metrics) cell(percent int) int { return (m.Base*percent + 50) / 100 }

// Step returns the size of the cells one step larger (1) or smaller (-1),
// or the same size when there is none.
func (m Metrics) Step(cell, dir int) int {
	best := cell
	for _, p := range steps {
		c := m.cell(p)
		if dir > 0 && c > cell {
			return min(c, m.MaxCell)
		}
		if dir < 0 && c < cell {
			best = max(c, m.MinCell)
		}
	}
	return best
}

func (m Metrics) head(cell int) int { return max(m.MinHead, int(headCells*float64(cell))) }

// Size returns the size of a window that fits around a field.
func (m Metrics) Size(cols, rows, cell int) image.Point {
	return image.Pt(max(cols*cell, m.MinWide)+2*m.Margin, rows*cell+m.head(cell)+m.Margin)
}

// Fit returns the largest cells with which a field fits in a size.
func (m Metrics) Fit(cols, rows int, size image.Point) int {
	cell := m.MinCell
	for cell < m.MaxCell {
		if need := m.Size(cols, rows, cell+1); need.X > size.X || need.Y > size.Y {
			break
		}
		cell++
	}
	return cell
}

// New lays a field out in the middle of a window.
func (m Metrics) New(cols, rows int, size image.Point) *Layout {
	l := &Layout{Cols: cols, Rows: rows, Cell: m.Fit(cols, rows, size)}
	need, head := m.Size(cols, rows, l.Cell), m.head(l.Cell)
	top := max(0, (size.Y-need.Y)/2)
	at := image.Pt((size.X-cols*l.Cell)/2, top+head)
	l.Field = image.Rectangle{Min: at, Max: at.Add(image.Pt(cols*l.Cell, rows*l.Cell))}
	wide := max(cols*l.Cell, m.MinWide)
	left := (size.X - wide) / 2
	l.Head = image.Rect(left, top, left+wide, top+head)
	face := head * 5 / 8
	at = image.Pt((size.X-face)/2, top+(head-face)/2)
	l.Face = image.Rectangle{Min: at, Max: at.Add(image.Pt(face, face))}
	return l
}

// At returns the room of a cell.
func (l *Layout) At(i int) image.Rectangle {
	at := l.Field.Min.Add(image.Pt(i%l.Cols*l.Cell, i/l.Cols*l.Cell))
	return image.Rectangle{Min: at, Max: at.Add(image.Pt(l.Cell, l.Cell))}
}

// Hit returns the cell at a point, or -1.
func (l *Layout) Hit(p image.Point) int {
	if !p.In(l.Field) {
		return -1
	}
	p = p.Sub(l.Field.Min)
	return p.Y/l.Cell*l.Cols + p.X/l.Cell
}
