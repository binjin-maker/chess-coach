package chess

import (
	"errors"
	"strconv"
	"strings"
)

type Color int8

const (
	White Color = 0
	Black Color = 1
)

func (c Color) Other() Color { return c ^ 1 }

type Piece int8

const (
	Empty Piece = iota
	WP
	WN
	WB
	WR
	WQ
	WK
	BP
	BN
	BB
	BR
	BQ
	BK
)

const (
	Pawn   = 1
	Knight = 2
	Bishop = 3
	Rook   = 4
	Queen  = 5
	King   = 6
)

var Values = [7]int{0, 100, 300, 310, 500, 900, 0}

var KindNames = [7]string{"", "pawn", "knight", "bishop", "rook", "queen", "king"}

func MakePiece(c Color, kind int) Piece { return Piece(kind + 6*int(c)) }

func (p Piece) Kind() int {
	if p > 6 {
		return int(p) - 6
	}
	return int(p)
}

func (p Piece) Color() Color {
	if p > 6 {
		return Black
	}
	return White
}

const pieceChars = ".PNBRQKpnbrqk"

func (p Piece) Char() byte { return pieceChars[p] }

func PieceFromChar(ch byte) Piece {
	i := strings.IndexByte(pieceChars, ch)
	if i <= 0 {
		return Empty
	}
	return Piece(i)
}

func Sq(file, rank int) int { return rank*8 + file }
func File(sq int) int       { return sq & 7 }
func Rank(sq int) int       { return sq >> 3 }

func SqName(sq int) string {
	return string([]byte{byte('a' + File(sq)), byte('1' + Rank(sq))})
}

func ParseSq(s string) int {
	if len(s) != 2 {
		return -1
	}
	f, r := int(s[0])-'a', int(s[1])-'1'
	if f < 0 || f > 7 || r < 0 || r > 7 {
		return -1
	}
	return Sq(f, r)
}

const (
	CastleWK = 1
	CastleWQ = 2
	CastleBK = 4
	CastleBQ = 8
)

type Position struct {
	Board    [64]Piece
	Turn     Color
	Castle   uint8
	EP       int8
	Halfmove int
	Fullmove int
}

type Move struct {
	From, To int8
	Promo    int8
	Flags    uint8
}

const (
	FlagCapture = 1
	FlagEP      = 2
	FlagCastle  = 4
	FlagDouble  = 8
)

func (m Move) IsZero() bool { return m.From == 0 && m.To == 0 }

func (m Move) UCI() string {
	s := SqName(int(m.From)) + SqName(int(m.To))
	if m.Promo != 0 {
		s += string("nbrq"[m.Promo-2])
	}
	return s
}

const StartFEN = "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1"

func Start() Position {
	p, _ := ParseFEN(StartFEN)
	return p
}

func ParseFEN(fen string) (Position, error) {
	var p Position
	p.EP = -1
	p.Fullmove = 1
	parts := strings.Fields(fen)
	if len(parts) < 1 {
		return p, errors.New("empty fen")
	}
	rank, file := 7, 0
	for i := 0; i < len(parts[0]); i++ {
		ch := parts[0][i]
		switch {
		case ch == '/':
			rank--
			file = 0
		case ch >= '1' && ch <= '8':
			file += int(ch - '0')
		default:
			pc := PieceFromChar(ch)
			if pc == Empty || file > 7 || rank < 0 {
				return p, errors.New("bad fen placement")
			}
			p.Board[Sq(file, rank)] = pc
			file++
		}
	}
	if len(parts) > 1 && parts[1] == "b" {
		p.Turn = Black
	}
	if len(parts) > 2 {
		for _, ch := range parts[2] {
			switch ch {
			case 'K':
				p.Castle |= CastleWK
			case 'Q':
				p.Castle |= CastleWQ
			case 'k':
				p.Castle |= CastleBK
			case 'q':
				p.Castle |= CastleBQ
			}
		}
	}
	if len(parts) > 3 && parts[3] != "-" {
		p.EP = int8(ParseSq(parts[3]))
	}
	if len(parts) > 4 {
		p.Halfmove, _ = strconv.Atoi(parts[4])
	}
	if len(parts) > 5 {
		p.Fullmove, _ = strconv.Atoi(parts[5])
		if p.Fullmove < 1 {
			p.Fullmove = 1
		}
	}
	return p, nil
}

