package main

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"time"

	"kibitz/chess"
	"kibitz/coach"
	"kibitz/engine"
	"kibitz/ui"
)

func save(name string, st *ui.State, scale float64) {
	img, _ := ui.Render(st, scale)
	f, _ := os.Create(name)
	png.Encode(f, img)
	f.Close()
	fmt.Println("wrote", name)
}

func main() {
	out := os.Args[1]
	set := ui.AppSettings{Strength: 1, Threads: 1, ShowEval: true, Hints: true, GradeOpp: true, OnTop: true}
	cset := set
	cset.Coach = true

	st := &ui.State{Status: "Looking for a chessboard…", StatusKind: 0, Set: set, Version: "1.0"}
	save(out+"/empty.png", st, 1)
	st = &ui.State{Status: "Looking for a chessboard…", StatusKind: 0, Set: cset, Version: "1.0"}
	save(out+"/coach_empty.png", st, 1)

	moves := []coach.MoveView{}
	sans := []string{"e4", "e5", "Nf3", "d6", "Bc4", "Bg4", "Nc3", "g6", "Nxe5", "Bxd1", "Bxf7+", "Ke7"}
	cls := []coach.Class{coach.CBook, coach.CBook, coach.CBook, coach.CBook, coach.CBook, coach.CInaccuracy, coach.CGood, coach.CMistake, coach.CBrilliant, coach.CBlunder, coach.CBest, coach.CForced}
	for i, s := range sans {
		col := chess.White
		if i%2 == 1 {
			col = chess.Black
		}
		moves = append(moves, coach.MoveView{Ply: i + 1, Number: i/2 + 1, SAN: s, Color: col, Class: cls[i]})
	}
	lu := moves[10]
	lu.Text = "Best move — keeps the win in hand."
	lo := moves[11]
	lo.Text = "Their only legal move."
	v := coach.View{Active: true, WhiteBottom: true, User: chess.White, Turn: chess.White, EvalWhite: engine.Score{Mate: 1}, EvalOK: true, Depth: 22, NPS: 2100000,
		LastUser: &lu, LastOpp: &lo, Insight: "Forced mate available!", InsightKind: "mate", Opening: "Philidor Defense",
		AccUser: 96.0, NUser: 6, AccOpp: 48.2, NOpp: 6, Moves: moves, Cur: 12, EngineOK: true, EloUser: 2250, EloOpp: 525}
	v.CountUser[coach.CBrilliant] = 1
	v.CountOpp[coach.CMistake] = 1
	v.CountOpp[coach.CBlunder] = 1
	v.CountOpp[coach.CInaccuracy] = 1
	v.FEN = "x"
	v.BestSAN, v.BestUCI, v.BestFrom, v.BestTo, v.BestKind, v.BestMate = "Nd5#", "c3d5", 18, 35, chess.Knight, 1
	st = &ui.State{V: v, Status: "Tracking your game", StatusKind: 1, Detail: "584 px board · you're White", Set: set, EvalFrac: 0.97, AutoScroll: true, Version: "1.0", Hover: "hint"}
	save(out+"/main_mate.png", st, 1)
	st.RevealFEN = "x"
	st.Hover = ""
	st.ArrowOn = true
	save(out+"/main_mate_revealed.png", st, 1)
	st.ArrowOn = false
	save(out+"/main_mate_fallback.png", st, 1)
	st.Set = cset
	st.RevealFEN = ""
	st.Hover = "hint"
	save(out+"/coach_mate.png", st, 1)
	st.RevealFEN = "x"
	st.Hover = ""
	st.ArrowOn = true
	save(out+"/coach_mate_revealed.png", st, 1)
	st.RevealFEN = ""
	st.Set.AutoShow = true
	save(out+"/coach_mate_auto.png", st, 1)

	vc := v
	vc.EvalWhite = engine.Score{CP: -120}
	vc.Insight, vc.InsightKind = "You're in check!", "check"
	vc.BestSAN, vc.BestUCI, vc.BestFrom, vc.BestTo, vc.BestKind, vc.BestMate = "Kf1", "e1f1", 4, 5, chess.King, 0
	lo3 := moves[11]
	lo3.SAN, lo3.Class, lo3.Text, lo3.Fact = "Qh4+", coach.CBest, "Best move.", ""
	lu3 := moves[6]
	lu3.Text = "Solid developing move."
	vc.LastUser, vc.LastOpp = &lu3, &lo3
	st = &ui.State{V: vc, Status: "Tracking your game", StatusKind: 1, Detail: "584 px board · you're White", Set: set, EvalFrac: coach.WinPct(vc.EvalWhite) / 100, AutoScroll: true, Version: "1.0"}
	save(out+"/main_check.png", st, 1)
	st.Set = cset
	save(out+"/coach_check.png", st, 1)

	vt := vc
	vt.EvalWhite = engine.Score{CP: -540}
	vt.Insight, vt.InsightKind = "Tough spot — find a defense", "trouble"
	vt.BestSAN, vt.BestUCI, vt.BestFrom, vt.BestTo, vt.BestKind = "Rd1", "a1d1", 0, 3, chess.Rook
	lo4 := moves[9]
	lo4.Color, lo4.Class, lo4.SAN, lo4.Text, lo4.Fact = chess.Black, coach.CGood, "Nxe4", "Good move.", ""
	lu4 := moves[9]
	lu4.Color, lu4.Class, lu4.SAN, lu4.Text, lu4.Fact = chess.White, coach.CBlunder, "Qd3", "Hangs your knight.", "That hangs your knight."
	vt.LastUser, vt.LastOpp = &lu4, &lo4
	st = &ui.State{V: vt, Status: "Tracking your game", StatusKind: 1, Detail: "584 px board · you're White", Set: set, EvalFrac: coach.WinPct(vt.EvalWhite) / 100, AutoScroll: true, Version: "1.0"}
	save(out+"/main_trouble.png", st, 1)
	st.Set = cset
	save(out+"/coach_trouble.png", st, 1)

	lu2 := moves[8]
	lu2.Text = "Brilliant sacrifice — and it works!"
	lo2 := moves[7]
	lo2.Text, lo2.Fact = "They slipped up — your chance!", "That puts them on the back foot."
	v2 := v
	v2.EvalWhite = engine.Score{CP: 223}
	v2.LastUser, v2.LastOpp = &lu2, &lo2
	v2.Insight, v2.InsightKind = "", ""
	v2.Turn = chess.Black
	v2.Cur = 9
	st2 := &ui.State{V: v2, Status: "Tracking your game", StatusKind: 1, Detail: "584 px board · you're White", Set: set, EvalFrac: coach.WinPct(engine.Score{CP: 223}) / 100, AutoScroll: true, Version: "1.0", Hover: "flip", Toast: "Learned your piece style"}
	save(out+"/main_brilliant.png", st2, 1.5)
	st2.Set = cset
	st2.Toast = ""
	save(out+"/coach_brilliant.png", st2, 1.5)
	v2.Turn = chess.White
	v2.Cur = 10
	st2.V = v2
	st2.CatTyping, st2.CatShown = true, 52
	st2.Pose = ui.CatPose{Talk: true}
	save(out+"/coach_typing.png", st2, 1)

	v3 := v
	v3.User = chess.Black
	v3.WhiteBottom = false
	v3.EvalWhite = engine.Score{CP: 180}
	bl := moves[9]
	bl.Text, bl.Fact = "Allows a forced mate in 2.", "That allows a forced mate in 2."
	wl := moves[10]
	wl.Text = "Solid move."
	v3.LastUser, v3.LastOpp = &bl, &wl
	v3.Insight, v3.InsightKind = "", ""
	v3.Turn = chess.Black
	st3 := &ui.State{V: v3, Status: "Tracking your game", StatusKind: 1, Detail: "you're Black", Set: set, EvalFrac: coach.WinPct(engine.Score{CP: 180}) / 100, AutoScroll: true, Version: "1.0"}
	save(out+"/main_black.png", st3, 1)
	v3.Turn = chess.White
	st3.V = v3
	st3.Set = cset
	save(out+"/coach_blunder.png", st3, 1)

	rv := coach.Review{ID: 1, Started: time.Now().Add(-12 * time.Minute), StartFEN: chess.StartFEN, User: chess.White, Result: "1-0", Ending: "checkmate", Opening: "Philidor Defense",
		AccUser: 91.4, AccOpp: 48.2, NUser: 6, NOpp: 6, EloUser: 2050, EloOpp: 600}
	evals := []int{30, 34, 34, 40, 28, 99, 44, 227, 225, 9000, 9000, 9000, 9000}
	rp := chess.Start()
	all := append(append([]string{}, sans...), "Nd5#")
	allCls := append(append([]coach.Class{}, cls...), coach.CBest)
	for i, san := range all {
		m, _ := rp.ParseSAN(san)
		rm := coach.ReviewMove{Ply: i + 1, Num: rp.Fullmove, Color: rp.Turn, SAN: san, UCI: m.UCI(), Class: allCls[i], Graded: true, EvalOK: true}
		if evals[i] == 9000 {
			rm.Eval = engine.Score{Mate: 2}
		} else {
			rm.Eval = engine.Score{CP: evals[i]}
		}
		switch san {
		case "g6":
			rm.Text, rm.BestUCI, rm.BestSAN = "Gives away your advantage.", "b8c6", "Nc6"
		case "Bxd1":
			rm.Text, rm.BestUCI, rm.BestSAN = "Allows a forced mate in 2.", "d6e5", "dxe5"
		case "Nc3":
			rm.Text, rm.BestUCI, rm.BestSAN = "Good move, though something a bit stronger was there.", "b1c3", "Nc3"
		case "Nxe5":
			rm.Text = "Brilliant sacrifice — and it works!"
		default:
			rm.Text = "Best move."
		}
		if rm.Color == rv.User {
			rv.CountUser[rm.Class]++
		} else {
			rv.CountOpp[rm.Class]++
		}
		rv.Moves = append(rv.Moves, rm)
		rp = rp.Make(m)
	}
	str := &ui.State{V: v, Page: ui.PageReview, Status: "Tracking your game", StatusKind: 1, Set: cset, Version: "1.0", Review: &rv, ReviewPos: rv.Positions(), ReviewPly: 8}
	save(out+"/review_summary.png", str, 1)
	str.ReviewTab = 1
	save(out+"/review_moves.png", str, 1)
	str.ReviewPly = 10
	save(out+"/review_moves2.png", str, 1.5)
	rv2 := rv
	rv2.ID, rv2.Result, rv2.User, rv2.AccUser, rv2.EloUser, rv2.Opening = 2, "1-0", chess.Black, 64.3, 950, "Italian Game: Blackburne-Kostić Gambit"
	rv2.Started = time.Now().Add(-26 * time.Hour)
	rv3 := rv
	rv3.ID, rv3.Result, rv3.Ending = 3, "", ""
	str.Games = []coach.Review{rv3, rv, rv2}
	str.LiveID = 3
	str.Page = ui.PageGames
	str.Hover = "gm1"
	save(out+"/games.png", str, 1)

	st4 := &ui.State{V: v, Page: 1, Status: "Tracking your game", StatusKind: 1, Set: cset, EngineName: "Stockfish 17.1", SetsCount: 2, Version: "1.0", Hover: "tg_opp"}
	save(out+"/settings.png", st4, 1)

	c := ui.NewCanvas(5*100, 110, 2)
	c.Fill(ui.RGB(0x15161A))
	poses := []ui.CatPose{{}, {Blink: true}, {Talk: true}, {Ear: 1}, {Pop: 0.5}}
	for i, p := range poses {
		c.CatPosed(50+float64(i)*100, 55, 42, ui.ExprSmug, p)
	}
	f, _ := os.Create(out + "/poses.png")
	png.Encode(f, c.Img)
	f.Close()

	b := ui.NewCanvas(8*40, 8*40, 1)
	for r := 0; r < 8; r++ {
		for cc := 0; cc < 8; cc++ {
			col := ui.RGB(0xEBECD0)
			if (r+cc)%2 == 1 {
				col = ui.RGB(0x779556)
			}
			b.Rect(float64(cc*40), float64(r*40), 40, 40, col)
		}
	}
	ov := ui.NewCanvas(8*40, 8*40, 1)
	ov.BoardArrow(7, 1, 5, 2, 0, 0, 40, 40, ui.HintArrow, ui.HintArrowEdge)
	ov.BoardArrow(6, 4, 4, 4, 0, 0, 40, 40, ui.HintArrow, ui.HintArrowEdge)
	ov.BoardArrow(7, 5, 2, 0, 0, 0, 40, 40, ui.HintArrow, ui.HintArrowEdge)
	ov.BoardArrow(0, 6, 1, 4, 0, 0, 40, 40, ui.HintArrow, ui.HintArrowEdge)
	draw.DrawMask(b.Img, b.Img.Bounds(), ov.Img, image.Point{}, image.NewUniform(color.Alpha{205}), image.Point{}, draw.Over)
	f, _ = os.Create(out + "/arrows.png")
	png.Encode(f, b.Img)
	f.Close()
}
