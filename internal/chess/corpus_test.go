//go:build calibration

package chess

import (
	"bufio"
	"fmt"
	"os"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
)

// Offline companion to tools/odds/prepare.py. This code and the games are not
// linked into a player build. Never choose between two ambiguous PGN moves.
func corpusMove(g *Game, token string) (Move, bool) {
	p := &g.Position
	file := func(i int) byte {
		if p.Turn == Red {
			return '9' - byte(i%9)
		}
		return '1' + byte(i%9)
	}
	var match Move
	count := 0
	for _, m := range g.Legal {
		v := p.cells[m.From]
		name := ".KABNRCP"[v.kind()]
		if token[1] >= '1' && token[1] <= '9' {
			if token[0] != name || token[1] != file(m.From) {
				continue
			}
		} else {
			if token[1] != name {
				continue
			}
			front, back := false, false
			for i := m.From % 9; i < 90; i += 9 {
				if p.cells[i] == v {
					d := (m.From - i) * int(p.Turn)
					front, back = front || d > 0, back || d < 0
				}
			}
			if !(token[0] == 'F' && !front && back || token[0] == 'H' && front && !back || token[0] == 'M' && front && back) {
				continue
			}
		}
		d := (m.From/9 - m.To/9) * int(p.Turn)
		verb, dest := byte('='), file(m.To)
		if d > 0 {
			verb = '+'
		} else if d < 0 {
			verb = '-'
		}
		if m.From%9 == m.To%9 {
			dest = '0' + byte(abs(d))
		}
		if verb == token[2] && dest == token[3] {
			match = m
			count++
		}
	}
	return match, count == 1
}

type matchRecord struct {
	key    string
	year   int
	result string
}

// A game and its left-right reflection share the smaller byte string.
// Replaying the complete line also rejects positions after a rules mismatch.
func corpusLine(line string) (matchRecord, bool) {
	items := strings.Fields(line)
	if len(items) != 3 || len(items[2]) < 4*24 || len(items[2])%4 != 0 {
		return matchRecord{}, false
	}
	y, err := strconv.Atoi(items[0])
	if err != nil || !slices.Contains([]string{"R", "D", "B"}, items[1]) {
		return matchRecord{}, false
	}
	g := New()
	var left, right strings.Builder
	for text := items[2]; len(text) > 0; text = text[4:] {
		m, ok := corpusMove(g, text[:4])
		if !ok || !g.Play(m) {
			return matchRecord{}, false
		}
		for _, i := range []int{m.From, m.To} {
			left.WriteByte(byte(i))
			right.WriteByte(byte(i + 8 - 2*(i%9)))
		}
	}
	if g.Result != "" && map[Side]string{Red: "R", Black: "B", 0: "D"}[g.Winner] != items[1] {
		return matchRecord{}, false
	}
	return matchRecord{min(left.String(), right.String()), y, items[1]}, true
}

