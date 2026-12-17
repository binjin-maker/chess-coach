package ui

import (
	"fmt"
	"image/color"
	"math"
	"time"

	"kibitz/chess"
	"kibitz/coach"
	"kibitz/engine"
)

const (
	PageMain = iota
	PageSettings
	PageReview
	PageGames
)

var reviewClasses = []coach.Class{coach.CBrilliant, coach.CGreat, coach.CBest, coach.CExcellent, coach.CGood, coach.CBook, coach.CInaccuracy, coach.CMistake, coach.CMiss, coach.CBlunder}

func When(t time.Time, now time.Time) string {
	if t.IsZero() {
		return ""
	}
	t, now = t.Local(), now.Local()
	y1, m1, d1 := t.Date()
	y2, m2, d2 := now.Date()
	switch {
	case y1 == y2 && m1 == m2 && d1 == d2:
		return "Today " + t.Format("15:04")
	case y1 == y2 && m1 == m2 && d1 == d2-1:
		return "Yesterday " + t.Format("15:04")
	}
	return t.Format("Jan 2 15:04")
}

func (c *Canvas) Chevron(cx, cy, s float64, left bool, col color.RGBA) {
	d := s / 2
	if left {
		c.Polyline([][2]float64{{cx + d/2, cy - d}, {cx - d/2, cy}, {cx + d/2, cy + d}}, 2, col)
	} else {
		c.Polyline([][2]float64{{cx - d/2, cy - d}, {cx + d/2, cy}, {cx - d/2, cy + d}}, 2, col)
	}
}

func (c *Canvas) IconHistory(cx, cy, s float64, col color.RGBA) {
	r := s * 0.42
	c.Polyline(arcPts(cx, cy, r, r, -math.Pi*0.75, math.Pi*1.1, 24), 1.6, col)
	ax, ay := cx+r*math.Cos(-math.Pi*0.75), cy+r*math.Sin(-math.Pi*0.75)
	c.Poly([][2]float64{{ax - 4, ay - 1}, {ax + 1.5, ay - 3.5}, {ax + 0.5, ay + 2.5}}, col)
	c.Line(cx, cy, cx, cy-r*0.6, 1.6, col)
	c.Line(cx, cy, cx+r*0.45, cy+r*0.3, 1.6, col)
}

func resultInfo(rv *coach.Review, live bool) (title string, kind int) {
	switch {
	case rv.Result == "":
		if live {
			return "Game in progress", 3
		}
		return "Game ended", 4
	case rv.Result == "½-½":
		return "Draw by " + rv.Ending, 2
	case (rv.Result == "1-0") == (rv.User == chess.White):
		return "You won by " + rv.Ending, 0
	}
	return "You lost by " + rv.Ending, 1
}

func (c *Canvas) resultChip(cx, cy, r float64, kind int) {
	switch kind {
	case 0:
		c.Circle(cx, cy, r, cGreen)
		c.Check(cx, cy, r*0.9, r*0.2, rgb(0xFFFFFF))
	case 1:
		c.Circle(cx, cy, r, cRed)
		c.Cross(cx, cy, r*0.75, r*0.2, rgb(0xFFFFFF))
	case 2:
		c.Circle(cx, cy, r, rgb(0x8A8F99))
		c.Text(cx, cy-r*0.5, "½", FBold, r*1.0, rgb(0xFFFFFF), AlignCenter)
	case 3:
		c.Circle(cx, cy, r, rgb(0x3A6FB5))
		for i := -1; i <= 1; i++ {
			c.Circle(cx+float64(i)*r*0.42, cy, r*0.13, rgb(0xFFFFFF))
		}
	default:
		c.Circle(cx, cy, r, rgb(0x4A4F59))
		c.Rect(cx-r*0.4, cy-r*0.08, r*0.8, r*0.16, rgb(0xFFFFFF))
	}
}

func reviewEval(rv *coach.Review, ply int) (engine.Score, bool) {
	for k := ply; k >= 1; k-- {
		if m := rv.Moves[k-1]; m.EvalOK {
			return m.Eval, true
		}
	}
	return rv.StartEval, true
}

func moveText(rv *coach.Review, m coach.ReviewMove) string {
	if !m.Graded {
		return "Not graded yet."
	}
	if m.Color == rv.User {
		return m.Text
	}
	if t := coach.TheyText(m.Text); t != "" {
		return t
	}
	g := coach.Grade{Class: m.Class}
	return coach.OpponentText(&g)
}

