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
	st := &ui.State{Status: "Looking for a chessboard…", StatusKind: 0, Set: set, Version: "1.0"}
	save(out+"/empty.png", st, 1)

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
		LastUser: &lu, LastOpp: &lo, Insight: "There's a forced mate here. Find it!", Opening: "Philidor Defense",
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

	lu2 := moves[8]
	lu2.Text = "Brilliant sacrifice — and it works!"
	lo2 := moves[7]
	lo2.Text = "They slipped up — there's a chance here."
	v2 := v
	v2.EvalWhite = engine.Score{CP: 223}
	v2.LastUser, v2.LastOpp = &lu2, &lo2
	v2.Insight = ""
	v2.Turn = chess.Black
	v2.Cur = 9
	st2 := &ui.State{V: v2, Status: "Tracking your game", StatusKind: 1, Detail: "584 px board · you're White", Set: set, EvalFrac: coach.WinPct(engine.Score{CP: 223}) / 100, AutoScroll: true, Version: "1.0", Hover: "flip", Toast: "Learned your piece style"}
	save(out+"/main_brilliant.png", st2, 1.5)

	v3 := v
	v3.User = chess.Black
	v3.WhiteBottom = false
	v3.EvalWhite = engine.Score{CP: 180}
	bl := moves[9]
	bl.Text = "Allows a forced mate in 2."
	wl := moves[10]
	wl.Text = "Solid move."
	v3.LastUser, v3.LastOpp = &bl, &wl
	v3.Insight = ""
	v3.Turn = chess.Black
	st3 := &ui.State{V: v3, Status: "Tracking your game", StatusKind: 1, Detail: "you're Black", Set: set, EvalFrac: coach.WinPct(engine.Score{CP: 180}) / 100, AutoScroll: true, Version: "1.0"}
	save(out+"/main_black.png", st3, 1)

	st4 := &ui.State{V: v, Page: 1, Status: "Tracking your game", StatusKind: 1, Set: set, EngineName: "Stockfish 17.1", SetsCount: 2, Version: "1.0", Hover: "tg_opp"}
	save(out+"/settings.png", st4, 1)
}
