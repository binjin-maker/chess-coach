package app

import (
	"image"
	"math"
	"testing"

	"kibitz/ui"
	"kibitz/vision"
)

func TestUnblend(t *testing.T) {
	const n = 320
	f := &vision.Frame{W: n + 8, H: n + 8, Stride: (n + 8) * 4, OX: 96, OY: 96}
	f.Pix = make([]byte, f.H*f.Stride)
	for y := 0; y < f.H; y++ {
		for x := 0; x < f.W; x++ {
			i := y*f.Stride + x*4
			c := []byte{0xD0, 0xEC, 0xEB}
			if ((x-4)/40+(y-4)/40)%2 == 1 {
				c = []byte{0x56, 0x95, 0x77}
			}
			if (x-4)%40 > 12 && (x-4)%40 < 28 && (y-4)%40 > 10 && (y-4)%40 < 30 && (y-4)/40 > 5 {
				c = []byte{0xF0, 0xF0, 0xF0}
			}
			copy(f.Pix[i:], c)
			f.Pix[i+3] = 255
		}
	}
	orig := append([]byte(nil), f.Pix...)
	c := ui.NewCanvas(n, n, 1)
	c.BoardArrow(6, 4, 4, 4, 0, 0, 40, 40, ui.HintArrow, ui.HintArrowEdge)
	c.BoardArrow(7, 1, 5, 2, 0, 0, 40, 40, ui.HintArrow, ui.HintArrowEdge)
	ov := &Overlay{Img: c.Img, Rect: image.Rect(100, 100, 100+n, 100+n), K: 210.0 / 255}
	if Unblend(f, ov) {
		t.Fatal("detected an overlay that was not captured")
	}
	for i := range orig {
		if f.Pix[i] != orig[i] {
			t.Fatal("frame changed without overlay")
		}
	}
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			oi := y*c.Img.Stride + x*4
			a := float64(c.Img.Pix[oi+3]) / 255 * ov.K
			fi := (y+4)*f.Stride + (x+4)*4
			for ch := 0; ch < 3; ch++ {
				p := float64(c.Img.Pix[oi+ch])*ov.K + (1-a)*float64(f.Pix[fi+2-ch])
				f.Pix[fi+2-ch] = byte(math.Round(p))
			}
		}
	}
	if !Unblend(f, ov) {
		t.Fatal("captured overlay not detected")
	}
	worst := 0
	for i := range orig {
		d := int(f.Pix[i]) - int(orig[i])
		if d < 0 {
			d = -d
		}
		if d > worst {
			worst = d
		}
	}
	if worst > 8 {
		t.Fatalf("restore error %d", worst)
	}
	t.Logf("worst restore error %d", worst)
}
