package chess

import (
	"math/rand"
	"slices"
	"strings"
	"testing"
)

func sq(s string) int {
	row := int(s[1] - '1')
	if len(s) == 3 {
		row = 9
	}
	return row*9 + int(s[0]-'A')
}

func move(a, b string) Move { return Move{sq(a), sq(b)} }

func setup(side Side, pieces string) Position {
	p := []byte(strings.Repeat(".", 90))
	for _, v := range strings.Fields(pieces) {
		p[sq(v[1:])] = v[0]
	}
	return fromRows(side, string(p))
}

func perft(p *Position, depth int) int {
	if depth == 0 {
		return 1
	}
	count := 0
	for _, m := range p.Legal() {
		v := p.push(m)
		count += perft(p, depth-1)
		p.pop(m, v)
	}
	return count
}

func TestInitialPerft(t *testing.T) {
	p := Initial()
	for d, want := range []int{1, 44, 1920, 79666, 3290240} {
		if d == 4 && testing.Short() {
			break
		}
		if got := perft(&p, d); got != want {
			t.Fatalf("depth %d: %d, want %d", d, got, want)
		}
		if p != Initial() {
			t.Fatalf("generation mutated the position at depth %d", d)
		}
	}
}

func TestMovement(t *testing.T) {
	for _, tc := range []struct {
		name, pieces, from, to string
		ok                     bool
	}{
		{"rook", "KE10 kD1 RA5", "A5", "I5", true},
		{"rook blocked", "KE10 kD1 RA5 pC5", "A5", "F5", false},
		{"blocked horse", "KE10 kD1 NB8 pC8", "B8", "D7", false},
		{"horse other leg", "KE10 kD1 NB8 pC8", "B8", "C6", true},
		{"elephant eye", "KE10 kD1 BC10 PD9", "C10", "E8", false},
		{"elephant river", "KE10 kD1 BE8", "E8", "G6", true},
		{"elephant across river", "KE10 kD1 BG6", "G6", "I4", false},
		{"guard palace", "KE10 kD1 AD10", "D10", "C9", false},
		{"guard diagonal", "KE10 kD1 AD10", "D10", "E9", true},
		{"general palace", "KD10 kE1", "D10", "C10", false},
		{"general diagonal", "KD10 kF1", "D10", "E9", false},
		{"cannon needs screen", "KE10 kD1 CB8 nB2", "B8", "B2", false},
		{"cannon capture", "KE10 kD1 CB8 pB6 nB2", "B8", "B2", true},
		{"double screen", "KE10 kD1 CB8 pB6 PB5 nB2", "B8", "B2", false},
		{"cannon cannot jump to empty", "KE10 kD1 CB8 pB6", "B8", "B2", false},
		{"pawn before river", "KE10 kD1 PG6", "G6", "H6", false},
		{"pawn after river", "KE10 kD1 PG5", "G5", "H5", true},
		{"pawn retreat", "KE10 kD1 PG5", "G5", "G6", false},
		{"flying generals", "KE10 kE1 RE6", "E6", "A6", false},
		{"pin", "KE10 kF1 RE6 rE1", "E6", "F6", false},
		{"escape", "KE10 kF1 rE1", "E10", "D10", true},
		{"cannon check by adding a screen", "KE10 kF1 RD6 cE1", "D6", "E6", false},
		{"friendly capture", "KE10 kD1 RA8 PA6", "A8", "A6", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := setup(Red, tc.pieces)
			if slices.Contains(p.Legal(), move(tc.from, tc.to)) != tc.ok {
				t.Fatalf("%s to %s, want legal=%t", tc.from, tc.to, tc.ok)
			}
		})
	}
}

func TestChecks(t *testing.T) {
	for _, tc := range []struct {
		pieces string
		side   Side
		want   bool
	}{
		{"kD1 KE10 nC9", Red, true},
		{"kD1 KE10 nC9 PD9", Red, false},
		{"kD1 KE10 nC9 PC10", Red, true},
		{"kD1 KE10 cE2 pE3", Red, true},
		{"kD1 KE10 cE2 pE3 PE4", Red, false},
		{"kD1 KE10 cE2", Red, false},
		{"kE1 KE10", Black, true},
		{"kE1 KD10 PE2", Black, true},
		{"kE2 KD10 PE1", Black, false},
		{"kE1 KD10 PF1", Black, true},
		{"kE1 KD10 pC10", Red, true},
	} {
		p := setup(tc.side, tc.pieces)
		if p.InCheck(tc.side) != tc.want {
			t.Errorf("%s: want check=%t", tc.pieces, tc.want)
		}
	}
}

func TestEndings(t *testing.T) {
	for _, tc := range []struct{ pieces, reason string }{
		{"kE1 KE10 RE2 RD2 RF2", "mate"},
		{"kE1 KE10 PE5 RD3 RF3 RA2", "stalemate"},
	} {
		g := start(setup(Black, tc.pieces))
		if g.Result != tc.reason || g.Winner != Red || g.Play(Move{4, 13}) {
			t.Errorf("%s: got %q %v, legal %v", tc.pieces, g.Result, g.Winner, g.Legal)
		}
	}
}

func TestRepetitionAndUndo(t *testing.T) {
	g := New()
	cycle := []Move{move("B10", "C8"), move("B1", "C3"), move("C8", "B10"), move("C3", "B1")}
	for i := 0; i < 8; i++ {
		if !g.Play(cycle[i%4]) {
			t.Fatal("illegal", i)
		}
	}
	if g.Result != "repeat" || g.Winner != 0 || len(g.Legal) > 0 {
		t.Fatal("missing draw")
	}
	if !g.Undo(8) || g.Result != "" || g.Position != Initial() || len(g.Legal) != 44 || g.Undo(1) {
		t.Fatal("undo failed")
	}
	if g.Play(Move{-1, 0}) || g.Play(Move{0, 100000}) || g.Play(move("A1", "A2")) {
		t.Fatal("invalid move accepted")
	}
}

func TestLongCheckLoses(t *testing.T) {
	g := start(setup(Red, "kE1 RD3 KE10 PE6"))
	cycle := []Move{move("D3", "E3"), move("E1", "D1"), move("E3", "D3"), move("D1", "E1")}
	for i := 0; i < 8; i++ {
		if !g.Play(cycle[i%4]) {
			t.Fatal("illegal", i)
		}
	}
	if g.Result != "perpetual" || g.Winner != Black {
		t.Fatalf("perpetual result=%q winner=%v", g.Result, g.Winner)
	}
}

func TestRandomPlayRestoresPosition(t *testing.T) {
	r := rand.New(rand.NewSource(42))
	for i := 0; i < 12; i++ {
		g := New()
		for j := 0; j < 140 && g.Result == ""; j++ {
			m := g.Legal[r.Intn(len(g.Legal))]
			if !g.Play(m) || g.Position.InCheck(-g.Position.Turn) {
				t.Fatalf("bad move %v", m)
			}
			if g.Position != fromRows(g.Position.Turn, g.Position.String()) {
				t.Fatal("incremental state diverged")
			}
		}
		if !g.Undo(len(g.Moves)) || g.Position != Initial() {
			t.Fatal("undo changed board")
		}
	}
}