func (p *Position) Placement() string {
	var sb strings.Builder
	for r := 7; r >= 0; r-- {
		empty := 0
		for f := 0; f < 8; f++ {
			pc := p.Board[Sq(f, r)]
			if pc == Empty {
				empty++
				continue
			}
			if empty > 0 {
				sb.WriteByte(byte('0' + empty))
				empty = 0
			}
			sb.WriteByte(pc.Char())
		}
		if empty > 0 {
			sb.WriteByte(byte('0' + empty))
		}
		if r > 0 {
			sb.WriteByte('/')
		}
	}
	return sb.String()
}

func (p *Position) castleString() string {
	s := ""
	if p.Castle&CastleWK != 0 {
		s += "K"
	}
	if p.Castle&CastleWQ != 0 {
		s += "Q"
	}
	if p.Castle&CastleBK != 0 {
		s += "k"
	}
	if p.Castle&CastleBQ != 0 {
		s += "q"
	}
	if s == "" {
		s = "-"
	}
	return s
}

func (p *Position) FEN() string {
	turn := "w"
	if p.Turn == Black {
		turn = "b"
	}
	ep := "-"
	if p.EP >= 0 && p.epCapturable() {
		ep = SqName(int(p.EP))
	}
	return p.Placement() + " " + turn + " " + p.castleString() + " " + ep + " " + strconv.Itoa(p.Halfmove) + " " + strconv.Itoa(p.Fullmove)
}

func (p *Position) Key() string {
	turn := "w"
	if p.Turn == Black {
		turn = "b"
	}
	return p.Placement() + " " + turn + " " + p.castleString()
}

func (p *Position) epCapturable() bool {
	ep := int(p.EP)
	f, r := File(ep), Rank(ep)
	pawn := MakePiece(p.Turn, Pawn)
	fromRank := r - 1
	if p.Turn == Black {
		fromRank = r + 1
	}
	if fromRank < 0 || fromRank > 7 {
		return false
	}
	for _, df := range [2]int{-1, 1} {
		ff := f + df
		if ff >= 0 && ff < 8 && p.Board[Sq(ff, fromRank)] == pawn {
			return true
		}
	}
	return false
}

var knightOff = [8][2]int{{1, 2}, {2, 1}, {2, -1}, {1, -2}, {-1, -2}, {-2, -1}, {-2, 1}, {-1, 2}}
var kingOff = [8][2]int{{1, 0}, {1, 1}, {0, 1}, {-1, 1}, {-1, 0}, {-1, -1}, {0, -1}, {1, -1}}
var diagDirs = [4][2]int{{1, 1}, {1, -1}, {-1, 1}, {-1, -1}}
var orthoDirs = [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}

func onBoard(f, r int) bool { return f >= 0 && f < 8 && r >= 0 && r < 8 }

func attackerOfKind(b *[64]Piece, sq int, by Color, kind int) int {
	f, r := File(sq), Rank(sq)
	switch kind {
	case Pawn:
		rr := r - 1
		pc := WP
		if by == Black {
			rr = r + 1
			pc = BP
		}
		for _, df := range [2]int{-1, 1} {
			ff := f + df
			if onBoard(ff, rr) && b[Sq(ff, rr)] == pc {
				return Sq(ff, rr)
			}
		}
	case Knight, King:
		offs := knightOff
		if kind == King {
			offs = kingOff
		}
		pc := MakePiece(by, kind)
		for _, o := range offs {
			ff, rr := f+o[0], r+o[1]
			if onBoard(ff, rr) && b[Sq(ff, rr)] == pc {
				return Sq(ff, rr)
			}
		}
	case Bishop, Rook, Queen:
		pc := MakePiece(by, kind)
		dirs := [][2]int{}
		if kind != Rook {
			dirs = append(dirs, diagDirs[:]...)
		}
		if kind != Bishop {
			dirs = append(dirs, orthoDirs[:]...)
		}
		for _, d := range dirs {
			ff, rr := f+d[0], r+d[1]
			for onBoard(ff, rr) {
				x := b[Sq(ff, rr)]
				if x != Empty {
					if x == pc {
						return Sq(ff, rr)
					}
					break
				}
				ff += d[0]
				rr += d[1]
			}
		}
	}
	return -1
}

