//go:build windows

package main

import (
	"image"
	"time"
	"unsafe"

	"kibitz/ui"
)

type selector struct {
	hwnd     uintptr
	vr       image.Rectangle
	bright   []byte
	dim      []byte
	buf      []byte
	dragging bool
	has      bool
	sx, sy   int
	cx, cy   int
	prev     image.Rectangle
	pill     []byte
	pw, ph   int
	px, py   int
	done     func(r image.Rectangle, ok bool)
}

func (s *selector) rect() image.Rectangle {
	return image.Rect(s.sx, s.sy, s.cx, s.cy).Canon()
}

func (s *selector) bounds() image.Rectangle {
	return image.Rect(0, 0, s.vr.Dx(), s.vr.Dy())
}

func (s *selector) restore(r image.Rectangle) {
	r = r.Intersect(s.bounds())
	w := s.vr.Dx()
	for y := r.Min.Y; y < r.Max.Y; y++ {
		i := (y*w + r.Min.X) * 4
		j := (y*w + r.Max.X) * 4
		copy(s.buf[i:j], s.dim[i:j])
	}
}

func (s *selector) drawSel(r image.Rectangle) {
	b := s.bounds()
	in := r.Intersect(b)
	w := s.vr.Dx()
	for y := in.Min.Y; y < in.Max.Y; y++ {
		i := (y*w + in.Min.X) * 4
		j := (y*w + in.Max.X) * 4
		copy(s.buf[i:j], s.bright[i:j])
	}
	put := func(x, y int) {
		if x < 0 || y < 0 || x >= b.Max.X || y >= b.Max.Y {
			return
		}
		i := (y*w + x) * 4
		s.buf[i], s.buf[i+1], s.buf[i+2] = 0xFF, 0xA9, 0x5A
	}
	for t := 0; t < 2; t++ {
		for x := r.Min.X - 2; x < r.Max.X+2; x++ {
			put(x, r.Min.Y-1-t)
			put(x, r.Max.Y+t)
		}
		for y := r.Min.Y - 2; y < r.Max.Y+2; y++ {
			put(r.Min.X-1-t, y)
			put(r.Max.X+t, y)
		}
	}
}

func (s *selector) drawPill() {
	w := s.vr.Dx()
	for y := 0; y < s.ph; y++ {
		for x := 0; x < s.pw; x++ {
			sx, sy := s.px+x, s.py+y
			if sx < 0 || sy < 0 || sx >= w || sy >= s.vr.Dy() {
				continue
			}
			k := (y*s.pw + x) * 4
			a := int(s.pill[k+3])
			if a == 0 {
				continue
			}
			i := (sy*w + sx) * 4
			for ch := 0; ch < 3; ch++ {
				s.buf[i+ch] = byte(int(s.pill[k+ch]) + int(s.buf[i+ch])*(255-a)/255)
			}
		}
	}
}

func (s *selector) update() {
	pad := 4
	if !s.prev.Empty() {
		s.restore(s.prev.Inset(-pad))
	}
	r := s.rect()
	if s.has && !r.Empty() {
		s.drawSel(r)
	}
	s.drawPill()
	dirty := s.prev.Inset(-pad).Union(r.Inset(-pad))
	s.prev = r
	if s.has {
		rc := RECT{int32(dirty.Min.X), int32(dirty.Min.Y), int32(dirty.Max.X), int32(dirty.Max.Y)}
		pInvalidateRect.Call(s.hwnd, uintptr(unsafe.Pointer(&rc)), 0)
	}
	pr := RECT{int32(s.px), int32(s.py), int32(s.px + s.pw), int32(s.py + s.ph)}
	pInvalidateRect.Call(s.hwnd, uintptr(unsafe.Pointer(&pr)), 0)
}

