package vision

import (
	"errors"
	"math"

	"kibitz/chess"
)

const N = 32

var maskW [N * N]float32
var maskSum float32

func init() {
	for j := 0; j < N; j++ {
		for i := 0; i < N; i++ {
			u := (float64(i) + 0.5) / N
			v := (float64(j) + 0.5) / N
			w := float32(0)
			if u > 0.06 && u < 0.94 && v > 0.06 && v < 0.94 && !((u < 0.3 || u > 0.7) && (v < 0.3 || v > 0.7)) {
				w = 1
			}
			maskW[j*N+i] = w
			maskSum += w
		}
	}
}

type Sample struct {
	C  [N * N * 3]float32
	BG [3]float32
}

func SampleCell(f *Frame, b Board, r, c int, s *Sample) {
	cx, cy := b.X+float64(c)*b.SX, b.Y+float64(r)*b.SY
	bx, by := b.SX/N, b.SY/N
	offs := [3]float64{-1.0 / 3, 0, 1.0 / 3}
	for j := 0; j < N; j++ {
		y := cy + (float64(j)+0.5)*by
		for i := 0; i < N; i++ {
			x := cx + (float64(i)+0.5)*bx
			var sr, sg, sb float32
			for _, oy := range offs {
				for _, ox := range offs {
					rr, gg, bb := f.bilinear(x+ox*bx, y+oy*by)
					sr += rr
					sg += gg
					sb += bb
				}
			}
			k := (j*N + i) * 3
			s.C[k], s.C[k+1], s.C[k+2] = sr/9, sg/9, sb/9
		}
	}
	s.BG = ringColor(f, b, r, c)
}

func (s *Sample) emptyErr() float32 {
	var e float32
	for i := 0; i < N*N; i++ {
		w := maskW[i]
		if w == 0 {
			continue
		}
		k := i * 3
		dr, dg, db := s.C[k]-s.BG[0], s.C[k+1]-s.BG[1], s.C[k+2]-s.BG[2]
		e += w * (dr*dr + dg*dg + db*db)
	}
	return e / maskSum
}

type Template struct {
	A  []float32 `json:"a"`
	F  []float32 `json:"f"`
	af []float32
}

func (t *Template) prep() {
	t.af = make([]float32, N*N*3)
	for i := 0; i < N*N; i++ {
		for ch := 0; ch < 3; ch++ {
			t.af[i*3+ch] = t.A[i] * t.F[i*3+ch]
		}
	}
}

func (t *Template) err(s *Sample, limit float32) float32 {
	if t.af == nil {
		t.prep()
	}
	var e float32
	lim := limit * maskSum
	for i := 0; i < N*N; i++ {
		w := maskW[i]
		if w == 0 {
			continue
		}
		k := i * 3
		ia := 1 - t.A[i]
		dr := s.C[k] - (t.af[k] + ia*s.BG[0])
		dg := s.C[k+1] - (t.af[k+1] + ia*s.BG[1])
		db := s.C[k+2] - (t.af[k+2] + ia*s.BG[2])
		e += w * (dr*dr + dg*dg + db*db)
		if e > lim {
			return e / maskSum
		}
	}
	return e / maskSum
}

type PieceSet struct {
	Name    string             `json:"name"`
	T       [13]*Template      `json:"t"`
	Pending map[int]*rawSample `json:"pending,omitempty"`
}

type rawSample struct {
	C      []float32  `json:"c"`
	BG     [3]float32 `json:"bg"`
	Parity int        `json:"parity"`
}

type Cell struct {
	Piece   chess.Piece
	Err     float32
	Second  float32
	Certain bool
	Occ     float32
}

type Reading struct {
	Cells     [64]Cell
	BG        [64][3]float32
	Highlight [64]bool
	Uncertain int
	MeanErr   float32
}

func (ps *PieceSet) Classify(s *Sample) Cell {
	empty := s.emptyErr()
	best, second := empty, float32(math.MaxFloat32)
	bp := chess.Empty
	for p := 1; p <= 12; p++ {
		t := ps.T[p]
		if t == nil {
			continue
		}
		lim := second
		e := t.err(s, lim)
		if e < best {
			second = best
			best = e
			bp = chess.Piece(p)
		} else if e < second {
			second = e
		}
	}
	c := Cell{Piece: bp, Err: best, Second: second, Occ: empty}
	rms := math.Sqrt(float64(best) / 3)
	c.Certain = (rms < 26 && best < 0.5*second) || (rms < 40 && best < 0.3*second)
	return c
}

