package vision

import (
	"image"
	"math"
	"sort"
)

type Board struct {
	X, Y   float64
	SX, SY float64
}

func (b Board) Rect() image.Rectangle {
	return image.Rect(int(math.Floor(b.X)), int(math.Floor(b.Y)), int(math.Ceil(b.X+8*b.SX)), int(math.Ceil(b.Y+8*b.SY)))
}

func (b Board) Size() float64 { return 4 * (b.SX + b.SY) }

func (b Board) Valid() bool { return b.SX > 0 && b.SY > 0 }

type Found struct {
	Board Board
	Score float64
}

type run struct{ x, y0, y1 int }

func absd(a, b byte) int {
	if a > b {
		return int(a - b)
	}
	return int(b - a)
}

func verticalRuns(f *Frame, roi image.Rectangle, thr, gap, minLen int) []run {
	roi = roi.Intersect(f.Bounds())
	x0, x1 := roi.Min.X-f.OX, roi.Max.X-f.OX
	y0, y1 := roi.Min.Y-f.OY, roi.Max.Y-f.OY
	w := x1 - x0
	if w < 3 || y1-y0 < minLen {
		return nil
	}
	start := make([]int32, w)
	last := make([]int32, w)
	for i := range start {
		start[i] = -1
	}
	var runs []run
	emit := func(j int) {
		if int(last[j]-start[j])+1 >= minLen {
			runs = append(runs, run{x0 + j + f.OX, int(start[j]) + f.OY, int(last[j]) + f.OY})
		}
		start[j] = -1
	}
	for y := y0; y < y1; y++ {
		row := f.Pix[y*f.Stride:]
		for x := x0 + 1; x < x1-1; x++ {
			i := x * 4
			d := absd(row[i-4], row[i+4]) + absd(row[i-3], row[i+5]) + absd(row[i-2], row[i+6])
			j := x - x0
			if d > thr {
				if start[j] < 0 {
					start[j] = int32(y)
				}
				last[j] = int32(y)
			} else if start[j] >= 0 && y-int(last[j]) > gap {
				emit(j)
			}
		}
	}
	for j := range start {
		if start[j] >= 0 {
			emit(j)
		}
	}
	return runs
}

type cluster struct {
	y0s, y1s []int
	xs       []int
}

func median(v []int) int {
	c := append([]int(nil), v...)
	sort.Ints(c)
	return c[len(c)/2]
}

func FindBoards(f *Frame, roi image.Rectangle) []Found {
	roi = roi.Intersect(f.Bounds())
	minLen := 120
	if m := int(0.45 * float64(min(roi.Dx(), roi.Dy()))); roi.Dx() < f.W || roi.Dy() < f.H {
		if m > minLen {
			minLen = m
		}
	}
	runs := verticalRuns(f, roi, 40, 3, minLen)
	sort.Slice(runs, func(i, j int) bool {
		if runs[i].y0 != runs[j].y0 {
			return runs[i].y0 < runs[j].y0
		}
		return runs[i].y1 < runs[j].y1
	})
	var clusters []*cluster
	for _, r := range runs {
		var hit *cluster
		for i := len(clusters) - 1; i >= 0; i-- {
			c := clusters[i]
			cy0 := c.y0s[0]
			if r.y0-cy0 > 6 {
				break
			}
			if abs(c.y0s[0]-r.y0) <= 3 && abs(c.y1s[0]-r.y1) <= 3 {
				hit = c
				break
			}
		}
		if hit == nil {
			hit = &cluster{}
			clusters = append(clusters, hit)
		}
		hit.y0s = append(hit.y0s, r.y0)
		hit.y1s = append(hit.y1s, r.y1)
		hit.xs = append(hit.xs, r.x)
	}
	var out []Found
	for _, c := range clusters {
		if len(c.xs) < 6 {
			continue
		}
		lines := mergeLines(c.xs)
		if len(lines) < 4 {
			continue
		}
		Y0 := float64(median(c.y0s))
		S := float64(median(c.y1s)+1) - Y0
		s := S / 8
		if s < 12 {
			continue
		}
		type cand struct {
			x0  float64
			cnt int
		}
		var cands []cand
		for _, xi := range lines {
			for k := 0; k <= 8; k++ {
				x0 := xi - float64(k)*s
				cnt := 0
				for _, xj := range lines {
					kk := (xj - x0) / s
					rk := math.Round(kk)
					if rk >= 0 && rk <= 8 && math.Abs(kk-rk)*s <= 2.0 {
						cnt++
					}
				}
				if cnt < 4 {
					continue
				}
				dup := false
				for i := range cands {
					if math.Abs(cands[i].x0-x0) < 2.5 {
						dup = true
						if cnt > cands[i].cnt {
							cands[i] = cand{x0, cnt}
						}
					}
				}
				if !dup {
					cands = append(cands, cand{x0, cnt})
				}
			}
		}
		sort.Slice(cands, func(i, j int) bool { return cands[i].cnt > cands[j].cnt })
		if len(cands) > 6 {
			cands = cands[:6]
		}
		for _, cd := range cands {
			b := Board{X: cd.x0, Y: Y0, SX: s, SY: s}
			if !inside(f, b) {
				continue
			}
			b = Refine(f, b)
			if !inside(f, b) {
				continue
			}
			sc := CheckerScore(f, b)
			if sc >= 0.8 {
				out = append(out, Found{b, sc})
			}
		}
	}
	sort.Slice(out, func(i, j int) bool {
		si, sj := out[i].Board.Size()*out[i].Score, out[j].Board.Size()*out[j].Score
		return si > sj
	})
	var res []Found
	for _, o := range out {
		keep := true
		for _, r := range res {
			if iou(o.Board.Rect(), r.Board.Rect()) > 0.3 {
				keep = false
				break
			}
		}
		if keep {
			res = append(res, o)
		}
	}
	return res
}

