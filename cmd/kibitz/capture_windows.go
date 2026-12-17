//go:build windows

package main

import (
	"errors"
	"image"
	"time"
	"unsafe"

	"kibitz/vision"
)

type gdiCapture struct{}

func virtualScreen() image.Rectangle {
	x, y := sysMetric(SM_XVIRTUALSCREEN), sysMetric(SM_YVIRTUALSCREEN)
	w, h := sysMetric(SM_CXVIRTUALSCREEN), sysMetric(SM_CYVIRTUALSCREEN)
	if w <= 0 || h <= 0 {
		return image.Rect(0, 0, sysMetric(SM_CXSCREEN), sysMetric(SM_CYSCREEN))
	}
	return image.Rect(x, y, x+w, y+h)
}

func (gdiCapture) Screen() image.Rectangle { return virtualScreen() }

func (gdiCapture) Capture(r image.Rectangle) (*vision.Frame, error) {
	t0 := time.Now()
	defer func() {
		if d := time.Since(t0); d > 60*time.Millisecond {
			dbg("capture %v took %v", r, d)
		}
	}()
	r = r.Intersect(virtualScreen())
	w, h := r.Dx(), r.Dy()
	if w <= 0 || h <= 0 {
		return nil, errors.New("empty capture area")
	}
	screen, _, _ := pGetDC.Call(0)
	if screen == 0 {
		return nil, errors.New("GetDC failed")
	}
	defer pReleaseDC.Call(0, screen)
	mem, _, _ := pCreateCompatibleDC.Call(screen)
	if mem == 0 {
		return nil, errors.New("CreateCompatibleDC failed")
	}
	defer pDeleteDC.Call(mem)
	bmi := BITMAPINFO{Header: BITMAPINFOHEADER{Size: 40, Width: int32(w), Height: -int32(h), Planes: 1, BitCount: 32, Compression: BI_RGB}}
	var bits unsafe.Pointer
	hbm, _, _ := pCreateDIBSection.Call(mem, uintptr(unsafe.Pointer(&bmi)), DIB_RGB_COLORS, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if hbm == 0 || bits == nil {
		return nil, errors.New("CreateDIBSection failed")
	}
	defer pDeleteObject.Call(hbm)
	old, _, _ := pSelectObject.Call(mem, hbm)
	ok, _, _ := pBitBlt.Call(mem, 0, 0, uintptr(w), uintptr(h), screen, uintptr(int32(r.Min.X)), uintptr(int32(r.Min.Y)), SRCCOPY)
	pSelectObject.Call(mem, old)
	if ok == 0 {
		return nil, errors.New("BitBlt failed")
	}
	pix := make([]byte, w*h*4)
	copy(pix, unsafe.Slice((*byte)(bits), w*h*4))
	return &vision.Frame{W: w, H: h, Stride: w * 4, Pix: pix, OX: r.Min.X, OY: r.Min.Y}, nil
}
