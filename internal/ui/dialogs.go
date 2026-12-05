//go:build windows

package ui

// The windows of the Game menu that ask or tell something: the size of a
// custom field, and the statistics.

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/mevdschee/mine4win/internal/mines"
	"github.com/rodrigocfd/windigo/co"
	"github.com/rodrigocfd/windigo/ui"
	"github.com/rodrigocfd/windigo/win"
)

// customGame asks for the size of a field and the number of mines, and
// starts a game with them.
func (a *App) customGame() {
	const width, row, pad = 250, 32, 14
	wnd := newModal(a.wnd, ui.OptsModal().Title("Custom Field").Size(ui.Dpi(width, pad+3*row+40)))
	var edits [3]*ui.Edit
	for i, f := range []struct {
		label string
		value int
	}{
		{fmt.Sprintf("&Width (%d to %d):", mines.MinSize, mines.MaxW), a.game.W},
		{fmt.Sprintf("&Height (%d to %d):", mines.MinSize, mines.MaxH), a.game.H},
		{"&Mines:", a.game.Mines},
	} {
		y := pad + i*row
		ui.NewStatic(wnd, ui.OptsStatic().Text(f.label).Position(ui.Dpi(pad, y+3)).Size(ui.Dpi(140, 18)))
		edits[i] = ui.NewEdit(wnd, ui.OptsEdit().Text(strconv.Itoa(f.value)).Position(ui.Dpi(width-pad-70, y)).
			Width(ui.DpiX(70)).CtrlStyle(co.ES_AUTOHSCROLL|co.ES_NUMBER))
	}
	y := pad + 3*row + 4
	ok := ui.NewButton(wnd, ui.OptsButton().Text("Play").Position(ui.Dpi(width-pad-168, y)).Width(ui.DpiX(80)).
		CtrlId(uint16(co.ID_OK)).CtrlStyle(co.BS_DEFPUSHBUTTON))
	cancel := ui.NewButton(wnd, ui.OptsButton().Text("Cancel").Position(ui.Dpi(width-pad-80, y)).Width(ui.DpiX(80)).
		CtrlId(uint16(co.ID_CANCEL)))
	cancel.On().BnClicked(func() { closeModal(wnd) })
	focus := func(e *ui.Edit) {
		e.Focus()
		e.SetSelection(0, -1)
	}
	wnd.On().WmCreate(func(_ ui.WmCreate) int {
		wnd.UiThread(func() { focus(edits[0]) })
		return 0
	})
	play := false
	var level mines.Level
	ok.On().BnClicked(func() {
		var n [3]int
		for i, e := range edits {
			v, err := strconv.Atoi(strings.TrimSpace(e.Text()))
			if err != nil {
				focus(e)
				beep()
				return
			}
			n[i] = v
		}
		// Values out of range become the nearest ones, which are shown
		// before they are played.
		level = mines.Custom(n[0], n[1], n[2])
		if got := [3]int{level.W, level.H, level.Mines}; got != n {
			for i := len(edits) - 1; i >= 0; i-- {
				if got[i] != n[i] {
					edits[i].SetText(strconv.Itoa(got[i]))
					focus(edits[i])
				}
			}
			beep()
			return
		}
		play = true
		closeModal(wnd)
	})
	wnd.ShowModal()
	if play {
		a.setLevel(level)
	}
}

