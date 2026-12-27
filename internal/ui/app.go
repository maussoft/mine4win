//go:build windows

package ui

import (
	"fmt"
	"image"
	"syscall"
	"time"

	"github.com/maussoft/mine4win/internal/config"
	"github.com/maussoft/mine4win/internal/layout"
	"github.com/maussoft/mine4win/internal/mines"
	"github.com/maussoft/mine4win/internal/stats"
	"github.com/rodrigocfd/windigo/co"
	"github.com/rodrigocfd/windigo/ui"
	"github.com/rodrigocfd/windigo/win"
)

const (
	appName = "mine4win"
	repoURL = "https://github.com/maussoft/mine4win"
	author  = "Maussoft B.V."
	iconId  = 1 // RT_GROUP_ICON "#1" in winres/winres.json
)

// Menu and accelerator commands.
const (
	cmdNew uint16 = 0x9000 + iota
	cmdCustom
	cmdStatistics
	cmdExit
	cmdQuestions
	cmdAnimate
	cmdZoomIn
	cmdZoomOut
	cmdZoomReset
	cmdHelp
	cmdUpdate
	cmdAbout
	cmdLevel // and the ones after it, one for each of mines.Levels
)

// The timers of the window.
const (
	timerFade  = iota + 1 // tiles that change
	timerClock            // shows the time of the game
)

// menuLine is the height of the line between the menu bar and the field, at
// the top of the client area. It is only seen in dark mode: in light mode
// Windows draws a line under the menu bar, and this one has the colour of
// the window.
const menuLine = 1

// App is the main window with its game.
type App struct {
	wnd     *ui.Main
	menu    win.HMENU
	cfg     *config.Settings
	cfgDir  string
	demo    bool // a made-up game, and nothing is kept
	stats   stats.Stats
	version string
	metrics layout.Metrics

	game *mines.Game
	best bool // the game was won in the best time
	// The time of the game: what was played before, and since when the
	// clock runs now. The clock stands still when since is zero.
	elapsed   time.Duration
	since     time.Time
	minimized bool

	// The size of the cells that the player wants, and the one that the
	// window was last given. They differ for a field that is too large for
	// the screen; the next field gets the size that is wanted again.
	wanted, given int

	board // the field as it is drawn
}

// Options are the arguments of the program.
type Options struct {
	Demo bool // open with a game that is under way, and keep no settings
}

// Run shows the main window and returns the exit code.
func Run(version string, opts Options) int {
	a := &App{version: version, demo: opts.Demo}
	a.epoch = time.Now()
	if a.demo {
		a.cfg, a.stats = demoSettings(), stats.Stats{}
	} else {
		a.cfgDir, _ = config.Dir()
		a.cfg = config.Load(a.cfgDir)
		a.stats = stats.Load(a.cfgDir)
	}
	a.metrics = layout.ForDPI(func(px int) int { return int(dpi(px)) })
	initTheme()

	a.menu = buildMenu()
	show := showCommand()
	if a.cfg.Maximized && show == co.SW_SHOWNORMAL {
		show = co.SW_SHOWMAXIMIZED
	}
	a.wnd = ui.NewMain(ui.OptsMain().
		Title("Minesweeper - "+appName).
		ClassIconId(iconId).
		ClassBrush(win.HBRUSH(0)).
		Menu(a.menu).
		AccelTable(accelerators()).
		Size(int(dpi(400)), int(dpi(400))).
		Center(true).
		CmdShow(show).
		ProcessDlgMsgs(false). // Space and Enter are keys of the game
		Style(co.WS_OVERLAPPEDWINDOW | co.WS_CLIPCHILDREN))
	a.newField()
	a.events()
	return a.wnd.RunAsMain()
}

