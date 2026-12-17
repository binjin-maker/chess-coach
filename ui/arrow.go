package ui

import (
	"image/color"
	"math"
)

type pt = [2]float64

func vsub(a, b pt) pt         { return pt{a[0] - b[0], a[1] - b[1]} }
func vadd(a, b pt) pt         { return pt{a[0] + b[0], a[1] + b[1]} }
func vmul(a pt, k float64) pt { return pt{a[0] * k, a[1] * k} }
func vperp(a pt) pt           { return pt{-a[1], a[0]} }
func vlen(a pt) float64       { return math.Hypot(a[0], a[1]) }
func vnorm(a pt) pt {
	l := vlen(a)
	if l == 0 {
		return pt{1, 0}
	}
	return pt{a[0] / l, a[1] / l}
}

func segQuad(a, b pt, h, e0, e1 float64) [][2]float64 {
	u := vnorm(vsub(b, a))
	n := vperp(u)
	a2 := vsub(a, vmul(u, e0))
	b2 := vadd(b, vmul(u, e1))
	return [][2]float64{vadd(a2, vmul(n, h)), vadd(b2, vmul(n, h)), vsub(b2, vmul(n, h)), vsub(a2, vmul(n, h))}
}

func (c *Canvas) Arrow(path [][2]float64, w, hw, hl, rim float64, fill, edge color.RGBA) {
	n := len(path)
	if n < 2 {
		return
	}
	tip := path[n-1]
	u := vnorm(vsub(tip, path[n-2]))
	if last := vlen(vsub(tip, path[n-2])); hl > last*0.85 {
		hl = last * 0.85
	}
	base := vsub(tip, vmul(u, hl))
	pts := append(append([][2]float64{}, path[:n-1]...), base)
	draw := func(h, grow float64, col color.RGBA) {
		for i := 0; i+1 < len(pts); i++ {
			e0, e1 := grow, h
			if i > 0 {
				e0 = h
			}
			if i+1 == len(pts)-1 {
				e1 = hl * 0.45
			}
			c.Poly(segQuad(pts[i], pts[i+1], h, e0, e1), col)
		}
		nn := vperp(u)
		hh := hw/2 + grow
		t := vadd(tip, vmul(u, grow*1.9))
		b := vsub(base, vmul(u, grow))
		c.Poly([][2]float64{vadd(b, vmul(nn, hh)), t, vsub(b, vmul(nn, hh))}, col)
	}
	if rim > 0 {
		draw(w/2+rim, rim, edge)
	}
	draw(w/2, 0, fill)
}

func ArrowPath(fr, fc, tr, tc int, x0, y0, sx, sy float64) [][2]float64 {
	ctr := func(r, c float64) pt { return pt{x0 + (c+0.5)*sx, y0 + (r+0.5)*sy} }
	a := ctr(float64(fr), float64(fc))
	b := ctr(float64(tr), float64(tc))
	dr, dc := tr-fr, tc-fc
	adr, adc := dr, dc
	if adr < 0 {
		adr = -adr
	}
	if adc < 0 {
		adc = -adc
	}
	cell := (sx + sy) / 2
	u := vnorm(vsub(b, a))
	if (adr == 2 && adc == 1) || (adr == 1 && adc == 2) {
		var k pt
		if adr == 2 {
			k = ctr(float64(tr), float64(fc))
		} else {
			k = ctr(float64(fr), float64(tc))
		}
		u2 := vnorm(vsub(b, k))
		return [][2]float64{a, k, vadd(b, vmul(u2, 0.22*cell))}
	}
	return [][2]float64{a, vadd(b, vmul(u, 0.22*cell))}
}

var (
	HintArrow     = rgb(0xFFAA00)
	HintArrowEdge = rgb(0x8A5300)
)

func (c *Canvas) BoardArrow(fr, fc, tr, tc int, x0, y0, sx, sy float64, fill, edge color.RGBA) {
	cell := (sx + sy) / 2
	c.Arrow(ArrowPath(fr, fc, tr, tc, x0, y0, sx, sy), 0.23*cell, 0.62*cell, 0.46*cell, math.Max(1, cell*0.025), fill, edge)
}
