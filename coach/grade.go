package coach

import (
	"fmt"
	"math"

	"kibitz/chess"
	"kibitz/engine"
)

type Class int

const (
	CNone Class = iota
	CBrilliant
	CGreat
	CBest
	CExcellent
	CGood
	CBook
	CInaccuracy
	CMistake
	CMiss
	CBlunder
	CForced
	ClassCount
)

var ClassNames = [ClassCount]string{"", "Brilliant", "Great", "Best", "Excellent", "Good", "Book", "Inaccuracy", "Mistake", "Miss", "Blunder", "Forced"}

func (c Class) String() string { return ClassNames[c] }

func (c Class) Bad() bool { return c == CMistake || c == CBlunder || c == CMiss }

type Grade struct {
	Class     Class
	Mover     chess.Color
	WinBefore float64
	WinAfter  float64
	Accuracy  float64
	Text      string
	Depth     int
}

func WinPct(s engine.Score) float64 {
	if s.Mate != 0 {
		if s.Mate > 0 {
			return 100
		}
		return 0
	}
	cp := float64(s.CP)
	if cp > 1500 {
		cp = 1500
	}
	if cp < -1500 {
		cp = -1500
	}
	return 50 + 50*(2/(1+math.Exp(-0.00368208*cp))-1)
}

func MoveAccuracy(before, after float64) float64 {
	a := 103.1668*math.Exp(-0.04354*(before-after)) - 3.1669 + 1
	if a > 100 {
		a = 100
	}
	if a < 0 {
		a = 0
	}
	return a
}

func balance(p *chess.Position, c chess.Color) int {
	return p.Material(c) - p.Material(c.Other())
}

func lineSwing(start chess.Position, moves []string, pov chess.Color, maxPlies int) (int, int) {
	cur := start
	base := balance(&start, pov)
	var bal []int
	var quiet []bool
	var netAt [][7]int
	var net [7]int
	for i := 0; i < len(moves) && i < maxPlies+6; i++ {
		m, ok := cur.ParseUCI(moves[i])
		if !ok {
			break
		}
		cap := cur.Board[m.To]
		if m.Flags&chess.FlagEP != 0 {
			cap = chess.MakePiece(cur.Turn.Other(), chess.Pawn)
		}
		if cap != chess.Empty {
			if cap.Color() == pov {
				net[cap.Kind()]++
			} else {
				net[cap.Kind()]--
			}
		}
		cur = cur.Make(m)
		bal = append(bal, balance(&cur, pov)-base)
		quiet = append(quiet, cap == chess.Empty && m.Promo == 0)
		netAt = append(netAt, net)
	}
	n := len(bal)
	for k := n - 1; k >= 0; k-- {
		settled := (k == n-1 && quiet[k]) || (k < n-1 && quiet[k+1])
		if !settled || k > maxPlies+5 {
			continue
		}
		sw := bal[k]
		lost := 0
		bestDiff := 1 << 30
		for kind := chess.Pawn; kind <= chess.Queen; kind++ {
			if netAt[k][kind] <= 0 {
				continue
			}
			d := chess.Values[kind] + sw
			if d < 0 {
				d = -d
			}
			if d < bestDiff {
				bestDiff, lost = d, kind
			}
		}
		if bestDiff > 150 {
			lost = 0
		}
		return sw, lost
	}
	return 0, 0
}

func capturedValue(p *chess.Position, m chess.Move) int {
	if m.Flags&chess.FlagEP != 0 {
		return chess.Values[chess.Pawn]
	}
	v := chess.Values[p.Board[m.To].Kind()]
	if m.Promo != 0 {
		v += chess.Values[m.Promo] - chess.Values[chess.Pawn]
	}
	return v
}

func bestOpponentGain(n *chess.Position) (int, int) {
	best, kind := 0, 0
	for _, m := range n.LegalMoves() {
		if m.Flags&chess.FlagCapture == 0 {
			continue
		}
		if g := n.SEE(m); g > best {
			best = g
			kind = n.Board[m.To].Kind()
		}
	}
	return best, kind
}

func plural(kind int) string {
	if kind <= 0 {
		return "material"
	}
	return "your " + chess.KindNames[kind]
}