// showStatistics shows what was played of every level, in a table that the
// window paints itself.
func (a *App) showStatistics() {
	columns := []struct {
		title string
		width int // at 96 dpi
	}{
		{"Level", 110}, {"Played", 58}, {"Won", 52}, {"Win %", 56}, {"Streak", 56},
		{"Best streak", 82}, {"Best time", 76},
	}
	const pad, row, head = 16, 24, 26
	width := 2 * pad
	for _, c := range columns {
		width += c.width
	}
	rows := len(mines.Levels)
	height := pad + head + rows*row + 14 + 26 + pad
	wnd := newModal(a.wnd, ui.OptsModal().Title("Statistics").Size(ui.Dpi(width, height)))
	buttonY := height - pad - 26
	reset := ui.NewButton(wnd, ui.OptsButton().Text("&Reset").Position(ui.Dpi(pad, buttonY)).Width(ui.DpiX(80)))
	closeBtn := ui.NewButton(wnd, ui.OptsButton().Text("Close").Position(ui.Dpi(width-pad-80, buttonY)).Width(ui.DpiX(80)).
		CtrlId(uint16(co.ID_OK)).CtrlStyle(co.BS_DEFPUSHBUTTON))
	closeBtn.On().BnClicked(func() { closeModal(wnd) })
	wnd.On().WmCommandAccelMenu(uint16(co.ID_CANCEL), func() { closeModal(wnd) }) // Esc
	reset.On().BnClicked(func() {
		ret, _ := wnd.Hwnd().MessageBox("Set the statistics of all levels back to zero?", appName, co.MB_YESNO|co.MB_ICONQUESTION|co.MB_DEFBUTTON2)
		if ret != co.ID_YES {
			return
		}
		a.stats.Reset()
		a.saveStats()
		wnd.Hwnd().InvalidateRect(nil, true)
	})

	normal := uiFont(-messageFont().Height, 400)
	bold := uiFont(-messageFont().Height, 600)
	wnd.On().WmCreate(func(_ ui.WmCreate) int {
		for _, c := range wnd.Hwnd().EnumChildWindows() {
			c.SendMessage(co.WM_SETFONT, win.WPARAM(normal), 1)
		}
		wnd.UiThread(func() { closeBtn.Focus() })
		return 0
	})
	wnd.On().WmPaint(func() {
		var ps win.PAINTSTRUCT
		hdcW, err := wnd.Hwnd().BeginPaint(&ps)
		if err != nil {
			return
		}
		defer wnd.Hwnd().EndPaint(&ps)
		hdc := uintptr(hdcW)
		procSetBkMode.Call(hdc, 1) // TRANSPARENT
		old := selectObject(hdc, normal)
		defer selectObject(hdc, old)

		// line draws a row of the table, the first cell in a font. All
		// cells but the first are numbers, which stand to the right.
		line := func(y int, first uintptr, cells []string) {
			x := pad
			for i, c := range columns {
				rc := win.RECT{Left: int32(ui.DpiX(x)), Top: int32(ui.DpiY(y)), Right: int32(ui.DpiX(x + c.width)), Bottom: int32(ui.DpiY(y + row))}
				if i == 0 {
					selectObject(hdc, first)
					drawText(hdc, cells[i], rc, dtVCenter)
					selectObject(hdc, normal)
				} else {
					drawText(hdc, cells[i], rc, dtVCenter|dtRight)
				}
				x += c.width
			}
		}
		var titles []string
		for _, c := range columns {
			titles = append(titles, c.title)
		}
		setTextColor(hdc, colors.textDim)
		line(pad, normal, titles)
		rule := win.RECT{Left: int32(ui.DpiX(pad)), Top: int32(ui.DpiY(pad + head - 2)), Right: int32(ui.DpiX(width - pad))}
		rule.Bottom = rule.Top + 1
		fillRect(hdc, &rule, colors.line)

		setTextColor(hdc, colors.text)
		for i, l := range mines.Levels {
			r := a.stats.Of(l.Name)
			cells := []string{l.Title, strconv.Itoa(r.Played), strconv.Itoa(r.Won), "-", strconv.Itoa(r.Streak),
				strconv.Itoa(r.BestStreak), "-"}
			if r.Played > 0 {
				cells[3] = strconv.Itoa(r.Percent()) + "%"
			}
			if r.Won > 0 {
				cells[6] = clockText(r.BestTime)
			}
			// The level that is played now stands out.
			font := normal
			if l == a.game.Level {
				font = bold
			}
			line(pad+head+i*row, font, cells)
		}
	})
	wnd.ShowModal()
	deleteObject(normal)
	deleteObject(bold)
}
