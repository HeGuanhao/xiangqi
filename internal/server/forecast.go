package server

import (
	"sync"

	"xiangqi/internal/chess"
)

// Like the move log, index 0 is the starting position. An agreement or
// resignation never changes an estimate. A terminal move adds a result,
// not a fictitious 100% forecast to the end of the chart.
func (r *room) trackPosition() {
	ply := len(r.game.Moves)
	if len(r.forecasts) > ply {
		clear(r.forecasts[ply+1:])
		r.forecasts = r.forecasts[:ply+1]
	} else if r.game.Result == "" {
		position := r.game.Position
		r.forecasts = append(r.forecasts, sync.OnceValue(func() chess.Chances {
			return position.Chances(ply)
		}))
	}
}

// Evaluate immutable board copies after the hub mutex is released. Both
// seats and subsequent reconnects reuse the very same result for each ply.
func (s *snapshot) resolveChances() {
	s.Chances = make([]chess.Chances, len(s.pendingChances))
	for i, read := range s.pendingChances {
		s.Chances[i] = read()
	}
	s.pendingChances = nil
}
