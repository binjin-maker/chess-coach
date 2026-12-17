package ui

import (
	"image"
	"image/color"
	"image/draw"
	"math"
	"strings"
	"sync"

	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
	"golang.org/x/image/vector"

	"kibitz/assets"
)

type Font struct {
	f     *opentype.Font
	mu    sync.Mutex
	faces map[int]font.Face
}

var (
	FRegular, FMedium, FSemi, FBold *Font
)

func init() {
	load := func(b []byte) *Font {
		f, err := opentype.Parse(b)
		if err != nil {
			panic(err)
		}
		return &Font{f: f, faces: map[int]font.Face{}}
	}
	FRegular = load(assets.FontRegular)
	FMedium = load(assets.FontMedium)
	FSemi = load(assets.FontSemiBold)
	FBold = load(assets.FontBold)
}

func (f *Font) face(px float64) font.Face {
	key := int(math.Round(px * 4))
	f.mu.Lock()
	defer f.mu.Unlock()
	if fc, ok := f.faces[key]; ok {
		return fc
	}
	fc, err := opentype.NewFace(f.f, &opentype.FaceOptions{Size: float64(key) / 4, DPI: 72, Hinting: font.HintingFull})
	if err != nil {
		panic(err)
	}
	f.faces[key] = fc
	return fc
}

type Canvas struct {
	Img *image.RGBA
	S   float64
	OX  float64
	OY  float64
}

func NewCanvas(w, h float64, s float64) *Canvas {
	return &Canvas{Img: image.NewRGBA(image.Rect(0, 0, int(math.Ceil(w*s)), int(math.Ceil(h*s)))), S: s}
}

func rgb(hex uint32) color.RGBA {
	return color.RGBA{uint8(hex >> 16), uint8(hex >> 8), uint8(hex), 255}
}

func rgba(hex uint32, a uint8) color.RGBA {
	c := rgb(hex)
	f := float64(a) / 255
	return color.RGBA{uint8(float64(c.R) * f), uint8(float64(c.G) * f), uint8(float64(c.B) * f), a}
}

func mix(a, b color.RGBA, t float64) color.RGBA {
	l := func(x, y uint8) uint8 { return uint8(float64(x)*(1-t) + float64(y)*t + 0.5) }
	return color.RGBA{l(a.R, b.R), l(a.G, b.G), l(a.B, b.B), l(a.A, b.A)}
}

func (c *Canvas) Fill(col color.RGBA) {
	draw.Draw(c.Img, c.Img.Bounds(), image.NewUniform(col), image.Point{}, draw.Src)
}

func (c *Canvas) Rect(x, y, w, h float64, col color.RGBA) {
	r := image.Rect(int(math.Round((x-c.OX)*c.S)), int(math.Round((y-c.OY)*c.S)), int(math.Round((x+w-c.OX)*c.S)), int(math.Round((y+h-c.OY)*c.S)))
	draw.Draw(c.Img, r, image.NewUniform(col), image.Point{}, draw.Over)
}

type pathFn func(z *vector.Rasterizer, tx func(x, y float64) (float32, float32))

func (c *Canvas) shape(bx, by, bw, bh float64, col color.RGBA, fn pathFn) {
	x0 := int(math.Floor((bx-c.OX)*c.S)) - 1
	y0 := int(math.Floor((by-c.OY)*c.S)) - 1
	x1 := int(math.Ceil((bx+bw-c.OX)*c.S)) + 1
	y1 := int(math.Ceil((by+bh-c.OY)*c.S)) + 1
	b := c.Img.Bounds()
	if x0 < b.Min.X {
		x0 = b.Min.X
	}
	if y0 < b.Min.Y {
		y0 = b.Min.Y
	}
	if x1 > b.Max.X {
		x1 = b.Max.X
	}
	if y1 > b.Max.Y {
		y1 = b.Max.Y
	}
	if x1 <= x0 || y1 <= y0 {
		return
	}
	z := vector.NewRasterizer(x1-x0, y1-y0)
	tx := func(x, y float64) (float32, float32) {
		px := (x-c.OX)*c.S - float64(x0)
		py := (y-c.OY)*c.S - float64(y0)
		if px < 0 {
			px = 0
		}
		if py < 0 {
			py = 0
		}
		if px > float64(x1-x0) {
			px = float64(x1 - x0)
		}
		if py > float64(y1-y0) {
			py = float64(y1 - y0)
		}
		return float32(px), float32(py)
	}
	fn(z, tx)
	z.Draw(c.Img, image.Rect(x0, y0, x1, y1), image.NewUniform(col), image.Point{})
}

