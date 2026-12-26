package chess

import (
	"sync"
	"testing"
)

func TestChancesUseOpeningPriorAndPreserveBoard(t *testing.T) {
	g := New()
	prior := g.Position.Chances(0)
	if prior != units([3]float64{float64(initialCounts[0]), float64(initialCounts[1]), float64(initialCounts[2])}) {
		t.Fatalf("wrong historical opening %v", prior)
	}
	for i, m := range []Move{{70, 67}, {3, 13}, {67, 31}, {13, 3}, {64, 37}, {1, 20}} {
		if !g.Play(m) {
			t.Fatalf("illegal fixture %v", m)
		}
		before := g.Position
		got := g.Position.Chances(i + 1)
		if got[0]+got[1]+got[2] != 10000 || g.Position != before {
			t.Fatalf("bad odds or changed position on ply %d: %v", i+1, got)
		}
	}
	if got := g.Position.Chances(6); got[0] <= got[2] || got[0] <= prior[0] {
		t.Fatalf("red can mate next move, got %v", got)
	}
}

func TestChancesStableAcrossGames(t *testing.T) {
	cases := []Position{
		setup(Red, "kE1 KD10 RD2 RF2 RA3 pI4"),
		setup(Black, "KE10 kD1 rD9 rF9 rA8 PI7"),
		Initial(),
	}
	var want []positionScore
	for i, p := range cases {
		estimate := p.Chances(42)
		if i == 0 && estimate[0] <= estimate[2] || i == 1 && estimate[0] >= estimate[2] {
			t.Fatalf("wrong side for position %d: %v", i, estimate)
		}
		want = append(want, measure(p, 42))
	}
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 3; j++ {
				for k, p := range cases {
					if got := measure(p, 42); got != want[k] {
						t.Errorf("unstable features: %+v, want %+v", got, want[k])
					}
				}
			}
		}()
	}
	wg.Wait()
}

func TestChancesRounding(t *testing.T) {
	for input, expected := range map[[3]float64]Chances{
		{1, 1, 1}: {3334, 3333, 3333},
		{0, 3, 1}: {0, 7500, 2500},
		{4, 2, 0}: {6667, 3333, 0},
	} {
		if got := units(input); got != expected {
			t.Errorf("%v: got %v, want %v", input, got, expected)
		}
	}
}

func BenchmarkChances(b *testing.B) {
	g := New()
	g.Play(Move{70, 67})
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = g.Position.Chances(1)
	}
}
