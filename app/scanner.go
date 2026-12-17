package app

import (
	"fmt"
	"image"
	"sync"
	"time"

	"kibitz/chess"
	"kibitz/coach"
	"kibitz/vision"
)

type Capturer interface {
	Screen() image.Rectangle
	Capture(r image.Rectangle) (*vision.Frame, error)
}

type Scanner struct {
	cap     Capturer
	coach   *coach.Coach
	store   *SetStore
	builtin []byte
	Notify  func()
	OnFound func(r image.Rectangle)

	mu       sync.Mutex
	board    vision.Board
	locked   bool
	paused   bool
	findReq  bool
	roi      *image.Rectangle
	learnReq bool
	resetReq bool
	status   string
	kind     int
	detail   string
	toast    string
	toastTil time.Time

	setIdx    int
	misses    int
	lastFull  time.Time
	lastSeen  time.Time
	goodOnce  bool
	lastHash  uint64
	sameCount int
	lastObs   coach.Obs
	haveObs   bool

	guard guardState
	ov    *Overlay
}

type guardState struct {
	id      int
	cells   []int
	since   time.Time
	active  bool
	hits    int
	tripped bool
	early   bool
}

func (s *Scanner) Board() (vision.Board, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.board, s.locked
}

func (s *Scanner) SetGuard(cells []int) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	id := s.guard.id + 1
	s.guard = guardState{id: id, cells: cells, since: time.Now(), active: true}
	return id
}

func (s *Scanner) GuardTripped(id int) (tripped, early bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.guard.id != id || !s.guard.tripped {
		return false, false
	}
	return true, s.guard.early
}

func (s *Scanner) checkGuard(rd *vision.Reading, ok bool) {
	s.mu.Lock()
	g := &s.guard
	trip := false
	if el := time.Since(g.since); g.active && el >= 150*time.Millisecond {
		bad := !ok
		if ok && rd != nil {
			for _, c := range g.cells {
				if c >= 0 && c < 64 && !rd.Cells[c].Certain {
					bad = true
				}
			}
		}
		if !bad {
			g.hits = 0
		} else if g.hits++; g.hits >= 2 {
			g.tripped, g.active, trip = true, false, true
			g.early = el < 1300*time.Millisecond
		}
	}
	s.mu.Unlock()
	if trip {
		s.notify()
	}
}

func frameHash(f *vision.Frame) uint64 {
	h := uint64(1469598103934665603)
	for y := 0; y < f.H; y += 2 {
		row := f.Pix[y*f.Stride : y*f.Stride+f.W*4]
		for x := 0; x < len(row); x += 12 {
			h ^= uint64(row[x]) | uint64(row[x+1])<<8 | uint64(row[x+2])<<16
			h *= 1099511628211
		}
	}
	return h
}

func NewScanner(cp Capturer, c *coach.Coach, store *SetStore, builtin []byte) *Scanner {
	return &Scanner{cap: cp, coach: c, store: store, builtin: builtin, setIdx: -1, status: "Starting…"}
}

func (s *Scanner) notify() {
	if s.Notify != nil {
		s.Notify()
	}
}

func (s *Scanner) setStatus(st string, kind int, detail string) {
	s.mu.Lock()
	changed := st != s.status || kind != s.kind || detail != s.detail
	s.status, s.kind, s.detail = st, kind, detail
	s.mu.Unlock()
	if changed {
		s.notify()
	}
}

func (s *Scanner) say(t string) {
	s.mu.Lock()
	s.toast = t
	s.toastTil = time.Now().Add(3 * time.Second)
	s.mu.Unlock()
	s.notify()
}

func (s *Scanner) Status() (string, int, string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.status, s.kind, s.detail
}

func (s *Scanner) Toast() (string, time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if time.Now().After(s.toastTil) {
		return "", time.Time{}
	}
	return s.toast, s.toastTil
}

func (s *Scanner) Paused() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.paused
}

