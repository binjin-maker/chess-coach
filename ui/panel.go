package ui

import (
	"fmt"
	"image"
	"image/color"
	"math"

	"kibitz/chess"
	"kibitz/coach"
	"kibitz/engine"
)

const (
	W = 360.0
	H = 680.0
)

var (
	cBG      = rgb(0x15161A)
	cBorder  = rgb(0x2A2D34)
	cCard    = rgb(0x1D1F24)
	cCardBd  = rgb(0x262930)
	cText    = rgb(0xECEDEF)
	cText2   = rgb(0xA3A8B3)
	cText3   = rgb(0x6C717C)
	cSep     = rgb(0x22252A)
	cHover   = rgb(0x262930)
	cPress   = rgb(0x30343C)
	cBtn     = rgb(0x21242A)
	cAccent  = rgb(0x5AA9FF)
	cInsight = rgb(0x1B283A)
	cInsTxt  = rgb(0x9CC7FF)
	cWhiteSq = rgb(0xF2F2F2)
	cBlackSq = rgb(0x3A3D44)
	cGreen   = rgb(0x6FBF4A)
	cAmber   = rgb(0xF0B840)
	cRed     = rgb(0xE8605A)
	cBook    = rgb(0xC9A27A)
)

const (
	UpdIdle = iota
	UpdChecking
	UpdUpToDate
	UpdDownloading
	UpdReady
	UpdFailed
	UpdOffline
)

type Hit struct {
	X, Y, W, H float64
	ID         string
}

type AppSettings struct {
	Strength int  `json:"strength"`
	Threads  int  `json:"threads"`
	ShowEval bool `json:"showEval"`
	Hints    bool `json:"hints"`
	GradeOpp bool `json:"gradeOpp"`
	OnTop    bool `json:"onTop"`
	Coach    bool `json:"coach"`
	AutoShow bool `json:"autoShow"`
}

type State struct {
	V          coach.View
	Status     string
	StatusKind int
	Detail     string
	Paused     bool
	Page       int
	Hover      string
	Pressed    string
	Scroll     float64
	AutoScroll bool
	EvalFrac   float64
	Set        AppSettings
	EngineName string
	Toast      string
	SetsCount  int
	Version    string
	UpdState   int
	UpdVer     string
	UpdPct     int
	RevealFEN  string
	HideFEN    string
	ArrowOn    bool
	Cat        CatSays
	CatTyping  bool
	CatShown   int
	Pose       CatPose
	Review     *coach.Review
	ReviewPos  []chess.Position
	ReviewPly  int
	ReviewTab  int
	ReviewLive bool
	ReviewFrom int
	Games      []coach.Review
	LiveID     int64
}

func HintState(st *State) (ok, revealed bool) {
	v := st.V
	if v.Insight == "" || v.BestSAN == "" || v.FEN == "" {
		return false, false
	}
	if st.RevealFEN == v.FEN {
		return true, true
	}
	if st.Set.AutoShow && st.HideFEN != v.FEN {
		return true, true
	}
	return true, false
}

func CatContext(st *State) CatCtx {
	ok, rev := HintState(st)
	return CatCtx{HintOK: ok, Revealed: rev, Auto: rev && st.RevealFEN != st.V.FEN, Arrow: st.ArrowOn, GradeOpp: st.Set.GradeOpp}
}

func revealText(st *State) string {
	v := st.V
	if st.ArrowOn {
		if v.BestMate > 0 {
			return fmt.Sprintf("Follow the arrow — mate in %d", v.BestMate)
		}
		return "Follow the arrow on your board"
	}
	t := MoveWords(v)
	if v.BestMate > 0 {
		t += fmt.Sprintf(" · mate in %d", v.BestMate)
	}
	return t
}

type renderer struct {
	c    *Canvas
	st   *State
	hits []Hit
}

func (r *renderer) hit(x, y, w, h float64, id string) {
	r.hits = append(r.hits, Hit{x, y, w, h, id})
}

func (r *renderer) hoverBG(x, y, w, h, rad float64, id string, base color.RGBA) {
	col := base
	if r.st.Hover == id {
		col = cHover
		if base != (color.RGBA{}) {
			col = mix(base, rgb(0xFFFFFF), 0.06)
		}
	}
	if r.st.Pressed == id {
		col = cPress
	}
	if col != (color.RGBA{}) {
		r.c.RoundRect(x, y, w, h, rad, col)
	}
}

func Render(st *State, scale float64) (*image.RGBA, []Hit) {
	r := &renderer{c: NewCanvas(W, H, scale), st: st}
	c := r.c
	c.Fill(cBG)
	r.header()
	footTop := H - 82.0
	switch {
	case st.Page == PageSettings:
		r.settings(footTop)
	case st.Page == PageReview:
		r.reviewPage(footTop)
	case st.Page == PageGames:
		r.gamesPage(footTop)
	case !st.V.Active:
		r.empty(footTop)
	default:
		r.main(footTop)
	}
	r.footer(footTop)
	if st.Toast != "" {
		tw := c.Measure(st.Toast, FMedium, 12.5) + 32
		if tw > W-40 {
			tw = W - 40
		}
		x := (W - tw) / 2
		ty := footTop - 46
		c.RoundRect(x-1, ty-1, tw+2, 34, 17, rgb(0x3B4F6E))
		c.RoundRect(x, ty, tw, 32, 16, rgb(0x24344B))
		c.Text(W/2, ty+9.5, c.Ellipsize(st.Toast, FMedium, 12.5, tw-24), FMedium, 12.5, rgb(0xDCEBFF), AlignCenter)
	}
	c.RoundRectOutline(0, 0, W, H, 10, 1, cBorder)
	return c.Img, r.hits
}

