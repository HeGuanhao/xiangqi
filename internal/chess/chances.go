package chess

import "math"

// Chances gives Red win, draw, Black win in that fixed order, in ten-
// thousandths. Only estimates made before the outcome belong in a timeline.
type Chances [3]uint16

// Use largest remainders, so all clients start with the same exact total.
func units(values [3]float64) Chances {
	sum := values[0] + values[1] + values[2]
	var result Chances
	remaining := 10000
	for i, value := range values {
		scaled := 10000 * value / sum
		result[i] = uint16(scaled)
		values[i] = scaled - float64(result[i])
		remaining -= int(result[i])
	}
	for ; remaining > 0; remaining-- {
		best := 0
		for j := 1; j < len(values); j++ {
			if values[j] > values[best] {
				best = j
			}
		}
		result[best]++
		values[best] = -1
	}
	return result
}

// Chances estimates outcomes among comparable recorded games. It neither
// estimates player skill nor supplies a move to either side.
func (p Position) Chances(ply int) Chances {
	if ply == 0 {
		return units([3]float64{float64(initialCounts[0]), float64(initialCounts[1]), float64(initialCounts[2])})
	}
	x := measure(p, ply).features()
	var logits [3]float64
	for i, v := range x {
		logits[0] += weights[0][i] * v
		logits[2] += weights[1][i] * v
	}
	high := max(logits[0], logits[1], logits[2])
	for j := range logits {
		logits[j] = math.Exp(logits[j] - high)
	}
	return units(logits)
}