func buildMenu() win.HMENU {
	bar, _ := win.CreateMenu()
	popup := func(title string, items ...any) {
		m, _ := win.CreatePopupMenu()
		for i := 0; i < len(items); i++ {
			switch v := items[i].(type) {
			case nil:
				appendMenu(m, mfSeparator, 0, "")
			case uint16:
				i++
				appendMenu(m, mfString, uintptr(v), items[i].(string))
			}
		}
		appendMenu(bar, mfPopup, uintptr(m), title)
	}
	game := []any{cmdNew, "&New Game\tF2", nil}
	for i, l := range mines.Levels {
		game = append(game, cmdLevel+uint16(i), fmt.Sprintf("&%s\tCtrl+%d", l.Title, i+1))
	}
	game = append(game, cmdCustom, fmt.Sprintf("&Custom...\tCtrl+%d", len(mines.Levels)+1),
		nil, cmdStatistics, "&Statistics...\tF4", nil, cmdExit, "E&xit")
	popup("&Game", game...)
	popup("&Options",
		cmdQuestions, "&Question Marks",
		cmdAnimate, "&Animations",
		nil,
		cmdZoomIn, "Zoom &In\tCtrl+Plus",
		cmdZoomOut, "Zoom &Out\tCtrl+Minus",
		cmdZoomReset, "&Restore Default Zoom\tCtrl+0")
	popup("&Help",
		cmdHelp, "View &Help\tF1",
		cmdUpdate, "Check for &Updates...",
		nil,
		cmdAbout, "&About "+appName)
	return bar
}

// accelerators are the keys of the menus. The keys of the field are in
// onKey: as accelerators they would be taken from the dialogs.
func accelerators() win.HACCEL {
	const ctrl = co.ACCELF_VIRTKEY | co.ACCELF_CONTROL
	keys := []win.ACCEL{
		{FVirt: co.ACCELF_VIRTKEY, Key: co.VK_F2, Cmd: cmdNew},
		{FVirt: ctrl, Key: co.VK('N'), Cmd: cmdNew},
		{FVirt: co.ACCELF_VIRTKEY, Key: co.VK_F4, Cmd: cmdStatistics},
		{FVirt: co.ACCELF_VIRTKEY, Key: co.VK_F1, Cmd: cmdHelp},
		{FVirt: ctrl, Key: co.VK_OEM_PLUS, Cmd: cmdZoomIn},
		{FVirt: ctrl | co.ACCELF_SHIFT, Key: co.VK_OEM_PLUS, Cmd: cmdZoomIn},
		{FVirt: ctrl, Key: co.VK_ADD, Cmd: cmdZoomIn},
		{FVirt: ctrl, Key: co.VK_OEM_MINUS, Cmd: cmdZoomOut},
		{FVirt: ctrl, Key: co.VK_SUBTRACT, Cmd: cmdZoomOut},
		{FVirt: ctrl, Key: co.VK('0'), Cmd: cmdZoomReset},
		{FVirt: ctrl, Key: co.VK_NUMPAD0, Cmd: cmdZoomReset},
		{FVirt: ctrl, Key: co.VK('1' + len(mines.Levels)), Cmd: cmdCustom},
	}
	for i := range mines.Levels {
		keys = append(keys, win.ACCEL{FVirt: ctrl, Key: co.VK('1' + i), Cmd: cmdLevel + uint16(i)})
	}
	h, _ := win.CreateAcceleratorTable(keys...)
	return h
}

