package ui

import (
	"fmt"
	"image/color"
	"math"

	"kibitz/chess"
	"kibitz/coach"
)

const (
	ExprSmug = iota
	ExprHappy
	ExprShocked
	ExprGrumpy
	ExprExcited
	ExprThinking
)

var (
	catFur     = rgb(0xE8954A)
	catFurDark = rgb(0xC97A34)
	catStripe  = rgb(0xB5621F)
	catEarIn   = rgb(0xF4B6B0)
	catMuzzle  = rgb(0xFFF4E8)
	catNose    = rgb(0xE8747C)
	catIris    = rgb(0x6CC24A)
	catPupil   = rgb(0x1E1E22)
	catGold    = rgb(0xF2C94C)
	catTie     = rgb(0xC0392B)
	catTieKnot = rgb(0x962D22)
)

func arcPts(cx, cy, rx, ry, a0, a1 float64, n int) [][2]float64 {
	pts := make([][2]float64, 0, n+1)
	for i := 0; i <= n; i++ {
		a := a0 + (a1-a0)*float64(i)/float64(n)
		pts = append(pts, [2]float64{cx + rx*math.Cos(a), cy + ry*math.Sin(a)})
	}
	return pts
}

func (c *Canvas) ellipse(cx, cy, rx, ry float64, col color.RGBA) {
	c.Poly(arcPts(cx, cy, rx, ry, 0, 2*math.Pi, 40), col)
}

