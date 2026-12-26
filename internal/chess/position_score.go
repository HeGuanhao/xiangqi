package chess

import (
	"context"
	"math"
	"sync"
)

// Everything here must be knowable at the time the board is displayed.
// Scores are from Red's perspective regardless of seat or board orientation.
type positionScore struct {
	ply, turn, power, material, static, one, two, three, depth int
	redAttack, blackAttack, redShield, blackShield, check      int
}

var evaluators = sync.Pool{New: func() any {
	return &search{ctx: context.Background(), qdepth: 3, nodeLimit: 8400, table: make([]entry, 2048)}
}}

func measure(p Position, ply int) positionScore {
	f := positionScore{ply: ply, turn: int(p.Turn), static: evaluate(&p) * int(p.Turn)}
	if p.InCheck(p.Turn) {
		f.check = 1
	}
	for _, piece := range p.cells {
		if piece == Empty {
			continue
		}
		sign := 1
		attack, shield := &f.redAttack, &f.redShield
		if piece < 0 {
			sign, attack, shield = -1, &f.blackAttack, &f.blackShield
		}
		f.material += sign * value[piece.kind()]
		switch piece.kind() {
		case Rook, Cannon, Horse, Pawn:
			*attack += value[piece.kind()]
		case Guard, Elephant:
			*shield += value[piece.kind()]
		}
	}
	f.power = f.redAttack + f.blackAttack

	// Reuse only scratch storage. History from another game or search must
	// never influence an estimate. A stopped iteration is discarded in full.
	s := evaluators.Get().(*search)
	s.Analysis = Analysis{board: p}
	s.nodes, s.stopped = 0, false
	clear(s.table)
	s.history = [2][90][90]int{}
	s.killers = [24]Move{}
	f.one, f.two, f.three = f.static, f.static, f.static
	for d := 1; d <= 3; d++ {
		score := s.negamax(d, 0, -infinity, infinity) * f.turn
		if s.stopped {
			break
		}
		f.three, f.depth = score, d
		if d <= 2 {
			f.two = score
		}
		if d == 1 {
			f.one = score
		}
		if abs(score) > mate-100 {
			break
		}
	}
	evaluators.Put(s)
	return f
}

// Use the same feature extraction in the offline fit and in the game. The
// first three inputs also define the material-only baseline. Compress large
// margins: a short tactical search is least trustworthy far out in the tails.
func (f positionScore) features() [30]float64 {
	scale := func(v int) float64 { return math.Asinh(float64(min(1800, max(-1800, v))) / 220) }
	m, stand := scale(f.material), scale(f.static)
	a, b, c := scale(f.one), scale(f.two), scale(f.three)
	phase := float64(f.power) / 8660 // both armies' initial attacking material
	turn, check := float64(f.turn), float64(f.check)
	shield := float64(f.redShield-f.blackShield) / 425
	attack := scale(f.redAttack - f.blackAttack)
	opening := max(0, 1-float64(f.ply)/40)
	short := 0.
	if f.depth < 3 {
		short = 1
	}
	return [30]float64{
		1, m, math.Abs(m),
		phase, phase * phase, opening, turn, turn * phase, check, turn * check,
		stand, math.Abs(stand), shield, math.Abs(shield), float64(f.redShield+f.blackShield) / 1700,
		attack, math.Abs(attack),
		a, b, c, math.Abs(a), math.Abs(b), math.Abs(c),
		math.Abs(b - c), math.Abs(a - c), c * phase, math.Abs(c) * phase,
		short, short * turn, turn * opening,
	}
}
