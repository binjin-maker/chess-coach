package coach

import (
	"time"

	"kibitz/chess"
	"kibitz/engine"
)

type ReviewMove struct {
	Ply     int          `json:"ply"`
	Num     int          `json:"n"`
	Color   chess.Color  `json:"c"`
	SAN     string       `json:"san"`
	UCI     string       `json:"uci"`
	Class   Class        `json:"cls"`
	Graded  bool         `json:"g"`
	Text    string       `json:"t,omitempty"`
	Acc     float64      `json:"acc,omitempty"`
	BestUCI string       `json:"bu,omitempty"`
	BestSAN string       `json:"bs,omitempty"`
	Eval    engine.Score `json:"ev"`
	EvalOK  bool         `json:"eok"`
}

type Review struct {
	ID        int64           `json:"id"`
	Started   time.Time       `json:"started"`
	Updated   time.Time       `json:"updated"`
	StartFEN  string          `json:"fen"`
	User      chess.Color     `json:"user"`
	Result    string          `json:"result"`
	Ending    string          `json:"ending"`
	Opening   string          `json:"opening"`
	StartEval engine.Score    `json:"sev"`
	AccUser   float64         `json:"accU"`
	AccOpp    float64         `json:"accO"`
	NUser     int             `json:"nU"`
	NOpp      int             `json:"nO"`
	EloUser   int             `json:"eloU"`
	EloOpp    int             `json:"eloO"`
	CountUser [ClassCount]int `json:"cntU"`
	CountOpp  [ClassCount]int `json:"cntO"`
	Moves     []ReviewMove    `json:"moves"`
}

func (r *Review) Graded() (user, total int) {
	for _, m := range r.Moves {
		if m.Graded {
			total++
			if m.Color == r.User {
				user++
			}
		}
	}
	return
}

func whiteScore(n *Node) (engine.Score, bool) {
	switch n.Terminal {
	case TermMate:
		if n.Pos.Turn == chess.White {
			return engine.Score{Mate: -1}, true
		}
		return engine.Score{Mate: 1}, true
	case TermDraw:
		return engine.Score{}, true
	}
	if n.An.Depth == 0 {
		return engine.Score{}, false
	}
	s := n.An.Lines[0].Score
	if n.Pos.Turn == chess.Black {
		s = s.Neg()
	}
	return s, true
}

func (c *Coach) Review() (Review, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.nodes) < 2 {
		return Review{}, false
	}
	r := Review{ID: c.gameID, Started: time.Unix(0, c.gameID), Updated: c.now(), StartFEN: c.nodes[0].Pos.FEN(), User: chess.White}
	if !c.whiteBottom {
		r.User = chess.Black
	}
	r.StartEval, _ = whiteScore(c.nodes[0])
	var accU, accO []float64
	for i := 1; i < len(c.nodes); i++ {
		P, n := c.nodes[i-1], c.nodes[i]
		m := ReviewMove{Ply: i, Num: P.Pos.Fullmove, Color: P.Pos.Turn, SAN: n.SAN, UCI: n.Move.UCI()}
		if n.Grade != nil {
			m.Graded, m.Class, m.Text, m.Acc = true, n.Grade.Class, n.Grade.Text, n.Grade.Accuracy
			if m.Color == r.User {
				r.CountUser[m.Class]++
			} else {
				r.CountOpp[m.Class]++
			}
			if m.Class != CBook && m.Class != CForced {
				if m.Color == r.User {
					accU = append(accU, m.Acc)
				} else {
					accO = append(accO, m.Acc)
				}
			}
		}
		if P.An.Depth > 0 && len(P.An.Lines[0].PV) > 0 {
			if bm, ok := P.Pos.ParseUCI(P.An.Lines[0].PV[0]); ok {
				m.BestUCI, m.BestSAN = bm.UCI(), P.Pos.SAN(bm)
			}
		}
		m.Eval, m.EvalOK = whiteScore(n)
		if n.BookName != "" {
			r.Opening = n.BookName
		}
		r.Moves = append(r.Moves, m)
	}
	r.AccUser, r.NUser = gameAccuracy(accU), len(accU)
	r.AccOpp, r.NOpp = gameAccuracy(accO), len(accO)
	r.EloUser, r.EloOpp = EstimateElo(r.AccUser, r.NUser), EstimateElo(r.AccOpp, r.NOpp)
	last := c.nodes[len(c.nodes)-1]
	switch last.Terminal {
	case TermMate:
		r.Ending = "checkmate"
		r.Result = "1-0"
		if last.Pos.Turn == chess.White {
			r.Result = "0-1"
		}
	case TermDraw:
		r.Ending, r.Result = "stalemate", "½-½"
	}
	return r, true
}

func (r *Review) Positions() []chess.Position {
	p, err := chess.ParseFEN(r.StartFEN)
	if err != nil {
		return nil
	}
	out := []chess.Position{p}
	for _, m := range r.Moves {
		mv, ok := p.ParseUCI(m.UCI)
		if !ok {
			break
		}
		p = p.Make(mv)
		out = append(out, p)
	}
	return out
}