func (c *Canvas) RoundRect(x, y, w, h, r float64, col color.RGBA) {
	if r*2 > h {
		r = h / 2
	}
	if r*2 > w {
		r = w / 2
	}
	c.shape(x, y, w, h, col, func(z *vector.Rasterizer, tx func(x, y float64) (float32, float32)) {
		k := 0.5523 * r
		m := func(px, py float64) { a, b := tx(px, py); z.MoveTo(a, b) }
		l := func(px, py float64) { a, b := tx(px, py); z.LineTo(a, b) }
		cu := func(ax, ay, bx, by, cx, cy float64) {
			a1, a2 := tx(ax, ay)
			b1, b2 := tx(bx, by)
			c1, c2 := tx(cx, cy)
			z.CubeTo(a1, a2, b1, b2, c1, c2)
		}
		m(x+r, y)
		l(x+w-r, y)
		cu(x+w-r+k, y, x+w, y+r-k, x+w, y+r)
		l(x+w, y+h-r)
		cu(x+w, y+h-r+k, x+w-r+k, y+h, x+w-r, y+h)
		l(x+r, y+h)
		cu(x+r-k, y+h, x, y+h-r+k, x, y+h-r)
		l(x, y+r)
		cu(x, y+r-k, x+r-k, y, x+r, y)
		z.ClosePath()
	})
}

func (c *Canvas) RoundRectOutline(x, y, w, h, r, t float64, col color.RGBA) {
	c.shape(x, y, w, h, col, func(z *vector.Rasterizer, tx func(x, y float64) (float32, float32)) {
		ring := func(x, y, w, h, r float64, rev bool) {
			k := 0.5523 * r
			type pt struct{ x, y float64 }
			var seq []func()
			m := func(px, py float64) { a, b := tx(px, py); z.MoveTo(a, b) }
			l := func(px, py float64) func() { return func() { a, b := tx(px, py); z.LineTo(a, b) } }
			cu := func(ax, ay, bx, by, cx, cy float64) func() {
				return func() {
					a1, a2 := tx(ax, ay)
					b1, b2 := tx(bx, by)
					c1, c2 := tx(cx, cy)
					z.CubeTo(a1, a2, b1, b2, c1, c2)
				}
			}
			if !rev {
				m(x+r, y)
				seq = []func(){l(x+w-r, y), cu(x+w-r+k, y, x+w, y+r-k, x+w, y+r), l(x+w, y+h-r), cu(x+w, y+h-r+k, x+w-r+k, y+h, x+w-r, y+h), l(x+r, y+h), cu(x+r-k, y+h, x, y+h-r+k, x, y+h-r), l(x, y+r), cu(x, y+r-k, x+r-k, y, x+r, y)}
			} else {
				m(x+r, y)
				seq = []func(){cu(x+r-k, y, x, y+r-k, x, y+r), l(x, y+h-r), cu(x, y+h-r+k, x+r-k, y+h, x+r, y+h), l(x+w-r, y+h), cu(x+w-r+k, y+h, x+w, y+h-r+k, x+w, y+h-r), l(x+w, y+r), cu(x+w, y+r-k, x+w-r+k, y, x+w-r, y), l(x+r, y)}
			}
			_ = pt{}
			for _, f := range seq {
				f()
			}
			z.ClosePath()
		}
		ring(x, y, w, h, r, false)
		ir := r - t
		if ir < 0 {
			ir = 0
		}
		ring(x+t, y+t, w-2*t, h-2*t, ir, true)
	})
}

func (c *Canvas) Circle(cx, cy, r float64, col color.RGBA) {
	c.RoundRect(cx-r, cy-r, 2*r, 2*r, r, col)
}

