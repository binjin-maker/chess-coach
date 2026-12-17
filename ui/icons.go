package ui

import (
	"image/color"
	"math"

	"kibitz/coach"
)

var ClassColor = map[coach.Class]color.RGBA{
	coach.CBrilliant:  rgb(0x1BB5A8),
	coach.CGreat:      rgb(0x4F8FE6),
	coach.CBest:       rgb(0x6FBF4A),
	coach.CExcellent:  rgb(0x8CC152),
	coach.CGood:       rgb(0x93A86A),
	coach.CBook:       rgb(0xB08A63),
	coach.CInaccuracy: rgb(0xF0C440),
	coach.CMistake:    rgb(0xF0903A),
	coach.CMiss:       rgb(0xE8605A),
	coach.CBlunder:    rgb(0xE03C3C),
	coach.CForced:     rgb(0x8A909C),
	coach.CNone:       rgb(0x4A4E57),
}

func (c *Canvas) Star(cx, cy, r float64, col color.RGBA) {
	var pts [][2]float64
	for i := 0; i < 10; i++ {
		a := -math.Pi/2 + float64(i)*math.Pi/5
		rr := r
		if i%2 == 1 {
			rr = r * 0.45
		}
		pts = append(pts, [2]float64{cx + rr*math.Cos(a), cy + rr*math.Sin(a)})
	}
	c.Poly(pts, col)
}

func (c *Canvas) Check(cx, cy, s, w float64, col color.RGBA) {
	c.Polyline([][2]float64{{cx - s*0.42, cy + s*0.02}, {cx - s*0.12, cy + s*0.32}, {cx + s*0.45, cy - s*0.3}}, w, col)
}

func (c *Canvas) Cross(cx, cy, s, w float64, col color.RGBA) {
	c.Line(cx-s/2, cy-s/2, cx+s/2, cy+s/2, w, col)
	c.Line(cx-s/2, cy+s/2, cx+s/2, cy-s/2, w, col)
}

func (c *Canvas) BookIcon(cx, cy, s float64, col, bg color.RGBA) {
	c.RoundRect(cx-s*0.48, cy-s*0.36, s*0.44, s*0.72, s*0.06, col)
	c.RoundRect(cx+s*0.04, cy-s*0.36, s*0.44, s*0.72, s*0.06, col)
	c.Rect(cx-s*0.36, cy-s*0.2, s*0.26, s*0.06, bg)
	c.Rect(cx+s*0.12, cy-s*0.2, s*0.26, s*0.06, bg)
	c.Rect(cx-s*0.36, cy-s*0.04, s*0.26, s*0.06, bg)
	c.Rect(cx+s*0.12, cy-s*0.04, s*0.26, s*0.06, bg)
}

func (c *Canvas) Badge(cx, cy, r float64, cls coach.Class) {
	col := ClassColor[cls]
	white := rgb(0xFFFFFF)
	c.Circle(cx, cy, r, col)
	fs := r * 0.95
	switch cls {
	case coach.CBrilliant:
		c.Text(cx, cy-fs/2, "!!", FBold, fs, white, AlignCenter)
	case coach.CGreat:
		c.Text(cx, cy-fs/2, "!", FBold, fs, white, AlignCenter)
	case coach.CBest:
		c.Star(cx, cy+r*0.03, r*0.62, white)
	case coach.CExcellent:
		c.Check(cx, cy, r*1.05, r*0.2, white)
	case coach.CGood:
		c.Check(cx, cy, r*0.85, r*0.17, white)
	case coach.CBook:
		c.BookIcon(cx, cy, r*1.1, white, col)
	case coach.CInaccuracy:
		c.Text(cx, cy-fs/2, "?!", FBold, fs*0.92, white, AlignCenter)
	case coach.CMistake:
		c.Text(cx, cy-fs/2, "?", FBold, fs, white, AlignCenter)
	case coach.CBlunder:
		c.Text(cx, cy-fs/2, "??", FBold, fs*0.92, white, AlignCenter)
	case coach.CMiss:
		c.Cross(cx, cy, r*0.75, r*0.2, white)
	case coach.CForced:
		c.Line(cx-r*0.45, cy, cx+r*0.3, cy, r*0.18, white)
		c.Poly([][2]float64{{cx + r*0.5, cy}, {cx + r*0.1, cy - r*0.38}, {cx + r*0.1, cy + r*0.38}}, white)
	default:
		for i := -1; i <= 1; i++ {
			c.Circle(cx+float64(i)*r*0.42, cy, r*0.13, white)
		}
	}
}

func (c *Canvas) IconPin(cx, cy, s float64, col color.RGBA, on bool) {
	if on {
		c.Circle(cx, cy-s*0.12, s*0.3, col)
		c.Poly([][2]float64{{cx - s*0.2, cy}, {cx + s*0.2, cy}, {cx, cy + s*0.5}}, col)
	} else {
		c.RoundRectOutline(cx-s*0.3, cy-s*0.42, s*0.6, s*0.6, s*0.3, s*0.11, col)
		c.Line(cx, cy+s*0.18, cx, cy+s*0.5, s*0.11, col)
	}
}

func (c *Canvas) IconPause(cx, cy, s float64, col color.RGBA, paused bool) {
	if paused {
		c.Poly([][2]float64{{cx - s*0.28, cy - s*0.38}, {cx + s*0.38, cy}, {cx - s*0.28, cy + s*0.38}}, col)
		return
	}
	c.RoundRect(cx-s*0.32, cy-s*0.38, s*0.22, s*0.76, s*0.05, col)
	c.RoundRect(cx+s*0.1, cy-s*0.38, s*0.22, s*0.76, s*0.05, col)
}

