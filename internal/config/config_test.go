package config

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestSaveAndLoad(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "sub")
	if got := Load(dir); !reflect.DeepEqual(got, Default()) {
		t.Fatalf("without a file: %+v", got)
	}
	s := Default()
	s.Level, s.Questions, s.Custom.Mines, s.Game, s.Seconds, s.Width, s.Placed = "expert", true, 7, "x", 75, 900, true
	if err := s.Save(dir); err != nil {
		t.Fatal(err)
	}
	if got := Load(dir); !reflect.DeepEqual(got, s) {
		t.Fatalf("got %+v, want %+v", got, s)
	}
	os.WriteFile(filepath.Join(dir, "settings.json"), []byte("{broken"), 0o600)
	if got := Load(dir); !reflect.DeepEqual(got, Default()) {
		t.Fatalf("with a broken file: %+v", got)
	}
	os.WriteFile(filepath.Join(dir, "settings.json"), []byte(`{"width":-5,"seconds":-5,"animations":false}`), 0o600)
	if got := Load(dir); got.Level != "beginner" || got.Width != 0 || got.Seconds != 0 || got.Animate {
		t.Fatalf("with values out of range: %+v", got)
	}
}
