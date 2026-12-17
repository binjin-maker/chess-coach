package engine

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Score struct {
	CP   int
	Mate int
}

func (s Score) Neg() Score { return Score{CP: -s.CP, Mate: -s.Mate} }

type Line struct {
	MultiPV int
	Depth   int
	Score   Score
	PV      []string
	Nodes   int64
	NPS     int64
}

type Engine struct {
	cmd     *exec.Cmd
	in      io.WriteCloser
	lines   chan string
	wmu     sync.Mutex
	gmu     sync.Mutex
	multiPV int
	Name    string
	dead    chan struct{}
}

func Start(path string, prep func(*exec.Cmd), options map[string]string) (*Engine, error) {
	cmd := exec.Command(path)
	if prep != nil {
		prep(cmd)
	}
	in, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	e := &Engine{cmd: cmd, in: in, lines: make(chan string, 1024), multiPV: 1, dead: make(chan struct{})}
	go func() {
		sc := bufio.NewScanner(out)
		sc.Buffer(make([]byte, 64*1024), 1024*1024)
		for sc.Scan() {
			e.lines <- sc.Text()
		}
		close(e.dead)
		close(e.lines)
	}()
	e.send("uci")
	if err := e.waitFor("uciok", 15*time.Second, func(l string) {
		if strings.HasPrefix(l, "id name ") {
			e.Name = strings.TrimPrefix(l, "id name ")
		}
	}); err != nil {
		e.Close()
		return nil, err
	}
	for k, v := range options {
		e.send(fmt.Sprintf("setoption name %s value %s", k, v))
	}
	if err := e.Ready(); err != nil {
		e.Close()
		return nil, err
	}
	return e, nil
}

func (e *Engine) send(s string) {
	e.wmu.Lock()
	defer e.wmu.Unlock()
	io.WriteString(e.in, s+"\n")
}

func (e *Engine) waitFor(prefix string, timeout time.Duration, each func(string)) error {
	t := time.NewTimer(timeout)
	defer t.Stop()
	for {
		select {
		case l, ok := <-e.lines:
			if !ok {
				return errors.New("engine exited")
			}
			if each != nil {
				each(l)
			}
			if strings.HasPrefix(l, prefix) {
				return nil
			}
		case <-t.C:
			return errors.New("engine timeout waiting for " + prefix)
		}
	}
}

func (e *Engine) Ready() error {
	e.send("isready")
	return e.waitFor("readyok", 15*time.Second, nil)
}

func (e *Engine) Alive() bool {
	select {
	case <-e.dead:
		return false
	default:
		return true
	}
}

func (e *Engine) Stop() { e.send("stop") }

func (e *Engine) NewGame() {
	e.gmu.Lock()
	defer e.gmu.Unlock()
	e.send("ucinewgame")
	e.Ready()
}

func (e *Engine) Go(fen string, depth, multiPV int, searchMoves []string, info func(Line)) (string, error) {
	e.gmu.Lock()
	defer e.gmu.Unlock()
	if multiPV != e.multiPV {
		e.send("setoption name MultiPV value " + strconv.Itoa(multiPV))
		e.multiPV = multiPV
	}
	e.send("position fen " + fen)
	cmd := "go depth " + strconv.Itoa(depth)
	if len(searchMoves) > 0 {
		cmd += " searchmoves " + strings.Join(searchMoves, " ")
	}
	e.send(cmd)
	for {
		l, ok := <-e.lines
		if !ok {
			return "", errors.New("engine exited")
		}
		if strings.HasPrefix(l, "bestmove") {
			f := strings.Fields(l)
			if len(f) > 1 {
				return f[1], nil
			}
			return "", nil
		}
		if strings.HasPrefix(l, "info ") && info != nil {
			if ln, ok := ParseInfo(l); ok {
				info(ln)
			}
		}
	}
}

func ParseInfo(l string) (Line, bool) {
	f := strings.Fields(l)
	var ln Line
	ln.MultiPV = 1
	hasScore, hasPV := false, false
	for i := 1; i < len(f); i++ {
		switch f[i] {
		case "depth":
			if i+1 < len(f) {
				ln.Depth, _ = strconv.Atoi(f[i+1])
				i++
			}
		case "multipv":
			if i+1 < len(f) {
				ln.MultiPV, _ = strconv.Atoi(f[i+1])
				i++
			}
		case "nodes":
			if i+1 < len(f) {
				ln.Nodes, _ = strconv.ParseInt(f[i+1], 10, 64)
				i++
			}
		case "nps":
			if i+1 < len(f) {
				ln.NPS, _ = strconv.ParseInt(f[i+1], 10, 64)
				i++
			}
		case "score":
			if i+2 < len(f) {
				v, _ := strconv.Atoi(f[i+2])
				if f[i+1] == "cp" {
					ln.Score = Score{CP: v}
				} else {
					ln.Score = Score{Mate: v}
					if v == 0 {
						ln.Score.Mate = -1000
					}
				}
				hasScore = true
				i += 2
				if i+1 < len(f) && (f[i+1] == "lowerbound" || f[i+1] == "upperbound") {
					return ln, false
				}
			}
		case "pv":
			ln.PV = append([]string(nil), f[i+1:]...)
			hasPV = len(ln.PV) > 0
			i = len(f)
		case "string", "currmove", "currmovenumber":
			if f[i] == "string" {
				return ln, false
			}
			i++
		}
	}
	return ln, hasScore && hasPV && ln.Depth > 0
}

func (e *Engine) Close() {
	e.send("quit")
	done := make(chan struct{})
	go func() {
		e.cmd.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		e.cmd.Process.Kill()
	}
}

func (e *Engine) Pid() int {
	if e.cmd.Process == nil {
		return 0
	}
	return e.cmd.Process.Pid
}
