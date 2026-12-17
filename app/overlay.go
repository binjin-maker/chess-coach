package app

import (
	"image"

	"kibitz/vision"
)

type Overlay struct {
	Img  *image.RGBA
	Rect image.Rectangle
	K    float64
}

func (s *Scanner) SetOverlay(ov *Overlay) {
	s.mu.Lock()
	s.ov = ov
	s.mu.Unlock()
}

func Unblend(f *vision.Frame, ov *Overlay) bool {
	if ov == nil || ov.Img == nil {
		return false
	}
	r := ov.Rect.Intersect(f.Bounds())
	if r.Empty() {
		return false
	}
	pix := ov.Img.Pix
	at := func(x, y int) (int, int) {
		return (y-ov.Rect.Min.Y)*ov.Img.Stride + (x-ov.Rect.Min.X)*4, (y-f.OY)*f.Stride + (x-f.OX)*4
	}
	total, good := 0, 0
	for y := r.Min.Y; y < r.Max.Y; y += 2 {
		for x := r.Min.X; x < r.Max.X; x += 2 {
			oi, fi := at(x, y)
			a := float64(pix[oi+3]) / 255 * ov.K
			if a < 0.55 {
				continue
			}
			total++
			ok := true
			for ch := 0; ch < 3; ch++ {
				u := (float64(f.Pix[fi+2-ch]) - float64(pix[oi+ch])*ov.K) / (1 - a)
				if u < -28 || u > 283 {
					ok = false
					break
				}
			}
			if ok {
				good++
			}
		}
	}
	if total < 8 || good*10 < total*8 {
		return false
	}
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			oi, fi := at(x, y)
			if pix[oi+3] == 0 {
				continue
			}
			a := float64(pix[oi+3]) / 255 * ov.K
			if a > 0.97 {
				a = 0.97
			}
			for ch := 0; ch < 3; ch++ {
				u := (float64(f.Pix[fi+2-ch]) - float64(pix[oi+ch])*ov.K) / (1 - a)
				if u < 0 {
					u = 0
				} else if u > 255 {
					u = 255
				}
				f.Pix[fi+2-ch] = byte(u + 0.5)
			}
		}
	}
	return true
}
