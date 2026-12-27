//go:build windows

package ui

import "github.com/maussoft/mine4win/internal/config"

// With --demo mine4win opens with a game that is under way, to make a
// screenshot. The settings and statistics of the user are not read, and
// nothing is saved.

// demoGame is a field of 16 by 16 with 40 mines, as in the settings.
const demoGame = "16x16x40:" +
	"aaaaaaaaaaaaaaab" +
	"aaaaaaaaaabaaaaa" +
	"abaaabaaababaaab" +
	"ccccabbaabaaaccc" +
	"cccfccccfcccbccc" +
	"ccccccccfccccccc" +
	"ccccccccfccccccc" +
	"ccccccccfccccccb" +
	"cfccccfccccfcfca" +
	"ccffcfccccccccca" +
	"ccfabfccccccfccb" +
	"cccccccccccbaaaa" +
	"ccccccbbaabaaaaa" +
	"cccccccaaabbaaaa" +
	"ccbccccaaaaaaaaa" +
	"abaccccbbaaaabaa"

func demoSettings() *config.Settings {
	s := config.Default()
	s.Level, s.Game, s.Seconds = "intermediate", demoGame, 97
	return s
}