func (s *Scanner) SetPaused(p bool) {
	s.mu.Lock()
	s.paused = p
	s.mu.Unlock()
	s.notify()
}

func (s *Scanner) Find() {
	s.mu.Lock()
	s.findReq = true
	s.mu.Unlock()
}

func (s *Scanner) Select(r image.Rectangle) {
	s.mu.Lock()
	s.roi = &r
	s.mu.Unlock()
}

func (s *Scanner) Learn() {
	s.mu.Lock()
	s.learnReq = true
	s.mu.Unlock()
}

func (s *Scanner) ResetStyles() {
	s.mu.Lock()
	s.resetReq = true
	s.mu.Unlock()
}

func (s *Scanner) BoardRect() (image.Rectangle, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.board.Rect(), s.locked
}

func (s *Scanner) Run(stop <-chan struct{}) {
	for {
		select {
		case <-stop:
			return
		default:
		}
		t0 := time.Now()
		s.step()
		wait := 130*time.Millisecond - time.Since(t0)
		if wait < 30*time.Millisecond {
			wait = 30 * time.Millisecond
		}
		time.Sleep(wait)
	}
}

func (s *Scanner) unlock() {
	s.mu.Lock()
	s.locked = false
	s.mu.Unlock()
	s.misses = 0
	s.goodOnce = false
}

func (s *Scanner) step() {
	s.mu.Lock()
	paused, locked, board := s.paused, s.locked, s.board
	findReq, roi, learn, reset := s.findReq, s.roi, s.learnReq, s.resetReq
	s.findReq, s.roi, s.learnReq, s.resetReq = false, nil, false, false
	s.mu.Unlock()
	if reset {
		s.store.ResetLearned(s.builtin)
		s.setIdx = -1
		s.say("Forgot learned piece styles")
	}
	if paused {
		s.setStatus("Paused", 2, "Press play to resume")
		return
	}
	if roi != nil {
		s.unlock()
		s.findIn(*roi, true)
		return
	}
	if findReq {
		s.unlock()
		locked = false
	}
	if !locked {
		every := 800 * time.Millisecond
		if !s.lastSeen.IsZero() && time.Since(s.lastSeen) > 30*time.Second {
			every = 2 * time.Second
		}
		if !findReq && time.Since(s.lastFull) < every {
			return
		}
		s.lastFull = time.Now()
		s.findIn(s.cap.Screen(), false)
		return
	}
	f, err := s.cap.Capture(board.Rect().Inset(-4))
	if err != nil {
		s.setStatus("Screen capture failed", 3, err.Error())
		return
	}
	s.mu.Lock()
	ov := s.ov
	s.mu.Unlock()
	Unblend(f, ov)
	if vision.CheckerScore(f, board) < 0.7 {
		s.checkGuard(nil, false)
		s.misses++
		if s.misses >= 4 {
			s.unlock()
			s.setStatus("Board lost — looking again…", 0, "")
		}
		return
	}
	s.misses = 0
	s.lastSeen = time.Now()
	if h := frameHash(f); h == s.lastHash && !learn {
		s.sameCount++
		if s.sameCount > 3 {
			if s.haveObs {
				s.coach.Feed(s.lastObs)
			}
			return
		}
	} else {
		s.lastHash, s.sameCount = h, 0
	}
	ss := vision.SampleBoard(f, board)
	ps, rd, ok := s.pickSet(s.store.Sets(), ss)
	if learn || !ok {
		if isStart, wb := vision.LooksLikeStart(ss); isStart {
			nps, err := vision.Calibrate(ss, wb, "Learned "+time.Now().Format("Jan 2 15:04"))
			if err == nil {
				s.store.Add(nps)
				s.setIdx = 0
				ps, rd, ok = nps, nps.Read(ss), true
				if learn {
					s.say("Learned this piece style")
				} else {
					s.say("New piece style learned")
				}
			}
		} else if learn {
			s.say("Set up the starting position, then press Learn")
		}
	}
	s.checkGuard(&rd, ok)
	if !ok {
		s.haveObs = false
		if s.goodOnce {
			s.setStatus("Can't see the pieces clearly", 2, "Close any popups over the board")
		} else {
			s.setStatus("Can't read these pieces", 3, "Show the starting position once")
		}
		return
	}
	s.goodOnce = true
	var o coach.Obs
	for i := 0; i < 64; i++ {
		o.Cells[i] = rd.Cells[i].Piece
		o.Certain[i] = rd.Cells[i].Certain
		o.Highlight[i] = rd.Highlight[i]
	}
	s.lastObs, s.haveObs = o, true
	ev := s.coach.Feed(o)
	if ev.Accepted {
		s.learnPending(ps, ev, ss, rd)
	}
	side := "White"
	if !s.coach.WhiteBottom() {
		side = "Black"
	}
	s.setStatus("Tracking your game", 1, fmt.Sprintf("%d px board · you're %s", int(board.Size()+0.5), side))
}

