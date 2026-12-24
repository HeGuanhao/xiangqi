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
		m := g.Analysis().Choose(context.Background(), level)
		t.Logf("%s: %v (%s)", level, m, time.Since(start))
		if !slices.Contains(g.Legal, m) || g.Position != initial {
			t.Fatalf("bad computer move %v", m)
		}
	}
	if ValidLevel("typo") {
		t.Fatal("unknown level")
	}
}

func TestComputerSeesMate(t *testing.T) {
	for _, level := range []string{Medium, Hard} {
		g := start(setup(Red, "kE1 KD10 RD2 RF2 RA3 pI4"))
		m := g.Analysis().Choose(context.Background(), level)
		if !g.Play(m) || g.Result != "mate" || g.Winner != Red {
			t.Fatalf("%s missed mate in one: %v %q", level, m, g.Result)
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