type gradeInput struct {
	PP, P, N    *Node
	PrevOpp     *Grade
	LegalCount  int
	MinDepth    int
	OpeningName string
}

func computeGrade(in gradeInput) *Grade {
	P, N := in.P, in.N
	mover := P.Pos.Turn
	played := N.Move.UCI()
	g := &Grade{Mover: mover, Depth: N.An.Depth}
	if in.LegalCount == 1 {
		g.Class = CForced
		g.Accuracy = 100
		g.Text = "Only legal move."
		if P.An.Depth > 0 {
			g.WinBefore = WinPct(P.An.Lines[0].Score)
			g.WinAfter = g.WinBefore
		}
		return g
	}
	l1 := P.An.Lines[0]
	l2 := P.An.Lines[1]
	hasL2 := len(l2.PV) > 0 && l2.Depth >= l1.Depth-1
	var after engine.Score
	switch {
	case N.Terminal == TermMate:
		after = engine.Score{Mate: 1}
	case N.Terminal == TermDraw:
		after = engine.Score{CP: 0}
	case len(l1.PV) > 0 && l1.PV[0] == played:
		after = l1.Score
	case hasL2 && l2.PV[0] == played:
		after = l2.Score
	default:
		after = N.An.Lines[0].Score.Neg()
	}
	wb := WinPct(l1.Score)
	wa := WinPct(after)
	if after.Mate > 0 && l1.Score.Mate > 0 {
		wa = wb
	}
	loss := wb - wa
	if loss < 0 {
		loss = 0
	}
	g.WinBefore, g.WinAfter = wb, wa
	g.Accuracy = MoveAccuracy(wb, wa)
	isBest := (len(l1.PV) > 0 && l1.PV[0] == played) || (loss < 0.3 && math.Abs(float64(after.CP-l1.Score.CP)) <= 5 && after.Mate == l1.Score.Mate)
	if N.InBook {
		g.Class = CBook
		g.Accuracy = 100
		if in.OpeningName != "" {
			g.Text = "Theory · " + in.OpeningName
		} else {
			g.Text = "Book move."
		}
		return g
	}
	switch {
	case isBest:
		g.Class = CBest
		if isBrilliant(P, N, wb, wa) {
			g.Class = CBrilliant
		} else if hasL2 && WinPct(l1.Score)-WinPct(l2.Score) >= 10 && wb < 97 && !isObvious(in.PP, P, N.Move) && in.LegalCount >= 3 && !P.Pos.InCheck() {
			g.Class = CGreat
		}
	case loss < 2:
		g.Class = CExcellent
	case loss < 5:
		g.Class = CGood
	case loss < 10:
		g.Class = CInaccuracy
	case loss < 20:
		g.Class = CMistake
	default:
		g.Class = CBlunder
	}
	if !isBest && after.Mate < 0 && l1.Score.Mate >= 0 {
		g.Class = CBlunder
	}
	if !isBest && l1.Score.Mate > 0 && after.Mate <= 0 {
		switch {
		case wa < 50:
			g.Class = CBlunder
		case wa < 90 && severity(g.Class) < 2:
			g.Class = CMistake
		case severity(g.Class) < 1:
			g.Class = CInaccuracy
		}
	}
	if (g.Class == CMistake || g.Class == CBlunder) && in.PrevOpp != nil && in.PrevOpp.Class.Bad() && wb >= 65 && wa >= 30 {
		g.Class = CMiss
	}
	g.Text = explain(g, P, N, l1, after)
	return g
}

func severity(c Class) int {
	switch c {
	case CInaccuracy:
		return 1
	case CMistake, CMiss:
		return 2
	case CBlunder:
		return 3
	}
	return 0
}

func isObvious(PP, P *Node, m chess.Move) bool {
	if m.Flags&chess.FlagCapture == 0 {
		return false
	}
	if P.Pos.SEE(m) >= 200 {
		return true
	}
	if PP != nil && !P.Move.IsZero() && P.Move.Flags&chess.FlagCapture != 0 {
		return capturedValue(&P.Pos, m) >= capturedValue(&PP.Pos, P.Move)
	}
	return false
}