func (r *renderer) pageTop(x, y float64, title, back, right string) {
	c := r.c
	r.hoverBG(x-6, y-7, 30, 30, 8, back, cBtn)
	c.Chevron(x+9, y+8, 12, true, cText2)
	r.hit(x-6, y-7, 30, 30, back)
	c.Text(x+32, y-1, title, FSemi, 17, cText, AlignLeft)
	if right != "" {
		c.Text(W-20, y+2, right, FMedium, 11.5, cText3, AlignRight)
	}
}

func (r *renderer) reviewPage(footTop float64) {
	c, st := r.c, r.st
	rv := st.Review
	x, w := 20.0, W-40
	y := 64.0
	when := ""
	if rv != nil {
		when = When(rv.Started, time.Now())
	}
	r.pageTop(x, y, "Game review", "rv_back", when)
	y += 30
	r.segmented(x, y, w, []string{"Summary", "Moves"}, st.ReviewTab, "rvt")
	y += 42
	if rv == nil || len(rv.Moves) == 0 {
		c.Text(W/2, y+40, "No moves to review yet.", FMedium, 13, cText2, AlignCenter)
		return
	}
	if st.ReviewTab == 0 {
		r.reviewSummary(x, y, w, rv)
	} else {
		r.reviewMoves(x, y, w, rv, footTop)
	}
}

func (r *renderer) reviewSummary(x, y, w float64, rv *coach.Review) {
	c, st := r.c, r.st
	title, kind := resultInfo(rv, st.ReviewLive)
	c.RoundRect(x, y, w, 52, 12, cCard)
	c.resultChip(x+26, y+26, 15, kind)
	c.Text(x+50, y+10, title, FSemi, 14, cText, AlignLeft)
	op := rv.Opening
	if op == "" {
		op = fmt.Sprintf("%d moves", (len(rv.Moves)+1)/2)
	}
	c.Text(x+50, y+29, c.Ellipsize(op, FMedium, 11.5, w-60), FMedium, 11.5, cBook, AlignLeft)
	y += 60
	half := (w - 8) / 2
	sides := []struct {
		label  string
		col    chess.Color
		acc    float64
		n, elo int
		x      float64
	}{
		{"YOU", rv.User, rv.AccUser, rv.NUser, rv.EloUser, x},
		{"OPPONENT", rv.User.Other(), rv.AccOpp, rv.NOpp, rv.EloOpp, x + half + 8},
	}
	for _, s := range sides {
		c.RoundRect(s.x, y, half, 70, 12, cCard)
		side := "WHITE"
		dot := cWhiteSq
		if s.col == chess.Black {
			side, dot = "BLACK", cBlackSq
		}
		c.Circle(s.x+16, y+15, 4.5, dot)
		c.Text(s.x+26, y+9, s.label+" · "+side, FSemi, 9.5, cText3, AlignLeft)
		val := "—"
		if s.n > 0 {
			val = fmt.Sprintf("%.1f", s.acc)
		}
		vw := c.Text(s.x+12, y+25, val, FBold, 21, cText, AlignLeft)
		if s.n > 0 {
			c.Text(s.x+12+vw+3, y+33, "%", FSemi, 11, cText3, AlignLeft)
		}
		elo := "Elo —"
		if s.elo > 0 {
			elo = fmt.Sprintf("~%d est. Elo", s.elo)
		}
		c.Text(s.x+12, y+52, elo, FMedium, 11, cText2, AlignLeft)
	}
	y += 78
	c.Text(x, y, "ADVANTAGE", FSemi, 9.5, cText3, AlignLeft)
	c.Text(x+w, y, "click to jump", FRegular, 9.5, cText3, AlignRight)
	y += 15
	r.evalGraph(x, y, w, 64, rv, -1)
	y += 72
	c.Text(x+w-92, y, "YOU", FSemi, 9.5, cText3, AlignCenter)
	c.Text(x+w-30, y, "OPP", FSemi, 9.5, cText3, AlignCenter)
	y += 15
	for i, cl := range reviewClasses {
		ry := y + float64(i)*20
		if i%2 == 0 {
			c.RoundRect(x, ry, w, 20, 5, rgb(0x1A1C21))
		}
		c.Badge(x+12, ry+10, 7, cl)
		c.Text(x+26, ry+3.5, cl.String(), FMedium, 12, ClassColor[cl], AlignLeft)
		for j, n := range []int{rv.CountUser[cl], rv.CountOpp[cl]} {
			col := cText3
			if n > 0 {
				col = cText
			}
			cx := x + w - 92
			if j == 1 {
				cx = x + w - 30
			}
			c.Text(cx, ry+3.5, fmt.Sprintf("%d", n), FSemi, 12, col, AlignCenter)
		}
	}
}