func (r *renderer) header() {
	c, st := r.c, r.st
	c.Logo(14, 12, 22)
	tw := c.Text(44, 15, "Kibitz", FSemi, 15, cText, AlignLeft)
	if st.UpdState == UpdReady {
		label := "Update"
		pw := c.Measure(label, FSemi, 11.5) + 22
		px := 44 + tw + 10
		r.hoverBG(px, 12, pw, 22, 11, "update", rgb(0x2E5A9E))
		c.Text(px+pw/2, 17, label, FSemi, 11.5, rgb(0xEAF3FF), AlignCenter)
		r.hit(px, 12, pw, 22, "update")
	}
	type btn struct {
		id string
		fn func(cx, cy float64, col color.RGBA)
	}
	ic := cText2
	btns := []btn{
		{"close", func(cx, cy float64, col color.RGBA) { c.IconClose(cx, cy, 18, col) }},
		{"min", func(cx, cy float64, col color.RGBA) { c.IconMin(cx, cy, 16, col) }},
		{"gear", func(cx, cy float64, col color.RGBA) {
			bg := cBG
			if st.Hover == "gear" {
				bg = cHover
			}
			if st.Pressed == "gear" {
				bg = cPress
			}
			if st.Page == 1 {
				col = cAccent
			}
			c.IconGear(cx, cy, 16, col, bg)
		}},
		{"games", func(cx, cy float64, col color.RGBA) {
			if st.Page == PageGames || st.Page == PageReview {
				col = cAccent
			}
			c.IconHistory(cx, cy, 17, col)
		}},
		{"pause", func(cx, cy float64, col color.RGBA) {
			if st.Paused {
				col = cAmber
			}
			c.IconPause(cx, cy, 13, col, st.Paused)
		}},
		{"pin", func(cx, cy float64, col color.RGBA) {
			if st.Set.OnTop {
				col = cAccent
			}
			c.IconPin(cx, cy, 15, col, st.Set.OnTop)
		}},
	}
	for i, b := range btns {
		cx := W - 24 - float64(i)*29
		cy := 23.0
		bx, by := cx-14, cy-14
		if b.id == "close" && st.Hover == "close" {
			c.RoundRect(bx, by, 28, 28, 7, rgb(0xC4413C))
			b.fn(cx, cy, cText)
		} else {
			r.hoverBG(bx, by, 28, 28, 7, b.id, color.RGBA{})
			b.fn(cx, cy, ic)
		}
		r.hit(bx, by, 28, 28, b.id)
	}
	c.Rect(0, 46, W, 1, cSep)
}

func resultText(v coach.View) string {
	switch v.Terminal {
	case coach.TermMate:
		if v.Turn == chess.White {
			return "0-1"
		}
		return "1-0"
	case coach.TermDraw:
		return "½-½"
	}
	return ""
}

func evalText(s engine.Score) string {
	if s.Mate != 0 {
		if s.Mate > 0 {
			return fmt.Sprintf("M%d", s.Mate)
		}
		return fmt.Sprintf("-M%d", -s.Mate)
	}
	v := float64(s.CP) / 100
	if math.Abs(v) < 0.005 {
		return "0.00"
	}
	return fmt.Sprintf("%+.2f", v)
}

func describe(v coach.View) string {
	if v.Terminal == coach.TermMate {
		if v.Turn == v.User {
			return "Checkmate — you lost this one"
		}
		return "Checkmate — you won!"
	}
	if v.Terminal == coach.TermDraw {
		return "Stalemate — it's a draw"
	}
	s := v.EvalWhite
	if v.User == chess.Black {
		s = s.Neg()
	}
	if s.Mate != 0 {
		if s.Mate > 0 {
			return fmt.Sprintf("You have mate in %d", s.Mate)
		}
		return fmt.Sprintf("Opponent has mate in %d", -s.Mate)
	}
	cp := s.CP
	a := cp
	if a < 0 {
		a = -a
	}
	who, other := "You're", "Opponent is"
	if cp < 0 {
		who = other
	}
	switch {
	case a < 35:
		return "Equal position"
	case a < 100:
		return who + " slightly better"
	case a < 250:
		return who + " better"
	case a < 700:
		return who + " winning"
	}
	return who + " completely winning"
}

func EvalFraction(v coach.View) float64 {
	if !v.EvalOK {
		return 0.5
	}
	return coach.WinPct(v.EvalWhite) / 100
}

