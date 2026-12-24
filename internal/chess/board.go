// Package chess implements Chinese chess. Square 0 is the upper left (A1)
// from Red's perspective. Only the UI rotates the coordinate system.
package chess

import (
	"math/rand"
	"strings"
)

type Side int8

const (
	Red   Side = 1
	Black Side = -1
)

func (s Side) String() string {
	switch s {
	case Red:
		return "red"
	case Black:
		return "black"
	}
	return ""
}

// Positive pieces belong to Red, negative pieces to Black.
type Piece int8

const (
	Empty Piece = iota
	King
	Guard
	Elephant
	Horse
	Rook
	Cannon
	Pawn
)

const symbols = "pcrnbak.KABNRCP"

func (v Piece) Symbol() string {
	return string(symbols[v+7])
}

func (v Piece) kind() Piece {
	if v < 0 {
		return -v
	}
	return v
}

type Move struct {
	From int `json:"from"`
	To   int `json:"to"`
}

type Position struct {
	cells [90]Piece
	Turn  Side
	kings [2]int
	key   uint64 // incremental position index used by the search, never for adjudication
}

func (p *Position) String() string {
	var s strings.Builder
	s.Grow(90)
	for _, piece := range p.cells {
		s.WriteByte(symbols[piece+7])
	}
	return s.String()
}

func sideIndex(s Side) int {
	if s == Red {
		return 0
	}
	return 1
}

func Initial() Position {
	return fromRows(Red,
		"rnbakabnr",
		".........",
		".c.....c.",
		"p.p.p.p.p",
		".........",
		".........",
		"P.P.P.P.P",
		".C.....C.",
		".........",
		"RNBAKABNR",
	)
}

func fromRows(turn Side, rows ...string) Position {
	p := Position{Turn: turn, kings: [2]int{-1, -1}}
	if turn == Black {
		p.key = turnKey
	}
	for i, s := range strings.Join(rows, "") {
		v := Piece(strings.IndexRune(symbols, s) - 7)
		p.cells[i] = v
		p.key ^= keys[i][v+7]
		if v.kind() == King {
			p.kings[sideIndex(Side(v))] = i
		}
	}
	return p
}

type step struct {
	to, block int // block is the horse leg / elephant eye or -1
}

var (
	rays         [90][4][]int
	steps        [2][8][90][]step
	horseAttacks [90][]step
	keys         [90][15]uint64
	turnKey      uint64
)

func inside(x, y int) bool { return x >= 0 && x < 9 && y >= 0 && y < 10 }

func init() {
	straight := [][2]int{{0, -1}, {0, 1}, {-1, 0}, {1, 0}}
	diagonal := [][2]int{{-1, -1}, {1, -1}, {-1, 1}, {1, 1}}
	knights := [][2]int{{-1, -2}, {1, -2}, {-1, 2}, {1, 2}, {-2, -1}, {-2, 1}, {2, -1}, {2, 1}}
	random := rand.New(rand.NewSource(61))
	turnKey = random.Uint64()
	for i := 0; i < 90; i++ {
		x, y := i%9, i/9
		for j := range keys[i] {
			if j != 7 { // an empty square contributes nothing
				keys[i][j] = random.Uint64()
			}
		}
		for k, d := range straight {
			for a, b := x+d[0], y+d[1]; inside(a, b); a, b = a+d[0], b+d[1] {
				rays[i][k] = append(rays[i][k], 9*b+a)
			}
		}
		for idx, s := range []int{1, -1} {
			add := func(v Piece, dx, dy, block int) {
				a, b := x+dx, y+dy
				if !inside(a, b) {
					return
				}
				switch v {
				case King, Guard:
					if a < 3 || a > 5 || (s == 1 && b < 7) || (s == -1 && b > 2) {
						return
					}
				case Elephant:
					if (s == 1 && b < 5) || (s == -1 && b > 4) {
						return
					}
				}
				to := 9*b + a
				steps[idx][v][i] = append(steps[idx][v][i], step{to, block})
				if v == Horse && idx == 0 {
					horseAttacks[to] = append(horseAttacks[to], step{i, block})
				}
			}
			for _, d := range straight {
				add(King, d[0], d[1], -1)
			}
			for _, d := range diagonal {
				add(Guard, d[0], d[1], -1)
				add(Elephant, 2*d[0], 2*d[1], i+d[0]+9*d[1])
			}
			for _, d := range knights {
				add(Horse, d[0], d[1], i+d[0]/2+9*(d[1]/2))
			}
			add(Pawn, 0, -s, -1)
			if (s == 1 && y < 5) || (s == -1 && y > 4) {
				add(Pawn, -1, 0, -1)
				add(Pawn, 1, 0, -1)
			}
		}
	}
}