func (r *renderer) evalGraph(x, y, w, h float64, rv *coach.Review, sel int) {
	c := r.c
	c.RoundRect(x, y, w, h, 9, rgb(0x2B2E35))
	ix, iy, iw, ih := x+5, y+5, w-10, h-10
	n := len(rv.Moves)
	if n == 0 {
		return
	}
	px := func(k int) float64 { return ix + iw*float64(k)/float64(n) }
	py := func(s engine.Score) float64 { return iy + ih - ih*coach.WinPct(s)/100 }
	area := [][2]float64{{px(0), iy + ih}}
	pts := make([][2]float64, n+1)
	for k := 0; k <= n; k++ {
		s, _ := reviewEval(rv, k)
		pts[k] = [2]float64{px(k), py(s)}
		area = append(area, pts[k])
	}
	area = append(area, [2]float64{px(n), iy + ih})
	c.Poly(area, rgb(0xE4E4E2))
	c.Rect(ix, iy+ih/2, iw, 1, rgba(0x8A8F99, 120))
	if sel >= 0 && sel <= n {
		c.Rect(px(sel)-1, iy, 2, ih, cAccent)
	}
	for k := 1; k <= n; k++ {
		m := rv.Moves[k-1]
		if !m.Graded {
			continue
		}
		switch m.Class {
		case coach.CBrilliant, coach.CGreat, coach.CMistake, coach.CMiss, coach.CBlunder:
			c.Circle(pts[k][0], pts[k][1], 3.4, rgb(0x15161A))
			c.Circle(pts[k][0], pts[k][1], 2.6, ClassColor[m.Class])
		}
	}
	for k := 0; k <= n; k++ {
		x0 := px(k) - iw/float64(n)/2
		r.hit(x0, y, iw/float64(n), h, fmt.Sprintf("rvp%d", k))
	}
}

func uciSquares(u string) (int, int) {
	if len(u) < 4 {
		return -1, -1
	}
	return chess.ParseSq(u[0:2]), chess.ParseSq(u[2:4])
}

func (r *renderer) reviewMoves(x, y, w float64, rv *coach.Review, footTop float64) {
	c, st := r.c, r.st
	n := len(rv.Moves)
	ply := st.ReviewPly
	if ply < 0 {
		ply = 0
	}
	if ply > n {
		ply = n
	}
	wb := rv.User == chess.White
	cell := 35.0
	bx := (W-8*cell-14)/2 + 14
	sc, _ := reviewEval(rv, ply)
	frac := coach.WinPct(sc) / 100
	if !wb {
		frac = 1 - frac
	}
	barX := bx - 14
	c.RoundRect(barX, y, 8, 8*cell, 4, rgb(0x3A3D44))
	hh := 8 * cell * frac
	bottomCol := cWhiteSq
	if !wb {
		bottomCol = rgb(0x111214)
	}
	c.RoundRect(barX, y+8*cell-hh, 8, hh, 4, bottomCol)
	mk := BoardMarks{From: -1, To: -1}
	var m coach.ReviewMove
	if ply > 0 {
		m = rv.Moves[ply-1]
		mk.From, mk.To = uciSquares(m.UCI)
		if m.Graded {
			mk.Badge, mk.BadgeOn = m.Class, true
			switch m.Class {
			case coach.CBest, coach.CBook, coach.CForced, coach.CBrilliant, coach.CGreat:
			default:
				if bf, bt := uciSquares(m.BestUCI); bf >= 0 && m.BestUCI != m.UCI {
					mk.Arrows = [][2]int{{bf, bt}}
				}
			}
		}
	}
	if ply < len(st.ReviewPos) {
		pos := st.ReviewPos[ply]
		c.MiniBoard(bx, y, cell, &pos, wb, mk)
	}
	y += 8*cell + 8
	c.RoundRect(x, y, w, 80, 12, cCard)
	if ply == 0 {
		c.Text(x+14, y+12, "Starting position", FSemi, 14, cText, AlignLeft)
		c.Text(x+14, y+34, "Use the arrows below or ← → to step through.", FRegular, 12, cText2, AlignLeft)
	} else {
		cls := m.Class
		if !m.Graded {
			cls = coach.CNone
		}
		c.Badge(x+28, y+26, 14, cls)
		num := fmt.Sprintf("%d.", m.Num)
		if m.Color == chess.Black {
			num = fmt.Sprintf("%d...", m.Num)
		}
		tx := x + 52
		nw := c.Text(tx, y+11, num, FMedium, 14, cText3, AlignLeft)
		sw := c.Text(tx+nw+4, y+11, m.SAN, FSemi, 14, cText, AlignLeft)
		if m.Graded {
			c.Text(tx+nw+4+sw+8, y+11, "· "+m.Class.String(), FSemi, 14, ClassColor[m.Class], AlignLeft)
		}
		who := "You"
		if m.Color != rv.User {
			who = "Opponent"
		}
		c.Text(x+w-12, y+12, who+" · "+evalText(sc), FMedium, 11, cText3, AlignRight)
		lines := c.Wrap(moveText(rv, m), FRegular, 12, w-64, 1)
		for i, l := range lines {
			c.Text(tx, y+33+float64(i)*16, l, FRegular, 12, cText2, AlignLeft)
		}
		if len(mk.Arrows) > 0 && m.BestSAN != "" {
			bw := c.Text(tx, y+54, "Best was ", FMedium, 12, cText3, AlignLeft)
			c.Text(tx+bw, y+54, m.BestSAN+" (green arrow)", FSemi, 12, BestArrow, AlignLeft)
		}
	}
	y += 88
	btns := []struct{ id, label string }{{"rv_first", "first"}, {"rv_prev", "prev"}, {"rv_next", "next"}, {"rv_last", "last"}}
	bw := 46.0
	for i, b := range btns {
		bx := x + float64(i)*(bw+6)
		r.hoverBG(bx, y, bw, 34, 9, b.id, cBtn)
		cx, cy := bx+bw/2, y+17
		switch b.label {
		case "first":
			c.Rect(cx-6, cy-6, 2, 12, cText2)
			c.Chevron(cx+2, cy, 12, true, cText2)
		case "prev":
			c.Chevron(cx, cy, 12, true, cText2)
		case "next":
			c.Chevron(cx, cy, 12, false, cText2)
		case "last":
			c.Chevron(cx-2, cy, 12, false, cText2)
			c.Rect(cx+4, cy-6, 2, 12, cText2)
		}
		r.hit(bx, y, bw, 34, b.id)
	}
	mx := x + 4*(bw+6)
	mw := w - 4*(bw+6)
	r.hoverBG(mx, y, mw, 34, 9, "rv_mistake", cBtn)
	c.Text(mx+mw/2, y+10.5, "Next mistake", FSemi, 12, rgb(0xF0A35E), AlignCenter)
	r.hit(mx, y, mw, 34, "rv_mistake")
	y += 42
	c.Text(W/2, y, fmt.Sprintf("Move %d of %d", (ply+1)/2, (n+1)/2), FMedium, 11, cText3, AlignCenter)
}

