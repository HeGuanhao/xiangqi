package chess

import (
	"context"
	"slices"
)

// Exposure gives one legal reply that captures the piece just moved. It
// describes a possibility, not a verdict on whether the trade is good.
type Exposure struct {
	Move
	By int `json:"by"`
}

type Advice struct {
	Suggestion Record     `json:"suggestion"`
	Result     string     `json:"result,omitempty"`
	Exposed    []Exposure `json:"exposed,omitempty"`
	Target     *int       `json:"target,omitempty"`
	Escapes    *int       `json:"escapes,omitempty"`
	Defends    *Move      `json:"defends,omitempty"`
	ExtraMoves int        `json:"extraMoves,omitempty"`
}

// Explain a quiet recommendation using the position immediately after the
// move. The opponent has not replied yet. An attack is not a promised capture.
func (a *Advice) describe(before []Move, after Position) {
	m := a.Suggestion
	if a.Result != "" || m.Check || m.Taken != "" {
		return
	}
	// If the player passed instead, could the opponent take this piece?
	// Only report an escape when no legal reply can capture it after moving.
	previous := after
	previous.pop(m.Move, Empty)
	previous.Turn = -previous.Turn
	previous.key ^= turnKey
	for _, threat := range previous.Legal() {
		if threat.To == m.From {
			attacker := threat.From
			a.Escapes = &attacker
			break
		}
	}
	// Name an actual capture that can be answered by the moved piece.
	// Geometry alone misses discovered checks, pins and blocked horse legs.
	for _, reply := range after.Legal() {
		if reply.To == m.To {
			a.Escapes = nil
		}
		victim := after.cells[reply.To]
		if victim == Empty || reply.To == m.To || a.Defends != nil && value[victim.kind()] <= value[after.cells[a.Defends.To].kind()] {
			continue
		}
		next := after
		next.push(reply)
		if slices.Contains(next.Legal(), Move{m.To, reply.To}) {
			threat := reply
			a.Defends = &threat
		}
	}
	after.Turn = -after.Turn
	after.key ^= turnKey
	for _, choice := range before {
		if choice.From == m.From {
			a.ExtraMoves--
		}
	}
	for _, choice := range after.Legal() {
		if choice.From != m.To {
			continue
		}
		a.ExtraMoves++
		to := choice.To
		if after.cells[to] != Empty && (a.Target == nil || value[after.cells[to].kind()] > value[after.cells[*a.Target].kind()]) {
			a.Target = &to
		}
	}
}

// Coach copies the game before returning the work. The owner can move or
// undo while we examine the old position. Play also handles game-ending draws,
// for which a hypothetical capture on the following turn would be misleading.
func (g *Game) Coach() func() Advice {
	copyGame := *g
	copyGame.Moves = slices.Clone(g.Moves)
	copyGame.positions = slices.Clone(g.positions)
	return func() Advice {
		var advice Advice
		if copyGame.Result != "" {
			return advice
		}
		best := copyGame.Analysis().Choose(context.Background(), Medium)
		before := copyGame.Legal
		for _, move := range before {
			copyGame.Play(move)
			if move == best {
				advice.Suggestion = copyGame.Moves[len(copyGame.Moves)-1]
				advice.Result = copyGame.Result
				advice.describe(before, copyGame.Position)
			}
			for _, reply := range copyGame.Legal {
				if reply.To == move.To {
					advice.Exposed = append(advice.Exposed, Exposure{move, reply.From})
					break
				}
			}
			copyGame.Undo(1)
		}
		return advice
	}
}