// InCheck looks outwards from the general. An opposing guard or elephant
// cannot reach this palace. A cannon needs exactly one intervening piece.
func (p *Position) InCheck(s Side) bool {
	k := p.kings[sideIndex(s)]
	if k < 0 {
		return true
	}
	enemy := Piece(-s)
	for dir := range rays[k] {
		screen := false
		for distance, at := range rays[k][dir] {
			v := p.cells[at]
			if v == Empty {
				continue
			}
			if screen {
				if v == enemy*Cannon {
					return true
				}
				break
			}
			if v == enemy*Rook || (dir < 2 && v == enemy*King) {
				return true
			}
			if distance == 0 && v == enemy*Pawn && (dir >= 2 || (s == Red && dir == 0) || (s == Black && dir == 1)) {
				return true
			}
			screen = true
		}
	}
	for _, h := range horseAttacks[k] {
		if p.cells[h.to] == enemy*Horse && p.cells[h.block] == Empty {
			return true
		}
	}
	return false
}

// push and pop are paired on every branch, including a cancelled search.
func (p *Position) push(m Move) Piece {
	v, taken := p.cells[m.From], p.cells[m.To]
	p.key ^= keys[m.From][v+7] ^ keys[m.To][v+7] ^ keys[m.To][taken+7] ^ turnKey
	p.cells[m.From], p.cells[m.To] = Empty, v
	if v.kind() == King {
		p.kings[sideIndex(p.Turn)] = m.To
	}
	p.Turn = -p.Turn
	return taken
}

func (p *Position) pop(m Move, taken Piece) {
	v := p.cells[m.To]
	p.Turn = -p.Turn
	if v.kind() == King {
		p.kings[sideIndex(p.Turn)] = m.From
	}
	p.cells[m.From], p.cells[m.To] = v, taken
	p.key ^= keys[m.From][v+7] ^ keys[m.To][v+7] ^ keys[m.To][taken+7] ^ turnKey
}

// Generate candidates separately so the search can stop after a cutoff
// without testing the legality of the other candidates.
func (p *Position) candidates(moves []Move, capturesOnly bool) []Move {
	own := Piece(p.Turn)
	idx := sideIndex(p.Turn)
	for from, v := range p.cells {
		kind := own * v
		if kind <= 0 {
			continue
		}
		if kind == Rook || kind == Cannon {
			for dir := range rays[from] {
				screen := false
				for _, to := range rays[from][dir] {
					target := p.cells[to] * own
					if target == 0 {
						if !screen && !capturesOnly {
							moves = append(moves, Move{from, to})
						}
						continue
					}
					if kind == Cannon && !screen {
						screen = true
						continue
					}
					if target < 0 && target != -King {
						moves = append(moves, Move{from, to})
					}
					break
				}
			}
		} else {
			for _, st := range steps[idx][kind][from] {
				target := p.cells[st.to] * own
				if target > 0 || target == -King || (capturesOnly && target == 0) {
					continue
				}
				if st.block < 0 || p.cells[st.block] == Empty {
					moves = append(moves, Move{from, st.to})
				}
			}
		}
	}
	return moves
}

func (p *Position) Legal() []Move {
	moves := p.candidates(make([]Move, 0, 56), false)
	valid := moves[:0]
	for _, m := range moves {
		taken := p.push(m)
		if !p.InCheck(-p.Turn) {
			valid = append(valid, m)
		}
		p.pop(m, taken)
	}
	return valid
}