func (c *Canvas) Cat(cx, cy, r float64, expr int) {
	c.Circle(cx, cy, r, rgb(0x243246))
	c.RoundRectOutline(cx-r, cy-r, 2*r, 2*r, r, r*0.05, rgb(0x34486A))
	s := r / 40
	hx, hy := cx, cy+2*s
	tie := func() {
		ty := hy + 27*s
		c.Poly([][2]float64{{hx, ty}, {hx - 13*s, ty - 7*s}, {hx - 13*s, ty + 7*s}}, catTie)
		c.Poly([][2]float64{{hx, ty}, {hx + 13*s, ty - 7*s}, {hx + 13*s, ty + 7*s}}, catTie)
		c.Circle(hx, ty, 3.6*s, catTieKnot)
	}
	c.Poly([][2]float64{{hx - 25*s, hy - 6*s}, {hx - 22*s, hy - 33*s}, {hx - 6*s, hy - 20*s}}, catFur)
	c.Poly([][2]float64{{hx + 25*s, hy - 6*s}, {hx + 22*s, hy - 33*s}, {hx + 6*s, hy - 20*s}}, catFur)
	c.Poly([][2]float64{{hx - 21*s, hy - 11*s}, {hx - 20.5*s, hy - 27*s}, {hx - 10*s, hy - 18*s}}, catEarIn)
	c.Poly([][2]float64{{hx + 21*s, hy - 11*s}, {hx + 20.5*s, hy - 27*s}, {hx + 10*s, hy - 18*s}}, catEarIn)
	c.ellipse(hx, hy, 27*s, 23*s, catFur)
	c.Poly([][2]float64{{hx - 27*s, hy + 2*s}, {hx - 33*s, hy + 8*s}, {hx - 25*s, hy + 10*s}}, catFur)
	c.Poly([][2]float64{{hx + 27*s, hy + 2*s}, {hx + 33*s, hy + 8*s}, {hx + 25*s, hy + 10*s}}, catFur)
	for i := -1; i <= 1; i++ {
		x := hx + float64(i)*6*s
		c.RoundRect(x-1.6*s, hy-21*s, 3.2*s, 8*s-math.Abs(float64(i))*2.5*s, 1.6*s, catStripe)
	}
	c.Rect(hx-26*s, hy-2*s, 5*s, 2*s, catStripe)
	c.Rect(hx+21*s, hy-2*s, 5*s, 2*s, catStripe)
	tie()
	c.ellipse(hx-6.5*s, hy+9*s, 8.5*s, 6.5*s, catMuzzle)
	c.ellipse(hx+6.5*s, hy+9*s, 8.5*s, 6.5*s, catMuzzle)
	c.ellipse(hx, hy+14*s, 6*s, 4.5*s, catMuzzle)
	wcol := rgba(0xFFFFFF, 170)
	for _, side := range []float64{-1, 1} {
		for k := -1; k <= 1; k++ {
			c.Line(hx+side*13*s, hy+9*s+float64(k)*2.4*s, hx+side*30*s, hy+7*s+float64(k)*5*s, 0.9*s, wcol)
		}
	}
	c.Poly([][2]float64{{hx - 3.6*s, hy + 4.2*s}, {hx + 3.6*s, hy + 4.2*s}, {hx, hy + 8*s}}, catNose)
	ex, ey := 10.5*s, hy-4*s
	lw := 1.8 * s
	switch expr {
	case ExprHappy:
		for _, side := range []float64{-1, 1} {
			c.Polyline(arcPts(hx+side*ex, ey+2*s, 5*s, 4*s, math.Pi*1.05, math.Pi*1.95, 10), lw, catPupil)
		}
		c.Polyline(arcPts(hx-3.5*s, hy+9*s, 3.5*s, 3*s, 0.1, math.Pi-0.1, 8), 1.3*s, catPupil)
		c.Polyline(arcPts(hx+3.5*s, hy+9*s, 3.5*s, 3*s, 0.1, math.Pi-0.1, 8), 1.3*s, catPupil)
	case ExprShocked:
		for _, side := range []float64{-1, 1} {
			c.ellipse(hx+side*ex, ey, 6.2*s, 6.8*s, rgb(0xFFFFFF))
			c.Circle(hx+side*ex, ey+0.5*s, 2.1*s, catPupil)
		}
		c.ellipse(hx, hy+13*s, 3.2*s, 4*s, rgb(0x7A2E33))
	case ExprGrumpy:
		for _, side := range []float64{-1, 1} {
			c.ellipse(hx+side*ex, ey+1*s, 5.6*s, 4.6*s, catIris)
			c.ellipse(hx+side*ex, ey+1.5*s, 1.6*s, 3.6*s, catPupil)
			c.Poly([][2]float64{{hx + side*(ex-7*s), ey - 6*s}, {hx + side*(ex+7*s), ey - 6*s}, {hx + side*(ex+7*s), ey - 0.5*s}, {hx + side*(ex-7*s), ey + 1.8*s}}, catFur)
			c.Line(hx+side*(ex-6.5*s), ey+1.4*s, hx+side*(ex+6.5*s), ey-0.6*s, lw, catPupil)
		}
		c.Line(hx-4*s, hy+11.5*s, hx+4*s, hy+11.5*s, 1.3*s, catPupil)
	case ExprExcited:
		for _, side := range []float64{-1, 1} {
			c.ellipse(hx+side*ex, ey, 6.4*s, 6.8*s, catIris)
			c.ellipse(hx+side*ex, ey+0.4*s, 3.6*s, 5*s, catPupil)
			c.Circle(hx+side*ex-1.8*s, ey-2.4*s, 1.6*s, rgb(0xFFFFFF))
			c.Circle(hx+side*ex+1.6*s, ey+1.8*s, 0.8*s, rgb(0xFFFFFF))
		}
		c.Poly(append(arcPts(hx, hy+9.5*s, 5*s, 5*s, 0, math.Pi, 10), [2]float64{hx - 5*s, hy + 9.5*s}), rgb(0x7A2E33))
	case ExprThinking:
		for _, side := range []float64{-1, 1} {
			c.ellipse(hx+side*ex, ey, 5.6*s, 5.4*s, catIris)
			c.ellipse(hx+side*ex+2.2*s, ey-1.6*s, 1.7*s, 3.4*s, catPupil)
		}
		c.Polyline([][2]float64{{hx - 3.5*s, hy + 11.5*s}, {hx, hy + 10.5*s}, {hx + 4*s, hy + 12*s}}, 1.3*s, catPupil)
	default:
		for _, side := range []float64{-1, 1} {
			c.ellipse(hx+side*ex, ey+0.5*s, 5.8*s, 5.2*s, catIris)
			c.ellipse(hx+side*ex, ey+1*s, 1.6*s, 4*s, catPupil)
			c.Poly([][2]float64{{hx + side*(ex-7*s), ey - 6.5*s}, {hx + side*(ex+7*s), ey - 6.5*s}, {hx + side*(ex+7*s), ey - 0.6*s}, {hx + side*(ex-7*s), ey - 0.6*s}}, catFur)
			c.Line(hx+side*(ex-6*s), ey-0.6*s, hx+side*(ex+6*s), ey-0.6*s, lw, catFurDark)
		}
		c.Polyline(arcPts(hx-3.5*s, hy+9.5*s, 3.5*s, 2.6*s, 0.15, math.Pi-0.15, 8), 1.3*s, catPupil)
		c.Polyline(arcPts(hx+3.5*s, hy+9.5*s, 3.5*s, 2.6*s, 0.15, math.Pi-0.6, 8), 1.3*s, catPupil)
	}
	mx, my := hx+ex, ey+0.5*s
	c.RoundRectOutline(mx-8*s, my-8*s, 16*s, 16*s, 8*s, 1.6*s, catGold)
	c.Polyline([][2]float64{{mx + 6*s, my + 5.5*s}, {mx + 11*s, my + 13*s}, {mx + 13*s, my + 22*s}}, 0.9*s, rgb(0xD4A93A))
}