func (a *App) events() {
	on := a.wnd.On()
	on.WmCreate(func(_ ui.WmCreate) int {
		a.openGame()
		a.restoreWindow()
		a.applyTheme()
		return 0
	})
	on.WmDestroy(func() {
		a.cv.free()
		a.tiles.free()
		a.faces.free()
		deleteObject(a.font)
	})
	on.WmSize(func(p ui.WmSize) {
		a.minimized = p.Request() == co.SIZE_REQ_MINIMIZED
		if !a.minimized {
			a.resized()
		}
		a.runClock()
	})
	on.WmEraseBkgnd(func(p ui.WmEraseBkgnd) int {
		// All that shows of the window itself is the line under the menu bar.
		if rc, err := a.wnd.Hwnd().GetClientRect(); err == nil {
			line := colors.window
			if ownBar {
				line = colors.line
			}
			fillRect(uintptr(p.Hdc()), &rc, line)
		}
		return 1
	})
	on.WmActivate(func(p ui.WmActivate) {
		if p.Event() != co.WA_INACTIVE && !p.IsMinimized() {
			a.focus()
		}
	})
	on.WmClose(func() {
		a.saveSettings()
		a.wnd.Hwnd().DestroyWindow()
	})
	on.Wm(co.WM_QUERYENDSESSION, func(_ ui.Wm) uintptr {
		a.saveSettings()
		return 1
	})
	on.WmInitMenuPopup(func(_ ui.WmInitMenuPopup) { a.updateMenu() })
	on.WmGetMinMaxInfo(func(p ui.WmGetMinMaxInfo) {
		if a.game == nil {
			return
		}
		frame := a.frame()
		least := a.metrics.Size(a.game.W, a.game.H, a.metrics.MinCell).Add(frame)
		p.Info().PtMinTrackSize = win.POINT{X: int32(least.X), Y: int32(least.Y)}
	})
	for _, msg := range []co.WM{wmSettingChange, co.WM_SYSCOLORCHANGE, co.WM_THEMECHANGED} {
		on.Wm(msg, func(p ui.Wm) uintptr {
			if loadTheme() || p.Msg != wmSettingChange {
				a.applyTheme()
			}
			return a.wnd.Hwnd().DefWindowProc(p.Msg, p.WParam, p.LParam)
		})
	}
	a.menuBarEvents()

	commands := map[uint16]func(){
		cmdNew:        a.newGame,
		cmdCustom:     a.customGame,
		cmdStatistics: a.showStatistics,
		cmdExit:       func() { a.wnd.Hwnd().PostMessage(co.WM_CLOSE, 0, 0) },
		cmdQuestions: func() {
			a.cfg.Questions = !a.cfg.Questions
			if !a.cfg.Questions {
				a.game.ClearQuestions()
				a.update(-1)
			}
		},
		cmdAnimate:   func() { a.cfg.Animate = !a.cfg.Animate },
		cmdZoomIn:    func() { a.zoom(cmdZoomIn) },
		cmdZoomOut:   func() { a.zoom(cmdZoomOut) },
		cmdZoomReset: func() { a.zoom(cmdZoomReset) },
		cmdHelp:      func() { shellOpen(a.wnd.Hwnd(), repoURL+"#readme") },
		cmdUpdate:    a.checkForUpdates,
		cmdAbout:     func() { showAbout(a) },
	}
	for i, l := range mines.Levels {
		commands[cmdLevel+uint16(i)] = func() { a.setLevel(l) }
	}
	for id, fn := range commands {
		on.WmCommandAccelMenu(id, func() {
			a.release()
			fn()
		})
	}
}

func (a *App) updateMenu() {
	// The custom level comes before the others in the numbers of the
	// commands, so the items are marked one by one.
	items := []uint16{cmdCustom}
	chosen := cmdCustom
	for i, l := range mines.Levels {
		items = append(items, cmdLevel+uint16(i))
		if l == a.game.Level {
			chosen = cmdLevel + uint16(i)
		}
	}
	for _, id := range items {
		if id == chosen {
			chooseItem(a.menu, id, id, id)
		} else {
			a.menu.CheckMenuItemByCmd(false, id)
		}
	}
	a.menu.CheckMenuItemByCmd(a.cfg.Questions, cmdQuestions)
	a.menu.CheckMenuItemByCmd(a.cfg.Animate, cmdAnimate)
	enableItems(a.menu, a.canZoom(cmdZoomIn), cmdZoomIn)
	enableItems(a.menu, a.canZoom(cmdZoomOut), cmdZoomOut)
	enableItems(a.menu, a.canZoom(cmdZoomReset), cmdZoomReset)
}

// ---- the window ----

// frame is what the window is larger than the room for the field.
func (a *App) frame() image.Point {
	wr, err1 := a.wnd.Hwnd().GetWindowRect()
	cr, err2 := a.wnd.Hwnd().GetClientRect()
	if err1 != nil || err2 != nil {
		return image.Pt(0, menuLine)
	}
	return image.Pt(int(wr.Right-wr.Left-cr.Right), int(wr.Bottom-wr.Top-cr.Bottom)+menuLine)
}

// restoreWindow puts the window, which is still hidden, where it was. In the
// first run it goes around the field, in the middle of the screen.
func (a *App) restoreWindow() {
	h := a.wnd.Hwnd()
	wp, err := h.GetWindowPlacement()
	if err != nil || !a.cfg.Placed || a.cfg.Width < 100 || a.cfg.Height < 100 {
		a.wanted = a.metrics.Base
		a.wrapField(a.wanted, true)
		return
	}
	wp.RcNormalPosition = win.RECT{Left: int32(a.cfg.X), Top: int32(a.cfg.Y),
		Right: int32(a.cfg.X + a.cfg.Width), Bottom: int32(a.cfg.Y + a.cfg.Height)}
	wp.ShowCmd = co.SW_HIDE
	wp.SetLength()
	h.SetWindowPlacement(&wp) // moves it back on screen when needed
}