func (r *renderer) evalBar(x, y, w, h float64) {
	c, st := r.c, r.st
	v := st.V
	frac := st.EvalFrac
	if frac < 0.02 {
		frac = 0.02
	}
	if frac > 0.98 {
		frac = 0.98
	}
	c.RoundRect(x, y, w, h, 7, cBlackSq)
	whiteH := frac * h
	userWhite := v.User == chess.White
	if userWhite {
		c.RoundRect(x, y+h-whiteH, w, whiteH, 7, cWhiteSq)
		if whiteH > 14 {
			c.Rect(x, y+h-whiteH, w, 7, cWhiteSq)
		}
	} else {
		c.RoundRect(x, y, w, whiteH, 7, cWhiteSq)
		if whiteH > 14 {
			c.Rect(x, y+whiteH-7, w, 7, cWhiteSq)
		}
	}
	c.Rect(x, y+h/2-0.5, w, 1, rgba(0x888888, 90))
	if !v.EvalOK {
		return
	}
	var label string
	if rt := resultText(v); rt != "" {
		label = rt
	} else if v.EvalWhite.Mate == 0 {
		label = fmt.Sprintf("%.1f", math.Abs(float64(v.EvalWhite.CP)/100))
	} else {
		label = fmt.Sprintf("M%d", int(math.Abs(float64(v.EvalWhite.Mate))))
	}
	whiteLeads := frac >= 0.5
	fs := 9.5
	if c.Measure(label, FSemi, fs) > w-4 {
		fs = 8
	}
	var ly float64
	col := cBlackSq
	if whiteLeads {
		if userWhite {
			ly = y + h - 16
		} else {
			ly = y + 6
		}
	} else {
		col = cWhiteSq
		if userWhite {
			ly = y + 6
		} else {
			ly = y + h - 16
		}
	}
	c.Text(x+w/2, ly, label, FSemi, fs, col, AlignCenter)
}