func (c *Canvas) Poly(pts [][2]float64, col color.RGBA) {
	if len(pts) < 3 {
		return
	}
	minX, minY, maxX, maxY := pts[0][0], pts[0][1], pts[0][0], pts[0][1]
	for _, p := range pts {
		minX, minY = math.Min(minX, p[0]), math.Min(minY, p[1])
		maxX, maxY = math.Max(maxX, p[0]), math.Max(maxY, p[1])
	}
	c.shape(minX, minY, maxX-minX, maxY-minY, col, func(z *vector.Rasterizer, tx func(x, y float64) (float32, float32)) {
		a, b := tx(pts[0][0], pts[0][1])
		z.MoveTo(a, b)
		for _, p := range pts[1:] {
			a, b := tx(p[0], p[1])
			z.LineTo(a, b)
		}
		z.ClosePath()
	})
}

func (c *Canvas) Line(x1, y1, x2, y2, w float64, col color.RGBA) {
	dx, dy := x2-x1, y2-y1
	l := math.Hypot(dx, dy)
	if l == 0 {
		return
	}
	nx, ny := -dy/l*w/2, dx/l*w/2
	c.Poly([][2]float64{{x1 + nx, y1 + ny}, {x2 + nx, y2 + ny}, {x2 - nx, y2 - ny}, {x1 - nx, y1 - ny}}, col)
	c.Circle(x1, y1, w/2, col)
	c.Circle(x2, y2, w/2, col)
}

func (c *Canvas) Polyline(pts [][2]float64, w float64, col color.RGBA) {
	for i := 0; i+1 < len(pts); i++ {
		c.Line(pts[i][0], pts[i][1], pts[i+1][0], pts[i+1][1], w, col)
	}
}

func (c *Canvas) Measure(s string, f *Font, size float64) float64 {
	fc := f.face(size * c.S)
	return float64(font.MeasureString(fc, s)) / 64 / c.S
}

const (
	AlignLeft = iota
	AlignCenter
	AlignRight
)

func (c *Canvas) Text(x, y float64, s string, f *Font, size float64, col color.RGBA, align int) float64 {
	fc := f.face(size * c.S)
	w := float64(font.MeasureString(fc, s)) / 64
	px := (x - c.OX) * c.S
	switch align {
	case AlignCenter:
		px -= w / 2
	case AlignRight:
		px -= w
	}
	m := fc.Metrics()
	asc := float64(m.Ascent) / 64
	desc := float64(m.Descent) / 64
	capH := float64(m.CapHeight) / 64
	if capH <= 0 {
		capH = asc * 0.72
	}
	_ = desc
	baseline := (y-c.OY)*c.S + (size*c.S+capH)/2
	d := font.Drawer{Dst: c.Img, Src: image.NewUniform(col), Face: fc, Dot: fixed.Point26_6{X: fixed.Int26_6(math.Round(px * 64)), Y: fixed.Int26_6(math.Round(baseline) * 64)}}
	d.DrawString(s)
	return w / c.S
}

func (c *Canvas) Ellipsize(s string, f *Font, size, maxW float64) string {
	if c.Measure(s, f, size) <= maxW {
		return s
	}
	r := []rune(s)
	for len(r) > 1 {
		r = r[:len(r)-1]
		t := strings.TrimRight(string(r), " ") + "…"
		if c.Measure(t, f, size) <= maxW {
			return t
		}
	}
	return "…"
}

func (c *Canvas) Wrap(s string, f *Font, size, maxW float64, maxLines int) []string {
	words := strings.Fields(s)
	var lines []string
	cur := ""
	for _, w := range words {
		t := w
		if cur != "" {
			t = cur + " " + w
		}
		if c.Measure(t, f, size) <= maxW || cur == "" {
			cur = t
			continue
		}
		lines = append(lines, cur)
		cur = w
	}
	if cur != "" {
		lines = append(lines, cur)
	}
	if maxLines > 0 && len(lines) > maxLines {
		rest := strings.Join(lines[maxLines-1:], " ")
		lines = append(lines[:maxLines-1], c.Ellipsize(rest, f, size, maxW))
	}
	return lines
}

func (c *Canvas) Blit(src *image.RGBA, x, y float64, srcRect image.Rectangle) {
	dp := image.Pt(int(math.Round((x-c.OX)*c.S)), int(math.Round((y-c.OY)*c.S)))
	draw.Draw(c.Img, image.Rectangle{dp, dp.Add(srcRect.Size())}, src, srcRect.Min, draw.Over)
}

func RGB(hex uint32) color.RGBA { return rgb(hex) }

func RGBA(hex uint32, a uint8) color.RGBA { return rgba(hex, a) }
