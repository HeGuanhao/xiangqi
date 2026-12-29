package chess

import (
	"slices"
	"testing"
)

func TestAdviceUsesLegalReplies(t *testing.T) {
	g := New()
	for ply := 0; ply < 6; ply++ {
		before := g.Position
		work := g.Coach()
		// Move immediately, even before the analysis was scheduled.
		if !g.Play(g.Legal[(7*ply+1)%len(g.Legal)]) {
			t.Fatal("couldn't advance main game")
		}
		after := g.Position
		advice := work()
		if g.Position != after || len(g.Moves) != ply+1 {
			t.Fatal("advice touched the live game")
		}
		if !slices.Contains(before.Legal(), advice.Suggestion.Move) {
			t.Fatal("suggestion is not a legal move")
		}
		exposed := make(map[Move]int)
		for _, x := range advice.Exposed {
			exposed[x.Move] = x.By
		}
		for _, m := range before.Legal() {
			trial := start(before)
			trial.Play(m)
			if m == advice.Suggestion.Move && (trial.Moves[0] != advice.Suggestion || trial.Result != advice.Result) {
				t.Fatal("incorrect explanation")
			}
			by, marked := exposed[m]
			possible := slices.ContainsFunc(trial.Legal, func(r Move) bool { return r.To == m.To })
			if marked != possible || (marked && !slices.Contains(trial.Legal, Move{by, m.To})) {
				t.Fatalf("bad exposure %v by %d", m, by)
			}
		}
	}
}

func TestAdviceFinishingMove(t *testing.T) {
	g := start(lessonPosition("kE1 KE10 PE7 RA2 RI5"))
	advice := g.Coach()()
	if advice.Result != "mate" || !advice.Suggestion.Check || advice.Suggestion.Move != lessonMove("I5-I1") {
		t.Fatalf("missed mate %+v", advice)
	}
}

func TestAdviceDescribesConcreteThreats(t *testing.T) {
	g := New()
	before := g.Legal
	if !g.Play(lessonMove("H8-E8")) {
		t.Fatal("central cannon")
	}
	advice := Advice{Suggestion: g.Moves[0]}
	advice.describe(before, g.Position)
	if advice.Target == nil || *advice.Target != squareAt("E4") || g.Position.Turn != Black {
		t.Fatalf("central cannon should attack the black pawn at E4, got %+v", advice)
	}
	before = g.Legal
	if !g.Play(lessonMove("H1-G3")) {
		t.Fatal("develop horse")
	}
	advice = Advice{Suggestion: g.Moves[1]}
	advice.describe(before, g.Position)
	if advice.Defends == nil || *advice.Defends != lessonMove("E8-E4") || g.Position.Turn != Red {
		t.Fatalf("black horse should defend the center pawn against the cannon, got %+v", advice)
	}
	if !g.Play(*advice.Defends) || !g.Play(lessonMove("G3-E4")) {
		t.Fatal("the advertised recapture must actually work")
	}
	g = start(lessonPosition("kD1 KE10 NA10"))
	before = g.Legal
	if !g.Play(lessonMove("A10-B8")) {
		t.Fatal("develop corner horse")
	}
	advice = Advice{Suggestion: g.Moves[0]}
	advice.describe(before, g.Position)
	if advice.ExtraMoves != 4 {
		t.Fatalf("wrong horse mobility change %+v", advice)
	}
}

func TestAdviceChecksEscapeAgainstAllReplies(t *testing.T) {
	for _, tc := range []struct {
		pieces string
		safe   bool
	}{
		{"kE1 KF10 RB8 rB3", true},
		{"kE1 KF10 RB8 rB3 rD3", false},
	} {
		g := start(lessonPosition(tc.pieces))
		before := g.Legal
		if !g.Play(lessonMove("B8-D8")) {
			t.Fatal("bad example")
		}
		hint := Advice{Suggestion: g.Moves[0]}
		hint.describe(before, g.Position)
		if tc.safe != (hint.Escapes != nil) || tc.safe && *hint.Escapes != squareAt("B3") {
			t.Fatalf("incorrect escape detected for %s", tc.pieces)
		}
	}
}