func (p *Position) Attacked(sq int, by Color) bool {
	for k := Pawn; k <= King; k++ {
		if attackerOfKind(&p.Board, sq, by, k) >= 0 {
			return true
		}
	}
	return false
}

func (p *Position) KingSq(c Color) int {
	k := MakePiece(c, King)
	for i := 0; i < 64; i++ {
		if p.Board[i] == k {
			return i
		}
	}
	return -1
}

func (p *Position) InCheck() bool {
	k := p.KingSq(p.Turn)
	return k >= 0 && p.Attacked(k, p.Turn.Other())
}

func (p *Position) SideInCheck(c Color) bool {
	k := p.KingSq(c)
	return k >= 0 && p.Attacked(k, c.Other())
}

func addPawnMove(out []Move, from, to int, promo bool, flags uint8) []Move {
	if promo {
		for k := Queen; k >= Knight; k-- {
			out = append(out, Move{From: int8(from), To: int8(to), Promo: int8(k), Flags: flags})
		}
		return out
	}
	return append(out, Move{From: int8(from), To: int8(to), Flags: flags})
}

func (p *Position) pseudoMoves(out []Move) []Move {
	us := p.Turn
	for sq := 0; sq < 64; sq++ {
		pc := p.Board[sq]
		if pc == Empty || pc.Color() != us {
			continue
		}
		f, r := File(sq), Rank(sq)
		switch pc.Kind() {
		case Pawn:
			dir, start, promoRank := 1, 1, 7
			if us == Black {
				dir, start, promoRank = -1, 6, 0
			}
			r1 := r + dir
			if !onBoard(f, r1) {
				continue
			}
			if p.Board[Sq(f, r1)] == Empty {
				out = addPawnMove(out, sq, Sq(f, r1), r1 == promoRank, 0)
				if r == start && p.Board[Sq(f, r+2*dir)] == Empty {
					out = append(out, Move{From: int8(sq), To: int8(Sq(f, r+2*dir)), Flags: FlagDouble})
				}
			}
			for _, df := range [2]int{-1, 1} {
				ff := f + df
				if !onBoard(ff, r1) {
					continue
				}
				t := Sq(ff, r1)
				tp := p.Board[t]
				if tp != Empty && tp.Color() != us {
					out = addPawnMove(out, sq, t, r1 == promoRank, FlagCapture)
				} else if tp == Empty && int(p.EP) == t {
					out = append(out, Move{From: int8(sq), To: int8(t), Flags: FlagCapture | FlagEP})
				}
			}
		case Knight, King:
			offs := knightOff
			if pc.Kind() == King {
				offs = kingOff
			}
			for _, o := range offs {
				ff, rr := f+o[0], r+o[1]
				if !onBoard(ff, rr) {
					continue
				}
				t := Sq(ff, rr)
				tp := p.Board[t]
				if tp == Empty {
					out = append(out, Move{From: int8(sq), To: int8(t)})
				} else if tp.Color() != us {
					out = append(out, Move{From: int8(sq), To: int8(t), Flags: FlagCapture})
				}
			}
			if pc.Kind() == King {
				out = p.castleMoves(out, sq)
			}
		default:
			var dirs [][2]int
			if pc.Kind() != Rook {
				dirs = append(dirs, diagDirs[:]...)
			}
			if pc.Kind() != Bishop {
				dirs = append(dirs, orthoDirs[:]...)
			}
			for _, d := range dirs {
				ff, rr := f+d[0], r+d[1]
				for onBoard(ff, rr) {
					t := Sq(ff, rr)
					tp := p.Board[t]
					if tp == Empty {
						out = append(out, Move{From: int8(sq), To: int8(t)})
					} else {
						if tp.Color() != us {
							out = append(out, Move{From: int8(sq), To: int8(t), Flags: FlagCapture})
						}
						break
					}
					ff += d[0]
					rr += d[1]
				}
			}
		}
	}
	return out
}