func (r *renderer) gamesPage(footTop float64) {
	c, st := r.c, r.st
	x, w := 20.0, W-40
	y := 64.0
	r.pageTop(x, y, "Your last games", "gm_back", fmt.Sprintf("%d of %d saved", len(st.Games), 10))
	y += 34
	if len(st.Games) == 0 {
		c.Text(W/2, y+40, "No games yet.", FSemi, 14, cText, AlignCenter)
		c.Text(W/2, y+62, "Play a few moves and Kibitz saves the game here.", FRegular, 12, cText2, AlignCenter)
		return
	}
	now := time.Now()
	for i, g := range st.Games {
		if i >= 10 || y+46 > footTop-4 {
			break
		}
		id := fmt.Sprintf("gm%d", i)
		r.hoverBG(x, y, w, 46, 10, id, cCard)
		r.hit(x, y, w, 46, id)
		live := g.ID == st.LiveID && g.Result == ""
		_, kind := resultInfo(&g, live)
		c.resultChip(x+22, y+23, 12, kind)
		side := "White"
		if g.User == chess.Black {
			side = "Black"
		}
		t1 := fmt.Sprintf("You played %s · %d moves", side, (len(g.Moves)+1)/2)
		if live {
			t1 = fmt.Sprintf("Live game · %d moves", (len(g.Moves)+1)/2)
		}
		c.Text(x+44, y+7, t1, FSemi, 12.5, cText, AlignLeft)
		sub := When(g.Started, now)
		if g.Opening != "" {
			sub += " · " + g.Opening
		}
		c.Text(x+44, y+26, c.Ellipsize(sub, FRegular, 11, w-44-74), FRegular, 11, cText3, AlignLeft)
		acc := "—"
		if g.NUser > 0 {
			acc = fmt.Sprintf("%.1f%%", g.AccUser)
		}
		c.Text(x+w-12, y+7, acc, FSemi, 13, cText, AlignRight)
		if g.EloUser > 0 {
			c.Text(x+w-12, y+26, fmt.Sprintf("~%d", g.EloUser), FMedium, 11, cText2, AlignRight)
		}
		y += 50
	}
}