func pick(lines []string, seed int) string {
	if len(lines) == 0 {
		return ""
	}
	if seed < 0 {
		seed = -seed
	}
	return lines[seed%len(lines)]
}

var catLines = map[string][]string{
	"start":      {"Fresh board. Try not to knock any pieces off the table. That's my job.", "New game. I've cancelled two naps for this. Make it worth it.", "Okay, let's play. I'll be watching. Closely. With judgment."},
	"brilliant":  {"...Okay, that was gorgeous. I'm purring. Don't make it weird.", "A sacrifice?! I'm knocking a glass off the counter to celebrate.", "Brilliant. I'd give you a treat, but I ate them all."},
	"great":      {"The only move that works, and you found it. Fine. I'm impressed.", "Ooh, sharp eyes. Sharper than mine at 3 a.m.", "That was the needle in the haystack. Well pounced."},
	"best":       {"Best move. Exactly what I'd have played. Obviously.", "Purrfect. Stockfish and I both approve.", "That's the one. Keep it coming."},
	"excellent":  {"Very nice. Almost as good as what I'd do.", "Clean move. I approve from atop the bookshelf.", "Excellent. My tail is doing the happy swish."},
	"good":       {"Decent. There was something shinier, but I'll allow it.", "Fine. Not my favorite toy, but it squeaks.", "Good enough. I'm only slightly judging you."},
	"book":       {"Book move. Either you studied or you got lucky.", "Straight out of theory. Very proper. Very fancy.", "Textbook. I sat on that textbook once."},
	"inaccuracy": {"Hmm. A little wobbly. Like me on a narrow fence.", "Not terrible. Not great. I'm squinting at you.", "Slightly off. I've seen better moves from a laser pointer."},
	"mistake":    {"Oof. I'm going to pretend I didn't see that.", "Mistake. I'm not mad. Just disappointed. And hungry.", "That one hurt. My ears went flat."},
	"blunder":    {"Oh no. Oh no no no. *knocks your drink off the table*", "BLUNDER. I felt that in my whiskers.", "That was a big oops. Falling-off-the-couch big."},
	"miss":       {"They handed you a gift and you walked right past it.", "You missed it! It was wiggling right there like a string.", "The mouse was RIGHT THERE. Tragic."},
	"forced":     {"Only one legal move. Even I couldn't mess that up.", "Forced. No thinking required. My favorite kind of move."},
	"win":        {"CHECKMATE. I'm doing zoomies around the house.", "Game over, you win! Fetch me a fish to celebrate.", "Mate! I taught you everything you know. Mostly."},
	"loss":       {"Well, that's mate. Shake it off. I do it after every bath.", "We lost this one. Let's go stare out the window about it.", "Checkmated. Happens to the best of us. Rarely to me."},
	"draw":       {"Stalemate?! You let them escape. I'm hiding under the bed.", "A draw. Nobody gets the fish. Unacceptable."},
	"thinking":   {"Hmm, let me look at that move...", "Calculating. Don't rush me. I'm a cat.", "Checking with my whiskers..."},
	"oppbad":     {"Psst. Your opponent just slipped. Pounce!", "They messed up. I can smell it from here.", "Their last move? Big mistake. Go make them pay."},
	"oppgood":    {"Your opponent has claws. Be careful here.", "Ooh, strong move from them. Stay sharp."},
	"oppsolid":   {"Solid move from them. Your turn. Think, don't rush.", "Fair move by them. Show them who runs this house.", "Their move was fine. Yours should be better."},
	"mate":       {"I smell checkmate. It's in there. Find it.", "There's a forced mate. My tail is going crazy."},
	"critical":   {"Careful. Only one move holds here. No pressure. Lots of pressure.", "This is a big moment. One good move, a pile of bad ones."},
	"tactic":     {"There's a tactic on the board. My whiskers are twitching.", "Something juicy is hiding here. Hunt it down."},
	"check":      {"Check! Don't panic. Okay, panic a little. Then move.", "You're in check. Block it, take it, or run. Choose wisely.", "Check! Even I'd stop napping for this one."},
	"trouble":    {"This is bad. Vet-visit bad. Let's find the toughest defense.", "We're losing, but cats land on their feet. Make it hard for them.", "Rough spot. Dig your claws in and don't give up."},
	"waiting":    {"Their turn. I'll just sit on your keyboard while we wait.", "Waiting... I'm very patient. That's a lie."},
	"crushing":   {"You're crushing it. Don't get cocky. That's my job.", "This is going great. I'd groom myself but I'm too invested."},
	"losing":     {"This position is a hairball. Let's cough it up and fight.", "We're in trouble. Puff up your tail and look bigger."},
	"idle":       {"Open a board and I'll start judging. Lovingly."},
}

