//go:build windows

package ui

// The field and the line above it: the mines that are left, the face and
// the time. The tiles and the face are drawn once in the size of the window
// and copied from there. A tile that changes fades into the new one, and
// the tiles that open together do so from the one that was clicked outwards.

import (
	"image"
	"math"
	"slices"
	"strconv"
	"time"

	"github.com/mevdschee/mine4win/internal/art"
	"github.com/mevdschee/mine4win/internal/layout"
	"github.com/mevdschee/mine4win/internal/mines"
	"github.com/rodrigocfd/windigo/co"
	"github.com/rodrigocfd/windigo/ui"
	"github.com/rodrigocfd/windigo/win"
)

// Times in milliseconds.
const (
	fadeTime = 130.0 // a tile that changes
	fadeStep = 16.0  // later for every cell that it is further away
	fadeMost = 320.0 // the latest that a tile starts
)

// What the mouse is on or holds, apart from the number of a cell.
const (
	nothing = -1
	onFace  = -2
)

// fade is a tile that changes. One that does not has no time to take.
type fade struct {
	from       art.Tile
	start, dur float64
}

// board is the field as it is drawn.
type board struct {
	fld    *ui.Control // a control that fills the window
	epoch  time.Time
	cw, ch int32 // the size of the field
	cv     canvas
	lay    *layout.Layout

	// The tiles and the faces: where they are on the sheet, and the bitmap.
	tileSheet, faceSheet *art.Sheet
	tiles, faces         *picture
	font                 uintptr // of the line above the field

	shown  []art.Tile // what every cell looks like
	fades  []fade
	fading bool // timerFade runs

	hot      int // the cell under the mouse, or nothing or onFace
	tracking bool
	held     int // what a button was pressed on and still is
	holding  bool
	button   co.VK // that was pressed
	down     []int // the cells that were down when it was let go

	cursor     int // the cell of the keyboard
	showCursor bool
	clock      string // the time that is shown
}

// now is the time in milliseconds since the program started.
func (a *App) now() float64 { return float64(time.Since(a.epoch)) / float64(time.Millisecond) }

// newField makes the control that the field is drawn on. It has the
// keyboard, for the keys that are not in a menu.
func (a *App) newField() {
	a.hot, a.held = nothing, nothing
	a.fld = ui.NewControl(a.wnd, ui.OptsControl().
		ClassCursor(win.HCURSOR(loadCursor(idcArrow))).
		ClassBrush(win.HBRUSH(0)).
		Style(co.WS_CHILD|co.WS_VISIBLE|co.WS_TABSTOP).
		ExStyle(co.WS_EX_LEFT))
	a.fieldEvents()
}

// focus gives the field the keyboard.
func (a *App) focus() {
	if h := a.fld.Hwnd(); h != 0 && win.GetFocus() != h {
		h.SetFocus()
	}
}

func toRect(r image.Rectangle) win.RECT {
	return win.RECT{Left: int32(r.Min.X), Top: int32(r.Min.Y), Right: int32(r.Max.X), Bottom: int32(r.Max.Y)}
}

// invalidate has a part of the field painted again, or all of it with nil.
func (a *App) invalidate(rc *win.RECT) {
	if h := a.fld.Hwnd(); h != 0 {
		h.InvalidateRect(rc, false)
	}
}

func (a *App) redraw() { a.invalidate(nil) }

func (a *App) redrawHead() {
	if a.lay != nil {
		rc := toRect(a.lay.Head)
		a.invalidate(&rc)
	}
}

// redrawCells paints cells again. What is not a cell is the face.
func (a *App) redrawCells(cells ...int) {
	for _, i := range cells {
		if i >= 0 && i < len(a.shown) && a.lay != nil {
			rc := toRect(a.lay.At(i))
			a.invalidate(&rc)
		} else if i == onFace {
			a.redrawHead()
		}
	}
}

// resized lays the field out for the size that the window has now.
func (a *App) resized() {
	rc, err := a.wnd.Hwnd().GetClientRect()
	if err != nil || a.fld.Hwnd() == 0 || a.game == nil {
		return
	}
	a.cw, a.ch = rc.Right, max(0, rc.Bottom-menuLine)
	a.fld.Hwnd().SetWindowPos(0, win.POINT{Y: menuLine}, win.SIZE{Cx: a.cw, Cy: a.ch}, co.SWP_NOZORDER|co.SWP_NOACTIVATE)
	a.wnd.Hwnd().InvalidateRect(nil, true) // the line
	a.lay = a.metrics.New(a.game.W, a.game.H, image.Pt(int(a.cw), int(a.ch)))
	a.drawPictures(false)
	a.redraw()
}

