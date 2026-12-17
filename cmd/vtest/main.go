package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"kibitz/chess"
	"kibitz/vision"
)

func placement(rd vision.Reading, whiteBottom bool) string {
	var p chess.Position
	for r := 0; r < 8; r++ {
		for c := 0; c < 8; c++ {
			p.Board[vision.ScreenToSquare(r, c, whiteBottom)] = rd.Cells[r*8+c].Piece
		}
	}
	return p.Placement()
}

func main() {
	dir := os.Args[1]
	calib := os.Args[2:]
	sets := map[string]*vision.PieceSet{}
	for _, cf := range calib {
		f, err := vision.LoadImage(cf)
		if err != nil {
			panic(err)
		}
		t0 := time.Now()
		found := vision.FindBoards(f, f.Bounds())
		fmt.Printf("calib %s: %d boards in %v\n", filepath.Base(cf), len(found), time.Since(t0))
		if len(found) == 0 {
			continue
		}
		b := found[0].Board
		fmt.Printf("  board %.2f %.2f %.3f %.3f score %.3f\n", b.X, b.Y, b.SX, b.SY, found[0].Score)
		ss := vision.SampleBoard(f, b)
		ok, wb := vision.LooksLikeStart(ss)
		fmt.Printf("  start=%v whiteBottom=%v\n", ok, wb)
		ps, err := vision.Calibrate(ss, wb, filepath.Base(cf))
		if err != nil {
			panic(err)
		}
		sets[filepath.Base(cf)] = ps
	}
	files, _ := filepath.Glob(filepath.Join(dir, "*"))
	for _, fn := range files {
		f, err := vision.LoadImage(fn)
		if err != nil {
			continue
		}
		t0 := time.Now()
		found := vision.FindBoards(f, f.Bounds())
		dt := time.Since(t0)
		if len(found) == 0 {
			fmt.Printf("%-32s NO BOARD (%v)\n", filepath.Base(fn), dt)
			continue
		}
		b := found[0].Board
		ss := vision.SampleBoard(f, b)
		bestName := ""
		var best vision.Reading
		bestErr := float32(1e30)
		for name, ps := range sets {
			rd := ps.Read(ss)
			if rd.MeanErr < bestErr {
				bestErr, best, bestName = rd.MeanErr, rd, name
			}
		}
		hl := []string{}
		for i, h := range best.Highlight {
			if h {
				hl = append(hl, fmt.Sprintf("r%dc%d", i/8, i%8))
			}
		}
		var worst float32
		for _, c := range best.Cells {
			if c.Err > worst {
				worst = c.Err
			}
		}
		fmt.Printf("%-32s board(%.1f,%.1f,%.2f,%.2f) s=%.2f det=%v set=%s unc=%d meanErr=%.0f worst=%.0f hl=%s\n   W: %s\n   B: %s\n",
			filepath.Base(fn), b.X, b.Y, b.SX, b.SY, found[0].Score, dt.Round(time.Millisecond), strings.TrimSuffix(bestName, ".png"), best.Uncertain, best.MeanErr, worst, strings.Join(hl, ","),
			placement(best, true), placement(best, false))
		for i, c := range best.Cells {
			if !c.Certain || c.Err > 600 {
				fmt.Printf("     uncertain r%dc%d piece=%c err=%.0f second=%.0f occ=%.0f\n", i/8, i%8, c.Piece.Char(), c.Err, c.Second, c.Occ)
			}
		}
	}
}