// workArea is the part of the screen that a window can take.
func (a *App) workArea() (image.Rectangle, bool) {
	info, err := a.wnd.Hwnd().MonitorFromWindow(co.MONITOR_DEFAULTTONEAREST).GetMonitorInfo()
	if err != nil {
		return image.Rectangle{}, false
	}
	rc := info.RcWork
	return image.Rect(int(rc.Left), int(rc.Top), int(rc.Right), int(rc.Bottom)), true
}

// zoomed returns the size of the cells after Zoom In or Zoom Out, which is
// the size that they have now when the command does nothing. A maximized window
// has no zoom: the field fills it.
func (a *App) zoomed(cmd uint16) int {
	if a.lay == nil {
		return 0
	}
	cell := a.lay.Cell
	work, ok := a.workArea()
	if h := a.wnd.Hwnd(); !ok || h.IsZoomed() || h.IsIconic() {
		return cell
	}
	most := a.metrics.Fit(a.game.W, a.game.H, work.Size().Sub(a.frame()))
	if cmd == cmdZoomIn {
		return max(cell, min(most, a.metrics.Step(cell, 1)))
	}
	return a.metrics.Step(cell, -1)
}

// canZoom reports whether a zoom command does something. The default zoom
// also takes the room around the field away, so it is there for any size.
func (a *App) canZoom(cmd uint16) bool {
	if cmd == cmdZoomReset {
		return !a.wnd.Hwnd().IsZoomed()
	}
	return a.lay != nil && a.zoomed(cmd) != a.lay.Cell
}

// zoom makes the cells larger or smaller, and the window with them.
func (a *App) zoom(cmd uint16) {
	if !a.canZoom(cmd) {
		return
	}
	a.wanted = a.metrics.Base
	if cmd != cmdZoomReset {
		a.wanted = a.zoomed(cmd)
	}
	a.wrapField(a.wanted, false)
}

// wrapField gives the window the size that fits around the field with cells
// of a size, or smaller ones when the screen has no room for them.
func (a *App) wrapField(cell int, center bool) {
	h := a.wnd.Hwnd()
	if cell <= 0 || h.IsZoomed() || h.IsIconic() {
		return
	}
	wr, err := h.GetWindowRect()
	if err != nil {
		return
	}
	work, ok := a.workArea()
	if !ok {
		return
	}
	frame := a.frame()
	cell = min(cell, a.metrics.Fit(a.game.W, a.game.H, work.Size().Sub(frame)))
	a.given = cell
	size := a.metrics.Size(a.game.W, a.game.H, cell).Add(frame)
	// The middle of the title bar stays where it is.
	at := image.Pt((int(wr.Left+wr.Right)-size.X)/2, int(wr.Top))
	if center {
		at = work.Min.Add(work.Size().Sub(size).Div(2))
	}
	at.X = max(work.Min.X, min(at.X, work.Max.X-size.X))
	at.Y = max(work.Min.Y, min(at.Y, work.Max.Y-size.Y))
	h.SetWindowPos(0, win.POINT{X: int32(at.X), Y: int32(at.Y)}, win.SIZE{Cx: int32(size.X), Cy: int32(size.Y)},
		co.SWP_NOZORDER|co.SWP_NOACTIVATE)
}

// showCommand tells how the window appears: as a shortcut asks for.
func showCommand() co.SW {
	var si syscall.StartupInfo
	if syscall.GetStartupInfo(&si) == nil && si.Flags&1 != 0 { // STARTF_USESHOWWINDOW
		switch co.SW(si.ShowWindow) {
		case co.SW_SHOWMINIMIZED, co.SW_SHOWMAXIMIZED, co.SW_MINIMIZE, co.SW_SHOWMINNOACTIVE:
			return co.SW(si.ShowWindow)
		}
	}
	return co.SW_SHOWNORMAL
}

func (a *App) saveSettings() {
	if a.demo {
		return
	}
	h := a.wnd.Hwnd()
	if wp, err := h.GetWindowPlacement(); err == nil {
		rc := wp.RcNormalPosition
		a.cfg.X, a.cfg.Y, a.cfg.Width, a.cfg.Height = int(rc.Left), int(rc.Top), int(rc.Right-rc.Left), int(rc.Bottom-rc.Top)
		a.cfg.Placed, a.cfg.Maximized = true, h.IsZoomed()
	}
	a.cfg.Game, a.cfg.Seconds = "", 0
	if a.game.State == mines.Playing {
		a.cfg.Game, a.cfg.Seconds = a.game.String(), a.seconds()
	}
	a.cfg.Save(a.cfgDir)
}

