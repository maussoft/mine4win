// Package stats keeps the statistics of the games in
// %APPDATA%\mine4win\statistics.json: for every level how many games
// were played and won, and the best of them.
package stats

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/mevdschee/mine4win/internal/config"
)

const file = "statistics.json"

// Record is what is kept of a level.
type Record struct {
	Played     int `json:"played"` // games in which a cell was opened
	Won        int `json:"won"`
	Streak     int `json:"streak"`     // games won in a row, until now
	BestStreak int `json:"bestStreak"` // the most games won in a row
	BestTime   int `json:"bestTime"`   // the shortest game that was won, in seconds
}

// Percent is the part of the games played that was won.
func (r Record) Percent() int {
	if r.Played == 0 {
		return 0
	}
	return (r.Won*100 + r.Played/2) / r.Played
}

// Stats holds a record for every level, by its name.
type Stats map[string]*Record

// Load reads the statistics; without a readable file there are none.
func Load(dir string) Stats {
	s := Stats{}
	if data, err := os.ReadFile(filepath.Join(dir, file)); err == nil && json.Unmarshal(data, &s) != nil {
		return Stats{}
	}
	for name, r := range s {
		if r == nil {
			delete(s, name)
		}
	}
	return s
}

// Save writes the statistics.
func (s Stats) Save(dir string) error { return config.Write(dir, file, s) }

// Of returns the record of a level.
func (s Stats) Of(level string) Record {
	if r := s[level]; r != nil {
		return *r
	}
	return Record{}
}

func (s Stats) record(level string) *Record {
	if s[level] == nil {
		s[level] = &Record{}
	}
	return s[level]
}

// Start counts a game as played: when its first cell is opened.
func (s Stats) Start(level string) { s.record(level).Played++ }

// Win counts a game that was started as won. It reports whether it was the
// shortest one. A game takes at least a second: without one there is no best
// time.
func (s Stats) Win(level string, seconds int) bool {
	seconds = max(1, seconds)
	r := s.record(level)
	r.Won++
	r.Played = max(r.Played, r.Won) // a file that was changed by hand
	r.Streak++
	r.BestStreak = max(r.BestStreak, r.Streak)
	if r.BestTime == 0 || seconds < r.BestTime {
		r.BestTime = seconds
		return true
	}
	return false
}

// Lose ends the row of games won: a game that was started was given up.
func (s Stats) Lose(level string) { s.record(level).Streak = 0 }

// Reset forgets everything.
func (s Stats) Reset() {
	for name := range s {
		delete(s, name)
	}
}
