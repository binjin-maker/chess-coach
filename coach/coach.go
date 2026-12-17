package coach

import (
	"strings"
	"sync"
	"time"

	"kibitz/chess"
	"kibitz/engine"
)

type Term int

const (
	TermNone Term = iota
	TermMate
	TermDraw
)

type Analysis struct {
	Depth   int
	Lines   [2]engine.Line
	Reached int
	NPS     int64
	Nodes   int64
}

type Node struct {
	Pos         chess.Position
	Move        chess.Move
	SAN         string
	An          Analysis
	Grade       *Grade
	Terminal    Term
	InBook      bool
	BookName    string
	TurnGuess   bool
	Verify      engine.Line
	VerifyDepth int
	legal       int
}

type Obs struct {
	Cells     [64]chess.Piece
	Certain   [64]bool
	Highlight [64]bool
}

type Event struct {
	Accepted    bool
	Changed     bool
	NewGame     bool
	Pos         chess.Position
	WhiteBottom bool
}

type Settings struct {
	GradeDepth int
	MaxDepth   int
	Hints      bool
}

type Searcher interface {
	Go(fen string, depth, multiPV int, searchMoves []string, info func(engine.Line)) (string, error)
	Stop()
}

type job struct {
	node     *Node
	verify   *Node
	depth    int
	stopped  bool
	resent   bool
	searcher Searcher
}

type Coach struct {
	mu     sync.Mutex
	set    Settings
	book   *Book
	eng    Searcher
	engErr string

	whiteBottom bool
	orientKnown bool
	manual      bool

	nodes  []*Node
	cur    int
	gameID int64

	pendKey    string
	pendCount  int
	pendSince  time.Time
	appliedKey string

	running *job
	wake    chan struct{}
	notify  func()
	now     func() time.Time
}

func New(book *Book, set Settings, notify func()) *Coach {
	c := &Coach{book: book, set: set, wake: make(chan struct{}, 1), notify: notify, whiteBottom: true, now: time.Now}
	go c.analyzer()
	return c
}

func (c *Coach) fire() {
	if c.notify != nil {
		c.notify()
	}
}

func (c *Coach) SetEngine(e Searcher, errText string) {
	c.mu.Lock()
	c.eng = e
	c.engErr = errText
	c.kick()
	c.mu.Unlock()
	c.fire()
}

func (c *Coach) SetSettings(s Settings) {
	c.mu.Lock()
	c.set = s
	c.kick()
	c.mu.Unlock()
	c.fire()
}

func (c *Coach) Settings() Settings {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.set
}

func (c *Coach) Reset() {
	c.mu.Lock()
	c.nodes = nil
	c.cur = 0
	c.pendKey, c.appliedKey, c.pendCount = "", "", 0
	c.kick()
	c.mu.Unlock()
	c.fire()
}

func (c *Coach) Flip() {
	c.mu.Lock()
	c.whiteBottom = !c.whiteBottom
	c.orientKnown = true
	c.manual = true
	c.nodes = nil
	c.cur = 0
	c.pendKey, c.appliedKey, c.pendCount = "", "", 0
	c.kick()
	c.mu.Unlock()
	c.fire()
}

func (c *Coach) WhiteBottom() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.whiteBottom
}

func obsKey(o *Obs) string {
	var sb strings.Builder
	for i := 0; i < 64; i++ {
		if !o.Certain[i] {
			sb.WriteByte('?')
		} else {
			sb.WriteByte(o.Cells[i].Char())
		}
	}
	for i := 0; i < 64; i++ {
		if o.Highlight[i] {
			sb.WriteByte('h')
		} else {
			sb.WriteByte('.')
		}
	}
	return sb.String()
}

func uncertain(o *Obs) int {
	n := 0
	for _, c := range o.Certain {
		if !c {
			n++
		}
	}
	return n
}

func screenSq(i int, wb bool) int {
	r, c := i/8, i%8
	if wb {
		return chess.Sq(c, 7-r)
	}
	return chess.Sq(7-c, r)
}

func matches(p *chess.Position, o *Obs, wb bool, strict bool) bool {
	for i := 0; i < 64; i++ {
		if !o.Certain[i] && !strict {
			continue
		}
		if p.Board[screenSq(i, wb)] != o.Cells[i] {
			return false
		}
	}
	return true
}