func TestCorpus(t *testing.T) {
	dir := os.Getenv("XIANGQI_CORPUS")
	if dir == "" {
		t.Skip("set XIANGQI_CORPUS to the directory containing games.txt")
	}
	file, err := os.Open(dir + "/games.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	items := make(map[string]matchRecord)
	bad, duplicate := 0, 0
	scan := bufio.NewScanner(file)
	for scan.Scan() {
		g, ok := corpusLine(scan.Text())
		if !ok {
			bad++
			continue
		}
		if prev, ok := items[g.key]; ok {
			duplicate++
			g.year = max(prev.year, g.year)
			if prev.result != g.result {
				g.result = ""
			}
		}
		items[g.key] = g
	}
	if err := scan.Err(); err != nil {
		t.Fatal(err)
	}
	// Optional independent audit: exclude any identical or reflected game
	// even if it has a different origin, date, or result.
	if other := os.Getenv("XIANGQI_EXCLUDE"); other != "" {
		input, err := os.Open(other)
		if err != nil {
			t.Fatal(err)
		}
		defer input.Close()
		before := len(items)
		lines := bufio.NewScanner(input)
		for lines.Scan() {
			if g, ok := corpusLine(lines.Text()); ok {
				delete(items, g.key)
			}
		}
		if err := lines.Err(); err != nil {
			t.Fatal(err)
		}
		t.Logf("excluded %d records also found in the other corpus", before-len(items))
	}
	// Keep records sharing the same first 24 half-moves in one time split.
	// Drop the older cross-split examples instead of backdating a test game.
	split := func(year int) int {
		if year >= 2009 {
			return 2
		}
		if year >= 2006 {
			return 1
		}
		return 0
	}
	lastSplit := map[string]int{}
	for key, g := range items {
		lastSplit[key[:48]] = max(lastSplit[key[:48]], split(g.year))
	}
	var keys []string
	counts := [3]int{}
	conflict, overlap := 0, 0
	for key, g := range items {
		if g.result == "" {
			conflict++
			continue
		}
		if lastSplit[key[:48]] != split(g.year) {
			overlap++
			continue
		}
		keys = append(keys, key)
		counts[split(g.year)]++
	}
	slices.Sort(keys)
	t.Logf("bad replay %d, duplicates %d, conflicting %d, shared openings %d, games %d by split %v", bad, duplicate, conflict, overlap, len(keys), counts)
	if len(keys) == 0 {
		t.Fatal("no legal game")
	}
	// For parity checks, replay the same held-out positions through the
	// public game method, including basis-point rounding. Never rewrite the
	// training features while checking a deployed build.
	verify := os.Getenv("XIANGQI_VERIFY") == "1"
	name := "/features.csv"
	if verify {
		name = "/deployed.csv"
	}
	output, err := os.Create(dir + name)
	if err != nil {
		t.Fatal(err)
	}
	w := bufio.NewWriter(output)
	if verify {
		fmt.Fprintln(w, "game,year,outcome,ply,red,draw,black")
	} else {
		fmt.Fprint(w, "game,year,outcome,ply,depth")
		for i := range (positionScore{}).features() {
			fmt.Fprintf(w, ",x%d", i)
		}
		fmt.Fprintln(w)
	}
	type job struct {
		id     int
		record matchRecord
	}
	jobs := make(chan job)
	results := make([]string, len(keys))
	var wg sync.WaitGroup
	for i := 0; i < min(runtime.GOMAXPROCS(0), 4); i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range jobs {
				g := j.record
				outcome := strings.Index("RDB", g.result)
				var out strings.Builder
				pos := Initial()
				// One live sample per ten plies, with different offsets on
				// different games. Never include the final board or the result
				// itself among features.
				for n := 1; n < len(g.key)/2; n++ {
					pos.push(Move{int(g.key[2*n-2]), int(g.key[2*n-1])})
					if (n-1)%10 != (j.id+3*((n-1)/10))%10 {
						continue
					}
					if verify {
						c := pos.Chances(n)
						fmt.Fprintf(&out, "%d,%d,%d,%d,%d,%d,%d\n", j.id, g.year, outcome, n, c[0], c[1], c[2])
						continue
					}
					f := measure(pos, n)
					fmt.Fprintf(&out, "%d,%d,%d,%d,%d", j.id, g.year, outcome, n, f.depth)
					for _, x := range f.features() {
						out.WriteByte(',')
						out.WriteString(strconv.FormatFloat(x, 'g', 10, 64))
					}
					out.WriteByte('\n')
				}
				results[j.id] = out.String()
			}
		}()
	}
	for i, key := range keys {
		if verify && split(items[key].year) != 2 {
			continue
		}
		jobs <- job{i, items[key]}
		if i%5000 == 4999 {
			t.Logf("extracted %d games", i+1)
		}
	}
	close(jobs)
	wg.Wait()
	for _, text := range results {
		if _, err := w.WriteString(text); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Flush(); err != nil {
		t.Fatal(err)
	}
	if err := output.Close(); err != nil {
		t.Fatal(err)
	}
}
