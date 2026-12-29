package chess

import (
	"context"
	"slices"
	"testing"
	"time"
)

func TestComputerLevels(t *testing.T) {
	g := New()
	initial := g.Position
	for _, level := range []string{Easy, Medium, Hard} {
		start := time.Now()
		m, depth := g.Analysis().ChooseWithDepth(context.Background(), level)
		t.Logf("%s: %v, depth %d (%s)", level, m, depth, time.Since(start))
		if depth <= 0 || depth > map[string]int{Easy: 2, Medium: 4, Hard: 8}[level] {
			t.Fatalf("wrong depth %d for %s", depth, level)
		}
		if !slices.Contains(g.Legal, m) || g.Position != initial {
			t.Fatalf("bad computer move %v", m)
		}
	}
	if ValidLevel("typo") {
		t.Fatal("unknown level")
	}
}

func TestComputerSeesMate(t *testing.T) {
	for _, level := range []string{Easy, Medium, Hard} {
		g := start(setup(Red, "kE1 KE10 PE7 RA2 RI5"))
		m := g.Analysis().Choose(context.Background(), level)
		if !g.Play(m) || g.Result != "mate" || g.Winner != Red {
			t.Fatalf("%s missed mate in one: %v %q", level, m, g.Result)
		}
	}
}

func immediateMate(p Position) bool {
	for _, m := range p.Legal() {
		next := p
		next.push(m)
		if next.InCheck(next.Turn) && len(next.Legal()) == 0 {
			return true
		}
	}
	return false
}

func TestBeginnerLooksAtTheReply(t *testing.T) {
	for _, tc := range []struct {
		position string
		bait     Move
	}{
		{"kE1 KF10 RB8 nB6 rB3", move("B8", "B6")},
		{"kE1 KF10 RE8 bE3 rB3", move("E8", "E3")},
		{"kE1 KF10 RH8 cH3 rI3", move("H8", "H3")},
	} {
		g := start(setup(Red, tc.position))
		if !slices.Contains(g.Legal, tc.bait) {
			t.Fatal("invalid exercise")
		}
		for i := 0; i < 16; i++ {
			m, d := g.Analysis().ChooseWithDepth(context.Background(), Easy)
			if m == tc.bait || d != 2 || !slices.Contains(g.Legal, m) {
				t.Fatalf("bad exchange in %s: %v", tc.position, m)
			}
		}
	}
	p := setup(Red, "KE10 kE1 pE4 rA9 rI6 RC8 nC5")
	greedy := p
	greedy.push(move("C8", "C5"))
	if !immediateMate(greedy) {
		t.Fatal("bait should allow immediate mate")
	}
	for i := 0; i < 10; i++ {
		n := p
		n.push(start(p).Analysis().Choose(context.Background(), Easy))
		if immediateMate(n) {
			t.Fatal("ignored an immediate mate threat")
		}
	}
}

func TestMediumCanPlanPastTheFirstReply(t *testing.T) {
	// A free horse tempts a two-ply opponent. A deeper search finds a
	// move after which every black response allows an immediate mate.
	g := start(setup(Red, "kE1 KE10 PE7 RA3 RI4 nA7"))
	if immediateMate(g.Position) {
		t.Fatal("not a three-ply exercise")
	}
	m, depth := g.Analysis().ChooseWithDepth(context.Background(), Medium)
	if depth > 4 || !g.Play(m) || len(g.Legal) == 0 {
		t.Fatalf("unexpected choice: %v", m)
	}
	for _, reply := range g.Legal {
		next := g.Position
		next.push(reply)
		if !immediateMate(next) {
			t.Fatalf("%v missed a forced win after %v", m, reply)
		}
	}
}

func TestPrincipalVariationMatchesFullWindow(t *testing.T) {
	for _, p := range []Position{Initial(), setup(Red, "kE1 KE10 PE7 RA3 RI4 nA7"), setup(Black, "kE1 KE10 pE4 RE6 NB7 rC6")} {
		run := func(play bool) int {
			s := search{Analysis: Analysis{board: p}, ctx: context.Background(), qdepth: 2, table: make([]entry, 2048), play: play}
			score := s.negamax(3, 0, -infinity, infinity)
			if s.board != p {
				t.Fatal("unbalanced push or pop")
			}
			return score
		}
		if run(true) != run(false) {
			t.Fatalf("different three-ply score for %s", p.String())
		}
	}
}

func TestComputerCancels(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	g := New()
	start := time.Now()
	m := g.Analysis().Choose(ctx, Hard)
	if !slices.Contains(g.Legal, m) || time.Since(start) > 500*time.Millisecond {
		t.Fatal("did not cancel cleanly")
	}
}
