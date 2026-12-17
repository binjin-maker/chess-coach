package coach

import (
	"math"
	"strings"
)

func EstimateElo(acc float64, n int) int {
	if n < 4 {
		return 0
	}
	x := (acc - 40) / 58
	if x < 0 {
		x = 0
	}
	if x > 1 {
		x = 1
	}
	raw := 3000 * math.Pow(x, 1.6)
	w := float64(n) / float64(n+6)
	e := 1400 + (raw-1400)*w
	e = math.Max(100, math.Min(3200, e))
	return int(math.Round(e/25) * 25)
}

func lowerFirst(s string) string {
	if s == "" {
		return s
	}
	return strings.ToLower(s[:1]) + s[1:]
}

func YouText(t string) string {
	switch {
	case t == "":
		return ""
	case strings.HasPrefix(t, "Missed"):
		return "You " + lowerFirst(t)
	case strings.HasPrefix(t, "Hangs"), strings.HasPrefix(t, "Loses"), strings.HasPrefix(t, "Allows"),
		strings.HasPrefix(t, "Throws"), strings.HasPrefix(t, "Gives"), strings.HasPrefix(t, "Lets"),
		strings.HasPrefix(t, "Puts"), strings.HasPrefix(t, "Makes"):
		return "That " + lowerFirst(t)
	}
	return t
}

var theyPrefixes = []struct{ from, to string }{
	{"Hangs your ", "They hung their "},
	{"Loses your ", "That loses their "},
	{"Loses material", "That loses them material"},
	{"Allows a forced mate in ", "That gives us a forced mate in "},
	{"Missed a forced mate", "They missed a forced mate"},
	{"Missed a chance to win material", "They missed a chance to win material"},
	{"Missed the chance to punish their mistake", "They missed the chance to punish your mistake"},
	{"Throws away a winning position", "They threw away a winning position"},
	{"Gives away your advantage", "They gave away their advantage"},
	{"Lets your opponent take over", "That lets us take over"},
	{"Gives back some of your advantage", "They gave back some of their advantage"},
	{"Lets a big chunk of your advantage slip", "They let a big chunk of their advantage slip"},
	{"Puts you on the back foot", "That puts them on the back foot"},
	{"A slightly better plan was available", "They had a slightly better plan"},
	{"Makes a tough position even harder", "That makes their position even worse"},
	{"Stalemate — that throws away the win", "Stalemate — they threw away the win"},
}

func TheyText(t string) string {
	for _, p := range theyPrefixes {
		if strings.HasPrefix(t, p.from) {
			return p.to + t[len(p.from):]
		}
	}
	return ""
}
