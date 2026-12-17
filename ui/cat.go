package ui

import (
	"fmt"
	"image/color"
	"math"
	"strings"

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
	catMouthIn = rgb(0x7A2E33)
	catTongue  = rgb(0xE8747C)
)

type CatPose struct {
	Blink bool
	Talk  bool
	Ear   int
	Pop   float64
}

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
	c.CatPosed(cx, cy, r, expr, CatPose{})
}

func (c *Canvas) CatPosed(cx, cy, r float64, expr int, p CatPose) {
	c.Circle(cx, cy, r, rgb(0x243246))
	c.RoundRectOutline(cx-r, cy-r, 2*r, 2*r, r, r*0.05, rgb(0x34486A))
	if p.Pop > 0 && p.Pop < 1 {
		r *= 1 + 0.07*math.Sin(math.Pi*p.Pop)
	}
	s := r / 40
	hx, hy := cx, cy+2*s
	if p.Talk {
		hy -= 0.8 * s
	}
	lt := [2]float64{hx - 22*s, hy - 33*s}
	rt := [2]float64{hx + 22*s, hy - 33*s}
	if p.Ear == 1 {
		lt = [2]float64{hx - 27*s, hy - 29*s}
	} else if p.Ear == 2 {
		rt = [2]float64{hx + 27*s, hy - 29*s}
	}
	c.Poly([][2]float64{{hx - 25*s, hy - 6*s}, lt, {hx - 6*s, hy - 20*s}}, catFur)
	c.Poly([][2]float64{{hx + 25*s, hy - 6*s}, rt, {hx + 6*s, hy - 20*s}}, catFur)
	c.Poly([][2]float64{{hx - 21*s, hy - 11*s}, {lt[0] + 1.5*s, lt[1] + 6*s}, {hx - 10*s, hy - 18*s}}, catEarIn)
	c.Poly([][2]float64{{hx + 21*s, hy - 11*s}, {rt[0] - 1.5*s, rt[1] + 6*s}, {hx + 10*s, hy - 18*s}}, catEarIn)
	c.ellipse(hx, hy, 27*s, 23*s, catFur)
	c.Poly([][2]float64{{hx - 27*s, hy + 2*s}, {hx - 33*s, hy + 8*s}, {hx - 25*s, hy + 10*s}}, catFur)
	c.Poly([][2]float64{{hx + 27*s, hy + 2*s}, {hx + 33*s, hy + 8*s}, {hx + 25*s, hy + 10*s}}, catFur)
	for i := -1; i <= 1; i++ {
		x := hx + float64(i)*6*s
		c.RoundRect(x-1.6*s, hy-21*s, 3.2*s, 8*s-math.Abs(float64(i))*2.5*s, 1.6*s, catStripe)
	}
	c.Rect(hx-26*s, hy-2*s, 5*s, 2*s, catStripe)
	c.Rect(hx+21*s, hy-2*s, 5*s, 2*s, catStripe)
	ty := hy + 27*s
	c.Poly([][2]float64{{hx, ty}, {hx - 13*s, ty - 7*s}, {hx - 13*s, ty + 7*s}}, catTie)
	c.Poly([][2]float64{{hx, ty}, {hx + 13*s, ty - 7*s}, {hx + 13*s, ty + 7*s}}, catTie)
	c.Circle(hx, ty, 3.6*s, catTieKnot)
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
	if p.Blink {
		for _, side := range []float64{-1, 1} {
			c.Polyline(arcPts(hx+side*ex, ey, 5.2*s, 2.4*s, math.Pi*0.1, math.Pi*0.9, 10), lw, catPupil)
		}
	}
	mouth := func() {}
	switch expr {
	case ExprHappy:
		if !p.Blink {
			for _, side := range []float64{-1, 1} {
				c.Polyline(arcPts(hx+side*ex, ey+2*s, 5*s, 4*s, math.Pi*1.05, math.Pi*1.95, 10), lw, catPupil)
			}
		}
		mouth = func() {
			c.Polyline(arcPts(hx-3.5*s, hy+9*s, 3.5*s, 3*s, 0.1, math.Pi-0.1, 8), 1.3*s, catPupil)
			c.Polyline(arcPts(hx+3.5*s, hy+9*s, 3.5*s, 3*s, 0.1, math.Pi-0.1, 8), 1.3*s, catPupil)
		}
	case ExprShocked:
		if !p.Blink {
			for _, side := range []float64{-1, 1} {
				c.ellipse(hx+side*ex, ey, 6.2*s, 6.8*s, rgb(0xFFFFFF))
				c.Circle(hx+side*ex, ey+0.5*s, 2.1*s, catPupil)
			}
		}
		mouth = func() { c.ellipse(hx, hy+13*s, 3.2*s, 4*s, catMouthIn) }
	case ExprGrumpy:
		if !p.Blink {
			for _, side := range []float64{-1, 1} {
				c.ellipse(hx+side*ex, ey+1*s, 5.6*s, 4.6*s, catIris)
				c.ellipse(hx+side*ex, ey+1.5*s, 1.6*s, 3.6*s, catPupil)
				c.Poly([][2]float64{{hx + side*(ex-7*s), ey - 6*s}, {hx + side*(ex+7*s), ey - 6*s}, {hx + side*(ex+7*s), ey - 0.5*s}, {hx + side*(ex-7*s), ey + 1.8*s}}, catFur)
				c.Line(hx+side*(ex-6.5*s), ey+1.4*s, hx+side*(ex+6.5*s), ey-0.6*s, lw, catPupil)
			}
		}
		mouth = func() { c.Line(hx-4*s, hy+11.5*s, hx+4*s, hy+11.5*s, 1.3*s, catPupil) }
	case ExprExcited:
		if !p.Blink {
			for _, side := range []float64{-1, 1} {
				c.ellipse(hx+side*ex, ey, 6.4*s, 6.8*s, catIris)
				c.ellipse(hx+side*ex, ey+0.4*s, 3.6*s, 5*s, catPupil)
				c.Circle(hx+side*ex-1.8*s, ey-2.4*s, 1.6*s, rgb(0xFFFFFF))
				c.Circle(hx+side*ex+1.6*s, ey+1.8*s, 0.8*s, rgb(0xFFFFFF))
			}
		}
		mouth = func() {
			c.Poly(append(arcPts(hx, hy+9.5*s, 5*s, 5*s, 0, math.Pi, 10), [2]float64{hx - 5*s, hy + 9.5*s}), catMouthIn)
		}
	case ExprThinking:
		if !p.Blink {
			for _, side := range []float64{-1, 1} {
				c.ellipse(hx+side*ex, ey, 5.6*s, 5.4*s, catIris)
				c.ellipse(hx+side*ex+2.2*s, ey-1.6*s, 1.7*s, 3.4*s, catPupil)
			}
		}
		mouth = func() {
			c.Polyline([][2]float64{{hx - 3.5*s, hy + 11.5*s}, {hx, hy + 10.5*s}, {hx + 4*s, hy + 12*s}}, 1.3*s, catPupil)
		}
	default:
		if !p.Blink {
			for _, side := range []float64{-1, 1} {
				c.ellipse(hx+side*ex, ey+0.5*s, 5.8*s, 5.2*s, catIris)
				c.ellipse(hx+side*ex, ey+1*s, 1.6*s, 4*s, catPupil)
				c.Poly([][2]float64{{hx + side*(ex-7*s), ey - 6.5*s}, {hx + side*(ex+7*s), ey - 6.5*s}, {hx + side*(ex+7*s), ey - 0.6*s}, {hx + side*(ex-7*s), ey - 0.6*s}}, catFur)
				c.Line(hx+side*(ex-6*s), ey-0.6*s, hx+side*(ex+6*s), ey-0.6*s, lw, catFurDark)
			}
		}
		mouth = func() {
			c.Polyline(arcPts(hx-3.5*s, hy+9.5*s, 3.5*s, 2.6*s, 0.15, math.Pi-0.15, 8), 1.3*s, catPupil)
			c.Polyline(arcPts(hx+3.5*s, hy+9.5*s, 3.5*s, 2.6*s, 0.15, math.Pi-0.6, 8), 1.3*s, catPupil)
		}
	}
	if p.Talk {
		c.ellipse(hx, hy+12*s, 3.6*s, 3.4*s, catMouthIn)
		c.ellipse(hx, hy+13.8*s, 2.2*s, 1.3*s, catTongue)
	} else {
		mouth()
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
	"start":      {"Fresh board. Try not to knock any pieces off the table. That's my job.", "New game. I cancelled two naps for this. Make it worth it.", "Okay, let's play. I'll be watching. Closely. With judgment."},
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
	"draw":       {"Stalemate?! Nobody gets the fish. Unacceptable.", "A draw. I'm hiding under the bed about it."},
	"thinking":   {"Hmm, let me look at that move...", "Calculating. Don't rush me. I'm a cat.", "Checking with Stockfish and my whiskers..."},
	"oppbad":     {"Psst. Your opponent just slipped. Pounce!", "They messed up. I can smell it from here.", "Their last move? Big mistake. Go make them pay."},
	"oppgood":    {"Your opponent has claws. Be careful here.", "Ooh, strong move from them. Stay sharp."},
	"oppmeh":     {"Meh. A little sloppy from them.", "They wobbled a bit there. Keep pushing."},
	"oppbook":    {"Book move from them. They've done their homework.", "They're still in theory. Fancy."},
	"oppsolid":   {"Solid move from them. Your turn. Think, don't rush.", "Fair move by them. Show them who runs this house.", "Their move was fine. Yours should be better."},
	"mate":       {"I smell checkmate. It's in there. Find it.", "There's a forced mate. My tail is going crazy."},
	"check":      {"Check! Don't panic. Okay, panic a little. Then move.", "You're in check. Block it, take it, or run. Choose wisely.", "Check! Even I'd stop napping for this one."},
	"trouble":    {"This is bad. Vet-visit bad. Let's find the toughest defense.", "We're losing, but cats land on their feet. Make it hard for them.", "Rough spot. Dig your claws in and don't give up."},
	"critical":   {"Careful. Only one move holds here. No pressure. Lots of pressure.", "This is a big moment. One good move, a pile of bad ones."},
	"tactic":     {"There's a tactic on the board. My whiskers are twitching.", "Something juicy is hiding here. Hunt it down."},
	"waiting":    {"Their turn. I'll just sit on your keyboard while we wait.", "Waiting... I'm very patient. That's a lie."},
	"fish":       {"Fine, fine. Follow the arrow. You owe me a fish.", "Okay, okay. Follow the arrow. That's one fish you owe me.", "Since you asked nicely. Follow the arrow."},
	"idle":       {"Open a board and I'll start judging. Lovingly."},
}

type CatSays struct {
	Expr int
	Text string
	Hint bool
	Key  string
}

type CatCtx struct {
	HintOK   bool
	Revealed bool
	Auto     bool
	Arrow    bool
	GradeOpp bool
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

func userScore(v coach.View) (cp, mate int) {
	s := v.EvalWhite
	if v.User == chess.Black {
		return -s.CP, -s.Mate
	}
	return s.CP, s.Mate
}

func EvalSpeech(v coach.View) string {
	if !v.EvalOK || v.Terminal != coach.TermNone {
		return ""
	}
	cp, mate := userScore(v)
	switch {
	case mate > 0:
		return fmt.Sprintf("Stockfish sees mate in %d for us!", mate)
	case mate < 0:
		return fmt.Sprintf("Stockfish sees mate in %d for them. Yikes.", -mate)
	}
	a := math.Abs(float64(cp)) / 100
	switch {
	case cp >= 300:
		return fmt.Sprintf("Stockfish has us up %.1f. Winning!", a)
	case cp >= 70:
		return fmt.Sprintf("Stockfish has us up %.1f.", a)
	case cp > -70:
		return "Stockfish calls it about even."
	case cp > -300:
		return fmt.Sprintf("Stockfish has them up %.1f.", a)
	}
	return fmt.Sprintf("Stockfish has them up %.1f. Ouch.", a)
}

func MoveWords(v coach.View) string {
	if v.BestUCI == "" {
		return ""
	}
	if v.BestKind == chess.King && (v.BestTo-v.BestFrom == 2 || v.BestFrom-v.BestTo == 2) {
		if v.BestTo > v.BestFrom {
			return "Castle kingside"
		}
		return "Castle queenside"
	}
	name := chess.KindNames[v.BestKind]
	if name == "" {
		name = "piece"
	}
	t := strings.ToUpper(name[:1]) + name[1:] + " " + chess.SqName(v.BestFrom) + " to " + chess.SqName(v.BestTo)
	if v.BestPromo > 0 && v.BestPromo < len(chess.KindNames) {
		t += ", make a " + chess.KindNames[v.BestPromo]
	}
	return t
}

func MoveSentence(v coach.View) string {
	w := MoveWords(v)
	if strings.HasPrefix(w, "Castle") {
		return w + "."
	}
	if v.BestKind <= 0 || v.BestKind >= len(chess.KindNames) {
		return "Play " + w + "."
	}
	t := "Move your " + chess.KindNames[v.BestKind] + " from " + chess.SqName(v.BestFrom) + " to " + chess.SqName(v.BestTo)
	if v.BestPromo > 0 && v.BestPromo < len(chess.KindNames) {
		t += " and make a " + chess.KindNames[v.BestPromo]
	}
	return t + "."
}

func join(parts ...string) string {
	out := []string{}
	for _, p := range parts {
		if p != "" {
			out = append(out, p)
		}
	}
	return strings.Join(out, " ")
}

func endSummary(v coach.View) string {
	if v.NUser < 4 {
		return ""
	}
	if v.EloUser > 0 {
		return fmt.Sprintf("You played %.0f%% accurate, like a %d.", v.AccUser, v.EloUser)
	}
	return fmt.Sprintf("You played %.0f%% accurate.", v.AccUser)
}

func hintSpeech(kind string) (string, int) {
	switch kind {
	case "mate":
		return "mate", ExprExcited
	case "check":
		return "check", ExprShocked
	case "oppbad":
		return "oppbad", ExprExcited
	case "trouble":
		return "trouble", ExprGrumpy
	case "tactic":
		return "tactic", ExprExcited
	}
	return "critical", ExprShocked
}

func CatLine(v coach.View, x CatCtx) CatSays {
	if !v.Active {
		return CatSays{ExprSmug, pick(catLines["idle"], 0), false, "idle"}
	}
	seed := (v.Cur + 1) / 2
	key := fmt.Sprintf("%d|", v.Cur)
	switch v.Terminal {
	case coach.TermMate:
		if v.Turn == v.User {
			return CatSays{ExprGrumpy, join(pick(catLines["loss"], seed), endSummary(v)), false, key + "loss"}
		}
		return CatSays{ExprHappy, join(pick(catLines["win"], seed), endSummary(v)), false, key + "win"}
	case coach.TermDraw:
		return CatSays{ExprShocked, join(pick(catLines["draw"], seed), endSummary(v)), false, key + "draw"}
	}
	if v.Turn != v.User {
		if v.LastUser == nil {
			return CatSays{ExprSmug, join(pick(catLines["waiting"], seed), EvalSpeech(v)), false, key + "wait"}
		}
		if v.LastUser.Pending {
			return CatSays{ExprThinking, pick(catLines["thinking"], seed), false, key + "pend"}
		}
		cl := v.LastUser.Class
		extra := v.LastUser.Fact
		if cl == coach.CBook && v.Opening != "" {
			extra = "This is the " + v.Opening + "."
		}
		return CatSays{classExpr(cl), join(pick(catLines[classKey(cl)], seed+int(cl)), extra, EvalSpeech(v)), false, key + "g" + classKey(cl)}
	}
	fact := ""
	if v.LastOpp != nil && !v.LastOpp.Pending && x.GradeOpp {
		fact = v.LastOpp.Fact
	}
	if x.HintOK {
		hk, ex := hintSpeech(v.InsightKind)
		mate := ""
		if v.BestMate > 0 {
			mate = fmt.Sprintf("It's mate in %d.", v.BestMate)
		}
		if x.Revealed {
			how := "Follow the arrow."
			if !x.Arrow {
				how = MoveSentence(v)
			}
			if x.Auto {
				return CatSays{ExprExcited, join(pick(catLines[hk], seed), how, mate), true, key + "auto" + v.InsightKind}
			}
			t := pick(catLines["fish"], seed)
			if !x.Arrow {
				t = "Fine, fine. " + how + " You owe me a fish."
			}
			return CatSays{ExprExcited, join(t, mate), true, key + "rev"}
		}
		return CatSays{ex, join(pick(catLines[hk], seed), fact, EvalSpeech(v)), true, key + "hint" + v.InsightKind}
	}
	if v.LastOpp == nil {
		return CatSays{ExprSmug, pick(catLines["start"], seed), false, key + "start"}
	}
	if v.LastOpp.Pending || !x.GradeOpp {
		return CatSays{ExprSmug, join(pick(catLines["oppsolid"], seed), EvalSpeech(v)), false, key + "opp"}
	}
	expr, lk := ExprSmug, "oppsolid"
	switch v.LastOpp.Class {
	case coach.CMistake, coach.CBlunder, coach.CMiss:
		expr, lk = ExprExcited, "oppbad"
	case coach.CBrilliant, coach.CGreat:
		expr, lk = ExprShocked, "oppgood"
	case coach.CInaccuracy:
		lk = "oppmeh"
	case coach.CBook:
		lk = "oppbook"
	}
	if lk == "oppsolid" || lk == "oppbook" {
		if cp, mate := userScore(v); v.EvalOK && (mate > 0 || (mate == 0 && cp >= 400)) {
			expr = ExprHappy
		} else if v.EvalOK && (mate < 0 || (mate == 0 && cp <= -400)) {
			expr = ExprGrumpy
		}
	}
	return CatSays{expr, join(pick(catLines[lk], seed), fact, EvalSpeech(v)), false, key + lk}
}
