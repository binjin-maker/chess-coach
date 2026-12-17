package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"kibitz/chess"
	"kibitz/vision"
)

type item struct {
	File  string `json:"file"`
	FEN   string `json:"fen"`
	WB    bool   `json:"wb"`
	Start bool   `json:"start"`
	Set   string `json:"set"`
	Theme string `json:"theme"`
	Group int    `json:"group"`
	Dots  bool   `json:"dots"`
	Turn  string `json:"turn"`
}

func main() {
	dir := os.Args[1]
	var items []item
	data, _ := os.ReadFile(filepath.Join(dir, "truth.json"))
	json.Unmarshal(data, &items)
	var ps *vision.PieceSet
	var board vision.Board
	total, wrongCells, wrongImgs, uncImgs, noBoard, badOrient := 0, 0, 0, 0, 0, 0
	for _, it := range items {
		f, err := vision.LoadImage(filepath.Join(dir, it.File))
		if err != nil {
			panic(err)
		}
		found := vision.FindBoards(f, f.Bounds())
		if len(found) == 0 {
			fmt.Printf("%s: NO BOARD\n", it.File)
			noBoard++
			continue
		}
		b := found[0].Board
		ss := vision.SampleBoard(f, b)
		if it.Start {
			board = b
			ok, wb := vision.LooksLikeStart(ss)
			if !ok || wb != it.WB {
				fmt.Printf("%s: start detect ok=%v wb=%v (want %v)\n", it.File, ok, wb, it.WB)
				badOrient++
			}
			ps, _ = vision.Calibrate(ss, it.WB, it.File)
			fmt.Printf("%s: board %.2f,%.2f s=%.3f/%.3f score=%.2f\n", it.File, b.X, b.Y, b.SX, b.SY, found[0].Score)
			continue
		}
		if b.X-board.X > 1 || board.X-b.X > 1 {
			fmt.Printf("%s: board moved? %.2f vs %.2f\n", it.File, b.X, board.X)
		}
		total++
		rd := ps.Read(ss)
		want, _ := chess.ParseFEN(it.FEN + " w - - 0 1")
		bad := 0
		for r := 0; r < 8; r++ {
			for c := 0; c < 8; c++ {
				sq := vision.ScreenToSquare(r, c, it.WB)
				got := rd.Cells[r*8+c]
				if got.Piece != want.Board[sq] {
					bad++
					fmt.Printf("   %s r%dc%d got %c want %c err=%.0f second=%.0f certain=%v\n", it.File, r, c, got.Piece.Char(), want.Board[sq].Char(), got.Err, got.Second, got.Certain)
				}
			}
		}
		if bad > 0 {
			wrongImgs++
			wrongCells += bad
		}
		if rd.Uncertain > 0 {
			uncImgs++
			if !it.Dots {
				for i, c := range rd.Cells {
					if !c.Certain {
						fmt.Printf("   unc %s r%dc%d %c err=%.0f second=%.0f\n", it.File, i/8, i%8, c.Piece.Char(), c.Err, c.Second)
					}
				}
			}
		}
		hl := 0
		for _, h := range rd.Highlight {
			if h {
				hl++
			}
		}
		if hl != 2 {
			fmt.Printf("   %s highlights=%d\n", it.File, hl)
		}
	}
	fmt.Printf("images=%d wrongImgs=%d wrongCells=%d uncertainImgs=%d noBoard=%d badStart=%d\n", total, wrongImgs, wrongCells, uncImgs, noBoard, badOrient)
}