// wantPictures draws the tiles and the faces again in other colours.
func (a *App) wantPictures() {
	a.drawPictures(true)
	a.redraw()
}

// drawPictures draws the tiles and the faces in the size of the layout, when
// they have another size or with force. That takes a few milliseconds.
func (a *App) drawPictures(force bool) {
	if a.lay == nil {
		return
	}
	if force || a.tileSheet == nil || a.tileSheet.Size != a.lay.Cell {
		if s, err := art.Tiles(a.lay.Cell, &colors.tiles); err == nil {
			if pic := pictureOf(s.Image); pic != nil {
				a.tiles.free()
				a.tiles, a.tileSheet = pic, s
			}
		}
	}
	if size := a.lay.Face.Dx(); force || a.faceSheet == nil || a.faceSheet.Size != size {
		if s, err := art.Faces(size, &colors.tiles); err == nil {
			if pic := pictureOf(s.Image); pic != nil {
				a.faces.free()
				a.faces, a.faceSheet = pic, s
			}
		}
		deleteObject(a.font)
		a.font = uiFont(int32(a.lay.Head.Dy()*9/20), 600)
	}
}

// ---- the tiles ----

// look is what a cell looks like, without the mouse.
func (a *App) look(i int) art.Tile {
	c := a.game.Cells[i]
	return art.Look(c.Open, c.Mine, c.Mark == mines.Flag, c.Mark == mines.Question, a.game.State == mines.Lost, c.Near)
}

// resetField shows a field of another size.
func (a *App) resetField() {
	a.shown = make([]art.Tile, len(a.game.Cells))
	a.fades = make([]fade, len(a.game.Cells))
	for i := range a.shown {
		a.shown[i] = a.look(i)
	}
	a.hot, a.cursor, a.showCursor = nothing, a.game.H/2*a.game.W+a.game.W/2, false
	a.resized()
}

// update shows what changed in the game. With a cell the tiles change from
// there outwards, with -1 all at once.
func (a *App) update(from int) {
	now := a.now()
	for i := range a.shown {
		look := a.look(i)
		if look == a.shown[i] {
			continue
		}
		old := a.shown[i]
		a.shown[i] = look
		a.fades[i] = fade{}
		if !a.cfg.Animate || i == from || slices.Contains(a.down, i) {
			continue
		}
		delay := 0.0
		if from >= 0 {
			dx, dy := i%a.game.W-from%a.game.W, i/a.game.W-from/a.game.W
			delay = min(fadeMost, fadeStep*math.Hypot(float64(dx), float64(dy)))
		}
		a.fades[i] = fade{from: old, start: now + delay, dur: fadeTime}
		if !a.fading {
			a.fading = true
			a.wnd.Hwnd().SetTimer(timerFade, 15)
		}
	}
	a.redraw()
}

// tick paints the tiles that change.
func (a *App) tick() {
	now, busy := a.now(), false
	for i := range a.fades {
		f := &a.fades[i]
		if f.dur == 0 || now < f.start {
			busy = busy || f.dur > 0
			continue
		}
		if now >= f.start+f.dur {
			f.dur = 0
		} else {
			busy = true
		}
		a.redrawCells(i)
	}
	if !busy {
		a.fading = false
		a.wnd.Hwnd().KillTimer(timerFade)
	}
}

// pressed returns the cells that are down while the mouse holds a cell: the
// cell itself, or around a number the cells that it may open.
func (a *App) pressed() []int {
	if !a.holding || a.held < 0 || a.game.Over() {
		return nil
	}
	cells := []int{a.held}
	if a.game.Cells[a.held].Open {
		if a.game.Cells[a.held].Near == 0 {
			return nil
		}
		cells = a.game.Around(a.held)
	} else if a.button == co.VK_MBUTTON {
		return nil // the middle button is only for numbers
	}
	down := cells[:0]
	for _, i := range cells {
		if c := a.game.Cells[i]; !c.Open && c.Mark != mines.Flag {
			down = append(down, i)
		}
	}
	return down
}

// ---- painting ----

func (a *App) paint() {
	var ps win.PAINTSTRUCT
	hdcW, err := a.fld.Hwnd().BeginPaint(&ps)
	if err != nil {
		return
	}
	defer a.fld.Hwnd().EndPaint(&ps)
	if a.cw <= 0 || a.ch <= 0 {
		return
	}
	hdc := a.cv.begin(uintptr(hdcW), a.cw, a.ch)
	fillRect(hdc, &ps.RcPaint, colors.window)
	if a.lay != nil && a.tiles != nil && a.faces != nil {
		clip := image.Rect(int(ps.RcPaint.Left), int(ps.RcPaint.Top), int(ps.RcPaint.Right), int(ps.RcPaint.Bottom))
		if clip.Overlaps(a.lay.Head) {
			a.drawHead(hdc)
		}
		a.drawCells(hdc, clip)
	}
	a.cv.end(uintptr(hdcW), ps.RcPaint)
}