func (c *Canvas) IconGear(cx, cy, s float64, col, bg color.RGBA) {
	var pts [][2]float64
	n := 8
	for i := 0; i < n*4; i++ {
		a := float64(i) / float64(n*4) * 2 * math.Pi
		r := s * 0.48
		if (i/2)%2 == 1 {
			r = s * 0.36
		}
		pts = append(pts, [2]float64{cx + r*math.Cos(a), cy + r*math.Sin(a)})
	}
	c.Poly(pts, col)
	c.Circle(cx, cy, s*0.15, bg)
}

func (c *Canvas) IconMin(cx, cy, s float64, col color.RGBA) {
	c.Line(cx-s*0.35, cy, cx+s*0.35, cy, s*0.12, col)
}

func (c *Canvas) IconClose(cx, cy, s float64, col color.RGBA) {
	c.Cross(cx, cy, s*0.62, s*0.12, col)
}

func (c *Canvas) IconRefresh(cx, cy, s float64, col color.RGBA) {
	var pts [][2]float64
	for i := 0; i <= 14; i++ {
		a := -math.Pi*0.1 + float64(i)/14*math.Pi*1.55
		pts = append(pts, [2]float64{cx + s*0.36*math.Cos(a), cy + s*0.36*math.Sin(a)})
	}
	c.Polyline(pts, s*0.12, col)
	a := -math.Pi * 0.1
	tx, ty := cx+s*0.36*math.Cos(a), cy+s*0.36*math.Sin(a)
	c.Poly([][2]float64{{tx - s*0.22, ty - s*0.02}, {tx + s*0.2, ty - s*0.06}, {tx + s*0.02, ty + s*0.28}}, col)
}

func (c *Canvas) IconSelect(cx, cy, s float64, col color.RGBA) {
	d := s * 0.36
	l := s * 0.2
	w := s * 0.11
	for _, sx := range []float64{-1, 1} {
		for _, sy := range []float64{-1, 1} {
			x, y := cx+sx*d, cy+sy*d
			c.Line(x, y, x-sx*l, y, w, col)
			c.Line(x, y, x, y-sy*l, w, col)
		}
	}
}

func (c *Canvas) IconFlip(cx, cy, s float64, col color.RGBA) {
	c.Line(cx-s*0.18, cy-s*0.32, cx-s*0.18, cy+s*0.3, s*0.11, col)
	c.Poly([][2]float64{{cx - s*0.18, cy - s*0.46}, {cx - s*0.38, cy - s*0.2}, {cx + s*0.02, cy - s*0.2}}, col)
	c.Line(cx+s*0.18, cy+s*0.32, cx+s*0.18, cy-s*0.3, s*0.11, col)
	c.Poly([][2]float64{{cx + s*0.18, cy + s*0.46}, {cx + s*0.38, cy + s*0.2}, {cx - s*0.02, cy + s*0.2}}, col)
}

func (c *Canvas) IconLearn(cx, cy, s float64, col color.RGBA) {
	c.Circle(cx, cy-s*0.22, s*0.17, col)
	c.Poly([][2]float64{{cx - s*0.12, cy - s*0.08}, {cx + s*0.12, cy - s*0.08}, {cx + s*0.22, cy + s*0.26}, {cx - s*0.22, cy + s*0.26}}, col)
	c.RoundRect(cx-s*0.34, cy+s*0.26, s*0.68, s*0.14, s*0.05, col)
}

func (c *Canvas) IconBulb(cx, cy, s float64, col color.RGBA) {
	c.Circle(cx, cy-s*0.1, s*0.3, col)
	c.RoundRect(cx-s*0.15, cy+s*0.1, s*0.3, s*0.26, s*0.05, col)
	c.Rect(cx-s*0.1, cy+s*0.4, s*0.2, s*0.07, col)
}

func (c *Canvas) Logo(x, y, s float64) {
	top, bot := rgb(0x5AA9FF), rgb(0x2BD4B4)
	c.RoundRect(x, y, s, s, s*0.26, top)
	c.RoundRect(x, y+s*0.45, s, s*0.55, s*0.26, bot)
	c.Rect(x, y+s*0.45, s, s*0.25, mix(top, bot, 0.6))
	c.Rect(x, y+s*0.38, s, s*0.1, mix(top, bot, 0.3))
	w := rgb(0xFFFFFF)
	bx, by, bw, bh := x+s*0.16, y+s*0.17, s*0.68, s*0.5
	c.RoundRect(bx, by, bw, bh, s*0.14, w)
	c.Poly([][2]float64{{bx + bw*0.22, by + bh - 1}, {bx + bw*0.48, by + bh - 1}, {bx + bw*0.18, by + bh + s*0.17}}, w)
	pc := mix(top, bot, 0.45)
	pcx := bx + bw/2
	c.Circle(pcx, by+bh*0.3, s*0.075, pc)
	c.Poly([][2]float64{{pcx - s*0.06, by + bh*0.42}, {pcx + s*0.06, by + bh*0.42}, {pcx + s*0.13, by + bh*0.8}, {pcx - s*0.13, by + bh*0.8}}, pc)
	c.RoundRect(pcx-s*0.16, by+bh*0.76, s*0.32, s*0.07, s*0.03, pc)
}
