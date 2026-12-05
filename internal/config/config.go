// Package config keeps the settings of mine4win in
// %APPDATA%\mine4win\settings.json.
package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// Settings is everything that is remembered between runs.
type Settings struct {
	Level     string `json:"level"` // like "beginner", or "custom"
	Custom    Custom `json:"custom"`
	Questions bool   `json:"questionMarks"`
	Animate   bool   `json:"animations"`

	// The game that was left, to go on with later.
	Game    string `json:"game"`
	Seconds int    `json:"seconds"` // how long it was played

	// The window, in pixels; without Placed it is where Windows puts it.
	X         int  `json:"x"`
	Y         int  `json:"y"`
	Width     int  `json:"width"`
	Height    int  `json:"height"`
	Placed    bool `json:"placed"`
	Maximized bool `json:"maximized"`
}

// Custom is the size of a custom field.
type Custom struct {
	Width  int `json:"width"`
	Height int `json:"height"`
	Mines  int `json:"mines"`
}

// Default returns the settings of a first run.
func Default() *Settings {
	return &Settings{Level: "beginner", Custom: Custom{Width: 20, Height: 20, Mines: 60}, Animate: true}
}

// Dir returns the folder of the settings file.
func Dir() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "mine4win"), nil
}

// Load reads the settings; without a readable file it returns the defaults.
func Load(dir string) *Settings {
	s := Default()
	data, err := os.ReadFile(filepath.Join(dir, "settings.json"))
	if err != nil {
		return s
	}
	if json.Unmarshal(data, s) != nil {
		return Default()
	}
	if s.Width < 0 || s.Height < 0 {
		s.Width, s.Height = 0, 0
	}
	s.Seconds = max(0, s.Seconds)
	return s
}

// Save writes the settings.
func (s *Settings) Save(dir string) error {
	return Write(dir, "settings.json", s)
}

// Write writes a value as JSON to a file in the folder, in one piece: the
// file is whole or it is the old one.
func Write(dir, name string, v any) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	tmp := filepath.Join(dir, name+".tmp")
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, filepath.Join(dir, name))
}