func SampleBoard(f *Frame, b Board) []Sample {
	ss := make([]Sample, 64)
	for r := 0; r < 8; r++ {
		for c := 0; c < 8; c++ {
			SampleCell(f, b, r, c, &ss[r*8+c])
		}
	}
	return ss
}

func (ps *PieceSet) Read(ss []Sample) Reading {
	var rd Reading
	var sum float32
	for i := range ss {
		rd.Cells[i] = ps.Classify(&ss[i])
		rd.BG[i] = ss[i].BG
		if !rd.Cells[i].Certain {
			rd.Uncertain++
		}
		sum += rd.Cells[i].Err
	}
	rd.MeanErr = sum / 64
	A, B := baseColors(&rd.BG)
	dAB := cdist(A, B)
	thr := float32(math.Max(22, float64(0.18*dAB)))
	for r := 0; r < 8; r++ {
		for c := 0; c < 8; c++ {
			base := A
			if (r+c)%2 == 1 {
				base = B
			}
			if cdist(rd.BG[r*8+c], base) > thr {
				rd.Highlight[r*8+c] = true
			}
		}
	}
	return rd
}

func ScreenToSquare(r, c int, whiteBottom bool) int {
	if whiteBottom {
		return chess.Sq(c, 7-r)
	}
	return chess.Sq(7-c, r)
}

func SquareToScreen(sq int, whiteBottom bool) (int, int) {
	f, rk := chess.File(sq), chess.Rank(sq)
	if whiteBottom {
		return 7 - rk, f
	}
	return rk, 7 - f
}

func lum(r, g, b float32) float32 { return 0.299*r + 0.587*g + 0.114*b }

func LooksLikeStart(ss []Sample) (bool, bool) {
	var occ [64]float32
	for i := range ss {
		occ[i] = ss[i].emptyErr()
	}
	minOcc, maxEmpty := float32(math.MaxFloat32), float32(0)
	for r := 0; r < 8; r++ {
		for c := 0; c < 8; c++ {
			v := occ[r*8+c]
			if r <= 1 || r >= 6 {
				if v < minOcc {
					minOcc = v
				}
			} else if v > maxEmpty {
				maxEmpty = v
			}
		}
	}
	if !(minOcc > 3*maxEmpty+60 && minOcc > 250) {
		return false, false
	}
	var top, bot, nt, nb float32
	for r := 0; r < 8; r++ {
		if r >= 2 && r <= 5 {
			continue
		}
		for c := 0; c < 8; c++ {
			s := &ss[r*8+c]
			for i := 0; i < N*N; i++ {
				if maskW[i] == 0 {
					continue
				}
				k := i * 3
				dr, dg, db := s.C[k]-s.BG[0], s.C[k+1]-s.BG[1], s.C[k+2]-s.BG[2]
				if dr*dr+dg*dg+db*db < 40*40 {
					continue
				}
				l := lum(s.C[k], s.C[k+1], s.C[k+2])
				if r <= 1 {
					top += l
					nt++
				} else {
					bot += l
					nb++
				}
			}
		}
	}
	if nt == 0 || nb == 0 {
		return false, false
	}
	return true, bot/nb > top/nt
}

func Calibrate(ss []Sample, whiteBottom bool, name string) (*PieceSet, error) {
	start := chess.Start()
	inst := map[chess.Piece][]int{}
	for r := 0; r < 8; r++ {
		for c := 0; c < 8; c++ {
			pc := start.Board[ScreenToSquare(r, c, whiteBottom)]
			if pc != chess.Empty {
				inst[pc] = append(inst[pc], r*8+c)
			}
		}
	}
	ps := &PieceSet{Name: name, Pending: map[int]*rawSample{}}
	for p := chess.WP; p <= chess.BK; p++ {
		cells := inst[p]
		if len(cells) == 0 {
			return nil, errors.New("missing piece in start layout")
		}
		var light, dark []int
		for _, i := range cells {
			if (i/8+i%8)%2 == 0 {
				light = append(light, i)
			} else {
				dark = append(dark, i)
			}
		}
		if len(light) > 0 && len(dark) > 0 {
			ps.T[p] = triangulate(ss, light, dark)
		} else {
			i := cells[0]
			ps.T[p] = single(&ss[i])
			ps.Pending[int(p)] = &rawSample{C: append([]float32(nil), ss[i].C[:]...), BG: ss[i].BG, Parity: (i/8 + i%8) % 2}
		}
	}
	return ps, nil
}

