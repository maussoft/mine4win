package stats

import (
	"os"
	"path/filepath"
	"testing"
)

func TestStats(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "sub")
	s := Load(dir)
	if len(s) != 0 || s.Of("expert") != (Record{}) || s.Of("expert").Percent() != 0 {
		t.Fatalf("without a file: %+v", s)
	}
	for i, seconds := range []int{300, 200, 250} {
		s.Start("expert")
		if best := s.Win("expert", seconds); best != (i < 2) {
			t.Errorf("game %d: best %v", i, best)
		}
	}
	s.Start("expert")
	s.Lose("expert")
	s.Start("expert")
	s.Win("expert", 400)
	s.Start("beginner")
	want := Record{Played: 5, Won: 4, Streak: 1, BestStreak: 3, BestTime: 200}
	if got := s.Of("expert"); got != want || got.Percent() != 80 {
		t.Fatalf("got %+v, %d%%", got, got.Percent())
	}
	if err := s.Save(dir); err != nil {
		t.Fatal(err)
	}
	back := Load(dir)
	if back.Of("expert") != want || back.Of("beginner").Played != 1 || len(back) != 2 {
		t.Fatalf("read back %+v", back)
	}
	back.Reset()
	if len(back) != 0 {
		t.Error("reset")
	}
	os.WriteFile(filepath.Join(dir, file), []byte(`{"expert":null,"x":{"played":2}}`), 0o600)
	if s := Load(dir); len(s) != 1 || s.Of("x").Played != 2 {
		t.Errorf("with an empty record: %+v", s)
	}
	os.WriteFile(filepath.Join(dir, file), []byte("{broken"), 0o600)
	if s := Load(dir); len(s) != 0 {
		t.Errorf("with a broken file: %+v", s)
	}
}