func (a *App) drawCells(hdc uintptr, clip image.Rectangle) {
	down := map[int]bool{}
	for _, i := range a.pressed() {
		down[i] = true
	}
	now := a.now()
	for i := range a.shown {
		at := a.lay.At(i)
		if !at.Overlaps(clip) {
			continue
		}
		draw := func(t art.Tile, dst image.Rectangle, opacity uint8) {
			a.tiles.blend(hdc, toRect(dst), toRect(a.tileSheet.Tile(t)), opacity)
		}
		f := a.fades[i]
		switch {
		case down[i] && a.shown[i] == art.Question:
			draw(art.QuestionDown, at, 255)
		case down[i]:
			draw(art.Open, at, 255)
		case f.dur > 0 && now < f.start:
			draw(f.from, at, 255)
		case f.dur > 0 && now < f.start+f.dur:
			t := (now - f.start) / f.dur
			draw(a.shown[i], at, 255)
			old := at
			if a.shown[i] < art.Closed { // an opened tile shrinks away
				old = at.Inset(int(t * float64(a.lay.Cell) / 4))
			}
			draw(f.from, old, uint8(255*(1-t)))
		default:
			t := a.shown[i]
			if i == a.hot && !a.holding && !a.game.Over() {
				switch t {
				case art.Closed, art.Flag, art.Question:
					t++ // the same under the mouse
				}
			}
			draw(t, at, 255)
		}
		if i == a.cursor && a.showCursor && !a.game.Over() {
			draw(art.Cursor, at, 255)
		}
	}
}

func (a *App) drawHead(hdc uintptr) {
	face := art.Smile
	switch {
	case a.game.State == mines.Won:
		face = art.Cool
	case a.game.State == mines.Lost:
		face = art.Dead
	case len(a.pressed()) > 0:
		face = art.Wow
	}
	at := a.lay.Face
	if a.holding && a.held == onFace {
		at = at.Inset(max(1, at.Dx()/16)) // pressed
	}
	a.faces.blend(hdc, toRect(at), toRect(a.faceSheet.Face(face, a.hot == onFace)), 255)

	old := selectObject(hdc, a.font)
	defer selectObject(hdc, old)
	rc := toRect(a.lay.Head)
	pad := int32(a.lay.Cell / 8)
	rc.Left, rc.Right = rc.Left+pad, rc.Right-pad
	setTextColor(hdc, colors.text)
	drawText(hdc, strconv.Itoa(a.game.Left()), rc, dtVCenter)
	a.clock = clockText(a.seconds())
	if a.best {
		// The best time stands out, with the word where there is room.
		setTextColor(hdc, colors.link)
		if text := "Best " + a.clock; textWidth(hdc, utf16Of(text)) < rc.Right-int32(a.lay.Face.Max.X)-pad {
			a.clock = text
		}
	}
	drawText(hdc, a.clock, rc, dtVCenter|dtRight)
}

// ---- the mouse and the keyboard ----

func (a *App) fieldEvents() {
	// The timers are those of the window.
	main := a.wnd.On()
	main.WmTimer(timerFade, a.tick)
	main.WmTimer(timerClock, func() {
		if clockText(a.seconds()) != a.clock {
			a.redrawHead()
		}
	})

	on := a.fld.On()
	on.WmEraseBkgnd(func(_ ui.WmEraseBkgnd) int { return 1 })
	on.WmPaint(a.paint)
	down := func(button co.VK) func(ui.WmMouse) {
		return func(p ui.WmMouse) { a.mouseDown(button, p.Pos()) }
	}
	up := func(button co.VK) func(ui.WmMouse) {
		return func(p ui.WmMouse) { a.mouseUp(button, p.Pos()) }
	}
	// The second of two fast clicks is a click like any other.
	on.WmLButtonDown(down(co.VK_LBUTTON))
	on.WmLButtonDblClk(down(co.VK_LBUTTON))
	on.WmLButtonUp(up(co.VK_LBUTTON))
	on.WmMButtonDown(down(co.VK_MBUTTON))
	on.WmMButtonDblClk(down(co.VK_MBUTTON))
	on.WmMButtonUp(up(co.VK_MBUTTON))
	flag := func(p ui.WmMouse) {
		a.focus()
		a.hideCursor()
		// While another button is down this is the click with both
		// buttons of old, which opens around a number as the left one does.
		if i := a.hit(p.Pos()); i >= 0 && !a.holding {
			a.flag(i)
		}
	}
	on.WmRButtonDown(flag)
	on.WmRButtonDblClk(flag)
	on.WmMouseMove(func(p ui.WmMouse) {
		if !a.tracking {
			tme := win.TRACKMOUSEEVENT{DwFlags: co.TME_LEAVE, HwndTrack: a.fld.Hwnd()}
			tme.SetCbSize()
			a.tracking = win.TrackMouseEvent(&tme) == nil
		}
		a.point(a.hit(p.Pos()))
	})
	on.WmMouseLeave(func() {
		a.tracking = false
		a.setHot(nothing)
	})
	on.WmCaptureChanged(func(_ ui.WmCaptureChanged) { a.letGo() }) // by Alt+Tab for one
	on.WmKeyDown(func(p ui.WmKey) { a.onKey(p.VirtualKeyCode()) })
}

