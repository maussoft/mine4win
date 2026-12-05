// Package mines is the game of Minesweeper: a field of cells, some with a
// mine. There is no user interface in this package: it is tested on any
// platform.
package mines

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"strings"
)

// Level is the size of a field and the number of mines in it.
type Level struct {
	Name  string // as it is in the settings and the statistics
	Title string
	W, H  int
	Mines int
}

// Levels are the levels of the Minesweeper of Windows.
var Levels = []Level{
	{"beginner", "Beginner", 9, 9, 10},
	{"intermediate", "Intermediate", 16, 16, 40},
	{"expert", "Expert", 30, 16, 99},
}

// The sizes that a custom field can have.
const (
	MinSize = 5
	MaxW    = 60
	MaxH    = 40
)

// MaxMines is the most mines that a field can have. There is always room to
// keep the first cell that is opened and the cells around it free.
func MaxMines(w, h int) int { return (w - 1) * (h - 1) }

// Custom returns the level of a size, with the values brought in range. It
// is one of Levels when it is the same.
func Custom(w, h, mines int) Level {
	w, h = min(max(w, MinSize), MaxW), min(max(h, MinSize), MaxH)
	mines = min(max(mines, 1), MaxMines(w, h))
	for _, l := range Levels {
		if l.W == w && l.H == h && l.Mines == mines {
			return l
		}
	}
	return Level{"custom", "Custom", w, h, mines}
}

// Mark is what the player put on a closed cell.
type Mark uint8

const (
	None Mark = iota
	Flag
	Question
)

// Cell is a cell of the field.
type Cell struct {
	Mine bool
	Open bool
	Mark Mark
	Near int // the mines in the cells around it
}

// State tells how far a game is.
type State int

const (
	Ready State = iota // nothing was opened: the mines have no place yet
	Playing
	Won
	Lost
)

// Game is a field that is played. The cells are in rows, from the top down.
type Game struct {
	Level
	Cells []Cell
	State State
}

// New returns a field in which nothing was opened.
func New(l Level) *Game { return &Game{Level: l, Cells: make([]Cell, l.W*l.H)} }

// Over reports whether the game has ended.
func (g *Game) Over() bool { return g.State == Won || g.State == Lost }

// Around returns the cells around a cell.
func (g *Game) Around(i int) []int {
	x, y := i%g.W, i/g.W
	cells := make([]int, 0, 8)
	for ny := max(0, y-1); ny <= min(g.H-1, y+1); ny++ {
		for nx := max(0, x-1); nx <= min(g.W-1, x+1); nx++ {
			if n := ny*g.W + nx; n != i {
				cells = append(cells, n)
			}
		}
	}
	return cells
}

// Left is the number of mines without a flag. It is below zero when there
// are too many flags.
func (g *Game) Left() int {
	left := g.Mines
	for _, c := range g.Cells {
		if c.Mark == Flag {
			left--
		}
	}
	return left
}

// lay gives the mines their places, none of them at or around a cell.
func (g *Game) lay(first int) {
	free := map[int]bool{first: true}
	for _, n := range g.Around(first) {
		free[n] = true
	}
	var places []int
	for i := range g.Cells {
		if !free[i] {
			places = append(places, i)
		}
	}
	rand.Shuffle(len(places), func(i, j int) { places[i], places[j] = places[j], places[i] })
	for _, i := range places[:g.Mines] {
		g.Cells[i].Mine = true
	}
	g.count()
}

// count works out the numbers of the cells.
func (g *Game) count() {
	for i := range g.Cells {
		g.Cells[i].Near = 0
		for _, n := range g.Around(i) {
			if g.Cells[n].Mine {
				g.Cells[i].Near++
			}
		}
	}
}

// Open opens a closed cell that has no flag. A cell without mines around it
// opens the cells around it too. It reports whether a cell was opened.
func (g *Game) Open(i int) bool {
	if c := g.Cells[i]; g.Over() || c.Open || c.Mark == Flag {
		return false
	}
	if g.State == Ready {
		g.lay(i)
		g.State = Playing
	}
	g.open(i)
	g.settle()
	return true
}