func (a *App) saveStats() {
	if !a.demo {
		a.stats.Save(a.cfgDir)
	}
}

// ---- the game ----

// level is the level of the settings.
func (a *App) level() mines.Level {
	for _, l := range mines.Levels {
		if l.Name == a.cfg.Level {
			return l
		}
	}
	if a.cfg.Level == "custom" {
		return mines.Custom(a.cfg.Custom.Width, a.cfg.Custom.Height, a.cfg.Custom.Mines)
	}
	return mines.Levels[0]
}

// openGame goes on with the game that was left, or starts a new one.
func (a *App) openGame() {
	l := a.level()
	if g, err := mines.Parse(a.cfg.Game); err == nil && g.Level == l && g.State == mines.Playing {
		a.show(g, time.Duration(a.cfg.Seconds)*time.Second)
		return
	}
	a.show(mines.New(l), 0)
}

// show puts a game in the window.
func (a *App) show(g *mines.Game, elapsed time.Duration) {
	a.release()
	a.stopClock()
	fresh := a.game == nil || a.game.Level != g.Level
	a.game, a.elapsed, a.best = g, elapsed, false
	if fresh {
		a.resetField()
	} else {
		a.update(-1)
	}
	a.runClock()
}

// newGame starts a game of the same level. A game that was not finished is
// lost.
func (a *App) newGame() {
	if a.game.State == mines.Playing && a.counts() {
		a.stats.Lose(a.game.Name)
		a.saveStats()
	}
	a.show(mines.New(a.level()), 0)
}

// setLevel starts a game of a level, in a window that fits around it.
func (a *App) setLevel(l mines.Level) {
	same := l == a.game.Level
	a.cfg.Level = l.Name
	if l.Name == "custom" {
		a.cfg.Custom = config.Custom{Width: l.W, Height: l.H, Mines: l.Mines}
	}
	if cell := a.lay.Cell; cell != a.given && !a.wnd.Hwnd().IsZoomed() {
		a.wanted = cell // the player gave the window another size
	}
	a.newGame()
	if !same {
		a.wrapField(a.wanted, false)
	}
}

// counts reports whether the game is in the statistics: a custom one is not.
func (a *App) counts() bool { return a.game.Name != "custom" }

// play opens a cell, or the cells around a number that has its flags.
func (a *App) play(i int) {
	before := a.game.State
	var done bool
	if a.game.Cells[i].Open {
		done = a.game.Chord(i)
	} else {
		done = a.game.Open(i)
	}
	if !done {
		return
	}
	if a.counts() {
		if before == mines.Ready {
			a.stats.Start(a.game.Name)
		}
		// The clock still runs here, so this is the time of the game.
		switch a.game.State {
		case mines.Won:
			a.best = a.stats.Win(a.game.Name, a.seconds())
		case mines.Lost:
			a.stats.Lose(a.game.Name)
		}
		if before == mines.Ready || a.game.Over() {
			a.saveStats()
		}
	}
	a.runClock()
	a.update(i)
}

// flag puts a flag on a cell, or takes it away.
func (a *App) flag(i int) {
	if a.game.Toggle(i, a.cfg.Questions) {
		a.update(-1)
	}
}

// ---- the clock ----

// seconds is how long the game was played.
func (a *App) seconds() int {
	d := a.elapsed
	if !a.since.IsZero() {
		d += time.Since(a.since)
	}
	return int(d / time.Second)
}

// runClock starts or stops the clock. It runs from the first cell until the
// game is over, and stands still while the window is minimized.
func (a *App) runClock() {
	run := a.game != nil && a.game.State == mines.Playing && !a.minimized
	switch {
	case run && a.since.IsZero():
		a.since = time.Now()
		a.wnd.Hwnd().SetTimer(timerClock, 200) // so that no second is skipped
	case !run:
		a.stopClock()
	}
	a.redrawHead()
}

func (a *App) stopClock() {
	if !a.since.IsZero() {
		a.elapsed += time.Since(a.since)
		a.since = time.Time{}
		a.wnd.Hwnd().KillTimer(timerClock)
	}
}

// clockText writes seconds as minutes and seconds, like 3:07.
func clockText(seconds int) string {
	if seconds >= 3600 {
		return fmt.Sprintf("%d:%02d:%02d", seconds/3600, seconds/60%60, seconds%60)
	}
	return fmt.Sprintf("%d:%02d", seconds/60, seconds%60)
}
