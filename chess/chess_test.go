package chess

import "testing"

func perft(p *Position, depth int) int {
	if depth == 0 {
		return 1
	}
	moves := p.LegalMoves()
	if depth == 1 {
		return len(moves)
	}
	n := 0
	for _, m := range moves {
		c := p.Make(m)
		n += perft(&c, depth-1)
	}
	return n
}

func TestPerft(t *testing.T) {
	cases := []struct {
		fen    string
		counts []int
	}{
		{StartFEN, []int{20, 400, 8902, 197281}},
		{"r3k2r/p1ppqpb1/bn2pnp1/3PN3/1p2P3/2N2Q1p/PPPBBPPP/R3K2R w KQkq - 0 1", []int{48, 2039, 97862}},
		{"8/2p5/3p4/KP5r/1R3p1k/8/4P1P1/8 w - - 0 1", []int{14, 191, 2812, 43238}},
		{"r3k2r/Pppp1ppp/1b3nbN/nP6/BBP1P3/q4N2/Pp1P2PP/R2Q1RK1 w kq - 0 1", []int{6, 264, 9467}},
		{"rnbq1k1r/pp1Pbppp/2p5/8/2B5/8/PPP1NnPP/RNBQK2R w KQ - 1 8", []int{44, 1486, 62379}},
	}
	for _, c := range cases {
		p, err := ParseFEN(c.fen)
		if err != nil {
			t.Fatal(err)
		}
		for d, want := range c.counts {
			if got := perft(&p, d+1); got != want {
				t.Errorf("%s depth %d: got %d want %d", c.fen, d+1, got, want)
			}
		}
	}
}

func TestFENRoundTrip(t *testing.T) {
	for _, f := range []string{StartFEN, "r1b1kbnr/pppp1Npp/8/8/3nq3/8/PPPPBP1P/RNBQKR2 b Qkq - 1 7"} {
		p, _ := ParseFEN(f)
		if p.FEN() != f {
			t.Errorf("roundtrip %s -> %s", f, p.FEN())
		}
	}
}

func TestSAN(t *testing.T) {
	p := Start()
	moves := []string{"e4", "e5", "Nf3", "Nc6", "Bc4", "Nd4", "Nxe5", "Qg5", "Nxf7", "Qxg2", "Rf1", "Qxe4+", "Be2", "Nf3#"}
	for _, s := range moves {
		m, ok := p.ParseSAN(s)
		if !ok {
			t.Fatalf("cannot parse %s in %s", s, p.FEN())
		}
		if got := p.SAN(m); got != s {
			t.Errorf("san %s -> %s", s, got)
		}
		p = p.Make(m)
	}
	if !p.IsCheckmate() {
		t.Errorf("expected mate")
	}
	q, _ := ParseFEN("4k3/8/8/8/8/8/8/R3K2R w KQ - 0 1")
	m, _ := q.ParseUCI("e1g1")
	if q.SAN(m) != "O-O" {
		t.Errorf("castle san %s", q.SAN(m))
	}
	r, _ := ParseFEN("4k3/8/8/8/8/8/8/1N3N1K w - - 0 1")
	m, _ = r.ParseUCI("b1d2")
	if r.SAN(m) != "Nbd2" {
		t.Errorf("disambig %s", r.SAN(m))
	}
}

func TestSEE(t *testing.T) {
	p, _ := ParseFEN("1k1r4/1pp4p/p7/4p3/8/P5P1/1PP4P/2K1R3 w - - 0 1")
	m, _ := p.ParseUCI("e1e5")
	if v := p.SEE(m); v != 100 {
		t.Errorf("see1 %d", v)
	}
	p, _ = ParseFEN("1k1r3q/1ppn3p/p4b2/4p3/8/P2N2P1/1PP1R1BP/2K1Q3 w - - 0 1")
	m, _ = p.ParseUCI("d3e5")
	if v := p.SEE(m); v != -200 {
		t.Errorf("see2 %d", v)
	}
}