func abs(a int) int {
	if a < 0 {
		return -a
	}
	return a
}

func inside(f *Frame, b Board) bool {
	r := b.Rect()
	return r.In(f.Bounds().Inset(-2)) && b.SX >= 10 && b.SY >= 10
}

func iou(a, b image.Rectangle) float64 {
	in := a.Intersect(b)
	if in.Empty() {
		return 0
	}
	ia := float64(in.Dx() * in.Dy())
	return ia / (float64(a.Dx()*a.Dy()) + float64(b.Dx()*b.Dy()) - ia)
}

func mergeLines(xs []int) []float64 {
	s := append([]int(nil), xs...)
	sort.Ints(s)
	var out []float64
	i := 0
	for i < len(s) {
		j := i
		sum := 0
		for j < len(s) && s[j]-s[i] <= 2 {
			sum += s[j]
			j++
		}
		out = append(out, float64(sum)/float64(j-i)+0.5)
		i = j
	}
	return out
}

func (f *Frame) px(x, y int) (int, int, int) {
	x -= f.OX
	y -= f.OY
	if x < 0 {
		x = 0
	}
	if y < 0 {
		y = 0
	}
	if x >= f.W {
		x = f.W - 1
	}
	if y >= f.H {
		y = f.H - 1
	}
	i := y*f.Stride + x*4
	return int(f.Pix[i+2]), int(f.Pix[i+1]), int(f.Pix[i])
}

func pdist(f *Frame, x1, y1, x2, y2 int) int {
	r1, g1, b1 := f.px(x1, y1)
	r2, g2, b2 := f.px(x2, y2)
	return abs(r1-r2) + abs(g1-g2) + abs(b1-b2)
}

func peakFit(prof []float64, base int) (float64, float64, bool) {
	bi := -1
	bv := 0.0
	for i, v := range prof {
		if v > bv {
			bv, bi = v, i
		}
	}
	if bi <= 0 || bi >= len(prof)-1 {
		return 0, 0, false
	}
	a, b, c := prof[bi-1], prof[bi], prof[bi+1]
	den := a - 2*b + c
	d := 0.0
	if den != 0 {
		d = 0.5 * (a - c) / den
	}
	if d > 0.5 {
		d = 0.5
	}
	if d < -0.5 {
		d = -0.5
	}
	return float64(base+bi) + d, bv, true
}

