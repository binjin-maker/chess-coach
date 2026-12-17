package vision

import (
	"image"
	"image/draw"
	_ "image/jpeg"
	_ "image/png"
	"os"
)

type Frame struct {
	W, H   int
	Stride int
	Pix    []byte
	OX, OY int
}

func (f *Frame) Bounds() image.Rectangle {
	return image.Rect(f.OX, f.OY, f.OX+f.W, f.OY+f.H)
}

func FromImage(img image.Image) *Frame {
	b := img.Bounds()
	rgba := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(rgba, rgba.Bounds(), img, b.Min, draw.Src)
	f := &Frame{W: b.Dx(), H: b.Dy(), Stride: b.Dx() * 4, Pix: make([]byte, b.Dx()*b.Dy()*4)}
	for y := 0; y < f.H; y++ {
		src := rgba.Pix[y*rgba.Stride:]
		dst := f.Pix[y*f.Stride:]
		for x := 0; x < f.W; x++ {
			dst[x*4] = src[x*4+2]
			dst[x*4+1] = src[x*4+1]
			dst[x*4+2] = src[x*4]
			dst[x*4+3] = 255
		}
	}
	return f
}

func LoadImage(path string) (*Frame, error) {
	fh, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer fh.Close()
	img, _, err := image.Decode(fh)
	if err != nil {
		return nil, err
	}
	return FromImage(img), nil
}

func (f *Frame) ToRGBA() *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, f.W, f.H))
	for y := 0; y < f.H; y++ {
		src := f.Pix[y*f.Stride:]
		dst := img.Pix[y*img.Stride:]
		for x := 0; x < f.W; x++ {
			dst[x*4] = src[x*4+2]
			dst[x*4+1] = src[x*4+1]
			dst[x*4+2] = src[x*4]
			dst[x*4+3] = 255
		}
	}
	return img
}

func (f *Frame) Sub(r image.Rectangle) *Frame {
	r = r.Intersect(f.Bounds())
	if r.Empty() {
		return &Frame{OX: r.Min.X, OY: r.Min.Y}
	}
	off := (r.Min.Y-f.OY)*f.Stride + (r.Min.X-f.OX)*4
	return &Frame{W: r.Dx(), H: r.Dy(), Stride: f.Stride, Pix: f.Pix[off:], OX: r.Min.X, OY: r.Min.Y}
}

func (f *Frame) bilinear(x, y float64) (float32, float32, float32) {
	x -= 0.5 + float64(f.OX)
	y -= 0.5 + float64(f.OY)
	if x < 0 {
		x = 0
	}
	if y < 0 {
		y = 0
	}
	maxX, maxY := float64(f.W-1), float64(f.H-1)
	if x > maxX {
		x = maxX
	}
	if y > maxY {
		y = maxY
	}
	x0, y0 := int(x), int(y)
	fx, fy := float32(x-float64(x0)), float32(y-float64(y0))
	x1, y1 := x0+1, y0+1
	if x1 > f.W-1 {
		x1 = f.W - 1
	}
	if y1 > f.H-1 {
		y1 = f.H - 1
	}
	i00 := y0*f.Stride + x0*4
	i10 := y0*f.Stride + x1*4
	i01 := y1*f.Stride + x0*4
	i11 := y1*f.Stride + x1*4
	p := f.Pix
	w00 := (1 - fx) * (1 - fy)
	w10 := fx * (1 - fy)
	w01 := (1 - fx) * fy
	w11 := fx * fy
	b := w00*float32(p[i00]) + w10*float32(p[i10]) + w01*float32(p[i01]) + w11*float32(p[i11])
	g := w00*float32(p[i00+1]) + w10*float32(p[i10+1]) + w01*float32(p[i01+1]) + w11*float32(p[i11+1])
	r := w00*float32(p[i00+2]) + w10*float32(p[i10+2]) + w01*float32(p[i01+2]) + w11*float32(p[i11+2])
	return r, g, b
}