func (s *selector) paint() {
	var ps PAINTSTRUCT
	hdc, _, _ := pBeginPaint.Call(s.hwnd, uintptr(unsafe.Pointer(&ps)))
	r := image.Rect(int(ps.RcPaint.Left), int(ps.RcPaint.Top), int(ps.RcPaint.Right), int(ps.RcPaint.Bottom)).Intersect(s.bounds())
	if !r.Empty() {
		w := s.vr.Dx()
		tmp := make([]byte, r.Dx()*r.Dy()*4)
		for y := r.Min.Y; y < r.Max.Y; y++ {
			copy(tmp[(y-r.Min.Y)*r.Dx()*4:], s.buf[(y*w+r.Min.X)*4:(y*w+r.Max.X)*4])
		}
		blitBGRA(hdc, r.Min.X, r.Min.Y, r.Dx(), r.Dy(), tmp)
	}
	pEndPaint.Call(s.hwnd, uintptr(unsafe.Pointer(&ps)))
}

func (a *App) startSelect() {
	if a.sel != nil || a.selPending {
		return
	}
	a.selPending = true
	dbg("select: hide")
	pShowWindow.Call(a.hwnd, SW_HIDE)
	scale := float64(dpiFor(a.hwnd)) / 96
	go func() {
		time.Sleep(220 * time.Millisecond)
		vr := virtualScreen()
		f, err := gdiCapture{}.Capture(vr)
		dbg("select: captured %v err=%v", vr, err)
		var s *selector
		if err == nil {
			s = buildSelector(vr, f.Pix, scale)
		}
		a.selMu.Lock()
		a.selReady = s
		a.selMu.Unlock()
		postMessage(a.hwnd, WM_APP_SELECT, 0, 0)
	}()
}

func buildSelector(vr image.Rectangle, pix []byte, scale float64) *selector {
	s := &selector{vr: vr, bright: pix, dim: make([]byte, len(pix)), buf: make([]byte, len(pix))}
	for i := 0; i < len(pix); i += 4 {
		s.dim[i] = byte(int(pix[i]) * 45 / 100)
		s.dim[i+1] = byte(int(pix[i+1]) * 45 / 100)
		s.dim[i+2] = byte(int(pix[i+2]) * 45 / 100)
		s.dim[i+3] = 255
	}
	copy(s.buf, s.dim)
	msg := "Drag a box around the chessboard  ·  Esc to cancel"
	c := ui.NewCanvas(10, 10, scale)
	tw := c.Measure(msg, ui.FMedium, 14) + 40
	pc := ui.NewCanvas(tw, 40, scale)
	pc.RoundRect(0, 0, tw, 40, 20, ui.RGB(0x1E2A3C))
	pc.Text(tw/2, 12.5, msg, ui.FMedium, 14, ui.RGB(0xEAF3FF), ui.AlignCenter)
	img := pc.Img
	s.pw, s.ph = img.Bounds().Dx(), img.Bounds().Dy()
	s.pill = make([]byte, s.pw*s.ph*4)
	for i := 0; i < s.pw*s.ph; i++ {
		s.pill[i*4] = img.Pix[i*4+2]
		s.pill[i*4+1] = img.Pix[i*4+1]
		s.pill[i*4+2] = img.Pix[i*4]
		s.pill[i*4+3] = img.Pix[i*4+3]
	}
	if m := primaryWork(); !m.Empty() {
		s.px = m.Min.X - vr.Min.X + (m.Dx()-s.pw)/2
		s.py = m.Min.Y - vr.Min.Y + int(28*scale)
	}
	s.drawPill()
	return s
}

