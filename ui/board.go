package ui

import (
	"image"
	"image/color"
	"image/png"
	"math"
	"sync"

	xdraw "golang.org/x/image/draw"

	"kibitz/assets"
	"kibitz/chess"
	"kibitz/coach"
)

var (
	pieceOnce sync.Once
	pieceSrc  [13]image.Image
	pieceMu   sync.Mutex
	pieceSize = map[[2]int]*image.RGBA{}
	pieceCode = [13]string{"", "wP", "wN", "wB", "wR", "wQ", "wK", "bP", "bN", "bB", "bR", "bQ", "bK"}
	sqLight   = rgb(0xEEEED2)
	sqDark    = rgb(0x769656)
	sqHiLight = rgb(0xF6F669)
	sqHiDark  = rgb(0xBACA2B)
	BestArrow = rgb(0x5FB04A)
	bestEdge  = rgb(0x2D5A22)
)

func loadPieces() {
	for i := 1; i <= 12; i++ {
		f, err := assets.Pieces.Open("pieces/" + pieceCode[i] + ".png")
		if err != nil {
			continue
		}
		img, err := png.Decode(f)
		f.Close()
		if err == nil {
			pieceSrc[i] = img
		}
	}
}

func scaledPiece(p chess.Piece, px int) *image.RGBA {
	pieceOnce.Do(loadPieces)
	if p <= 0 || int(p) > 12 || pieceSrc[p] == nil || px <= 0 {
		return nil
	}
	key := [2]int{int(p), px}
	pieceMu.Lock()
	defer pieceMu.Unlock()
	if img, ok := pieceSize[key]; ok {
		return img
	}
	dst := image.NewRGBA(image.Rect(0, 0, px, px))
	xdraw.CatmullRom.Scale(dst, dst.Bounds(), pieceSrc[p], pieceSrc[p].Bounds(), xdraw.Src, nil)
	pieceSize[key] = dst
	return dst
}

func (c *Canvas) Piece(p chess.Piece, x, y, size float64) {
	px := int(math.Round(size * c.S))
	img := scaledPiece(p, px)
	if img == nil {
		return
	}
	ox := int(math.Round((x - c.OX) * c.S))
	oy := int(math.Round((y - c.OY) * c.S))
	xdraw.Draw(c.Img, image.Rect(ox, oy, ox+px, oy+px), img, image.Point{}, xdraw.Over)
}

type BoardMarks struct {
	From, To   int
	Badge      coach.Class
	BadgeOn    bool
	Arrows     [][2]int
	ArrowColor []color.RGBA
}

func SqXY(sq int, wb bool) (r, c int) {
	f, rk := chess.File(sq), chess.Rank(sq)
	if wb {
		return 7 - rk, f
	}
	return rk, 7 - f
}

func (c *Canvas) MiniBoard(x, y, cell float64, pos *chess.Position, wb bool, mk BoardMarks) {
	for r := 0; r < 8; r++ {
		for f := 0; f < 8; f++ {
			col := sqLight
			if (r+f)%2 == 1 {
				col = sqDark
			}
			c.Rect(x+float64(f)*cell, y+float64(r)*cell, cell, cell, col)
		}
	}
	for _, sq := range []int{mk.From, mk.To} {
		if sq < 0 || sq > 63 {
			continue
		}
		r, f := SqXY(sq, wb)
		col := sqHiLight
		if (r+f)%2 == 1 {
			col = sqHiDark
		}
		c.Rect(x+float64(f)*cell, y+float64(r)*cell, cell, cell, col)
	}
	fs := math.Max(7, cell*0.24)
	for i := 0; i < 8; i++ {
		fileCol := sqDark
		if (7+i)%2 == 1 {
			fileCol = sqLight
		}
		file := i
		rank := 7 - i
		if !wb {
			file = 7 - i
			rank = i
		}
		c.Text(x+float64(i+1)*cell-2, y+8*cell-fs-2, string(rune('a'+file)), FSemi, fs, fileCol, AlignRight)
		rankCol := sqDark
		if i%2 == 1 {
			rankCol = sqLight
		}
		c.Text(x+2, y+float64(i)*cell+1.5, string(rune('1'+rank)), FSemi, fs, rankCol, AlignLeft)
	}
	for sq := 0; sq < 64; sq++ {
		p := pos.Board[sq]
		if p == chess.Empty {
			continue
		}
		r, f := SqXY(sq, wb)
		c.Piece(p, x+float64(f)*cell, y+float64(r)*cell, cell)
	}
	if len(mk.Arrows) > 0 {
		ov := NewCanvas(8*cell, 8*cell, c.S)
		for i, a := range mk.Arrows {
			fr, ff := SqXY(a[0], wb)
			tr, tf := SqXY(a[1], wb)
			col := BestArrow
			if i < len(mk.ArrowColor) {
				col = mk.ArrowColor[i]
			}
			edge := mix(col, rgb(0x000000), 0.55)
			ov.BoardArrow(fr, ff, tr, tf, 0, 0, cell, cell, col, edge)
		}
		ox := int(math.Round((x - c.OX) * c.S))
		oy := int(math.Round((y - c.OY) * c.S))
		b := ov.Img.Bounds()
		xdraw.DrawMask(c.Img, b.Add(image.Pt(ox, oy)), ov.Img, image.Point{}, image.NewUniform(color.Alpha{200}), image.Point{}, xdraw.Over)
	}
	if mk.BadgeOn && mk.To >= 0 && mk.To < 64 {
		r, f := SqXY(mk.To, wb)
		br := math.Max(6, cell*0.22)
		c.Badge(x+float64(f+1)*cell-br*0.7, y+float64(r)*cell+br*0.7, br, mk.Badge)
	}
}