func startOrientation(o *Obs) (bool, bool) {
	st := chess.Start()
	for _, wb := range []bool{true, false} {
		if matches(&st, o, wb, true) {
			return wb, true
		}
	}
	return false, false
}

func guessOrientation(o *Obs) bool { return guessScore(o) >= 0 }

func (c *Coach) pickOrientation(o *Obs) bool {
	if c.manual {
		return c.whiteBottom
	}
	g := guessScore(o)
	if !c.orientKnown || g >= 14 || g <= -14 {
		return g >= 0
	}
	return c.whiteBottom
}

func guessScore(o *Obs) float64 {
	score := 0.0
	for i := 0; i < 64; i++ {
		pc := o.Cells[i]
		if pc == chess.Empty {
			continue
		}
		y := float64(i/8) - 3.5
		w := 0.0
		switch pc.Kind() {
		case chess.Pawn:
			w = 1
		case chess.King:
			w = 3
		default:
			w = 0.3
		}
		if pc.Color() == chess.White {
			score += w * y
		} else {
			score -= w * y
		}
	}
	return score
}

func (c *Coach) positionFromObs(o *Obs, wb bool) (chess.Position, bool, bool) {
	var p chess.Position
	p.EP = -1
	p.Fullmove = 1
	for i := 0; i < 64; i++ {
		p.Board[screenSq(i, wb)] = o.Cells[i]
	}
	p.InferCastling()
	user := chess.White
	if !wb {
		user = chess.Black
	}
	turn, known := user, false
	var hl []int
	for i := 0; i < 64; i++ {
		if o.Highlight[i] {
			hl = append(hl, i)
		}
	}
	if len(hl) == 2 {
		a, b := o.Cells[hl[0]], o.Cells[hl[1]]
		var to, from int = -1, -1
		if a != chess.Empty && b == chess.Empty {
			to, from = hl[0], hl[1]
		} else if b != chess.Empty && a == chess.Empty {
			to, from = hl[1], hl[0]
		}
		if to >= 0 {
			mover := o.Cells[to].Color()
			turn, known = mover.Other(), true
			ts, fs := screenSq(to, wb), screenSq(from, wb)
			if o.Cells[to].Kind() == chess.Pawn && chess.File(ts) == chess.File(fs) && abs(chess.Rank(ts)-chess.Rank(fs)) == 2 {
				p.EP = int8((ts + fs) / 2)
			}
		}
	}
	if !known {
		p.Turn = chess.White
		wChk := p.SideInCheck(chess.White)
		bChk := p.SideInCheck(chess.Black)
		switch {
		case wChk && !bChk:
			turn = chess.White
		case bChk && !wChk:
			turn = chess.Black
		}
	}
	p.Turn = turn
	if !p.Valid() {
		p.Turn = turn.Other()
		if !p.Valid() {
			return p, false, false
		}
		known = false
	}
	return p, true, !known
}

func abs(a int) int {
	if a < 0 {
		return -a
	}
	return a
}

func (c *Coach) makeNode(p chess.Position, m chess.Move, san string) *Node {
	n := &Node{Pos: p, Move: m, SAN: san}
	legal := p.LegalMoves()
	n.legal = len(legal)
	if len(legal) == 0 {
		if p.InCheck() {
			n.Terminal = TermMate
		} else {
			n.Terminal = TermDraw
		}
	}
	if c.book != nil {
		n.InBook, n.BookName = c.book.Lookup(&p)
	}
	return n
}

func (c *Coach) Feed(o Obs) Event {
	c.mu.Lock()
	defer c.mu.Unlock()
	if uncertain(&o) > 12 {
		c.pendKey, c.pendCount = "", 0
		return Event{}
	}
	key := obsKey(&o)
	if key != c.pendKey {
		c.pendKey, c.pendCount, c.pendSince = key, 1, c.now()
		return Event{}
	}
	c.pendCount++
	if key == c.appliedKey {
		return Event{Accepted: true, Pos: c.curPos(), WhiteBottom: c.whiteBottom}
	}
	ev := c.apply(&o)
	if ev.Accepted {
		c.appliedKey = key
		ev.Pos = c.curPos()
		ev.WhiteBottom = c.whiteBottom
	}
	if ev.Changed {
		c.regradeAll()
		c.kick()
		go c.fire()
	}
	return ev
}