func (r *renderer) main(footTop float64) {
	c, st := r.c, r.st
	v := st.V
	x0 := 48.0
	if st.Set.ShowEval {
		r.evalBar(14, 60, 22, footTop-72)
	} else {
		x0 = 16
	}
	cw := W - x0 - 14
	y := 58.0
	if st.Set.ShowEval && v.EvalOK {
		et := evalText(v.EvalWhite)
		if rt := resultText(v); rt != "" {
			et = rt
		}
		wv := c.Text(x0, y, et, FBold, 28, cText, AlignLeft)
		c.Text(x0+wv+10, y+8, c.Ellipsize(describe(v), FMedium, 13, cw-wv-10), FMedium, 13, cText2, AlignLeft)
	} else if v.EvalOK {
		c.Text(x0, y+4, describe(v), FSemi, 17, cText, AlignLeft)
	} else {
		c.Text(x0, y+4, "Analyzing position…", FSemi, 17, cText2, AlignLeft)
	}
	turnTxt, turnCol := "Your turn", cGreen
	if v.Turn != v.User {
		turnTxt, turnCol = "Opponent's turn", cText3
	}
	if v.Terminal != coach.TermNone {
		turnTxt, turnCol = "Game over", cText3
	}
	c.Circle(x0+4, y+41, 3.5, turnCol)
	tw := c.Text(x0+12, y+35, turnTxt, FMedium, 11.5, cText2, AlignLeft)
	info := ""
	switch {
	case st.V.EngineErr != "" && !st.V.EngineOK:
		info = "Engine error: " + st.V.EngineErr
	case v.Depth > 0:
		info = fmt.Sprintf("depth %d", v.Depth)
		if v.NPS > 0 {
			info += fmt.Sprintf(" · %.1fM n/s", float64(v.NPS)/1e6)
		}
	case v.Terminal == coach.TermNone:
		info = "thinking…"
	}
	if info != "" {
		c.Text(x0+12+tw+8, y+35, c.Ellipsize("· "+info, FRegular, 11.5, cw-tw-24), FRegular, 11.5, cText3, AlignLeft)
	}
	if st.Set.Coach {
		y = 112
		r.catStrip(x0, y, cw, 112)
		y += 118
		r.moveCard(x0, y, cw, 46, v.LastUser, true, true)
		y += 52
		r.moveCard(x0, y, cw, 46, v.LastOpp, false, true)
		y += 52
		if v.Opening != "" {
			c.BookIcon(x0+9, y+9, 13, cBook, cBG)
			c.Text(x0+22, y+3, c.Ellipsize(v.Opening, FMedium, 12, cw-24), FMedium, 12, cBook, AlignLeft)
		}
		y += 24
		half := (cw - 8) / 2
		r.accCard(x0, y, half, 56, "YOU", v.AccUser, v.NUser, v.CountUser, v.EloUser)
		r.accCard(x0+half+8, y, half, 56, "OPPONENT", v.AccOpp, v.NOpp, v.CountOpp, v.EloOpp)
		r.hit(x0, y, cw, 56, "review")
		y += 64
		r.moveList(x0, y, cw, footTop-y-10)
		return
	}
	y = 116
	r.moveCard(x0, y, cw, 96, v.LastUser, true, false)
	y += 104
	r.moveCard(x0, y, cw, 70, v.LastOpp, false, false)
	y += 78
	ins := v.Insight
	insCol, insBg := cInsTxt, cInsight
	clickable, revealed := HintState(st)
	if ins == "" {
		insCol, insBg = cText3, cCard
		switch {
		case v.Terminal != coach.TermNone:
			ins = "Game over — tap for your game review"
		case v.Turn != v.User:
			ins = "Waiting for your opponent…"
		case !st.Set.Hints:
			ins = "Hints are off."
		case v.Depth == 0:
			ins = "Looking at the position…"
		default:
			ins = "No alarms here — trust your plan."
		}
	}
	if clickable {
		hb := insBg
		if st.Hover == "hint" {
			hb = mix(insBg, rgb(0xFFFFFF), 0.05)
		}
		if revealed {
			hb = rgb(0x33291A)
			if st.Hover == "hint" {
				hb = rgb(0x3B3020)
			}
		}
		insBg = hb
	}
	c.RoundRect(x0, y, cw, 38, 10, insBg)
	switch {
	case revealed:
		gold := rgb(0xFFD27A)
		c.IconBulb(x0+18, y+19, 16, gold)
		pw := c.Measure("Hide", FSemi, 11) + 16
		c.Text(x0+34, y+12, c.Ellipsize(revealText(st), FSemi, 12.5, cw-44-pw-6), FSemi, 12.5, rgb(0xFFE3A8), AlignLeft)
		c.RoundRect(x0+cw-pw-8, y+8, pw, 22, 11, rgb(0x4A3B22))
		c.Text(x0+cw-8-pw/2, y+13, "Hide", FSemi, 11, gold, AlignCenter)
		r.hit(x0, y, cw, 38, "hint")
	case clickable:
		c.IconBulb(x0+18, y+19, 16, insCol)
		pw := c.Measure("Show move", FSemi, 11) + 16
		c.Text(x0+34, y+12, c.Ellipsize(ins, FMedium, 12.5, cw-44-pw-6), FMedium, 12.5, insCol, AlignLeft)
		c.RoundRect(x0+cw-pw-8, y+8, pw, 22, 11, rgb(0x2B4566))
		c.Text(x0+cw-8-pw/2, y+13, "Show move", FSemi, 11, rgb(0xDCEBFF), AlignCenter)
		r.hit(x0, y, cw, 38, "hint")
	default:
		c.IconBulb(x0+18, y+19, 16, insCol)
		c.Text(x0+34, y+12, c.Ellipsize(ins, FMedium, 12.5, cw-44), FMedium, 12.5, insCol, AlignLeft)
		if v.Terminal != coach.TermNone {
			r.hit(x0, y, cw, 38, "review")
		}
	}
	y += 46
	if v.Opening != "" {
		c.BookIcon(x0+9, y+9, 13, cBook, cBG)
		c.Text(x0+22, y+3, c.Ellipsize(v.Opening, FMedium, 12, cw-24), FMedium, 12, cBook, AlignLeft)
	}
	y += 24
	half := (cw - 8) / 2
	r.accCard(x0, y, half, 58, "YOU", v.AccUser, v.NUser, v.CountUser, v.EloUser)
	r.accCard(x0+half+8, y, half, 58, "OPPONENT", v.AccOpp, v.NOpp, v.CountOpp, v.EloOpp)
	r.hit(x0, y, cw, 58, "review")
	y += 66
	r.moveList(x0, y, cw, footTop-y-10)
}

