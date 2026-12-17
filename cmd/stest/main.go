package main

import (
	"fmt"
	"image"
	"os"
	"sync"
	"time"

	"kibitz/app"
	"kibitz/assets"
	"kibitz/coach"
	"kibitz/engine"
	"kibitz/vision"
)

type fakeCap struct {
	mu  sync.Mutex
	cur *vision.Frame
}

func (f *fakeCap) Screen() image.Rectangle { f.mu.Lock(); defer f.mu.Unlock(); return f.cur.Bounds() }
func (f *fakeCap) Capture(r image.Rectangle) (*vision.Frame, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.cur.Sub(r), nil
}

func main() {
	book := coach.NewBook()
	book.Load(assets.Openings)
	eng, err := engine.Start(os.Args[1], nil, map[string]string{"Threads": "2"})
	if err != nil {
		panic(err)
	}
	c := coach.New(book, coach.Settings{GradeDepth: 14, MaxDepth: 18, Hints: true}, nil)
	c.SetEngine(eng, "")
	store := app.LoadStore("/tmp/kibitz_store_test.json", assets.BuiltinSets)
	fmt.Println("sets:", store.Count())
	fc := &fakeCap{}
	sc := app.NewScanner(fc, c, store, assets.BuiltinSets)
	sc.OnFound = func(r image.Rectangle) { fmt.Println("  found board", r) }
	stop := make(chan struct{})
	seq := os.Args[2:]
	for _, fn := range seq {
		f, err := vision.LoadImage(fn)
		if err != nil {
			panic(err)
		}
		fc.mu.Lock()
		fc.cur = f
		fc.mu.Unlock()
		if fn == seq[0] {
			go sc.Run(stop)
		}
		time.Sleep(2500 * time.Millisecond)
		st, k, d := sc.Status()
		v := c.Snapshot()
		last := ""
		if v.LastUser != nil {
			last += fmt.Sprintf(" you:%s=%s", v.LastUser.SAN, v.LastUser.Class)
		}
		if v.LastOpp != nil {
			last += fmt.Sprintf(" opp:%s=%s", v.LastOpp.SAN, v.LastOpp.Class)
		}
		fmt.Printf("%-40s status=%q/%d %q fen=%s moves=%d%s eval=%+d/M%d ins=%q\n", fn, st, k, d, v.FEN, len(v.Moves), last, v.EvalWhite.CP, v.EvalWhite.Mate, v.Insight)
	}
	close(stop)
}