func Refine(f *Frame, b Board) Board {
	fitAxis := func(vertical bool) (float64, float64, bool) {
		var ks, ps []float64
		for k := 0; k <= 8; k++ {
			var c float64
			if vertical {
				c = b.X + float64(k)*b.SX
			} else {
				c = b.Y + float64(k)*b.SY
			}
			base := int(math.Round(c)) - 5
			prof := make([]float64, 11)
			n := 0
			for i := range prof {
				pos := base + i
				sum := 0
				if vertical {
					y0, y1 := int(b.Y+2), int(b.Y+8*b.SY-2)
					for y := y0; y < y1; y++ {
						sum += pdist(f, pos-1, y, pos, y)
					}
					n = y1 - y0
				} else {
					x0, x1 := int(b.X+2), int(b.X+8*b.SX-2)
					for x := x0; x < x1; x++ {
						sum += pdist(f, x, pos-1, x, pos)
					}
					n = x1 - x0
				}
				prof[i] = float64(sum)
			}
			p, v, ok := peakFit(prof, base)
			if !ok || n <= 0 || v/float64(n) < 25 {
				continue
			}
			ks = append(ks, float64(k))
			ps = append(ps, p)
		}
		if len(ks) < 3 {
			return 0, 0, false
		}
		var mk, mp float64
		for i := range ks {
			mk += ks[i]
			mp += ps[i]
		}
		mk /= float64(len(ks))
		mp /= float64(len(ks))
		var num, den float64
		for i := range ks {
			num += (ks[i] - mk) * (ps[i] - mp)
			den += (ks[i] - mk) * (ks[i] - mk)
		}
		if den == 0 {
			return 0, 0, false
		}
		slope := num / den
		return mp - slope*mk, slope, true
	}
	out := b
	if x0, sx, ok := fitAxis(true); ok && math.Abs(sx-b.SX) < 0.1*b.SX {
		out.X, out.SX = x0, sx
	}
	if y0, sy, ok := fitAxis(false); ok && math.Abs(sy-b.SY) < 0.1*b.SY {
		out.Y, out.SY = y0, sy
	}
	return out
}

func ringColor(f *Frame, b Board, r, c int) [3]float32 {
	var rs, gs, bs [32]float32
	n := 0
	cx, cy := b.X+float64(c)*b.SX, b.Y+float64(r)*b.SY
	for i := 0; i < 8; i++ {
		t := 0.3 + 0.4*float64(i)/7
		pts := [4][2]float64{{t, 0.04}, {t, 0.96}, {0.04, t}, {0.96, t}}
		for _, p := range pts {
			rr, gg, bb := f.bilinear(cx+p[0]*b.SX, cy+p[1]*b.SY)
			rs[n], gs[n], bs[n] = rr, gg, bb
			n++
		}
	}
	return [3]float32{medf(rs[:n]), medf(gs[:n]), medf(bs[:n])}
}

func medf(v []float32) float32 {
	c := make([]float32, len(v))
	copy(c, v)
	sort.Slice(c, func(i, j int) bool { return c[i] < c[j] })
	return c[len(c)/2]
}

func cdist(a, b [3]float32) float32 {
	dr, dg, db := a[0]-b[0], a[1]-b[1], a[2]-b[2]
	return float32(math.Sqrt(float64(dr*dr + dg*dg + db*db)))
}

func baseColors(cols *[64][3]float32) ([3]float32, [3]float32) {
	var ea, eb [3][]float32
	for r := 0; r < 8; r++ {
		for c := 0; c < 8; c++ {
			col := cols[r*8+c]
			for ch := 0; ch < 3; ch++ {
				if (r+c)%2 == 0 {
					ea[ch] = append(ea[ch], col[ch])
				} else {
					eb[ch] = append(eb[ch], col[ch])
				}
			}
		}
	}
	return [3]float32{medf(ea[0]), medf(ea[1]), medf(ea[2])}, [3]float32{medf(eb[0]), medf(eb[1]), medf(eb[2])}
}

func CheckerScore(f *Frame, b Board) float64 {
	var cols [64][3]float32
	for r := 0; r < 8; r++ {
		for c := 0; c < 8; c++ {
			cols[r*8+c] = ringColor(f, b, r, c)
		}
	}
	A, B := baseColors(&cols)
	dAB := cdist(A, B)
	if dAB < 40 {
		return 0
	}
	good := 0
	for r := 0; r < 8; r++ {
		for c := 0; c < 8; c++ {
			own, other := A, B
			if (r+c)%2 == 1 {
				own, other = B, A
			}
			d := cdist(cols[r*8+c], own)
			if d < 0.35*dAB && d < cdist(cols[r*8+c], other) {
				good++
			}
		}
	}
	return float64(good) / 64
}
