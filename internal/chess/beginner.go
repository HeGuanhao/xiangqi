package chess

import (
	"context"
	"math/rand"
	"slices"
)

// Easy considers a move and one opponent reply. Count legal defenders of
// a capture square without searching a third turn. Otherwise the horizon
// makes every defended horse in the starting position look like a free gift.
func (p *Position) replyValue(last Move, captured Piece) int {
	var buf [128]Move
	mobile, protected := false, false
	for _, next := range p.candidates(buf[:0], false) {
		if mobile && next.To != last.To {
			continue
		}
		taken := p.push(next)
		ok := !p.InCheck(-p.Turn)
		p.pop(next, taken)
		if ok {
			mobile = true
			if captured != Empty && next.To == last.To {
				protected = true
			}
			if captured == Empty || protected {
				break
			}
		}
	}
	if !mobile {
		return -mate + 2
	}
	v := evaluate(p)
	if protected {
		v += value[p.cells[last.To].kind()]
	}
	if p.InCheck(p.Turn) {
		v -= 24
	}
	return v
}

// Keep variety among near-equal moves. Never mix in a move losing a
// major piece or allowing mate when a substantially safer choice exists.
func (a Analysis) beginner(ctx context.Context, legal []Move) (Move, int) {
	type candidate struct {
		m     Move
		score int
	}
	var choices []candidate
	best := -infinity
	p := &a.board
	for _, move := range legal {
		if ctx.Err() != nil {
			return legal[0], 0
		}
		taken := p.push(move)
		replies := p.Legal()
		if len(replies) == 0 {
			return move, 1 // mate or stalemate
		}
		worst := infinity
		for _, reply := range replies {
			captured := p.push(reply)
			v := p.replyValue(reply, captured)
			p.pop(reply, captured)
			worst = min(worst, v)
			if worst <= -mate+2 {
				break
			}
		}
		if slices.Contains(a.recent, p.key) && worst > -mate+100 {
			worst -= 75
		}
		p.pop(move, taken)
		if worst > best {
			best = worst
		}
		choices = append(choices, candidate{move, worst})
	}
	// A pawn is worth 100. Pick from at most four moves within a quarter
	// pawn of the best two-ply result, instead of adding unrestricted noise.
	slices.SortStableFunc(choices, func(i, j candidate) int { return j.score - i.score })
	n := 1
	for n < min(4, len(choices)) && choices[n].score >= best-25 {
		n++
	}
	return choices[rand.Intn(n)].m, 2
}
