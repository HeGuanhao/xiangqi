package chess

import "slices"

type Record struct {
	Move
	Piece string `json:"piece"`
	Taken string `json:"taken,omitempty"`
	Check bool   `json:"check,omitempty"`
}

// Game keeps the exact positions so undo and threefold repetition do not
// depend on search hashes. Position i is the board after i half-moves.
type Game struct {
	Position  Position
	Moves     []Record
	Legal     []Move
	Check     bool
	Winner    Side
	Result    string
	positions []Position
}

func New() *Game {
	return start(Initial())
}

func start(pos Position) *Game {
	g := &Game{Position: pos, positions: []Position{pos}, Moves: []Record{}}
	g.update()
	return g
}

func (g *Game) Play(m Move) bool {
	if g.Result != "" || !slices.Contains(g.Legal, m) {
		return false
	}
	p := &g.Position
	record := Record{Move: m, Piece: p.cells[m.From].Symbol()}
	if captured := p.push(m); captured != Empty {
		record.Taken = captured.Symbol()
	}
	record.Check = p.InCheck(p.Turn)
	g.Moves = append(g.Moves, record)
	g.positions = append(g.positions, *p)
	g.update()
	return true
}

func (g *Game) Undo(n int) bool {
	last := len(g.Moves) - n
	if n <= 0 || last < 0 {
		return false
	}
	g.Position = g.positions[last]
	g.positions = g.positions[:last+1]
	g.Moves = g.Moves[:last]
	g.update()
	return true
}

func (g *Game) Finish(winner Side, reason string) {
	g.Winner, g.Result = winner, reason
	g.Legal = nil
}

func (g *Game) update() {
	g.Winner, g.Result = 0, ""
	p := &g.Position
	g.Check = p.InCheck(p.Turn)
	g.Legal = p.Legal()
	if len(g.Legal) == 0 {
		if g.Check {
			g.Finish(-p.Turn, "mate")
		} else {
			g.Finish(-p.Turn, "stalemate")
		}
		return
	}
	// Casual time-free rules: a unilateral perpetual checker loses, other
	// threefold repetitions and 60 full moves without a capture are draws.
	n := len(g.Moves)
	allChecks := [2]bool{true, true}
	matches := 1
	turn := p.Turn
	for i := n - 1; i >= 0; i-- {
		r := g.Moves[i]
		if r.Taken != "" {
			break
		}
		turn = -turn
		if !r.Check {
			allChecks[sideIndex(turn)] = false
		}
		if g.positions[i] == *p {
			matches++
			if matches == 3 {
				switch {
				case allChecks[0] && !allChecks[1]:
					g.Finish(Black, "perpetual")
				case !allChecks[0] && allChecks[1]:
					g.Finish(Red, "perpetual")
				default:
					g.Finish(0, "repeat")
				}
				return
			}
		}
		if n-i >= 120 {
			g.Finish(0, "quiet")
			return
		}
	}
}