func (a *App) openSelector() {
	a.selMu.Lock()
	s := a.selReady
	a.selReady = nil
	a.selMu.Unlock()
	a.selPending = false
	if s == nil {
		pShowWindow.Call(a.hwnd, SW_SHOW)
		a.toastLocal("Couldn't capture the screen")
		return
	}
	vr := s.vr
	s.done = func(r image.Rectangle, ok bool) {
		pShowWindow.Call(a.hwnd, SW_SHOW)
		if ok && r.Dx() > 40 && r.Dy() > 40 {
			a.scanner.Select(r.Add(vr.Min))
			a.toastLocal("Looking for a board in your selection…")
		}
	}
	hInst, _, _ := pGetModuleHandleW.Call(0)
	hwnd, _, _ := pCreateWindowExW.Call(WS_EX_TOPMOST|WS_EX_TOOLWINDOW, uintptr(unsafe.Pointer(u16("KibitzSelect"))), uintptr(unsafe.Pointer(u16("Select board"))), WS_POPUP,
		uintptr(int32(vr.Min.X)), uintptr(int32(vr.Min.Y)), uintptr(vr.Dx()), uintptr(vr.Dy()), 0, 0, hInst, 0)
	if hwnd == 0 {
		pShowWindow.Call(a.hwnd, SW_SHOW)
		return
	}
	s.hwnd = hwnd
	a.sel = s
	dbg("select: overlay created")
	pShowWindow.Call(hwnd, SW_SHOW)
	pSetForegroundWindow.Call(hwnd)
	pSetFocus.Call(hwnd)
}

func (a *App) finishSelect(ok bool) {
	s := a.sel
	if s == nil {
		return
	}
	a.sel = nil
	r := s.rect()
	pReleaseCapture.Call()
	pDestroyWindow.Call(s.hwnd)
	s.done(r, ok && s.has)
}

func selectProc(hwnd, msg, wp, lp uintptr) uintptr {
	s := A.sel
	if s == nil || s.hwnd != hwnd {
		r, _, _ := pDefWindowProcW.Call(hwnd, msg, wp, lp)
		return r
	}
	switch msg {
	case WM_ERASEBKGND:
		return 1
	case WM_PAINT:
		s.paint()
		return 0
	case WM_LBUTTONDOWN:
		s.dragging, s.has = true, true
		s.sx, s.sy = loword(lp), hiword(lp)
		s.cx, s.cy = s.sx, s.sy
		pSetCapture.Call(hwnd)
		s.update()
		return 0
	case WM_MOUSEMOVE:
		if s.dragging {
			s.cx, s.cy = loword(lp), hiword(lp)
			s.update()
		}
		return 0
	case WM_LBUTTONUP:
		if s.dragging {
			s.cx, s.cy = loword(lp), hiword(lp)
			s.dragging = false
			A.finishSelect(true)
		}
		return 0
	case WM_RBUTTONDOWN:
		A.finishSelect(false)
		return 0
	case WM_KEYDOWN:
		if wp == VK_ESCAPE {
			A.finishSelect(false)
		}
		return 0
	}
	r, _, _ := pDefWindowProcW.Call(hwnd, msg, wp, lp)
	return r
}

type flashWin struct {
	hwnd  uintptr
	mem   uintptr
	hbm   uintptr
	old   uintptr
	alpha int
	ticks int
}