func (r *renderer) moveCard(x, y, w, h float64, mv *coach.MoveView, user, compact bool) {
	c, st := r.c, r.st
	c.RoundRect(x, y, w, h, 12, cCardBd)
	c.RoundRect(x+1, y+1, w-2, h-2, 11, cCard)
	big := user
	rad := 20.0
	if !big {
		rad = 15
	}
	if compact {
		rad -= 3
	}
	row := h < 50
	if row {
		rad = 12
	}
	bx, by := x+14+rad, y+h/2
	if big && !compact {
		by = y + 34
	}
	label := "YOUR MOVE"
	if !user {
		label = "OPPONENT"
	}
	tx := bx + rad + 12
	ly := y + 10
	if compact {
		ly = y + 8
	}
	if row {
		ly = y + 6
	}
	c.Text(tx, ly, label, FSemi, 9.5, cText3, AlignLeft)
	if mv == nil {
		c.Badge(bx, by, rad, coach.CNone)
		msg := "Your first move will be graded here."
		if !user {
			msg = "Their moves show up here."
		}
		if row {
			c.Text(tx, ly+13, c.Ellipsize(msg, FMedium, 12.5, w-(tx-x)-10), FMedium, 12.5, cText2, AlignLeft)
			return
		}
		c.Text(tx, ly+16, c.Ellipsize(msg, FMedium, 13, w-(tx-x)-10), FMedium, 13, cText2, AlignLeft)
		return
	}
	cls := mv.Class
	if mv.Pending {
		cls = coach.CNone
	}
	if !user && !st.Set.GradeOpp {
		cls = coach.CNone
	}
	c.Badge(bx, by, rad, cls)
	num := fmt.Sprintf("%d.", mv.Number)
	if mv.Color == chess.Black {
		num = fmt.Sprintf("%d...", mv.Number)
	}
	fs := 16.0
	if !big {
		fs = 14
	}
	if compact {
		fs -= 1
	}
	if row {
		fs = 13.5
	}
	ty := ly + 14
	if row {
		ty = ly + 12
	}
	nw := c.Text(tx, ty, num, FMedium, fs, cText3, AlignLeft)
	sw := c.Text(tx+nw+4, ty, mv.SAN, FSemi, fs, cText, AlignLeft)
	ctext := "Analyzing…"
	ccol := cText3
	if !mv.Pending {
		ctext = mv.Class.String()
		ccol = ClassColor[mv.Class]
	}
	if !user && !st.Set.GradeOpp {
		ctext, ccol = "", cText3
	}
	if ctext != "" {
		c.Text(tx+nw+4+sw+8, ty, "· "+ctext, FSemi, fs, ccol, AlignLeft)
	}
	if row {
		return
	}
	text := mv.Text
	if mv.Pending {
		text = "Stockfish is checking this move…"
	}
	if !user && !st.Set.GradeOpp {
		text = "Opponent grading is off."
	}
	maxLines := 2
	if !big || compact {
		maxLines = 1
	}
	fsz := 12.5
	if !big {
		fsz = 12
	}
	lines := c.Wrap(text, FRegular, fsz, w-(tx-x)-12, maxLines)
	for i, l := range lines {
		c.Text(tx, ty+fs+6+float64(i)*(fsz+4), l, FRegular, fsz, cText2, AlignLeft)
	}
}

func (r *renderer) catStrip(x, y, w, h float64) {
	c, st := r.c, r.st
	v := st.V
	cs := st.Cat
	if cs.Text == "" {
		cs = CatLine(v, CatContext(st))
	}
	_, revealed := HintState(st)
	cy := y + h/2
	c.CatPosed(x+34, cy, 34, cs.Expr, st.Pose)
	bx, bw := x+78, w-78
	border, fill := rgb(0x313846), rgb(0x20242C)
	if cs.Hint {
		border, fill = rgb(0x3D5277), rgb(0x1C2638)
		if revealed {
			border, fill = rgb(0x6B5530), rgb(0x2C2418)
		}
	}
	c.RoundRect(bx, y, bw, h, 12, border)
	c.Poly([][2]float64{{bx + 1, cy - 8}, {bx - 7, cy - 1}, {bx + 1, cy + 6}}, border)
	c.RoundRect(bx+1, y+1, bw-2, h-2, 11, fill)
	c.Poly([][2]float64{{bx + 2.5, cy - 6.5}, {bx - 4.5, cy - 1}, {bx + 2.5, cy + 4.5}}, fill)
	nw := c.Text(bx+12, y+9, "Gambit", FSemi, 11, rgb(0xF0A35E), AlignLeft)
	if st.CatTyping || v.Thinking {
		dots := "talking"
		if !st.CatTyping {
			dots = "thinking"
		}
		c.Text(bx+12+nw+6, y+9.5, dots, FRegular, 10, cText3, AlignLeft)
	}
	textW := bw - 22
	if cs.Hint && v.BestSAN != "" {
		label, pc, tc := "Show move", rgb(0x2B4566), rgb(0xDCEBFF)
		if revealed {
			label, pc, tc = "Hide", rgb(0x4A3B22), rgb(0xFFD27A)
		}
		pw := c.Measure(label, FSemi, 11) + 16
		px := bx + bw - pw - 8
		if st.Hover == "hint" {
			pc = mix(pc, rgb(0xFFFFFF), 0.12)
		}
		c.RoundRect(px, y+6, pw, 21, 10.5, pc)
		c.Text(px+pw/2, y+10.5, label, FSemi, 11, tc, AlignCenter)
		r.hit(bx, y, bw, h, "hint")
	}
	col := rgb(0xE6E8EC)
	if revealed {
		col = rgb(0xFFE3A8)
	}
	lines := c.Wrap(cs.Text, FMedium, 12, textW, 5)
	left := -1
	if st.CatTyping {
		left = st.CatShown
	}
	for i, l := range lines {
		if left == 0 {
			break
		}
		if left > 0 {
			rs := []rune(l)
			if len(rs) > left {
				l = string(rs[:left])
				left = 0
			} else {
				left -= len(rs) + 1
				if left < 0 {
					left = 0
				}
			}
		}
		c.Text(bx+11, y+29+float64(i)*16, l, FMedium, 12, col, AlignLeft)
	}
}

