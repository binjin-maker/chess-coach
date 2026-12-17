package main

import (
	"fmt"
	"os"
	"strings"
	"time"

	"kibitz/assets"
	"kibitz/chess"
	"kibitz/coach"
	"kibitz/engine"
	"kibitz/vision"
)

func obsFrom(p chess.Position, wb bool, last *chess.Move) coach.Obs {
	var o coach.Obs
	for r := 0; r < 8; r++ {
		for c := 0; c < 8; c++ {
			o.Cells[r*8+c] = p.Board[vision.ScreenToSquare(r, c, wb)]
			o.Certain[r*8+c] = true
		}
	}
	if last != nil {
		for _, sq := range []int{int(last.From), int(last.To)} {
			r, c := vision.SquareToScreen(sq, wb)
			o.Highlight[r*8+c] = true
		}
	}
	return o
}

func waitGraded(c *coach.Coach, ply int, timeout time.Duration) coach.View {
	end := time.Now().Add(timeout)
	for {
		v := c.Snapshot()
		if ply == 0 || (len(v.Moves) >= ply && !v.Moves[ply-1].Pending && (v.Depth >= 16 || v.Terminal != coach.TermNone)) || time.Now().After(end) {
			return v
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func main() {
	t0 := time.Now()
	book := coach.NewBook()
	book.Load(assets.Openings)
	fmt.Printf("book: %d positions in %v\n", book.Size(), time.Since(t0))
	eng, err := engine.Start(os.Args[1], nil, map[string]string{"Threads": "2", "Hash": "64"})
	if err != nil {
		panic(err)
	}
	fmt.Println("engine:", eng.Name)
	c := coach.New(book, coach.Settings{GradeDepth: 16, MaxDepth: 18, Hints: true}, nil)
	c.SetEngine(eng, "")
	games := []struct {
		wb    bool
		moves string
	}{
		{true, "e4 e5 Nf3 Nc6 Bc4 Nd4 Nxe5 Qg5 Nxf7 Qxg2 Rf1 Qxe4+ Be2 Nf3#"},
		{true, "e4 e5 Nf3 d6 Bc4 Bg4 Nc3 g6 Nxe5 Bxd1 Bxf7+ Ke7 Nd5#"},
		{false, "d4 Nf6 c4 e6 Nc3 Bb4 Qc2 O-O a3 Bxc3+ Qxc3 b6 Bg5 Bb7 f3 h6 Bh4 d5 e3 Nbd7 cxd5 Nxd5 Bxd8 Nxc3 Bh4 Nd5"},
		{true, "e4 c5 Nf3 d6 Bc4 Nc6 O-O e6 d3 Nf6 c3 Be7 Re1 O-O Nbd2 a6 a4 Qc7 Nf1 Bd7 Ng3 Rad8 h3 h6 Be3 Kh8 Qe2 Nh7 d4 cxd4 cxd4 d5 exd5 exd5 Bd3 Bf6 Rac1 Qb6 Rb1 Rfe8"},
	}
	only := map[string]bool{}
	for _, a := range os.Args[2:] {
		only[a] = true
	}
	for gi, g := range games {
		if len(only) > 0 && !only[fmt.Sprint(gi)] {
			continue
		}
		p := chess.Start()
		c.Feed(obsFrom(p, g.wb, nil))
		c.Feed(obsFrom(p, g.wb, nil))
		ply := 0
		for _, san := range strings.Fields(g.moves) {
			m, ok := p.ParseSAN(san)
			if !ok {
				panic("bad san " + san)
			}
			p = p.Make(m)
			ply++
			o := obsFrom(p, g.wb, &m)
			c.Feed(o)
			c.Feed(o)
			v := waitGraded(c, ply, 8*time.Second)
			if len(v.Moves) < ply {
				fmt.Printf("  ply %d %s NOT TRACKED\n", ply, san)
				continue
			}
			mv := v.Moves[ply-1]
			who := "opp"
			if mv.Color == v.User {
				who = "YOU"
			}
			fmt.Printf("g%d %2d. %-7s %-3s %-11s eval=%+5d/M%-3d d%-2d %-55s | %s\n", gi, ply, san, who, mv.Class, v.EvalWhite.CP, v.EvalWhite.Mate, v.Depth, mv.Text, v.Insight)
		}
		v := c.Snapshot()
		fmt.Printf("   opening=%q accYou=%.1f accOpp=%.1f\n", v.Opening, v.AccUser, v.AccOpp)
	}
}