func (c *Coach) curPos() chess.Position {
	if len(c.nodes) == 0 {
		return chess.Position{}
	}
	return c.nodes[c.cur].Pos
}

func (c *Coach) newRoot(p chess.Position, guess bool) {
	c.gameID = c.now().UnixNano()
	n := c.makeNode(p, chess.Move{}, "")
	n.TurnGuess = guess
	c.nodes = []*Node{n}
	c.cur = 0
}

func (c *Coach) push(m chess.Move) {
	cur := c.nodes[c.cur]
	if c.cur+1 < len(c.nodes) && c.nodes[c.cur+1].Move == m {
		c.cur++
		return
	}
	san := cur.Pos.SAN(m)
	n := c.makeNode(cur.Pos.Make(m), m, san)
	c.nodes = append(c.nodes[:c.cur+1], n)
	c.cur++
}

func (c *Coach) apply(o *Obs) Event {
	if wb, ok := startOrientation(o); ok {
		st := chess.Start()
		if len(c.nodes) > 0 && c.whiteBottom == wb && c.nodes[0].Pos.Placement() == st.Placement() && c.nodes[0].Pos.Turn == chess.White {
			if c.cur != 0 {
				c.cur = 0
				return Event{Accepted: true, Changed: true}
			}
			return Event{Accepted: true}
		}
		c.whiteBottom, c.orientKnown, c.manual = wb, true, false
		c.newRoot(st, false)
		return Event{Accepted: true, Changed: true, NewGame: true}
	}
	if len(c.nodes) == 0 {
		wb := c.pickOrientation(o)
		p, ok, guess := c.positionFromObs(o, wb)
		if !ok && !c.orientKnown {
			wb = !wb
			p, ok, guess = c.positionFromObs(o, wb)
		}
		if !ok {
			return Event{}
		}
		c.whiteBottom = wb
		c.newRoot(p, guess)
		return Event{Accepted: true, Changed: true, NewGame: true}
	}
	wb := c.whiteBottom
	cur := c.nodes[c.cur]
	if matches(&cur.Pos, o, wb, false) {
		return Event{Accepted: true}
	}
	if m, ok := c.findMove(&cur.Pos, o, wb); ok {
		c.push(m)
		return Event{Accepted: true, Changed: true}
	}
	best := -1
	for d := 1; d < len(c.nodes) && best < 0; d++ {
		for _, i := range []int{c.cur - d, c.cur + d} {
			if i >= 0 && i < len(c.nodes) && matches(&c.nodes[i].Pos, o, wb, false) && best < 0 {
				best = i
			}
		}
	}
	if best >= 0 {
		c.cur = best
		return Event{Accepted: true, Changed: true}
	}
	if c.cur >= 1 {
		prev := c.nodes[c.cur-1]
		if m, ok := c.findMove(&prev.Pos, o, wb); ok && m != cur.Move {
			c.cur--
			c.push(m)
			return Event{Accepted: true, Changed: true}
		}
	}
	for _, m1 := range cur.Pos.LegalMoves() {
		mid := cur.Pos.Make(m1)
		if m2, ok := c.findMove(&mid, o, wb); ok {
			c.push(m1)
			c.push(m2)
			return Event{Accepted: true, Changed: true}
		}
	}
	if cur.TurnGuess && c.cur == 0 {
		alt := cur.Pos
		alt.Turn = alt.Turn.Other()
		alt.EP = -1
		if alt.Valid() {
			if m, ok := c.findMove(&alt, o, wb); ok {
				c.newRoot(alt, false)
				c.push(m)
				return Event{Accepted: true, Changed: true}
			}
		}
	}
	diff, missingOnly := diffCertain(&cur.Pos, o, wb)
	if missingOnly && diff <= 2 {
		return Event{Accepted: true}
	}
	if c.premovePreview(&cur.Pos, o, wb) {
		return Event{Accepted: true}
	}
	stable := c.now().Sub(c.pendSince)
	unc := uncertain(o)
	if (diff >= 4 && stable >= 1200*time.Millisecond && unc <= 2) || (diff >= 1 && stable >= 4*time.Second && unc == 0) {
		nwb := c.pickOrientation(o)
		p, ok, guess := c.positionFromObs(o, nwb)
		if ok {
			c.whiteBottom = nwb
			c.newRoot(p, guess)
			return Event{Accepted: true, Changed: true, NewGame: true}
		}
	}
	return Event{}
}