func (r *renderer) accCard(x, y, w, h float64, label string, acc float64, n int, counts [coach.ClassCount]int, elo int) {
	c := r.c
	c.RoundRect(x, y, w, h, 10, cCard)
	if elo > 0 {
		c.Text(x+w-10, y+h-22, fmt.Sprintf("~%d", elo), FSemi, 13, cText, AlignRight)
		c.Text(x+w-10, y+h-33, "EST. ELO", FSemi, 8, cText3, AlignRight)
	}
	c.Text(x+12, y+9, label, FSemi, 9.5, cText3, AlignLeft)
	val := "—"
	if n > 0 {
		val = fmt.Sprintf("%.1f", acc)
	}
	vw := c.Text(x+12, y+26, val, FBold, 20, cText, AlignLeft)
	if n > 0 {
		c.Text(x+12+vw+3, y+33, "%", FSemi, 11, cText3, AlignLeft)
	}
	xx := x + w - 10
	for _, cl := range []coach.Class{coach.CInaccuracy, coach.CMistake, coach.CBlunder} {
		cnt := counts[cl]
		if cl == coach.CMistake {
			cnt += counts[coach.CMiss]
		}
		s := fmt.Sprintf("%d", cnt)
		tw := c.Measure(s, FSemi, 11.5)
		col := cText3
		if cnt > 0 {
			col = cText
		}
		c.Text(xx, y+7, s, FSemi, 11, col, AlignRight)
		xx -= tw + 4
		c.Circle(xx-3, y+12.5, 3.5, ClassColor[cl])
		xx -= 12
	}
}

func (r *renderer) moveList(x, y, w, h float64) {
	c, st := r.c, r.st
	v := st.V
	c.Text(x, y, "MOVES", FSemi, 9.5, cText3, AlignLeft)
	if len(v.Moves) > 0 {
		lw := c.Measure("Game review", FSemi, 10.5)
		col := cInsTxt
		if st.Hover == "review" {
			col = rgb(0xCFE3FF)
		}
		c.Text(x+w-12, y-1.5, "Game review", FSemi, 10.5, col, AlignRight)
		c.Chevron(x+w-4, y+5, 7, false, col)
		r.hit(x+w-lw-18, y-6, lw+20, 20, "review")
	}
	y += 16
	h -= 16
	if h < 24 {
		return
	}
	type cell struct {
		mv  coach.MoveView
		idx int
	}
	type row struct {
		num  int
		w, b *cell
	}
	var rows []row
	for i, m := range v.Moves {
		ce := &cell{m, i + 1}
		if m.Color == chess.White || len(rows) == 0 || rows[len(rows)-1].b != nil {
			rows = append(rows, row{num: m.Number})
		}
		if m.Color == chess.White {
			rows[len(rows)-1].w = ce
		} else {
			rows[len(rows)-1].b = ce
		}
	}
	rowH := 23.0
	total := float64(len(rows)) * rowH
	if len(rows) == 0 {
		c.Text(x, y+4, "No moves yet.", FRegular, 12, cText3, AlignLeft)
		return
	}
	curRow := 0
	for i, rw := range rows {
		if (rw.w != nil && rw.w.idx == v.Cur) || (rw.b != nil && rw.b.idx == v.Cur) {
			curRow = i
		}
	}
	maxScroll := math.Max(0, total-h)
	if st.AutoScroll {
		target := float64(curRow+1)*rowH - h + rowH*0.5
		st.Scroll = math.Max(0, math.Min(maxScroll, target))
	}
	st.Scroll = math.Max(0, math.Min(maxScroll, st.Scroll))
	first := int(st.Scroll / rowH)
	off := st.Scroll - float64(first)*rowH
	colW := (w - 36) / 2
	sub := &Canvas{Img: image.NewRGBA(image.Rect(0, 0, int(math.Ceil(w*c.S)), int(math.Ceil((h+rowH)*c.S)))), S: c.S}
	for i := first; i < len(rows) && float64(i-first)*rowH-off < h; i++ {
		ry := float64(i-first) * rowH
		rw := rows[i]
		if i%2 == 1 {
			sub.Rect(0, ry, w, rowH, rgb(0x191B20))
		}
		sub.Text(4, ry+5.5, fmt.Sprintf("%d.", rw.num), FMedium, 11.5, cText3, AlignLeft)
		for k, ce := range []*cell{rw.w, rw.b} {
			if ce == nil {
				continue
			}
			cx := 36 + float64(k)*colW
			if ce.idx == v.Cur {
				sub.RoundRect(cx-2, ry+2, colW-4, rowH-4, 6, rgb(0x2C313B))
			}
			dot := ClassColor[ce.mv.Class]
			if ce.mv.Pending {
				dot = rgb(0x4A4E57)
			}
			if ce.mv.Color != v.User && !st.Set.GradeOpp {
				dot = rgb(0x4A4E57)
			}
			sub.Circle(cx+6, ry+rowH/2, 4, dot)
			col := cText
			if ce.idx > v.Cur {
				col = cText3
			}
			sub.Text(cx+15, ry+5, sub.Ellipsize(ce.mv.SAN, FMedium, 12.5, colW-22), FMedium, 12.5, col, AlignLeft)
		}
	}
	srcR := image.Rect(0, int(math.Round(off*c.S)), sub.Img.Bounds().Dx(), int(math.Round((off+h)*c.S)))
	c.Blit(sub.Img, x, y, srcR)
	r.hit(x, y, w, h, "list")
	if maxScroll > 0 {
		th := math.Max(20, h*h/total)
		ty := y + (h-th)*st.Scroll/maxScroll
		c.RoundRect(x+w-3, ty, 3, th, 1.5, rgb(0x3A3E47))
	}
}

