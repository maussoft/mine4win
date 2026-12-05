package mines

import (
	"reflect"
	"strings"
	"testing"
)

// field makes a game of rows in which * is a mine.
func field(rows ...string) *Game {
	g := New(Level{Name: "test", W: len(rows[0]), H: len(rows), Mines: strings.Count(strings.Join(rows, ""), "*")})
	for i, r := range strings.Join(rows, "") {
		g.Cells[i].Mine = r == '*'
	}
	g.count()
	g.State = Playing
	return g
}

func opened(g *Game) int {
	n := 0
	for _, c := range g.Cells {
		if c.Open {
			n++
		}
	}
	return n
}

func TestFirstCellIsFree(t *testing.T) {
	levels := append([]Level{Custom(5, 5, 99), Custom(60, 40, 9999)}, Levels...)
	for _, l := range levels {
		for i := range l.W * l.H {
			g := New(l)
			if !g.Open(i) || g.State == Lost || g.Cells[i].Near != 0 {
				t.Fatalf("%v: cell %d is not free", l, i)
			}
			laid := 0
			for _, c := range g.Cells {
				if c.Mine {
					laid++
				}
			}
			if laid != l.Mines {
				t.Fatalf("%v: %d mines", l, laid)
			}
		}
	}
}

func TestOpen(t *testing.T) {
	g := field(
		"....*",
		".....",
		".....",
		"*....",
		".....")
	g.Toggle(2, false) // a flag stays closed
	if g.Open(2) {
		t.Error("a flag was opened")
	}
	g.Open(4 * 5) // a number opens alone
	if opened(g) != 1 || g.Cells[20].Near != 1 {
		t.Errorf("%d cells open", opened(g))
	}
	g.Open(24)
	if opened(g) != 22 || g.State != Playing {
		t.Errorf("%d cells open, state %d", opened(g), g.State)
	}
	g.Toggle(2, false)
	g.Open(2)
	if g.State != Won || g.Left() != 0 {
		t.Errorf("state %d, %d left", g.State, g.Left())
	}
	if g.Open(4) || g.Toggle(4, false) || g.Chord(3) {
		t.Error("a game that is over goes on")
	}
}

func TestChord(t *testing.T) {
	rows := []string{"*..", "...", "..*"}
	g := field(rows...)
	g.Open(4)
	if g.Chord(4) || g.Chord(0) {
		t.Error("a chord without flags")
	}
	g.Toggle(0, false)
	g.Toggle(8, false)
	if !g.Chord(4) || g.State != Won {
		t.Errorf("state %d", g.State)
	}
	g = field(rows...)
	g.Open(4)
	g.Toggle(0, false)
	g.Toggle(1, false) // the wrong place
	if !g.Chord(4) || g.State != Lost || !g.Cells[8].Open || g.Cells[0].Open {
		t.Errorf("state %d", g.State)
	}
}

func TestToggle(t *testing.T) {
	g := New(Levels[0])
	var marks []Mark
	for range 3 {
		g.Toggle(0, true)
		marks = append(marks, g.Cells[0].Mark)
	}
	g.Toggle(0, false)
	g.Toggle(0, false)
	if !reflect.DeepEqual(marks, []Mark{Flag, Question, None}) || g.Cells[0].Mark != None {
		t.Errorf("%v", marks)
	}
	for i := range 12 {
		g.Toggle(i, false)
	}
	if g.Left() != -2 {
		t.Errorf("%d left", g.Left())
	}
	g.Cells[20].Mark = Question
	g.ClearQuestions()
	if g.Cells[20].Mark != None || g.Cells[0].Mark != Flag {
		t.Error("ClearQuestions")
	}
}

func TestParse(t *testing.T) {
	g := New(Levels[2])
	g.Toggle(5, true)
	for range 2 {
		back, err := Parse(g.String())
		if err != nil || !reflect.DeepEqual(g, back) {
			t.Fatalf("%s came back as %v, %v", g, back, err)
		}
		g.Open(200)
		g.Toggle(0, true)
	}
	all := strings.Repeat("a", 25)
	for _, s := range []string{"", "5x5x3", "5x5x3:", "5x5x99:" + all, "-5x5x3:" + all, "5x5x3:" + all + "a",
		"5x5x3:b" + all[1:], "5x5x3:c" + all[1:], "5x5x3:z" + all[1:], "5x5x3:A" + all[1:], "5x5x1:db" + all[2:]} {
		if _, err := Parse(s); err == nil {
			t.Errorf("%q was read", s)
		}
	}
}

func TestCustom(t *testing.T) {
	if l := Custom(1, 1000, 0); l.W != MinSize || l.H != MaxH || l.Mines != 1 {
		t.Errorf("%+v", l)
	}
	if l := Custom(30, 16, 99); l != Levels[2] {
		t.Errorf("%+v", l)
	}
}