type CatSays struct {
	Expr int
	Text string
	Hint bool
}

func classKey(c coach.Class) string {
	switch c {
	case coach.CBrilliant:
		return "brilliant"
	case coach.CGreat:
		return "great"
	case coach.CBest:
		return "best"
	case coach.CExcellent:
		return "excellent"
	case coach.CGood:
		return "good"
	case coach.CBook:
		return "book"
	case coach.CInaccuracy:
		return "inaccuracy"
	case coach.CMistake:
		return "mistake"
	case coach.CMiss:
		return "miss"
	case coach.CBlunder:
		return "blunder"
	case coach.CForced:
		return "forced"
	}
	return "thinking"
}

func classExpr(c coach.Class) int {
	switch c {
	case coach.CBrilliant, coach.CGreat, coach.CBest, coach.CExcellent:
		return ExprHappy
	case coach.CInaccuracy, coach.CMistake:
		return ExprGrumpy
	case coach.CBlunder, coach.CMiss:
		return ExprShocked
	}
	return ExprSmug
}

func CatLine(v coach.View, hintOK, revealed bool) CatSays {
	if !v.Active {
		return CatSays{ExprSmug, pick(catLines["idle"], 0), false}
	}
	seed := (v.Cur + 1) / 2
	if v.Terminal == coach.TermMate {
		if v.Turn == v.User {
			return CatSays{ExprGrumpy, pick(catLines["loss"], seed), false}
		}
		return CatSays{ExprHappy, pick(catLines["win"], seed), false}
	}
	if v.Terminal == coach.TermDraw {
		return CatSays{ExprShocked, pick(catLines["draw"], seed), false}
	}
	if revealed && v.BestSAN != "" {
		t := fmt.Sprintf("Fine, fine. Try %s. You owe me a fish.", v.BestSAN)
		if v.BestMate > 0 {
			t = fmt.Sprintf("Fine. %s, and it's mate in %d. You owe me a fish.", v.BestSAN, v.BestMate)
		}
		return CatSays{ExprExcited, t, true}
	}
	if v.Turn != v.User {
		if v.LastUser == nil {
			return CatSays{ExprSmug, pick(catLines["waiting"], seed), false}
		}
		if v.LastUser.Pending {
			return CatSays{ExprThinking, pick(catLines["thinking"], seed), false}
		}
		return CatSays{classExpr(v.LastUser.Class), pick(catLines[classKey(v.LastUser.Class)], seed+int(v.LastUser.Class)), false}
	}
	if hintOK {
		switch v.InsightKind {
		case "mate":
			return CatSays{ExprExcited, pick(catLines["mate"], seed), true}
		case "check":
			return CatSays{ExprShocked, pick(catLines["check"], seed), true}
		case "oppbad":
			return CatSays{ExprExcited, pick(catLines["oppbad"], seed), true}
		case "trouble":
			return CatSays{ExprGrumpy, pick(catLines["trouble"], seed), true}
		case "tactic":
			return CatSays{ExprExcited, pick(catLines["tactic"], seed), true}
		default:
			return CatSays{ExprShocked, pick(catLines["critical"], seed), true}
		}
	}
	if v.LastOpp == nil {
		if len(v.Moves) == 0 {
			return CatSays{ExprSmug, pick(catLines["start"], seed), false}
		}
		return CatSays{ExprSmug, pick(catLines["oppsolid"], seed), false}
	}
	if !v.LastOpp.Pending {
		switch v.LastOpp.Class {
		case coach.CMistake, coach.CBlunder, coach.CMiss:
			return CatSays{ExprExcited, pick(catLines["oppbad"], seed), false}
		case coach.CBrilliant, coach.CGreat:
			return CatSays{ExprShocked, pick(catLines["oppgood"], seed), false}
		}
	}
	if v.EvalOK && v.EvalWhite.Mate == 0 {
		cp := v.EvalWhite.CP
		if v.User == chess.Black {
			cp = -cp
		}
		if cp >= 400 {
			return CatSays{ExprHappy, pick(catLines["crushing"], seed), false}
		}
		if cp <= -400 {
			return CatSays{ExprGrumpy, pick(catLines["losing"], seed), false}
		}
	}
	return CatSays{ExprSmug, pick(catLines["oppsolid"], seed), false}
}
