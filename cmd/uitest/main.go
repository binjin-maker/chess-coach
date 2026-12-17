package main

import (
	"fmt"
	"image/png"
	"os"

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
		AccUser: 96.0, NUser: 3, AccOpp: 48.2, NOpp: 3, Moves: moves, Cur: 12, EngineOK: true}
	v.CountUser[coach.CBrilliant] = 1
	v.CountOpp[coach.CMistake] = 1
	v.CountOpp[coach.CBlunder] = 1
	v.CountOpp[coach.CInaccuracy] = 1
	v.FEN = "x"
	v.BestSAN = "Nd5#"
	v.BestMate = 1
	st = &ui.State{V: v, Status: "Tracking your game", StatusKind: 1, Detail: "584 px board · you're White", Set: set, EvalFrac: 0.97, AutoScroll: true, Version: "1.0", Hover: "hint"}
	save(out+"/main_mate.png", st, 1)
	st.RevealFEN = "x"
	st.Hover = ""
	save(out+"/main_mate_revealed.png", st, 1)
	st.Set = cset
	st.RevealFEN = ""
	st.Hover = "hint"
	save(out+"/coach_mate.png", st, 1)
	st.RevealFEN = "x"
	st.Hover = ""
	save(out+"/coach_mate_revealed.png", st, 1)

	vc := v
	vc.EvalWhite = engine.Score{CP: -120}
	vc.Insight, vc.InsightKind = "You're in check!", "check"
	vc.BestSAN, vc.BestMate = "Kf1", 0
	lo3 := moves[11]
	lo3.SAN, lo3.Class, lo3.Text = "Qh4+", coach.CBest, "Best move."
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
	vt.BestSAN = "Rd1"
	lo4 := moves[9]
	lo4.Color, lo4.Class, lo4.SAN, lo4.Text = chess.Black, coach.CGood, "Nxe4", "Good move."
	lu4 := moves[9]
	lu4.Color, lu4.Class, lu4.SAN, lu4.Text = chess.White, coach.CBlunder, "Qd3", "Hangs your knight."
	vt.LastUser, vt.LastOpp = &lu4, &lo4
	st = &ui.State{V: vt, Status: "Tracking your game", StatusKind: 1, Detail: "584 px board · you're White", Set: set, EvalFrac: coach.WinPct(vt.EvalWhite) / 100, AutoScroll: true, Version: "1.0"}
	save(out+"/main_trouble.png", st, 1)
	st.Set = cset
	save(out+"/coach_trouble.png", st, 1)

	lu2 := moves[8]
	lu2.Text = "Brilliant sacrifice — and it works!"
	lo2 := moves[7]
	lo2.Text = "They slipped up — there's a chance here."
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

	v3 := v
	v3.User = chess.Black
	v3.WhiteBottom = false
	v3.EvalWhite = engine.Score{CP: 180}
	bl := moves[9]
	bl.Text = "Allows a forced mate in 2."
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

	st4 := &ui.State{V: v, Page: 1, Status: "Tracking your game", StatusKind: 1, Set: cset, EngineName: "Stockfish 17.1", SetsCount: 2, Version: "1.0", Hover: "tg_opp"}
	save(out+"/settings.png", st4, 1)
}