func (r *renderer) empty(footTop float64) {
	c := r.c
	if r.st.Set.Coach {
		c.Cat(W/2, 126, 40, ExprSmug)
	} else {
		c.Logo(W/2-34, 92, 68)
	}
	c.Text(W/2, 182, "Open a chess game", FSemi, 19, cText, AlignCenter)
	lines := c.Wrap("I watch your screen, find the board and grade every move — without ever telling you what to play.", FRegular, 13, W-80, 3)
	for i, l := range lines {
		c.Text(W/2, 214+float64(i)*19, l, FRegular, 13, cText2, AlignCenter)
	}
	steps := []string{
		"Open any chessboard on screen",
		"New piece style? Show the start once",
		"Play — I grade every move",
	}
	y := 292.0
	for i, s := range steps {
		c.RoundRect(34, y, W-68, 44, 11, cCard)
		c.Circle(58, y+22, 12, rgb(0x263449))
		c.Text(58, y+16, fmt.Sprintf("%d", i+1), FBold, 12, cInsTxt, AlignCenter)
		c.Text(80, y+15, c.Ellipsize(s, FMedium, 12.5, W-130), FMedium, 12.5, cText, AlignLeft)
		y += 52
	}
	c.Text(W/2, y+16, "Ctrl+Shift+K shows or hides this window", FRegular, 11.5, cText3, AlignCenter)
}

func (r *renderer) footer(footTop float64) {
	c, st := r.c, r.st
	c.Rect(0, footTop, W, 1, cSep)
	dot := cText3
	switch st.StatusKind {
	case 1:
		dot = cGreen
	case 2:
		dot = cAmber
	case 3:
		dot = cRed
	}
	c.Circle(20, footTop+19, 4, dot)
	sw := c.Text(30, footTop+12, c.Ellipsize(st.Status, FMedium, 12, 200), FMedium, 12, rgb(0xCFD2D8), AlignLeft)
	if st.Detail != "" {
		c.Text(W-16, footTop+12.5, c.Ellipsize(st.Detail, FRegular, 11, W-60-sw), FRegular, 11, cText3, AlignRight)
	}
	type fb struct {
		id, label string
		icon      func(cx, cy float64, col color.RGBA)
	}
	btns := []fb{
		{"find", "Find", func(cx, cy float64, col color.RGBA) { c.IconRefresh(cx, cy, 14, col) }},
		{"select", "Select", func(cx, cy float64, col color.RGBA) { c.IconSelect(cx, cy, 14, col) }},
		{"flip", "Flip", func(cx, cy float64, col color.RGBA) { c.IconFlip(cx, cy, 14, col) }},
		{"learn", "Learn", func(cx, cy float64, col color.RGBA) { c.IconLearn(cx, cy, 14, col) }},
	}
	bw := (W - 28 - 3*8) / 4
	for i, b := range btns {
		bx := 14 + float64(i)*(bw+8)
		by := footTop + 38
		r.hoverBG(bx, by, bw, 32, 8, b.id, cBtn)
		lw := c.Measure(b.label, FMedium, 12)
		total := 14 + 6 + lw
		sx := bx + (bw-total)/2
		b.icon(sx+7, by+16, cText2)
		c.Text(sx+20, by+9.5, b.label, FMedium, 12, cText, AlignLeft)
		r.hit(bx, by, bw, 32, b.id)
	}
}

func (r *renderer) segmented(x, y, w float64, opts []string, sel int, prefix string) {
	c := r.c
	c.RoundRect(x, y, w, 32, 9, cCard)
	bw := (w - 6) / float64(len(opts))
	for i, o := range opts {
		bx := x + 3 + float64(i)*bw
		id := fmt.Sprintf("%s%d", prefix, i)
		if i == sel {
			c.RoundRect(bx, y+3, bw, 26, 7, rgb(0x2E3A4E))
			c.Text(bx+bw/2, y+9.5, o, FSemi, 12, cInsTxt, AlignCenter)
		} else {
			r.hoverBG(bx, y+3, bw, 26, 7, id, color.RGBA{})
			c.Text(bx+bw/2, y+9.5, o, FMedium, 12, cText2, AlignCenter)
		}
		r.hit(bx, y+3, bw, 26, id)
	}
}

func (r *renderer) toggle(x, y, w float64, label, caption string, on bool, id string) float64 {
	c := r.c
	h := 36.0
	if caption != "" {
		h = 48
	}
	r.hoverBG(x-8, y, w+16, h, 9, id, color.RGBA{})
	c.Text(x, y+7, label, FMedium, 13, cText, AlignLeft)
	if caption != "" {
		for i, l := range c.Wrap(caption, FRegular, 11.5, w-60, 1) {
			c.Text(x, y+26+float64(i)*14, l, FRegular, 11.5, cText3, AlignLeft)
		}
	}
	sx, sy := x+w-38, y+(h-22)/2
	track := rgb(0x3A3E47)
	if on {
		track = cAccent
	}
	c.RoundRect(sx, sy, 38, 22, 11, track)
	kx := sx + 11
	if on {
		kx = sx + 27
	}
	c.Circle(kx, sy+11, 8.5, rgb(0xFFFFFF))
	r.hit(x-8, y, w+16, h, id)
	return h
}