func diffCertain(p *chess.Position, o *Obs, wb bool) (int, bool) {
	diff := 0
	missingOnly := true
	for i := 0; i < 64; i++ {
		if !o.Certain[i] {
			continue
		}
		have := p.Board[screenSq(i, wb)]
		if have == o.Cells[i] {
			continue
		}
		diff++
		if !(have != chess.Empty && o.Cells[i] == chess.Empty) {
			missingOnly = false
		}
	}
	return diff, missingOnly
}

func (c *Coach) premovePreview(p *chess.Position, o *Obs, wb bool) bool {
	q := *p
	q.Turn = q.Turn.Other()
	q.EP = -1
	if q.SideInCheck(q.Turn.Other()) {
		return false
	}
	for _, m := range q.LegalMoves() {
		n := q.Make(m)
		if matches(&n, o, wb, false) {
			return true
		}
	}
	return false
}

func certainAt(o *Obs, sq int, wb bool) bool {
	f, r := chess.File(sq), chess.Rank(sq)
	if wb {
		return o.Certain[(7-r)*8+f]
	}
	return o.Certain[r*8+7-f]
}

func (c *Coach) findMove(p *chess.Position, o *Obs, wb bool) (chess.Move, bool) {
	var cands []chess.Move
	for _, m := range p.LegalMoves() {
		if !certainAt(o, int(m.From), wb) || !certainAt(o, int(m.To), wb) {
			continue
		}
		n := p.Make(m)
		if matches(&n, o, wb, false) {
			cands = append(cands, m)
		}
	}
	if len(cands) == 1 {
		return cands[0], true
	}
	if len(cands) > 1 {
		var strict []chess.Move
		for _, m := range cands {
			n := p.Make(m)
			if matches(&n, o, wb, true) {
				strict = append(strict, m)
			}
		}
		if len(strict) == 1 {
			return strict[0], true
		}
	}
	return chess.Move{}, false
}

func (c *Coach) kick() {
	select {
	case c.wake <- struct{}{}:
	default:
	}
	if c.running != nil && !c.running.stopped {
		top := c.nextJob()
		if top == nil || top.node != c.running.node || top.depth != c.running.depth || top.verify != c.running.verify {
			c.running.stopped = true
			if c.running.searcher != nil {
				c.running.searcher.Stop()
			}
		}
	}
}

func (c *Coach) need(n *Node, d int) bool {
	return n.Terminal == TermNone && n.An.Depth < d && n.An.Reached < d
}

func playedIsTop(P, N *Node) bool {
	played := N.Move.UCI()
	l1, l2 := P.An.Lines[0], P.An.Lines[1]
	if len(l1.PV) > 0 && l1.PV[0] == played {
		return true
	}
	return len(l2.PV) > 0 && l2.PV[0] == played && l2.Depth >= l1.Depth-1
}

func (c *Coach) verifyDepth(P *Node) int {
	d := P.An.Depth
	if d > 20 {
		d = 20
	}
	if d < c.set.GradeDepth {
		d = c.set.GradeDepth
	}
	return d
}

func (c *Coach) needVerify(P, N *Node) bool {
	if N.Terminal != TermNone || N.InBook || N.Grade != nil || P.An.Depth == 0 || len(P.An.Lines[0].PV) == 0 {
		return false
	}
	if playedIsTop(P, N) {
		return false
	}
	return N.VerifyDepth == 0
}

