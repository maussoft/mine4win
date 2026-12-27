// Command mine4win is Minesweeper for Windows, without ads, account or
// subscription.
package main

import (
	"fmt"
	"os"
	"runtime"
	"runtime/debug"
	"strings"

	"github.com/maussoft/mine4win/internal/diag"
	"github.com/maussoft/mine4win/internal/ui"
	"github.com/maussoft/mine4win/internal/update"
	wui "github.com/rodrigocfd/windigo/ui"
)

// version is set at build time by release.sh (-ldflags -X main.version=...).
var version = "dev"

func main() {
	runtime.LockOSThread() // the Win32 GUI is single-threaded
	diag.Start("mine4win", version, update.Verify)

	defer func() {
		if r := recover(); r != nil {
			diag.Crash(r, debug.Stack())
			wui.MsgError(nil, "mine4win", "mine4win crashed", fmt.Sprintf("%v\n\n%s", r, debug.Stack()))
			os.Exit(2)
		}
	}()

	var opts ui.Options
	for _, arg := range os.Args[1:] {
		switch strings.ToLower(arg) {
		case "--demo", "/demo":
			opts.Demo = true
		}
	}
	diag.Exit(ui.Run(version, opts))
}