func triangulate(ss []Sample, light, dark []int) *Template {
	t := &Template{A: make([]float32, N*N), F: make([]float32, N*N*3)}
	var wsum [N * N]float32
	pairs := 0
	for _, li := range light {
		for _, di := range dark {
			a, b := &ss[li], &ss[di]
			tri(a.C[:], a.BG, b.C[:], b.BG, t, &wsum)
			pairs++
		}
	}
	finishTemplate(t, &wsum, pairs)
	return t
}

func tri(ca []float32, ba [3]float32, cb []float32, bb [3]float32, t *Template, wsum *[N * N]float32) {
	db := [3]float32{ba[0] - bb[0], ba[1] - bb[1], ba[2] - bb[2]}
	den := db[0]*db[0] + db[1]*db[1] + db[2]*db[2]
	if den < 1 {
		den = 1
	}
	for i := 0; i < N*N; i++ {
		k := i * 3
		dc0, dc1, dc2 := ca[k]-cb[k], ca[k+1]-cb[k+1], ca[k+2]-cb[k+2]
		alpha := 1 - (dc0*db[0]+dc1*db[1]+dc2*db[2])/den
		if alpha < 0 {
			alpha = 0
		}
		if alpha > 1 {
			alpha = 1
		}
		t.A[i] += alpha
		if alpha > 0.02 {
			ia := 1 - alpha
			for ch := 0; ch < 3; ch++ {
				fa := (ca[k+ch] - ia*ba[ch]) / alpha
				fb := (cb[k+ch] - ia*bb[ch]) / alpha
				t.F[k+ch] += alpha * 0.5 * (fa + fb)
			}
			wsum[i] += alpha
		}
	}
}

func finishTemplate(t *Template, wsum *[N * N]float32, n int) {
	for i := 0; i < N*N; i++ {
		t.A[i] /= float32(n)
		for ch := 0; ch < 3; ch++ {
			k := i*3 + ch
			if wsum[i] > 0 {
				t.F[k] /= wsum[i]
			}
			if t.F[k] < 0 {
				t.F[k] = 0
			}
			if t.F[k] > 255 {
				t.F[k] = 255
			}
		}
	}
	t.prep()
}

func single(s *Sample) *Template {
	t := &Template{A: make([]float32, N*N), F: make([]float32, N*N*3)}
	var d [N * N]float32
	fg := make([]bool, N*N)
	for i := 0; i < N*N; i++ {
		k := i * 3
		dr, dg, db := s.C[k]-s.BG[0], s.C[k+1]-s.BG[1], s.C[k+2]-s.BG[2]
		d[i] = float32(math.Sqrt(float64(dr*dr + dg*dg + db*db)))
		fg[i] = d[i] > 28
	}
	outside := make([]bool, N*N)
	var stack []int
	push := func(i int) {
		if !fg[i] && !outside[i] {
			outside[i] = true
			stack = append(stack, i)
		}
	}
	for i := 0; i < N; i++ {
		push(i)
		push((N-1)*N + i)
		push(i * N)
		push(i*N + N - 1)
	}
	for len(stack) > 0 {
		i := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		x, y := i%N, i/N
		if x > 0 {
			push(i - 1)
		}
		if x < N-1 {
			push(i + 1)
		}
		if y > 0 {
			push(i - N)
		}
		if y < N-1 {
			push(i + N)
		}
	}
	for i := 0; i < N*N; i++ {
		k := i * 3
		var alpha float32
		switch {
		case fg[i] || !outside[i]:
			alpha = 1
		default:
			alpha = (d[i] - 6) / 22
			if alpha < 0 {
				alpha = 0
			}
			if alpha > 1 {
				alpha = 1
			}
		}
		t.A[i] = alpha
		for ch := 0; ch < 3; ch++ {
			v := s.C[k+ch]
			if alpha > 0.02 && alpha < 1 {
				v = (s.C[k+ch] - (1-alpha)*s.BG[ch]) / alpha
			}
			if v < 0 {
				v = 0
			}
			if v > 255 {
				v = 255
			}
			t.F[k+ch] = v
		}
	}
	t.prep()
	return t
}