func (c *Coach) nextJob() *job {
	if len(c.nodes) == 0 || c.eng == nil {
		return nil
	}
	gd := c.set.GradeDepth
	C := c.nodes[c.cur]
	pending := func(i int) *job {
		P, N := c.nodes[i-1], c.nodes[i]
		if N.Grade != nil || N.InBook {
			return nil
		}
		if c.need(P, gd) {
			return &job{node: P, depth: gd}
		}
		if c.needVerify(P, N) {
			return &job{node: P, verify: N, depth: c.verifyDepth(P)}
		}
		return nil
	}
	if c.cur >= 1 {
		if j := pending(c.cur); j != nil {
			return j
		}
	}
	if c.need(C, gd) {
		return &job{node: C, depth: gd}
	}
	for i := c.cur - 1; i >= 1 && i >= c.cur-8; i-- {
		if j := pending(i); j != nil {
			return j
		}
	}
	if c.need(C, c.set.MaxDepth) {
		return &job{node: C, depth: c.set.MaxDepth}
	}
	return nil
}

func (c *Coach) analyzer() {
	for {
		c.mu.Lock()
		j := c.nextJob()
		if j == nil {
			c.running = nil
			c.mu.Unlock()
			<-c.wake
			continue
		}
		j.searcher = c.eng
		c.running = j
		node, depth, eng, vn := j.node, j.depth, c.eng, j.verify
		fen := node.Pos.FEN()
		multi := 2
		var moves []string
		if vn != nil {
			multi = 1
			moves = []string{vn.Move.UCI()}
		}
		c.mu.Unlock()
		_, err := eng.Go(fen, depth, multi, moves, func(l engine.Line) {
			c.mu.Lock()
			if j.stopped && !j.resent {
				j.resent = true
				eng.Stop()
			}
			if vn != nil {
				if l.MultiPV == 1 && l.Depth >= vn.Verify.Depth && len(l.PV) > 0 && l.PV[0] == vn.Move.UCI() {
					vn.Verify = l
				}
			} else {
				c.applyLine(node, l)
			}
			c.mu.Unlock()
			if vn == nil {
				c.fire()
			}
		})
		c.mu.Lock()
		if err != nil {
			if c.eng == eng {
				c.eng = nil
				c.engErr = err.Error()
			}
			c.running = nil
			c.mu.Unlock()
			c.fire()
			continue
		}
		if !j.stopped {
			if vn != nil {
				vn.VerifyDepth = depth
			} else if node.An.Reached < depth {
				node.An.Reached = depth
			}
		}
		c.running = nil
		c.regradeAll()
		c.mu.Unlock()
		c.fire()
	}
}

func (c *Coach) applyLine(n *Node, l engine.Line) {
	idx := l.MultiPV - 1
	if idx < 0 || idx > 1 {
		return
	}
	if l.Depth < n.An.Lines[idx].Depth {
		return
	}
	n.An.Lines[idx] = l
	if idx == 0 {
		n.An.Depth = l.Depth
		n.An.NPS = l.NPS
		n.An.Nodes = l.Nodes
		if len(n.An.Lines[1].PV) > 0 && n.An.Lines[1].Depth < l.Depth-1 {
			n.An.Lines[1] = engine.Line{}
		}
	}
	for i, x := range c.nodes {
		if x == n {
			c.gradeNode(i)
			if i+1 < len(c.nodes) {
				c.gradeNode(i + 1)
			}
			break
		}
	}
}

func (c *Coach) regradeAll() {
	for i := 1; i < len(c.nodes); i++ {
		c.gradeNode(i)
	}
}

func (c *Coach) gradeNode(i int) {
	if i <= 0 || i >= len(c.nodes) {
		return
	}
	N, P := c.nodes[i], c.nodes[i-1]
	if N.Grade != nil {
		return
	}
	gd := c.set.GradeDepth
	opening := ""
	for k := i; k >= 0; k-- {
		if c.nodes[k].BookName != "" {
			opening = c.nodes[k].BookName
			break
		}
	}
	if N.InBook {
		N.Grade = &Grade{Class: CBook, Mover: P.Pos.Turn, Accuracy: 100, Text: "Book move."}
		if opening != "" {
			N.Grade.Text = "Theory · " + opening
		}
		return
	}
	pReady := P.An.Depth >= gd || (P.An.Reached >= gd && P.An.Depth > 0)
	if !pReady || len(P.An.Lines[0].PV) == 0 {
		return
	}
	played := N.Move.UCI()
	l1, l2 := P.An.Lines[0], P.An.Lines[1]
	var after engine.Line
	switch {
	case N.Terminal != TermNone:
	case l1.PV[0] == played:
		after = l1
	case len(l2.PV) > 0 && l2.PV[0] == played && l2.Depth >= l1.Depth-1:
		after = l2
	case N.VerifyDepth > 0 && len(N.Verify.PV) > 0:
		after = N.Verify
	default:
		return
	}
	var prevOpp *Grade
	if i >= 2 {
		prevOpp = c.nodes[i-1].Grade
	}
	var PP *Node
	if i >= 2 {
		PP = c.nodes[i-2]
	}
	N.Grade = computeGrade(gradeInput{PP: PP, P: P, N: N, After: after, PrevOpp: prevOpp, LegalCount: P.legal, OpeningName: opening})
}

