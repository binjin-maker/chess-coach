//go:build windows

package main

import (
	"image"
	"math"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"

	"kibitz/app"
	"kibitz/coach"
	"kibitz/ui"
	"kibitz/vision"
)

type arrowSpec struct {
	board    vision.Board
	rect     image.Rectangle
	from, to int
	wb       bool
}

type arrowWin struct {
	hwnd    uintptr
	shown   bool
	spec    arrowSpec
	fen     string
	guard   int
	at      time.Time
	blocked string
	fails   int
}

var arrowExclude = func() bool {
	v := windows.RtlGetVersion()
	return v.MajorVersion > 10 || (v.MajorVersion == 10 && v.BuildNumber >= 19041)
}()

func arrowCells(spec arrowSpec) []int {
	fr, fc := vision.SquareToScreen(spec.from, spec.wb)
	tr, tc := vision.SquareToScreen(spec.to, spec.wb)
	path := ui.ArrowPath(fr, fc, tr, tc, 0, 0, 1, 1)
	seen := map[int]bool{}
	var out []int
	add := func(x, y float64) {
		c, r := int(math.Floor(x)), int(math.Floor(y))
		if r < 0 || r > 7 || c < 0 || c > 7 || seen[r*8+c] {
			return
		}
		seen[r*8+c] = true
		out = append(out, r*8+c)
	}
	for i := 0; i+1 < len(path); i++ {
		a, b := path[i], path[i+1]
		n := int(math.Hypot(b[0]-a[0], b[1]-a[1])/0.2) + 1
		for k := 0; k <= n; k++ {
			t := float64(k) / float64(n)
			add(a[0]+(b[0]-a[0])*t, a[1]+(b[1]-a[1])*t)
		}
	}
	return out
}

func (a *App) panelVisible() bool {
	vis, _, _ := pIsWindowVisible.Call(a.hwnd)
	ic, _, _ := pIsIconic.Call(a.hwnd)
	return vis != 0 && ic == 0
}

func (a *App) syncArrow() {
	aw := &a.arrow
	v := a.st.V
	_, revealed := ui.HintState(&a.st)
	if aw.shown {
		if tripped, early := a.scanner.GuardTripped(aw.guard); tripped && aw.blocked != aw.fen {
			aw.blocked = aw.fen
			if early {
				aw.fails++
			}
			dbg("arrow guard tripped early=%v fails=%d", early, aw.fails)
		}
	}
	if aw.shown && aw.fails > 0 && time.Since(aw.at) > 1500*time.Millisecond && aw.blocked != aw.fen {
		aw.fails = 0
	}
	want := revealed && v.BestUCI != "" && v.Terminal == coach.TermNone && aw.fails < 3 && aw.blocked != v.FEN
	want = want && !a.scanner.Paused() && a.panelVisible()
	var spec arrowSpec
	if want {
		b, locked := a.scanner.Board()
		want = locked && b.Valid()
		spec = arrowSpec{board: b, rect: b.Rect(), from: v.BestFrom, to: v.BestTo, wb: v.WhiteBottom}
	}
	if !want {
		a.hideArrow()
		a.st.ArrowOn = false
		return
	}
	if !aw.shown || aw.spec != spec {
		a.showArrow(spec)
		aw.fen = v.FEN
	}
	a.st.ArrowOn = aw.shown
}

func (a *App) hideArrow() {
	if a.arrow.shown {
		pShowWindow.Call(a.arrow.hwnd, SW_HIDE)
		a.arrow.shown = false
		a.scanner.SetOverlay(nil)
	}
}

func (a *App) showArrow(spec arrowSpec) {
	aw := &a.arrow
	w, h := spec.rect.Dx(), spec.rect.Dy()
	if w <= 8 || h <= 8 {
		return
	}
	if aw.hwnd == 0 {
		hInst, _, _ := pGetModuleHandleW.Call(0)
		aw.hwnd, _, _ = pCreateWindowExW.Call(WS_EX_LAYERED|WS_EX_TRANSPARENT|WS_EX_TOPMOST|WS_EX_TOOLWINDOW|WS_EX_NOACTIVATE,
			uintptr(unsafe.Pointer(u16("KibitzArrow"))), uintptr(unsafe.Pointer(u16(""))), WS_POPUP,
			uintptr(int32(spec.rect.Min.X)), uintptr(int32(spec.rect.Min.Y)), uintptr(w), uintptr(h), 0, 0, hInst, 0)
		if aw.hwnd == 0 {
			return
		}
		if arrowExclude {
			r, _, _ := pSetWindowDisplayAffinity.Call(aw.hwnd, 0x11)
			dbg("arrow capture exclusion: %d", r)
		}
	}
	c := ui.NewCanvas(float64(w), float64(h), 1)
	fr, fc := vision.SquareToScreen(spec.from, spec.wb)
	tr, tc := vision.SquareToScreen(spec.to, spec.wb)
	c.BoardArrow(fr, fc, tr, tc, spec.board.X-float64(spec.rect.Min.X), spec.board.Y-float64(spec.rect.Min.Y), spec.board.SX, spec.board.SY, ui.HintArrow, ui.HintArrowEdge)
	screen, _, _ := pGetDC.Call(0)
	defer pReleaseDC.Call(0, screen)
	mem, _, _ := pCreateCompatibleDC.Call(screen)
	defer pDeleteDC.Call(mem)
	bmi := BITMAPINFO{Header: BITMAPINFOHEADER{Size: 40, Width: int32(w), Height: -int32(h), Planes: 1, BitCount: 32, Compression: BI_RGB}}
	var bits unsafe.Pointer
	hbm, _, _ := pCreateDIBSection.Call(mem, uintptr(unsafe.Pointer(&bmi)), DIB_RGB_COLORS, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if hbm == 0 || bits == nil {
		return
	}
	defer pDeleteObject.Call(hbm)
	dst := unsafe.Slice((*byte)(bits), w*h*4)
	src := c.Img.Pix
	for i := 0; i < w*h; i++ {
		dst[i*4] = src[i*4+2]
		dst[i*4+1] = src[i*4+1]
		dst[i*4+2] = src[i*4]
		dst[i*4+3] = src[i*4+3]
	}
	old, _, _ := pSelectObject.Call(mem, hbm)
	defer pSelectObject.Call(mem, old)
	pt := POINT{int32(spec.rect.Min.X), int32(spec.rect.Min.Y)}
	sz := SIZE{int32(w), int32(h)}
	zero := POINT{}
	blend := BLENDFUNCTION{AC_SRC_OVER, 0, 210, AC_SRC_ALPHA}
	pUpdateLayeredWindow.Call(aw.hwnd, screen, uintptr(unsafe.Pointer(&pt)), uintptr(unsafe.Pointer(&sz)), mem, uintptr(unsafe.Pointer(&zero)), 0, uintptr(unsafe.Pointer(&blend)), ULW_ALPHA)
	if !aw.shown {
		pShowWindow.Call(aw.hwnd, SW_SHOWNOACTIVATE)
	}
	setWindowPos(aw.hwnd, HWND_TOPMOST, 0, 0, 0, 0, SWP_NOMOVE|SWP_NOSIZE|SWP_NOACTIVATE)
	aw.shown, aw.spec, aw.at = true, spec, time.Now()
	a.scanner.SetOverlay(&app.Overlay{Img: c.Img, Rect: spec.rect, K: 210.0 / 255})
	aw.guard = a.scanner.SetGuard(arrowCells(spec))
	dbg("arrow shown %v %d->%d", spec.rect, spec.from, spec.to)
}
