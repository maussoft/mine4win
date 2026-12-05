//go:build windows

// Package ui is the mine4win window: a menu and the field, drawn with
// GDI.
package ui

import (
	"image"
	"syscall"
	"unicode/utf16"
	"unsafe"

	"github.com/rodrigocfd/windigo/co"
	"github.com/rodrigocfd/windigo/ui"
	"github.com/rodrigocfd/windigo/win"
	"golang.org/x/sys/windows"
)

// Win32 functions that windigo does not wrap, or not in the form needed.
var (
	user32  = windows.NewLazySystemDLL("user32.dll")
	gdi32   = windows.NewLazySystemDLL("gdi32.dll")
	shell32 = windows.NewLazySystemDLL("shell32.dll")
	uxtheme = windows.NewLazySystemDLL("uxtheme.dll")
	dwmapi  = windows.NewLazySystemDLL("dwmapi.dll")
	ntdll   = windows.NewLazySystemDLL("ntdll.dll")

	procAppendMenuW           = user32.NewProc("AppendMenuW")
	procEnableMenuItem        = user32.NewProc("EnableMenuItem")
	procCheckMenuRadioItem    = user32.NewProc("CheckMenuRadioItem")
	procSetMenuInfo           = user32.NewProc("SetMenuInfo")
	procSystemParametersInfoW = user32.NewProc("SystemParametersInfoW")
	procGetSysColor           = user32.NewProc("GetSysColor")
	procLoadImageW            = user32.NewProc("LoadImageW")
	procDrawIconEx            = user32.NewProc("DrawIconEx")
	procDestroyIcon           = user32.NewProc("DestroyIcon")
	procMessageBeep           = user32.NewProc("MessageBeep")
	procGetMenuBarInfo        = user32.NewProc("GetMenuBarInfo")
	procGetMenuItemInfoW      = user32.NewProc("GetMenuItemInfoW")
	procDrawTextW             = user32.NewProc("DrawTextW")
	procFillRect              = user32.NewProc("FillRect")
	procSetCursor             = user32.NewProc("SetCursor")
	procLoadCursorW           = user32.NewProc("LoadCursorW")
	procRedrawWindow          = user32.NewProc("RedrawWindow")

	procGetTextExtentPoint32W  = gdi32.NewProc("GetTextExtentPoint32W")
	procCreateFontIndirectW    = gdi32.NewProc("CreateFontIndirectW")
	procSelectObject           = gdi32.NewProc("SelectObject")
	procDeleteObject           = gdi32.NewProc("DeleteObject")
	procCreateCompatibleDC     = gdi32.NewProc("CreateCompatibleDC")
	procCreateCompatibleBitmap = gdi32.NewProc("CreateCompatibleBitmap")
	procCreateDIBSection       = gdi32.NewProc("CreateDIBSection")
	procDeleteDC               = gdi32.NewProc("DeleteDC")
	procBitBlt                 = gdi32.NewProc("BitBlt")
	procGdiAlphaBlend          = gdi32.NewProc("GdiAlphaBlend")
	procGdiFlush               = gdi32.NewProc("GdiFlush")
	procSetTextColor           = gdi32.NewProc("SetTextColor")
	procSetBkColor             = gdi32.NewProc("SetBkColor")
	procSetBkMode              = gdi32.NewProc("SetBkMode")
	procCreateSolidBrush       = gdi32.NewProc("CreateSolidBrush")

	procShellExecuteW = shell32.NewProc("ShellExecuteW")

	procSetWindowTheme   = uxtheme.NewProc("SetWindowTheme")
	procDwmSetWindowAttr = dwmapi.NewProc("DwmSetWindowAttribute")
	procWineGetVersion   = ntdll.NewProc("wine_get_version")
)

func isWine() bool { return procWineGetVersion.Find() == nil }

// logFont is LOGFONTW.
type logFont struct {
	Height, Width, Escapement, Orientation, Weight int32
	Italic, Underline, StrikeOut, CharSet          byte
	OutPrecision, ClipPrecision, Quality, Pitch    byte
	FaceName                                       [32]uint16
}

type size struct{ cx, cy int32 }

// bitmapInfoHeader is BITMAPINFOHEADER.
type bitmapInfoHeader struct {
	size                         uint32
	width, height                int32
	planes, bitCount             uint16
	compression, sizeImage       uint32
	xPelsPerMeter, yPelsPerMeter int32
	clrUsed, clrImportant        uint32
}

const (
	mfString    = 0x0000
	mfGrayed    = 0x0001
	mfPopup     = 0x0010
	mfSeparator = 0x0800

	srcCopy = 0x00CC0020
	// blendAlpha is a BLENDFUNCTION: draw over what is there, as see-through
	// as every pixel says. The opacity of the whole goes in bits 16 to 23.
	blendAlpha = 0x01000000

	wmSettingChange    = 0x001A
	spiNonClientMetric = 0x0029
	spiGetHighContrast = 0x0042

	dtCenter     = 0x0001
	dtRight      = 0x0002
	dtVCenter    = 0x0004
	dtSingleLine = 0x0020
	dtNoPrefix   = 0x0800
	dtHidePrefix = 0x00100000

	idcArrow = 32512
	idcWait  = 32514
	idcHand  = 32649
)