func (p *Position) castleMoves(out []Move, sq int) []Move {
	them := p.Turn.Other()
	if p.Turn == White && sq == 4 {
		if p.Castle&CastleWK != 0 && p.Board[5] == Empty && p.Board[6] == Empty && p.Board[7] == WR &&
			!p.Attacked(4, them) && !p.Attacked(5, them) && !p.Attacked(6, them) {
			out = append(out, Move{From: 4, To: 6, Flags: FlagCastle})
		}
		if p.Castle&CastleWQ != 0 && p.Board[3] == Empty && p.Board[2] == Empty && p.Board[1] == Empty && p.Board[0] == WR &&
			!p.Attacked(4, them) && !p.Attacked(3, them) && !p.Attacked(2, them) {
			out = append(out, Move{From: 4, To: 2, Flags: FlagCastle})
		}
	}
	if p.Turn == Black && sq == 60 {
		if p.Castle&CastleBK != 0 && p.Board[61] == Empty && p.Board[62] == Empty && p.Board[63] == BR &&
			!p.Attacked(60, them) && !p.Attacked(61, them) && !p.Attacked(62, them) {
			out = append(out, Move{From: 60, To: 62, Flags: FlagCastle})
		}
		if p.Castle&CastleBQ != 0 && p.Board[59] == Empty && p.Board[58] == Empty && p.Board[57] == Empty && p.Board[56] == BR &&
			!p.Attacked(60, them) && !p.Attacked(59, them) && !p.Attacked(58, them) {
			out = append(out, Move{From: 60, To: 58, Flags: FlagCastle})
		}
	}
	return out
}

var castleMask = func() [64]uint8 {
	var m [64]uint8
	m[0] = CastleWQ
	m[7] = CastleWK
	m[4] = CastleWK | CastleWQ
	m[56] = CastleBQ
	m[63] = CastleBK
	m[60] = CastleBK | CastleBQ
	return m
}()

func (p *Position) Make(m Move) Position {
	n := *p
	pc := n.Board[m.From]
	captured := n.Board[m.To]
	n.Board[m.To] = pc
	n.Board[m.From] = Empty
	if m.Flags&FlagEP != 0 {
		capSq := int(m.To) - 8
		if pc.Color() == Black {
			capSq = int(m.To) + 8
		}
		n.Board[capSq] = Empty
		captured = MakePiece(pc.Color().Other(), Pawn)
	}
	if m.Promo != 0 {
		n.Board[m.To] = MakePiece(pc.Color(), int(m.Promo))
	}
	if m.Flags&FlagCastle != 0 {
		switch m.To {
		case 6:
			n.Board[7], n.Board[5] = Empty, WR
		case 2:
			n.Board[0], n.Board[3] = Empty, WR
		case 62:
			n.Board[63], n.Board[61] = Empty, BR
		case 58:
			n.Board[56], n.Board[59] = Empty, BR
		}
	}
	n.Castle &^= castleMask[m.From] | castleMask[m.To]
	n.EP = -1
	if m.Flags&FlagDouble != 0 {
		n.EP = int8((int(m.From) + int(m.To)) / 2)
	}
	if pc.Kind() == Pawn || captured != Empty {
		n.Halfmove = 0
	} else {
		n.Halfmove++
	}
	if p.Turn == Black {
		n.Fullmove++
	}
	n.Turn = p.Turn.Other()
	return n
}