type MoveView struct {
	Ply     int
	Number  int
	SAN     string
	Color   chess.Color
	Class   Class
	Text    string
	Fact    string
	Pending bool
}

type View struct {
	Active      bool
	WhiteBottom bool
	User        chess.Color
	Turn        chess.Color
	EvalWhite   engine.Score
	EvalOK      bool
	Depth       int
	NPS         int64
	Terminal    Term
	InCheck     bool
	LastUser    *MoveView
	LastOpp     *MoveView
	Insight     string
	Opening     string
	AccUser     float64
	AccOpp      float64
	NUser, NOpp int
	CountUser   [ClassCount]int
	CountOpp    [ClassCount]int
	Moves       []MoveView
	Cur         int
	EngineErr   string
	EngineOK    bool
	Thinking    bool
	FEN         string
	BestSAN     string
	BestMate    int
	InsightKind string
	BestUCI     string
	BestFrom    int
	BestTo      int
	BestKind    int
	BestPromo   int
	EloUser     int
	EloOpp      int
	GameID      int64
}

func (c *Coach) Snapshot() View {
	c.mu.Lock()
	defer c.mu.Unlock()
	v := View{WhiteBottom: c.whiteBottom, EngineErr: c.engErr, EngineOK: c.eng != nil}
	v.User = chess.White
	if !c.whiteBottom {
		v.User = chess.Black
	}
	if len(c.nodes) == 0 {
		return v
	}
	v.Active = true
	C := c.nodes[c.cur]
	v.FEN = C.Pos.FEN()
	v.Turn = C.Pos.Turn
	v.Terminal = C.Terminal
	v.InCheck = C.Pos.InCheck()
	v.Cur = c.cur
	v.GameID = c.gameID
	v.Thinking = c.running != nil
	switch C.Terminal {
	case TermMate:
		v.EvalOK = true
		v.EvalWhite = engine.Score{Mate: 1}
		if C.Pos.Turn == chess.White {
			v.EvalWhite = engine.Score{Mate: -1}
		}
	case TermDraw:
		v.EvalOK = true
	default:
		if C.An.Depth > 0 {
			v.EvalOK = true
			s := C.An.Lines[0].Score
			if C.Pos.Turn == chess.Black {
				s = s.Neg()
			}
			v.EvalWhite = s
			v.Depth = C.An.Depth
			v.NPS = C.An.NPS
		}
	}
	num := 1
	if c.nodes[0].Pos.Fullmove > 1 {
		num = c.nodes[0].Pos.Fullmove
	}
	var accU, accO []float64
	for i := 1; i < len(c.nodes); i++ {
		n := c.nodes[i]
		mover := c.nodes[i-1].Pos.Turn
		mv := MoveView{Ply: i, SAN: n.SAN, Color: mover, Number: c.nodes[i-1].Pos.Fullmove}
		if num > 1 && c.nodes[0].Pos.Fullmove <= 1 {
			mv.Number = c.nodes[i-1].Pos.Fullmove
		}
		if n.Grade != nil {
			mv.Class = n.Grade.Class
			if mover == v.User {
				mv.Text = n.Grade.Text
				switch n.Grade.Class {
				case CGood, CInaccuracy, CMistake, CMiss, CBlunder:
					mv.Fact = YouText(n.Grade.Text)
				}
			} else {
				mv.Text = OpponentText(n.Grade)
				mv.Fact = TheyText(n.Grade.Text)
			}
		} else {
			mv.Pending = true
		}
		v.Moves = append(v.Moves, mv)
		if i > c.cur {
			continue
		}
		if mover == v.User {
			m := mv
			v.LastUser = &m
		} else {
			m := mv
			v.LastOpp = &m
		}
		if n.Grade != nil && n.Grade.Class != CBook && n.Grade.Class != CForced {
			if mover == v.User {
				accU = append(accU, n.Grade.Accuracy)
				v.CountUser[n.Grade.Class]++
			} else {
				accO = append(accO, n.Grade.Accuracy)
				v.CountOpp[n.Grade.Class]++
			}
		} else if n.Grade != nil {
			if mover == v.User {
				v.CountUser[n.Grade.Class]++
			} else {
				v.CountOpp[n.Grade.Class]++
			}
		}
	}
	v.AccUser, v.NUser = gameAccuracy(accU), len(accU)
	v.AccOpp, v.NOpp = gameAccuracy(accO), len(accO)
	v.EloUser = EstimateElo(v.AccUser, v.NUser)
	v.EloOpp = EstimateElo(v.AccOpp, v.NOpp)
	for k := c.cur; k >= 0; k-- {
		if c.nodes[k].BookName != "" {
			v.Opening = c.nodes[k].BookName
			break
		}
	}
	if C.Terminal == TermNone && C.Pos.Turn == v.User && C.An.Depth > 0 && len(C.An.Lines[0].PV) > 0 {
		if m, ok := C.Pos.ParseUCI(C.An.Lines[0].PV[0]); ok {
			v.BestSAN = C.Pos.SAN(m)
			v.BestUCI = m.UCI()
			v.BestFrom, v.BestTo = int(m.From), int(m.To)
			v.BestKind = C.Pos.Board[m.From].Kind()
			v.BestPromo = int(m.Promo)
			if C.An.Lines[0].Score.Mate > 0 {
				v.BestMate = C.An.Lines[0].Score.Mate
			}
		}
	}
	if c.set.Hints && C.Terminal == TermNone && C.Pos.Turn == v.User && C.An.Depth >= c.set.GradeDepth {
		var prev *Node
		if c.cur >= 1 {
			prev = c.nodes[c.cur-1]
		}
		v.Insight, v.InsightKind = c.insight(prev, C, v.LastOpp)
	}
	return v
}