func utf16Ptr(s string) *uint16 {
	p, _ := syscall.UTF16PtrFromString(s)
	return p
}

// utf16Of returns a string as UTF-16, without the zero at the end.
func utf16Of(s string) []uint16 { return utf16.Encode([]rune(s)) }

func rgb(r, g, b uint32) uint32 { return r | g<<8 | b<<16 }

func sysColor(index co.COLOR) uint32 {
	c, _, _ := procGetSysColor.Call(uintptr(index))
	return uint32(c)
}

// brushes caches one solid brush per colour; there are only a few.
var brushes = map[uint32]uintptr{}

func solidBrush(c uint32) uintptr {
	b, ok := brushes[c]
	if !ok {
		b, _, _ = procCreateSolidBrush.Call(uintptr(c))
		brushes[c] = b
	}
	return b
}

func fillRect(hdc uintptr, rc *win.RECT, color uint32) {
	procFillRect.Call(hdc, uintptr(unsafe.Pointer(rc)), solidBrush(color))
}

func appendMenu(h win.HMENU, flags uintptr, id uintptr, text string) {
	var p *uint16
	if text != "" {
		p = utf16Ptr(text)
	}
	procAppendMenuW.Call(uintptr(h), flags, id, uintptr(unsafe.Pointer(p)))
}

// enableItems enables menu items, or greys them.
func enableItems(m win.HMENU, enable bool, ids ...uint16) {
	flags := uintptr(mfGrayed)
	if enable {
		flags = 0
	}
	for _, id := range ids {
		procEnableMenuItem.Call(uintptr(m), uintptr(id), flags)
	}
}

// chooseItem marks one of the menu items first to last as the one chosen.
func chooseItem(m win.HMENU, first, last, chosen uint16) {
	procCheckMenuRadioItem.Call(uintptr(m), uintptr(first), uintptr(last), uintptr(chosen), 0) // MF_BYCOMMAND
}

func beep() { procMessageBeep.Call(0xFFFFFFFF) }

func boolArg(b bool) uintptr {
	if b {
		return 1
	}
	return 0
}

func loadCursor(id uintptr) uintptr {
	h, _, _ := procLoadCursorW.Call(0, id)
	return h
}

// waitCursor shows the hourglass until the returned function is called.
func waitCursor() func() {
	old, _, _ := procSetCursor.Call(loadCursor(idcWait))
	return func() { procSetCursor.Call(old) }
}

// shellOpen opens a file or URL with its default application.
func shellOpen(owner win.HWND, target string) {
	procShellExecuteW.Call(uintptr(owner), uintptr(unsafe.Pointer(utf16Ptr("open"))),
		uintptr(unsafe.Pointer(utf16Ptr(target))), 0, 0, 1) // SW_SHOWNORMAL
}

// nonClientMetrics is NONCLIENTMETRICSW.
type nonClientMetrics struct {
	size                                   uint32
	borderWidth, scrollWidth, scrollHeight int32
	captionWidth, captionHeight            int32
	captionFont                            logFont
	smCaptionWidth, smCaptionHeight        int32
	smCaptionFont                          logFont
	menuWidth, menuHeight                  int32
	menuFont, statusFont, messageFont      logFont
	paddedBorderWidth                      int32
}

// messageFont returns the font of Windows for text in windows: Segoe UI.
func messageFont() logFont {
	var ncm nonClientMetrics
	ncm.size = uint32(unsafe.Sizeof(ncm))
	procSystemParametersInfoW.Call(spiNonClientMetric, uintptr(ncm.size), uintptr(unsafe.Pointer(&ncm)), 0)
	return ncm.messageFont
}

// uiFont returns the font of Windows in a height in pixels and a weight
// (400 is normal, 600 semibold).
func uiFont(height, weight int32) uintptr {
	lf := messageFont()
	lf.Height, lf.Width, lf.Weight = -height, 0, weight
	lf.Quality = 5 // CLEARTYPE_QUALITY
	h, _, _ := procCreateFontIndirectW.Call(uintptr(unsafe.Pointer(&lf)))
	return h
}

func deleteObject(h uintptr) {
	if h != 0 {
		procDeleteObject.Call(h)
	}
}

func selectObject(hdc, obj uintptr) uintptr {
	old, _, _ := procSelectObject.Call(hdc, obj)
	return old
}

// textWidth measures text in the font that is selected.
func textWidth(hdc uintptr, u []uint16) int32 {
	if len(u) == 0 {
		return 0
	}
	var sz size
	procGetTextExtentPoint32W.Call(hdc, uintptr(unsafe.Pointer(&u[0])), uintptr(len(u)), uintptr(unsafe.Pointer(&sz)))
	return sz.cx
}

// drawText draws one line of text in a rectangle.
func drawText(hdc uintptr, s string, rc win.RECT, flags uintptr) {
	u := utf16Of(s)
	if len(u) > 0 {
		procDrawTextW.Call(hdc, uintptr(unsafe.Pointer(&u[0])), uintptr(len(u)), uintptr(unsafe.Pointer(&rc)), flags|dtSingleLine|dtNoPrefix)
	}
}