func (p *Position) LegalMoves() []Move {
	ps := p.pseudoMoves(make([]Move, 0, 64))
	out := ps[:0]
	for _, m := range ps {
		n := p.Make(m)
		k := n.KingSq(p.Turn)
		if k >= 0 && n.Attacked(k, p.Turn.Other()) {
			continue
		}
		out = append(out, m)
	}
	return out
}

func (p *Position) IsCheckmate() bool { return p.InCheck() && len(p.LegalMoves()) == 0 }

func (p *Position) SAN(m Move) string {
	pc := p.Board[m.From]
	var sb strings.Builder
	if m.Flags&FlagCastle != 0 {
		if File(int(m.To)) == 6 {
			sb.WriteString("O-O")
		} else {
			sb.WriteString("O-O-O")
		}
	} else if pc.Kind() == Pawn {
		if m.Flags&FlagCapture != 0 {
			sb.WriteByte(byte('a' + File(int(m.From))))
			sb.WriteByte('x')
		}
		sb.WriteString(SqName(int(m.To)))
		if m.Promo != 0 {
			sb.WriteByte('=')
			sb.WriteByte("NBRQ"[m.Promo-2])
		}
	} else {
		sb.WriteByte("NBRQK"[pc.Kind()-2])
		ambiguous, sameFile, sameRank := false, false, false
		for _, o := range p.LegalMoves() {
			if o.From != m.From && o.To == m.To && p.Board[o.From] == pc {
				ambiguous = true
				if File(int(o.From)) == File(int(m.From)) {
					sameFile = true
				}
				if Rank(int(o.From)) == Rank(int(m.From)) {
					sameRank = true
				}
			}
		}
		if ambiguous {
			switch {
			case !sameFile:
				sb.WriteByte(byte('a' + File(int(m.From))))
			case !sameRank:
				sb.WriteByte(byte('1' + Rank(int(m.From))))
			default:
				sb.WriteString(SqName(int(m.From)))
			}
		}
		if m.Flags&FlagCapture != 0 {
			sb.WriteByte('x')
		}
		sb.WriteString(SqName(int(m.To)))
	}
	n := p.Make(m)
	if n.InCheck() {
		if len(n.LegalMoves()) == 0 {
			sb.WriteByte('#')
		} else {
			sb.WriteByte('+')
		}
	}
	return sb.String()
}

func cleanSAN(s string) string {
	s = strings.TrimRight(s, "+#!?")
	s = strings.ReplaceAll(s, "0-0-0", "O-O-O")
	s = strings.ReplaceAll(s, "0-0", "O-O")
	s = strings.ReplaceAll(s, "=", "")
	return s
}

func (p *Position) ParseSAN(s string) (Move, bool) {
	s = cleanSAN(strings.TrimSpace(s))
	if s == "" {
		return Move{}, false
	}
	legal := p.LegalMoves()
	if s == "O-O" || s == "O-O-O" {
		for _, m := range legal {
			if m.Flags&FlagCastle != 0 && (File(int(m.To)) == 6) == (s == "O-O") {
				return m, true
			}
		}
		return Move{}, false
	}
	kind := Pawn
	if i := strings.IndexByte("NBRQK", s[0]); i >= 0 {
		kind = i + 2
		s = s[1:]
	}
	var promo int8
	if kind == Pawn && len(s) > 2 {
		if i := strings.IndexByte("NBRQ", s[len(s)-1]); i >= 0 {
			promo = int8(i + 2)
			s = s[:len(s)-1]
		}
	}
	s = strings.ReplaceAll(s, "x", "")
	if len(s) < 2 {
		return Move{}, false
	}
	to := ParseSq(s[len(s)-2:])
	dis := s[:len(s)-2]
	if to < 0 {
		return Move{}, false
	}
	for _, m := range legal {
		if int(m.To) != to || p.Board[m.From].Kind() != kind || m.Promo != promo {
			continue
		}
		ok := true
		for i := 0; i < len(dis); i++ {
			ch := dis[i]
			if ch >= 'a' && ch <= 'h' && File(int(m.From)) != int(ch-'a') {
				ok = false
			}
			if ch >= '1' && ch <= '8' && Rank(int(m.From)) != int(ch-'1') {
				ok = false
			}
		}
		if ok {
			return m, true
		}
	}
	return Move{}, false
}