func (r *renderer) settings(footTop float64) {
	c, st := r.c, r.st
	x, w := 20.0, W-40
	y := 60.0
	c.Text(x, y, "Settings", FSemi, 17, cText, AlignLeft)
	r.hoverBG(W-84, y-4, 64, 28, 8, "done", cBtn)
	c.Text(W-52, y+2.5, "Done", FSemi, 12.5, cInsTxt, AlignCenter)
	r.hit(W-84, y-4, 64, 28, "done")
	y += 34
	c.Text(x, y, "ENGINE STRENGTH", FSemi, 9.5, cText3, AlignLeft)
	y += 15
	r.segmented(x, y, w, []string{"Fast", "Balanced", "Deep"}, st.Set.Strength, "str")
	y += 38
	c.Text(x, y, "CPU USAGE", FSemi, 9.5, cText3, AlignLeft)
	y += 15
	r.segmented(x, y, w, []string{"Light", "Normal", "Max"}, st.Set.Threads, "thr")
	y += 40
	y += r.toggle(x, y, w, "Gambit the cat coach", "A smug cat comments on every move.", st.Set.Coach, "tg_coach")
	y += r.toggle(x, y, w, "Evaluation bar & score", "", st.Set.ShowEval, "tg_eval")
	y += r.toggle(x, y, w, "Hints & critical moments", "Speaks up at checks, tactics and tough spots.", st.Set.Hints, "tg_hints")
	y += r.toggle(x, y, w, "Always show hints", "Draws the arrow as soon as a hint pops up.", st.Set.AutoShow, "tg_auto")
	y += r.toggle(x, y, w, "Grade opponent's moves", "", st.Set.GradeOpp, "tg_opp")
	y += r.toggle(x, y, w, "Always on top", "", st.Set.OnTop, "tg_top") + 6
	c.Rect(x, y, w, 1, cSep)
	y += 12
	label := fmt.Sprintf("%d piece styles learned", st.SetsCount)
	if st.SetsCount == 1 {
		label = "1 piece style learned"
	}
	c.Text(x, y+8, label, FMedium, 13, cText, AlignLeft)
	r.hoverBG(W-20-92, y, 92, 30, 8, "forget", cBtn)
	c.Text(W-20-46, y+8.5, "Reset styles", FMedium, 12, cText2, AlignCenter)
	r.hit(W-20-92, y, 92, 30, "forget")
	y += 38
	c.Rect(x, y, w, 1, cSep)
	y += 10
	ust := ""
	switch st.UpdState {
	case UpdChecking:
		ust = "Checking for updates…"
	case UpdUpToDate:
		ust = "Up to date"
	case UpdDownloading:
		ust = fmt.Sprintf("Downloading %s… %d%%", st.UpdVer, st.UpdPct)
	case UpdReady:
		ust = "Version " + st.UpdVer + " is ready"
	case UpdFailed:
		ust = "Update failed — try again later"
	case UpdOffline:
		ust = "Couldn't reach GitHub"
	}
	c.Text(x, y+1, "Kibitz "+st.Version, FMedium, 13, cText, AlignLeft)
	if ust != "" {
		c.Text(x, y+18, c.Ellipsize(ust, FRegular, 11.5, w-110), FRegular, 11.5, cText3, AlignLeft)
	}
	bid, blabel := "chk", "Check now"
	if st.UpdState == UpdReady {
		bid, blabel = "update", "Restart"
	}
	if st.UpdState != UpdChecking && st.UpdState != UpdDownloading {
		r.hoverBG(W-20-92, y, 92, 30, 8, bid, cBtn)
		c.Text(W-20-46, y+8.5, blabel, FMedium, 12, cText2, AlignCenter)
		r.hit(W-20-92, y, 92, 30, bid)
	}
	y += 40
	eng := st.EngineName
	if eng == "" {
		eng = "Stockfish"
	}
	c.Text(x, y, c.Ellipsize(eng+" (GPLv3) · Ctrl+Shift+K shows or hides Kibitz", FRegular, 11, w), FRegular, 11, cText3, AlignLeft)
	c.Text(x, y+15, "Review pieces: cburnett by Colin M.L. Burnett (GPLv2+)", FRegular, 11, cText3, AlignLeft)
}

func HitTest(hits []Hit, x, y float64) string {
	for i := len(hits) - 1; i >= 0; i-- {
		h := hits[i]
		if x >= h.X && x < h.X+h.W && y >= h.Y && y < h.Y+h.H {
			return h.ID
		}
	}
	return ""
}

func HeaderDrag(x, y float64, hits []Hit) bool {
	return y < 46 && HitTest(hits, x, y) == ""
}