func setTextColor(hdc uintptr, color uint32) { procSetTextColor.Call(hdc, uintptr(color)) }

func inRect(rc win.RECT, pt win.POINT) bool {
	return pt.X >= rc.Left && pt.X < rc.Right && pt.Y >= rc.Top && pt.Y < rc.Bottom
}

// canvas is a bitmap to paint on, which goes to the window in one piece, so
// that nothing flickers.
type canvas struct {
	dc, bmp, old uintptr
	w, h         int32
}

// begin returns a device context to paint a window of w by h pixels on.
func (c *canvas) begin(hdc uintptr, w, h int32) uintptr {
	if c.dc == 0 {
		c.dc, _, _ = procCreateCompatibleDC.Call(0)
		procSetBkMode.Call(c.dc, 1) // TRANSPARENT
	}
	if c.bmp == 0 || c.w < w || c.h < h {
		if c.bmp != 0 {
			selectObject(c.dc, c.old)
			deleteObject(c.bmp)
		}
		c.w, c.h = max(c.w, w), max(c.h, h)
		c.bmp, _, _ = procCreateCompatibleBitmap.Call(hdc, uintptr(c.w), uintptr(c.h))
		c.old = selectObject(c.dc, c.bmp)
	}
	return c.dc
}

// end copies a part of what was painted to the window.
func (c *canvas) end(hdc uintptr, rc win.RECT) {
	procBitBlt.Call(hdc, uintptr(rc.Left), uintptr(rc.Top), uintptr(rc.Right-rc.Left), uintptr(rc.Bottom-rc.Top),
		c.dc, uintptr(rc.Left), uintptr(rc.Top), srcCopy)
}

func (c *canvas) free() {
	if c.bmp != 0 {
		selectObject(c.dc, c.old)
		deleteObject(c.bmp)
	}
	if c.dc != 0 {
		procDeleteDC.Call(c.dc)
	}
	*c = canvas{}
}

// picture is a bitmap of 32 bits per pixel with see-through pixels,
// selected in a memory DC from which it is drawn.
type picture struct {
	dc, bmp, old uintptr
	w, h         int
	pix          []byte // rows from the top down of blue, green, red and alpha
}

// newPicture makes a bitmap. It returns nil when Windows has no room for
// it.
func newPicture(w, h int) *picture {
	if w <= 0 || h <= 0 || w > 1<<15 || h > 1<<15 {
		return nil
	}
	dc, _, _ := procCreateCompatibleDC.Call(0)
	if dc == 0 {
		return nil
	}
	bi := bitmapInfoHeader{width: int32(w), height: -int32(h), planes: 1, bitCount: 32} // top down
	bi.size = uint32(unsafe.Sizeof(bi))
	var bits unsafe.Pointer
	bmp, _, _ := procCreateDIBSection.Call(dc, uintptr(unsafe.Pointer(&bi)), 0, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if bmp == 0 || bits == nil {
		procDeleteDC.Call(dc)
		return nil
	}
	old, _, _ := procSelectObject.Call(dc, bmp)
	return &picture{dc: dc, bmp: bmp, old: old, w: w, h: h, pix: unsafe.Slice((*byte)(bits), w*h*4)}
}

func (p *picture) free() {
	if p == nil {
		return
	}
	procSelectObject.Call(p.dc, p.old)
	procDeleteObject.Call(p.bmp)
	procDeleteDC.Call(p.dc)
	p.pix = nil
}

// pictureOf makes a picture of an image, nil when there is no room. An
// image has red first, Windows blue; both have the colours multiplied by
// how opaque they are, which is what AlphaBlend asks.
func pictureOf(img *image.RGBA) *picture {
	p := newPicture(img.Rect.Dx(), img.Rect.Dy())
	if p == nil {
		return nil
	}
	procGdiFlush.Call() // before the pixels are written
	for y := range p.h {
		src := img.Pix[y*img.Stride : y*img.Stride+p.w*4]
		dst := p.pix[y*p.w*4:]
		for i := 0; i+3 < len(src); i += 4 {
			dst[i], dst[i+1], dst[i+2], dst[i+3] = src[i+2], src[i+1], src[i], src[i+3]
		}
	}
	return p
}

// blend draws a part of the picture, the rectangle src of it, in the
// rectangle dst, with an opacity of 0 to 255. Where the sizes differ it is
// stretched.
func (p *picture) blend(hdc uintptr, dst, src win.RECT, opacity uint8) {
	procGdiAlphaBlend.Call(hdc, uintptr(dst.Left), uintptr(dst.Top), uintptr(dst.Right-dst.Left), uintptr(dst.Bottom-dst.Top),
		p.dc, uintptr(src.Left), uintptr(src.Top), uintptr(src.Right-src.Left), uintptr(src.Bottom-src.Top), blendAlpha|uintptr(opacity)<<16)
}

// dpi scales a number of pixels at 96 dpi to the screen.
func dpi(px int) int32 { return int32(ui.DpiX(px)) }