func (p *Position) ParseUCI(s string) (Move, bool) {
	if len(s) < 4 {
		return Move{}, false
	}
	from, to := ParseSq(s[0:2]), ParseSq(s[2:4])
	var promo int8
	if len(s) > 4 {
		switch s[4] {
		case 'n':
			promo = Knight
		case 'b':
			promo = Bishop
		case 'r':
			promo = Rook
		case 'q':
			promo = Queen
		}
	}
	for _, m := range p.LegalMoves() {
		if int(m.From) == from && int(m.To) == to && m.Promo == promo {
			return m, true
		}
	}
	return Move{}, false
}

func (p *Position) Material(c Color) int {
	t := 0
	for _, pc := range p.Board {
		if pc != Empty && pc.Color() == c {
			t += Values[pc.Kind()]
		}
	}
	return t
}

func (p *Position) Count(pc Piece) int {
	n := 0
	for _, x := range p.Board {
		if x == pc {
			n++
		}
	}
	return n
}

func (p *Position) SEE(m Move) int {
	b := p.Board
	var gain [40]int
	target := int(m.To)
	mover := b[m.From]
	gain[0] = Values[b[target].Kind()]
	if m.Flags&FlagEP != 0 {
		gain[0] = Values[Pawn]
		if mover.Color() == White {
			b[target-8] = Empty
		} else {
			b[target+8] = Empty
		}
	}
	if m.Promo != 0 {
		mover = MakePiece(mover.Color(), int(m.Promo))
		gain[0] += Values[m.Promo] - Values[Pawn]
	}
	b[m.From] = Empty
	b[target] = mover
	side := mover.Color().Other()
	d := 0
	for d < 38 {
		from := -1
		for k := Pawn; k <= King; k++ {
			if s := attackerOfKind(&b, target, side, k); s >= 0 {
				from = s
				break
			}
		}
		if from < 0 {
			break
		}
		attacker := b[from]
		if attacker.Kind() == King {
			tmp := b
			tmp[from] = Empty
			tmp[target] = attacker
			defended := false
			for k := Pawn; k <= King; k++ {
				if attackerOfKind(&tmp, target, side.Other(), k) >= 0 {
					defended = true
					break
				}
			}
			if defended {
				break
			}
		}
		d++
		gain[d] = Values[b[target].Kind()] - gain[d-1]
		b[from] = Empty
		b[target] = attacker
		side = side.Other()
	}
	for d > 0 {
		if gain[d] > -gain[d-1] {
			gain[d-1] = -gain[d]
		}
		d--
	}
	return gain[0]
}

func (p *Position) Valid() bool {
	if p.Count(WK) != 1 || p.Count(BK) != 1 {
		return false
	}
	for f := 0; f < 8; f++ {
		for _, r := range [2]int{0, 7} {
			k := p.Board[Sq(f, r)].Kind()
			if k == Pawn {
				return false
			}
		}
	}
	white, black := 0, 0
	for _, pc := range p.Board {
		if pc == Empty {
			continue
		}
		if pc.Color() == White {
			white++
		} else {
			black++
		}
	}
	if white > 16 || black > 16 {
		return false
	}
	if p.Count(WP) > 8 || p.Count(BP) > 8 {
		return false
	}
	return !p.SideInCheck(p.Turn.Other())
}

func (p *Position) InferCastling() {
	p.Castle = 0
	if p.Board[4] == WK {
		if p.Board[7] == WR {
			p.Castle |= CastleWK
		}
		if p.Board[0] == WR {
			p.Castle |= CastleWQ
		}
	}
	if p.Board[60] == BK {
		if p.Board[63] == BR {
			p.Castle |= CastleBK
		}
		if p.Board[56] == BR {
			p.Castle |= CastleBQ
		}
	}
}