func (s *Scanner) pickSet(sets []*vision.PieceSet, ss []vision.Sample) (*vision.PieceSet, vision.Reading, bool) {
	if s.setIdx >= 0 && s.setIdx < len(sets) {
		rd := sets[s.setIdx].Read(ss)
		if rd.Uncertain <= 6 {
			return sets[s.setIdx], rd, true
		}
	}
	best := -1
	var bestRd vision.Reading
	for i, ps := range sets {
		rd := ps.Read(ss)
		if best < 0 || rd.MeanErr < bestRd.MeanErr {
			best, bestRd = i, rd
		}
	}
	if best >= 0 && bestRd.Uncertain <= 6 {
		s.setIdx = best
		return sets[best], bestRd, true
	}
	return nil, vision.Reading{}, false
}

func (s *Scanner) learnPending(ps *vision.PieceSet, ev coach.Event, ss []vision.Sample, rd vision.Reading) {
	changed := false
	for _, p := range ps.PendingPieces() {
		par := ps.PendingParity(p)
		for sq := 0; sq < 64; sq++ {
			if ev.Pos.Board[sq] != p {
				continue
			}
			r, c := vision.SquareToScreen(sq, ev.WhiteBottom)
			cell := r*8 + c
			if (r+c)%2 == par || rd.Cells[cell].Piece != p {
				continue
			}
			if ps.Learn(p, &ss[cell], (r+c)%2) {
				changed = true
			}
			break
		}
	}
	if changed {
		s.store.Save()
	}
}

func (s *Scanner) findIn(roi image.Rectangle, manual bool) {
	f, err := s.cap.Capture(roi)
	if err != nil {
		s.setStatus("Screen capture failed", 3, err.Error())
		return
	}
	found := vision.FindBoards(f, roi)
	if len(found) == 0 && manual && roi.Dx() > 80 && roi.Dy() > 80 {
		b := vision.Board{X: float64(roi.Min.X), Y: float64(roi.Min.Y), SX: float64(roi.Dx()) / 8, SY: float64(roi.Dy()) / 8}
		b = vision.Refine(f, b)
		if sc := vision.CheckerScore(f, b); sc >= 0.6 {
			found = []vision.Found{{Board: b, Score: sc}}
		}
	}
	if len(found) == 0 {
		if manual {
			s.say("Couldn't find a board in that area")
		}
		s.setStatus("Looking for a chessboard…", 0, "Open a game or press Select")
		return
	}
	b := found[0].Board
	s.lastSeen = time.Now()
	s.lastHash, s.sameCount = 0, 0
	s.mu.Lock()
	s.board, s.locked = b, true
	s.mu.Unlock()
	s.misses = 0
	s.goodOnce = false
	if s.OnFound != nil {
		s.OnFound(b.Rect())
	}
	s.setStatus("Board found", 1, fmt.Sprintf("%d px board", int(b.Size()+0.5)))
}

func SideName(c chess.Color) string {
	if c == chess.White {
		return "White"
	}
	return "Black"
}