// hit returns what is at a point: a cell, onFace or nothing.
func (a *App) hit(pt win.POINT) int {
	if a.lay == nil {
		return nothing
	}
	p := image.Pt(int(pt.X), int(pt.Y))
	if p.In(a.lay.Face) {
		return onFace
	}
	return a.lay.Hit(p)
}

func (a *App) setHot(i int) {
	if i != a.hot {
		a.redrawCells(a.hot, i)
		a.hot = i
	}
}

// point follows the mouse. A button that is down on the field presses the
// cell that the mouse is on, so that a press can still change its mind. The
// face is only pressed when the button went down on it.
func (a *App) point(i int) {
	a.setHot(i)
	if !a.holding || i == a.held {
		return
	}
	if a.heldFace() != (i == onFace) && i != nothing {
		i = nothing
	}
	if i != a.held {
		a.hold(i)
	}
}

// heldFace reports whether the button went down on the face.
func (a *App) heldFace() bool { return a.button == 0 }

// hold changes what is pressed, and paints that.
func (a *App) hold(i int) {
	before := a.pressed()
	a.held = i
	a.redrawCells(append(before, a.pressed()...)...)
	a.redrawHead()
}

func (a *App) mouseDown(button co.VK, pt win.POINT) {
	a.focus()
	a.hideCursor()
	i := a.hit(pt)
	if a.holding || i == nothing || i == onFace && button != co.VK_LBUTTON {
		return
	}
	if i == onFace {
		button = 0
	}
	a.fld.Hwnd().SetCapture()
	a.holding, a.button = true, button
	a.hot = i
	a.hold(i)
}

func (a *App) mouseUp(button co.VK, pt win.POINT) {
	if !a.holding || a.button != button && !(a.heldFace() && button == co.VK_LBUTTON) {
		return
	}
	a.point(a.hit(pt))
	i, middle := a.held, a.button == co.VK_MBUTTON
	a.down = a.pressed()
	a.release()
	switch {
	case i == onFace:
		a.newGame()
	case i >= 0 && (!middle || a.game.Cells[i].Open):
		a.play(i)
	}
	a.down = nil
}

// release lets go of what the mouse holds, without doing anything with it.
func (a *App) release() {
	if a.holding {
		a.letGo()
		win.ReleaseCapture()
	}
}

func (a *App) letGo() {
	if a.holding {
		a.hold(nothing)
		a.holding = false
		a.redrawCells(a.hot)
	}
}

func (a *App) hideCursor() {
	if a.showCursor {
		a.showCursor = false
		a.redrawCells(a.cursor)
	}
}

// onKey handles the keys of the field. The first arrow only shows where the
// cursor is.
func (a *App) onKey(key co.VK) {
	if key == co.VK_ESCAPE {
		a.release()
		return
	}
	if a.holding {
		return
	}
	if a.game.Over() {
		if key == co.VK_RETURN {
			a.newGame()
		}
		return
	}
	x, y := a.cursor%a.game.W, a.cursor/a.game.W
	switch key {
	case co.VK_LEFT:
		x--
	case co.VK_RIGHT:
		x++
	case co.VK_UP:
		y--
	case co.VK_DOWN:
		y++
	case co.VK_SPACE, co.VK_RETURN, co.VK('F'):
		if !a.showCursor {
			break
		}
		if key == co.VK('F') {
			a.flag(a.cursor)
		} else {
			a.play(a.cursor)
		}
		return
	default:
		return
	}
	a.redrawCells(a.cursor)
	if a.showCursor {
		a.cursor = min(max(y, 0), a.game.H-1)*a.game.W + min(max(x, 0), a.game.W-1)
	}
	a.showCursor = true
	a.redrawCells(a.cursor)
}
