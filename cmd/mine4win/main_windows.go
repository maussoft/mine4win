// Command mine4win is Minesweeper for Windows, without ads, account or
// subscription.
package main

import (
	"fmt"
	"os"
	"runtime"
	"runtime/debug"

	"github.com/mevdschee/mine4win/internal/ui"
	wui "github.com/rodrigocfd/windigo/ui"
)

// version is set at build time by release.sh (-ldflags -X main.version=...).
var version = "dev"

func main() {
	runtime.LockOSThread() // the Win32 GUI is single-threaded

	defer func() {
		if r := recover(); r != nil {
			wui.MsgError(nil, "mine4win", "mine4win crashed", fmt.Sprintf("%v\n\n%s", r, debug.Stack()))
			os.Exit(2)
		}
	}()

	os.Exit(ui.Run(version))
}
