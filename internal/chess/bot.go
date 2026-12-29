package chess

import (
	"context"
	"math/rand"
	"time"
)

const (
	Easy     = "low"
	Medium   = "medium"
	Hard     = "high"
	mate     = 30000
	infinity = 32000
)

func ValidLevel(level string) bool {
	return level == Easy || level == Medium || level == Hard
}

// Analysis is a private copy. An undo/restart can cancel the search without
// blocking the room or racing the position being shown to the players.
type Analysis struct {
	board  Position
	recent []uint64
}

func (g *Game) Analysis() Analysis {
	a := Analysis{board: g.Position}
	for i := len(g.Moves) - 1; i >= 0 && g.Moves[i].Taken == ""; i-- {
		a.recent = append(a.recent, g.positions[i].key)
	}
	return a
}

var value = [8]int{0, 0, 210, 215, 440, 1000, 475, 100}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

// Evaluate relative to the side to move. In addition to material, favour
// mobile horses, open files, central defences and advanced central pawns.
func evaluate(p *Position) int {
	score, units, horses := 0, 0, 0
	for i, v := range p.cells {
		if v == Empty {
			continue
		}
		s, forward := 1, 9-i/9
		if v < 0 {
			s, forward = -1, i/9
		}
		central := 4 - abs(4-i%9)
		kind := v.kind()
		bonus := 0
		switch kind {
		case Pawn:
			bonus = forward*6 + central*4
			if forward >= 5 {
				bonus += 65 + central*9
			}
			if forward >= 7 && forward < 9 {
				bonus += 32
			}
			if forward == 9 {
				bonus -= 54
			}
		case Horse:
			units++
			horses += s
			bonus = central*6 + min(forward, 5)*4
			for _, st := range steps[0][Horse][i] {
				if p.cells[st.block] == Empty && int(p.cells[st.to])*s <= 0 {
					bonus += 7
				}
			}
		case Rook, Cannon:
			units++
			bonus = central * 3
			if kind == Rook {
				for _, line := range rays[i] {
					for _, j := range line {
						if p.cells[j] != Empty {
							break
						}
						bonus += 4
					}
				}
				if forward >= 6 {
					bonus += 12
				}
			} else if forward == 2 && central == 4 {
				bonus += 18
			}
		case King:
			bonus = central*10 - 24*forward
		case Elephant, Guard:
			if central == 4 {
				bonus = 12
			}
		}
		score += s * (value[kind] + bonus)
	}
	if units <= 6 {
		score += horses * 35
	}
	return score * int(p.Turn)
}

type bound uint8

const (
	exact bound = iota
	lower
	upper
)

type entry struct {
	key          uint64
	move         Move
	score, depth int
	flag         bound
}

type search struct {
	Analysis
	ctx       context.Context
	qdepth    int
	nodes     int
	nodeLimit int // Optional fixed budget for repeatable evaluation, independent of CPU speed.
	stopped   bool
	play      bool // Match search only. Keep the calibrated feature search unchanged.
	reduce    bool // Hard can test quiet late moves at reduced depth first.
	table     []entry
	path      [24]uint64
	killers   [24]Move
	history   [2][90][90]int
}

// Choose returns the last fully searched iteration, so a time limit never
// favours the moves at the beginning of the list.
func (a Analysis) Choose(ctx context.Context, level string) Move {
	m, _ := a.ChooseWithDepth(ctx, level)
	return m
}