func threatGain(p *chess.Position) int {
	if p.InCheck() {
		return 0
	}
	q := *p
	q.Turn = q.Turn.Other()
	q.EP = -1
	g, _ := bestOpponentGain(&q)
	return g
}

func isBrilliant(P, N *Node, wb, wa float64) bool {
	if wb >= 97 || wa < 50 || N.Terminal != TermNone {
		return false
	}
	gained := capturedValue(&P.Pos, N.Move)
	after, _ := bestOpponentGain(&N.Pos)
	before := threatGain(&P.Pos)
	return gained-after <= -200 && after > before+100
}

func explain(g *Grade, P, N *Node, l1 engine.Line, after engine.Score) string {
	wb, wa := g.WinBefore, g.WinAfter
	mover := g.Mover
	switch g.Class {
	case CBrilliant:
		return "Brilliant sacrifice — and it works!"
	case CGreat:
		if wb < 45 {
			return "Great find — the only move that keeps you in the game."
		}
		return "Great find — the only move that holds it together."
	case CBest:
		switch {
		case N.Terminal == TermMate:
			return "Checkmate!"
		case wa >= 90:
			return "Best move — keeps the win in hand."
		case wa >= 65:
			return "Best move — keeps your advantage."
		case wa >= 35:
			return "Best move."
		default:
			return "Best try in a tough spot."
		}
	case CExcellent:
		return "Excellent — nearly as strong as the top move."
	case CGood:
		return "Good move, though something a bit stronger was there."
	}
	if N.Terminal == TermDraw {
		return "Stalemate — that throws away the win."
	}
	nl := N.An.Lines[0]
	if N.Terminal == TermNone && nl.Score.Mate > 0 {
		return fmt.Sprintf("Allows a forced mate in %d.", nl.Score.Mate)
	}
	if N.Terminal == TermNone && len(nl.PV) > 0 {
		if r, ok := N.Pos.ParseUCI(nl.PV[0]); ok && r.Flags&chess.FlagCapture != 0 {
			net := N.Pos.SEE(r) - capturedValue(&P.Pos, N.Move)
			if net >= 150 {
				return "Hangs " + plural(N.Pos.Board[r.To].Kind()) + "."
			}
		}
		line := append([]string{N.Move.UCI()}, nl.PV...)
		if sw, lost := lineSwing(P.Pos, line, mover, 9); sw <= -200 {
			if lost > 0 {
				return "Loses " + plural(lost) + " to a tactic."
			}
			return "Loses material to a tactic."
		}
	}
	if l1.Score.Mate > 0 && after.Mate <= 0 {
		return "Missed a forced mate."
	}
	if len(l1.PV) > 0 {
		bestSw, _ := lineSwing(P.Pos, l1.PV, mover, 9)
		var playedSw int
		if len(nl.PV) > 0 {
			playedSw, _ = lineSwing(P.Pos, append([]string{N.Move.UCI()}, nl.PV...), mover, 9)
		}
		if bestSw >= 200 && bestSw-playedSw >= 150 {
			if g.Class == CMiss {
				return "Missed the chance to punish their mistake."
			}
			return "Missed a chance to win material."
		}
	}
	switch {
	case g.Class == CMiss:
		return "Missed the chance to punish their mistake."
	case wb >= 85 && wa < 65:
		return "Throws away a winning position."
	case wb >= 60 && wa < 50:
		return "Gives away your advantage."
	case wa < 30 && wb >= 45:
		return "Lets your opponent take over."
	case g.Class == CInaccuracy:
		return "A slightly better plan was available."
	}
	return "There was a much stronger move here."
}

func OpponentText(g *Grade) string {
	switch g.Class {
	case CBlunder:
		return "They blundered — punish it!"
	case CMistake:
		return "They slipped up — your chance!"
	case CMiss:
		return "They missed their chance."
	case CInaccuracy:
		return "Slightly inaccurate."
	case CBrilliant:
		return "A brilliant move from them."
	case CGreat:
		return "Strong move from them."
	case CBook:
		return "Book move."
	case CForced:
		return "Their only legal move."
	}
	return "Solid move."
}
