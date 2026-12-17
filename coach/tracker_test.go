package coach

import (
	"testing"
	"time"

	"kibitz/chess"
)

type clock struct{ t time.Time }

func (k *clock) now() time.Time { return k.t }

func obsOf(p chess.Position, wb bool) Obs {
	var o Obs
	for i := 0; i < 64; i++ {
		o.Cells[i] = p.Board[screenSq(i, wb)]
		o.Certain[i] = true
	}
	return o
}

func play(t *testing.T, p chess.Position, sans ...string) chess.Position {
	for _, s := range sans {
		m, ok := p.ParseSAN(s)
		if !ok {
			t.Fatalf("bad san %s", s)
		}
		p = p.Make(m)
	}
	return p
}

func newTestCoach() (*Coach, *clock) {
	c := New(nil, Settings{GradeDepth: 14, MaxDepth: 16}, nil)
	k := &clock{t: time.Unix(1000, 0)}
	c.now = k.now
	return c, k
}

func feedFor(c *Coach, k *clock, o Obs, d time.Duration) {
	end := k.t.Add(d)
	for !k.t.After(end) {
		c.Feed(o)
		k.t = k.t.Add(130 * time.Millisecond)
	}
}

func plies(c *Coach) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.nodes) - 1
}

func TestDragDoesNotReset(t *testing.T) {
	c, k := newTestCoach()
	p := play(t, chess.Start(), "e4", "e5", "Nf3", "Nc6")
	feedFor(c, k, obsOf(chess.Start(), true), 300*time.Millisecond)
	cur := chess.Start()
	for _, s := range []string{"e4", "e5", "Nf3", "Nc6"} {
		cur = play(t, cur, s)
		feedFor(c, k, obsOf(cur, true), 300*time.Millisecond)
	}
	if plies(c) != 4 {
		t.Fatalf("expected 4 plies, got %d", plies(c))
	}
	lifted := obsOf(p, true)
	lifted.Cells[7*8+5] = chess.Empty
	feedFor(c, k, lifted, 6*time.Second)
	if plies(c) != 4 {
		t.Fatalf("drag reset the game: %d plies", plies(c))
	}
	hover := obsOf(play(t, p, "Bc4"), true)
	feedFor(c, k, hover, 500*time.Millisecond)
	final := obsOf(play(t, p, "Bb5"), true)
	feedFor(c, k, final, 500*time.Millisecond)
	c.mu.Lock()
	last := c.nodes[c.cur].SAN
	n := len(c.nodes) - 1
	c.mu.Unlock()
	if n != 5 || last != "Bb5" {
		t.Fatalf("expected sibling replacement to Bb5 at ply 5, got %s at %d", last, n)
	}
}

func TestPremoveAndNoiseDoNotReset(t *testing.T) {
	c, k := newTestCoach()
	cur := chess.Start()
	feedFor(c, k, obsOf(cur, true), 300*time.Millisecond)
	cur = play(t, cur, "e4")
	feedFor(c, k, obsOf(cur, true), 300*time.Millisecond)
	pre := cur
	pre.Turn = chess.White
	pre = play(t, pre, "Nf3")
	feedFor(c, k, obsOf(pre, true), 6*time.Second)
	if plies(c) != 1 {
		t.Fatalf("premove preview reset the game: %d plies", plies(c))
	}
	both := play(t, cur, "c5", "Nf3")
	feedFor(c, k, obsOf(both, true), 400*time.Millisecond)
	if plies(c) != 3 {
		t.Fatalf("expected premove to resolve into 3 plies, got %d", plies(c))
	}
	noisy := obsOf(both, true)
	for _, i := range []int{20, 21, 28, 35, 36} {
		noisy.Certain[i] = false
		noisy.Cells[i] = chess.WQ
	}
	feedFor(c, k, noisy, 6*time.Second)
	if plies(c) != 3 {
		t.Fatalf("uncertain cells reset the game: %d plies", plies(c))
	}
}

func TestRealNewPositionResets(t *testing.T) {
	c, k := newTestCoach()
	cur := play(t, chess.Start(), "e4", "e5")
	feedFor(c, k, obsOf(chess.Start(), true), 300*time.Millisecond)
	feedFor(c, k, obsOf(play(t, chess.Start(), "e4"), true), 300*time.Millisecond)
	feedFor(c, k, obsOf(cur, true), 300*time.Millisecond)
	other, _ := chess.ParseFEN("r1bq1rk1/ppp2ppp/2np1n2/2b1p3/2B1P3/2PP1N2/PP3PPP/RNBQ1RK1 w - - 1 7")
	feedFor(c, k, obsOf(other, true), 600*time.Millisecond)
	if plies(c) != 2 {
		t.Fatalf("reset too early")
	}
	feedFor(c, k, obsOf(other, true), 1*time.Second)
	c.mu.Lock()
	pl := c.nodes[c.cur].Pos.Placement()
	c.mu.Unlock()
	if pl != other.Placement() {
		t.Fatalf("expected new game position, got %s", pl)
	}
}