func (g *Game) open(first int) {
	todo := []int{first}
	for len(todo) > 0 {
		i := todo[len(todo)-1]
		todo = todo[:len(todo)-1]
		c := &g.Cells[i]
		if c.Open || c.Mark == Flag {
			continue
		}
		c.Open, c.Mark = true, None
		if !c.Mine && c.Near == 0 {
			todo = append(todo, g.Around(i)...)
		}
	}
}

// settle sees whether the game was won or lost. When it is won the mines
// get their flags.
func (g *Game) settle() {
	closed := 0
	for _, c := range g.Cells {
		switch {
		case c.Open && c.Mine:
			g.State = Lost
			return
		case !c.Open:
			closed++
		}
	}
	if closed == g.Mines {
		g.State = Won
		for i := range g.Cells {
			if g.Cells[i].Mine {
				g.Cells[i].Mark = Flag
			}
		}
	}
}

// CanChord reports whether Chord opens cells: the cell is an open number
// with as many flags around it, and with closed cells that have none.
func (g *Game) CanChord(i int) bool {
	c := g.Cells[i]
	if g.Over() || !c.Open || c.Near == 0 {
		return false
	}
	flags, closed := 0, 0
	for _, n := range g.Around(i) {
		switch {
		case g.Cells[n].Mark == Flag:
			flags++
		case !g.Cells[n].Open:
			closed++
		}
	}
	return flags == c.Near && closed > 0
}

// Chord opens the cells around a number that has all its flags. With a flag
// in the wrong place that opens a mine.
func (g *Game) Chord(i int) bool {
	if !g.CanChord(i) {
		return false
	}
	for _, n := range g.Around(i) {
		g.open(n)
	}
	g.settle()
	return true
}

// Toggle puts a flag on a closed cell, or takes it away. With questions a
// question mark comes after the flag.
func (g *Game) Toggle(i int, questions bool) bool {
	c := &g.Cells[i]
	if g.Over() || c.Open {
		return false
	}
	switch {
	case c.Mark == None:
		c.Mark = Flag
	case c.Mark == Flag && questions:
		c.Mark = Question
	default:
		c.Mark = None
	}
	return true
}

// ClearQuestions takes all question marks away.
func (g *Game) ClearQuestions() {
	for i := range g.Cells {
		if g.Cells[i].Mark == Question {
			g.Cells[i].Mark = None
		}
	}
}

// String writes a game as one line of text: the size, the number of mines
// and a letter for every cell.
func (g *Game) String() string {
	var b strings.Builder
	fmt.Fprintf(&b, "%dx%dx%d:", g.W, g.H, g.Mines)
	for _, c := range g.Cells {
		v := byte(c.Mark) << 2
		if c.Mine {
			v |= 1
		}
		if c.Open {
			v |= 2
		}
		b.WriteByte('a' + v)
	}
	return b.String()
}

// Parse reads a game that String wrote and that is not over.
func Parse(s string) (*Game, error) {
	bad := errors.New("not a saved game")
	head, cells, _ := strings.Cut(s, ":")
	var w, h, mines int
	if n, err := fmt.Sscanf(head, "%dx%dx%d", &w, &h, &mines); n != 3 || err != nil {
		return nil, bad
	}
	l := Custom(w, h, mines)
	if l.W != w || l.H != h || l.Mines != mines || len(cells) != w*h {
		return nil, bad
	}
	g := New(l)
	laid, opened := 0, 0
	for i := range g.Cells {
		v := cells[i] - 'a' // a byte: what comes before the a is large
		c := Cell{Mine: v&1 != 0, Open: v&2 != 0, Mark: Mark(v >> 2)}
		if v >= 12 || c.Open && (c.Mine || c.Mark != None) {
			return nil, bad
		}
		if c.Mine {
			laid++
		}
		if c.Open {
			opened++
		}
		g.Cells[i] = c
	}
	switch {
	case laid == 0 && opened == 0:
	case laid == mines && opened > 0 && opened < w*h-mines:
		g.State = Playing
		g.count()
	default:
		return nil, bad
	}
	return g, nil
}