func (ps *PieceSet) Learn(p chess.Piece, s *Sample, parity int) bool {
	raw := ps.Pending[int(p)]
	if raw == nil || raw.Parity == parity {
		return false
	}
	t := &Template{A: make([]float32, N*N), F: make([]float32, N*N*3)}
	var wsum [N * N]float32
	tri(raw.C, raw.BG, s.C[:], s.BG, t, &wsum)
	finishTemplate(t, &wsum, 1)
	ps.T[p] = t
	delete(ps.Pending, int(p))
	return true
}

func (ps *PieceSet) Ready() bool {
	for p := 1; p <= 12; p++ {
		if ps.T[p] == nil || len(ps.T[p].A) != N*N || len(ps.T[p].F) != N*N*3 {
			return false
		}
	}
	return true
}

type CompactSet struct {
	Name    string             `json:"name"`
	A       [13][]byte         `json:"a"`
	F       [13][]byte         `json:"f"`
	PendC   map[int][]byte     `json:"pc,omitempty"`
	PendBG  map[int][3]float32 `json:"pb,omitempty"`
	PendPar map[int]int        `json:"pp,omitempty"`
	Builtin bool               `json:"builtin,omitempty"`
}

func q8(v float32) byte {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return byte(v + 0.5)
}

func (ps *PieceSet) Compact() CompactSet {
	cs := CompactSet{Name: ps.Name}
	for p := 1; p <= 12; p++ {
		t := ps.T[p]
		if t == nil {
			continue
		}
		a := make([]byte, len(t.A))
		for i, v := range t.A {
			a[i] = q8(v * 255)
		}
		f := make([]byte, len(t.F))
		for i, v := range t.F {
			f[i] = q8(v)
		}
		cs.A[p], cs.F[p] = a, f
	}
	if len(ps.Pending) > 0 {
		cs.PendC, cs.PendBG, cs.PendPar = map[int][]byte{}, map[int][3]float32{}, map[int]int{}
		for k, r := range ps.Pending {
			c := make([]byte, len(r.C))
			for i, v := range r.C {
				c[i] = q8(v)
			}
			cs.PendC[k], cs.PendBG[k], cs.PendPar[k] = c, r.BG, r.Parity
		}
	}
	return cs
}

func (cs CompactSet) Expand() *PieceSet {
	ps := &PieceSet{Name: cs.Name, Pending: map[int]*rawSample{}}
	for p := 1; p <= 12; p++ {
		if len(cs.A[p]) != N*N || len(cs.F[p]) != N*N*3 {
			continue
		}
		t := &Template{A: make([]float32, N*N), F: make([]float32, N*N*3)}
		for i, v := range cs.A[p] {
			t.A[i] = float32(v) / 255
		}
		for i, v := range cs.F[p] {
			t.F[i] = float32(v)
		}
		t.prep()
		ps.T[p] = t
	}
	for k, c := range cs.PendC {
		if len(c) != N*N*3 {
			continue
		}
		r := &rawSample{C: make([]float32, len(c)), BG: cs.PendBG[k], Parity: cs.PendPar[k]}
		for i, v := range c {
			r.C[i] = float32(v)
		}
		ps.Pending[k] = r
	}
	return ps
}

func (ps *PieceSet) PendingPieces() []chess.Piece {
	var out []chess.Piece
	for k := range ps.Pending {
		out = append(out, chess.Piece(k))
	}
	return out
}

func (ps *PieceSet) PendingParity(p chess.Piece) int {
	if r := ps.Pending[int(p)]; r != nil {
		return r.Parity
	}
	return -1
}