// ChooseWithDepth reports the last completed main iteration in half-moves,
// excluding tactical extensions. A proven immediate win needs only one ply.
func (a Analysis) ChooseWithDepth(ctx context.Context, level string) (Move, int) {
	legal := a.board.Legal()
	if len(legal) == 0 {
		return Move{}, 0
	}
	if level == Easy {
		return a.beginner(ctx, legal)
	}
	depth, qdepth, timeout, size := 4, 3, 300*time.Millisecond, 1<<14
	if level == Hard {
		depth, qdepth, timeout, size = 8, 6, 1450*time.Millisecond, 1<<17
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	s := &search{Analysis: a, ctx: ctx, qdepth: qdepth, table: make([]entry, size), play: true, reduce: level == Hard}
	rand.Shuffle(len(legal), func(i, j int) { legal[i], legal[j] = legal[j], legal[i] })
	s.path[0] = a.board.key
	completed := 0
	for d := 1; d <= depth; d++ {
		chosen, alpha := 0, -infinity
		for i, m := range legal {
			taken := s.board.push(m)
			score := -s.child(d-1, 1, alpha, infinity, i > 0, false)
			s.board.pop(m, taken)
			if s.stopped {
				return legal[0], completed
			}
			if score > alpha {
				chosen, alpha = i, score
				if score >= mate-1 {
					return m, 1
				}
			}
		}
		legal[0], legal[chosen] = legal[chosen], legal[0]
		completed = d
		if abs(alpha) > mate-100 {
			break
		}
	}
	return legal[0], completed
}

// Search the last iteration's preferred line first. For alternatives a
// narrow window often proves they cannot improve alpha. Re-search every
// promising reduced move at full depth before selecting it.
func (s *search) child(depth, ply, alpha, beta int, later, reduce bool) int {
	if reduce {
		v := s.negamax(depth-1, ply, -alpha-1, -alpha)
		if s.stopped || -v <= alpha {
			return v
		}
	}
	if later && alpha+1 < beta {
		v := s.negamax(depth, ply, -alpha-1, -alpha)
		if s.stopped || -v <= alpha || -v >= beta {
			return v
		}
	}
	return s.negamax(depth, ply, -beta, -alpha)
}

func (s *search) repeated(ply int) bool {
	for i := ply - 2; i >= 0; i -= 2 {
		if s.path[i] == s.board.key {
			return true
		}
	}
	for _, key := range s.recent {
		if key == s.board.key {
			return true
		}
	}
	return false
}

func (s *search) moveScore(m, preferred Move, ply int) int {
	if m == preferred {
		return 1 << 25
	}
	if victim := s.board.cells[m.To]; victim != Empty {
		return 1<<23 + 16*value[victim.kind()] - value[s.board.cells[m.From].kind()]
	}
	if s.killers[ply] == m {
		return 1 << 22
	}
	return s.history[sideIndex(s.board.Turn)][m.From][m.To]
}

// Mate scores in the transposition table are relative to the position,
// whereas the recursive search prefers mates closer to its own root.
func distance(score, offset int) int {
	if score > mate-100 {
		return score + offset
	}
	if score < -mate+100 {
		return score - offset
	}
	return score
}

func (s *search) negamax(depth, ply, alpha, beta int) int {
	s.nodes++
	if (s.nodeLimit > 0 && s.nodes > s.nodeLimit) || (s.nodes&127 == 1 && s.ctx.Err() != nil) {
		s.stopped = true
		return 0
	}
	p := &s.board
	if s.repeated(ply) {
		return 0
	}
	s.path[ply] = p.key
	before := alpha
	var preferred Move
	slot := &s.table[p.key&uint64(len(s.table)-1)]
	if depth > 0 && slot.key == p.key {
		preferred = slot.move
		if slot.depth >= depth {
			v := distance(slot.score, -ply)
			if slot.flag == exact || (slot.flag == lower && v >= beta) || (slot.flag == upper && v <= alpha) {
				return v
			}
		}
	}

	// Quiescence follows captures past the nominal horizon. In check,
	// standing pat is illegal and every possible evasion must be considered.
	check := p.InCheck(p.Turn)
	capturesOnly := depth <= 0 && !check
	best := -infinity
	var buf [128]Move
	if capturesOnly {
		// Even a quiet position may already be a loss by stalemate.
		mobile := false
		for _, m := range p.candidates(buf[:0], false) {
			taken := p.push(m)
			mobile = !p.InCheck(-p.Turn)
			p.pop(m, taken)
			if mobile {
				break
			}
		}
		if !mobile {
			return -mate + ply
		}
		best = evaluate(p)
		if best >= beta || depth <= -s.qdepth {
			return best
		}
		alpha = max(alpha, best)
	}
	var weights [128]int
	moves := p.candidates(buf[:0], capturesOnly)
	order := weights[:]
	if len(moves) > len(order) {
		order = make([]int, len(moves))
	}
	for i, m := range moves {
		order[i] = s.moveScore(m, preferred, ply)
	}
	var bestMove Move
	for i := range moves {
		k := i
		for j := i + 1; j < len(moves); j++ {
			if order[j] > order[k] {
				k = j
			}
		}
		moves[i], moves[k] = moves[k], moves[i]
		order[i], order[k] = order[k], order[i]
		m := moves[i]
		taken := p.push(m)
		if p.InCheck(-p.Turn) {
			p.pop(m, taken)
			continue
		}
		var v int
		if depth <= -s.qdepth-1 {
			v = -evaluate(p)
		} else if s.play && depth > 1 {
			late := s.reduce && depth >= 4 && i >= 5 && best != -infinity &&
				taken == Empty && !check && m != preferred && m != s.killers[ply] && !p.InCheck(p.Turn)
			v = -s.child(depth-1, ply+1, alpha, beta, best != -infinity, late)
		} else {
			v = -s.negamax(depth-1, ply+1, -beta, -alpha)
		}
		p.pop(m, taken)
		if s.stopped {
			return 0
		}
		if v > best {
			best, bestMove = v, m
		}
		alpha = max(alpha, v)
		if alpha >= beta {
			if taken == Empty && depth > 0 {
				s.killers[ply] = m
				s.history[sideIndex(p.Turn)][m.From][m.To] += depth * depth
			}
			break
		}
	}
	if best == -infinity {
		// Unlike Western chess, stalemate is a loss.
		return -mate + ply
	}
	if depth > 0 {
		flag := exact
		if best <= before {
			flag = upper
		} else if best >= beta {
			flag = lower
		}
		*slot = entry{p.key, bestMove, distance(best, ply), depth, flag}
	}
	return best
}