func (a *App) showFlash(r image.Rectangle) {
	pad := 9
	x, y, w, h := r.Min.X-pad, r.Min.Y-pad, r.Dx()+2*pad, r.Dy()+2*pad
	if w <= 0 || h <= 0 {
		return
	}
	hInst, _, _ := pGetModuleHandleW.Call(0)
	hwnd, _, _ := pCreateWindowExW.Call(WS_EX_LAYERED|WS_EX_TRANSPARENT|WS_EX_TOPMOST|WS_EX_TOOLWINDOW|WS_EX_NOACTIVATE,
		uintptr(unsafe.Pointer(u16("KibitzFlash"))), uintptr(unsafe.Pointer(u16(""))), WS_POPUP,
		uintptr(int32(x)), uintptr(int32(y)), uintptr(w), uintptr(h), 0, 0, hInst, 0)
	if hwnd == 0 {
		return
	}
	c := ui.NewCanvas(float64(w), float64(h), 1)
	c.RoundRectOutline(1, 1, float64(w-2), float64(h-2), 14, 4, ui.RGBA(0x5AA9FF, 70))
	c.RoundRectOutline(4, 4, float64(w-8), float64(h-8), 10, 3, ui.RGBA(0x5AA9FF, 255))
	screen, _, _ := pGetDC.Call(0)
	mem, _, _ := pCreateCompatibleDC.Call(screen)
	bmi := BITMAPINFO{Header: BITMAPINFOHEADER{Size: 40, Width: int32(w), Height: -int32(h), Planes: 1, BitCount: 32, Compression: BI_RGB}}
	var bits unsafe.Pointer
	hbm, _, _ := pCreateDIBSection.Call(mem, uintptr(unsafe.Pointer(&bmi)), DIB_RGB_COLORS, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if hbm == 0 || bits == nil {
		pDeleteDC.Call(mem)
		pReleaseDC.Call(0, screen)
		pDestroyWindow.Call(hwnd)
		return
	}
	dst := unsafe.Slice((*byte)(bits), w*h*4)
	src := c.Img.Pix
	for i := 0; i < w*h; i++ {
		dst[i*4] = src[i*4+2]
		dst[i*4+1] = src[i*4+1]
		dst[i*4+2] = src[i*4]
		dst[i*4+3] = src[i*4+3]
	}
	old, _, _ := pSelectObject.Call(mem, hbm)
	pt := POINT{int32(x), int32(y)}
	sz := SIZE{int32(w), int32(h)}
	zero := POINT{}
	blend := BLENDFUNCTION{AC_SRC_OVER, 0, 255, AC_SRC_ALPHA}
	pUpdateLayeredWindow.Call(hwnd, screen, uintptr(unsafe.Pointer(&pt)), uintptr(unsafe.Pointer(&sz)), mem, uintptr(unsafe.Pointer(&zero)), 0, uintptr(unsafe.Pointer(&blend)), ULW_ALPHA)
	pReleaseDC.Call(0, screen)
	pShowWindow.Call(hwnd, SW_SHOWNOACTIVATE)
	fw := &flashWin{hwnd: hwnd, mem: mem, hbm: hbm, old: old, alpha: 255}
	a.flashes[hwnd] = fw
	pSetTimer.Call(hwnd, 1, 30, 0)
}

func flashProc(hwnd, msg, wp, lp uintptr) uintptr {
	fw := A.flashes[hwnd]
	if fw != nil && msg == WM_TIMER {
		fw.ticks++
		if fw.ticks > 22 {
			fw.alpha -= 20
		}
		if fw.alpha <= 0 {
			pKillTimer.Call(hwnd, 1)
			delete(A.flashes, hwnd)
			pDestroyWindow.Call(hwnd)
			pSelectObject.Call(fw.mem, fw.old)
			pDeleteObject.Call(fw.hbm)
			pDeleteDC.Call(fw.mem)
			return 0
		}
		blend := BLENDFUNCTION{AC_SRC_OVER, 0, byte(fw.alpha), AC_SRC_ALPHA}
		pUpdateLayeredWindow.Call(hwnd, 0, 0, 0, 0, 0, 0, uintptr(unsafe.Pointer(&blend)), ULW_ALPHA)
		return 0
	}
	r, _, _ := pDefWindowProcW.Call(hwnd, msg, wp, lp)
	return r
}

func primaryWork() image.Rectangle {
	mon, _, _ := pMonitorFromPoint.Call(0, 1)
	if mon == 0 {
		return image.Rectangle{}
	}
	mi := MONITORINFO{Size: uint32(unsafe.Sizeof(MONITORINFO{}))}
	pGetMonitorInfoW.Call(mon, uintptr(unsafe.Pointer(&mi)))
	return image.Rect(int(mi.Work.Left), int(mi.Work.Top), int(mi.Work.Right), int(mi.Work.Bottom))
}

func onAnyMonitor(x, y int) bool {
	p := uintptr(uint32(int32(x))) | uintptr(uint32(int32(y)))<<32
	mon, _, _ := pMonitorFromPoint.Call(p, 0)
	return mon != 0
}