func gameAccuracy(a []float64) float64 {
	if len(a) == 0 {
		return 0
	}
	var sum, hsum float64
	for _, x := range a {
		sum += x
		if x < 1 {
			x = 1
		}
		hsum += 1 / x
	}
	mean := sum / float64(len(a))
	harm := float64(len(a)) / hsum
	return (mean + harm) / 2
}

func (c *Coach) insight(prev, C *Node, lastOpp *MoveView) (string, string) {
	if C.legal <= 1 {
		return "", ""
	}
	l1, l2 := C.An.Lines[0], C.An.Lines[1]
	if l1.Score.Mate > 0 {
		return "Forced mate available!", "mate"
	}
	if C.Pos.InCheck() {
		return "You're in check!", "check"
	}
	if lastOpp != nil && lastOpp.Class.Bad() {
		return "They slipped — punish it!", "oppbad"
	}
	if l1.Score.Mate < 0 {
		return "They have mate — defend!", "trouble"
	}
	w1 := WinPct(l1.Score)
	if w1 <= 25 {
		return "Tough spot — find a defense", "trouble"
	}
	if len(l1.PV) == 0 {
		return "", ""
	}
	first, ok := C.Pos.ParseUCI(l1.PV[0])
	if !ok || (prev != nil && isObvious(prev, C, first)) || (prev == nil && first.Flags&chess.FlagCapture != 0 && C.Pos.SEE(first) >= 200) {
		return "", ""
	}
	if len(l2.PV) > 0 && l2.Depth >= l1.Depth-1 && w1-WinPct(l2.Score) >= 15 {
		if w1 >= 60 {
			return "One move keeps your edge", "critical"
		}
		return "Only one good move here", "critical"
	}
	sw, _ := lineSwing(C.Pos, l1.PV, C.Pos.Turn, 9)
	if prev != nil {
		sw += balance(&C.Pos, C.Pos.Turn) - balance(&prev.Pos, C.Pos.Turn)
	}
	if sw >= 200 {
		return "There's a tactic here!", "tactic"
	}
	return "", ""
}
