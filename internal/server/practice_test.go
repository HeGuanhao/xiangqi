package server

import (
	"context"
	"net/http"
	"slices"
	"testing"

	"xiangqi/internal/chess"
)

func rewind(s snapshot, n int) command {
	c := action(s, "rewind")
	c.Ply = &n
	return c
}

func TestLANStillNeedsConsent(t *testing.T) {
	a, b, _ := players(t)
	host := a.call(command{Action: "create", Mode: "lan", Side: "red"}, 200)
	game := b.call(action(host, "join"), 200)
	game = a.call(play(game, 54, 45), 200)
	game = b.call(play(game, 27, 36), 200)
	for _, seat := range []client{a, b} {
		seat.call(rewind(game, 0), http.StatusBadRequest)
		seat.call(action(game, "coach"), http.StatusBadRequest)
	}
	original := game
	game = a.call(action(game, "undo"), 200)
	if game.Request == nil || game.Request.By != "red" || game.Request.Count != 2 || game.Board != original.Board {
		t.Fatal("request should not change the board")
	}
	a.call(action(game, "accept"), 400)
	b.call(rewind(game, 0), 400)
	a.call(rewind(game, 0), 400)
	game = b.call(action(game, "decline"), 200)
	if game.Request != nil || game.Board != original.Board || !slices.Equal(game.History, original.History) || !slices.Equal(game.Chances, original.Chances) {
		t.Fatal("refusing an undo must preserve both the game and the forecasts")
	}
	game = a.call(action(game, "undo"), 200)
	game = b.call(action(game, "accept"), 200)
	if game.Board != host.Board || game.Turn != "red" || len(game.History) != 0 || len(game.Chances) != 1 || game.BotDepth != 0 {
		t.Fatal("only the opponent's approval can roll a LAN game back")
	}
}

func TestRewindRequiresPrivateCurrentTurn(t *testing.T) {
	a, b, _ := players(t)
	s := a.call(command{Action: "create", Mode: "ai", Level: chess.Easy, Side: "red"}, 200)
	s = a.call(play(s, 54, 45), 200)
	s = a.call(action(s, "wait"), 200)
	if s.BotDepth != 2 {
		t.Fatalf("missing search depth: %d", s.BotDepth)
	}
	a.call(action(s, "rewind"), 400)
	for _, n := range []int{-1, 1, 2, 99} {
		a.call(rewind(s, n), 400)
	}
	b.call(rewind(s, 0), 403)
	old := rewind(s, 0)
	old.Version--
	a.call(old, 409)
	next := a.call(rewind(s, 0), 200)
	if len(next.History) != 0 || next.Turn != "red" || next.BotDepth != 0 || next.Undo != 0 || len(next.Chances) != 1 {
		t.Fatal("expected a clean opening")
	}
	s = a.call(command{Action: "create", Previous: next.Room, Mode: "ai", Level: chess.Easy, Side: "black"}, 200)
	s = a.call(action(s, "wait"), 200)
	start := s
	m := s.Legal[0]
	s = a.call(play(s, m.From, m.To), 200)
	s = a.call(action(s, "wait"), 200)
	a.call(rewind(s, 0), 400)
	next = a.call(rewind(s, 1), 200)
	if next.Board != start.Board || next.Turn != "black" || next.Undo != 0 || !slices.Equal(next.Chances, start.Chances) {
		t.Fatal("black must retain the computer's opening")
	}
}

func TestUndoCrossingComputerReply(t *testing.T) {
	a, _, _ := players(t)
	initial := a.call(command{Action: "create", Mode: "ai", Level: chess.Easy, Side: "red"}, 200)
	waiting := a.call(play(initial, 54, 45), 200)
	click := action(waiting, "undo")
	_ = a.call(action(waiting, "wait"), 200)
	a.call(click, 409) // no named target
	wrong, target := 1, 0
	click.Ply = &wrong
	a.call(click, 409)
	click.Ply = &target
	back := a.call(click, 200)
	if back.Board != initial.Board || back.BotDepth != 0 || len(back.History) != 0 {
		t.Fatal("undo should return to the exact position seen before the click")
	}
	a.call(click, 409) // never replay the same command
}

func TestPracticeUndoAllAndBranch(t *testing.T) {
	h := newHub()
	defer h.close()
	r, err := h.create(command{Mode: "ai", Level: chess.Easy, Side: "red"}, alice)
	if err != nil {
		t.Fatal(err)
	}
	// Feed a real line into this private room without scheduling a bot for
	// each pair. All actual undos still run through the normal command path.
	line := []chess.Move{
		{From: 70, To: 67}, {From: 7, To: 24}, {From: 88, To: 69}, {From: 8, To: 7},
		{From: 89, To: 88}, {From: 33, To: 42}, {From: 88, To: 34}, {From: 1, To: 20},
		{From: 64, To: 66}, {From: 0, To: 1}, {From: 82, To: 65}, {From: 19, To: 18},
	}
	boards := []string{r.game.Position.String()}
	for _, m := range line {
		if !r.game.Play(m) {
			t.Fatalf("illegal fixture: %v", m)
		}
		r.trackPosition()
		boards = append(boards, r.game.Position.String())
	}
	v := r.view(chess.Red)
	v.resolveChances()
	original := v.Chances
	do := func(c command) {
		t.Helper()
		var e *problem
		v, e = h.do(context.Background(), alice, c)
		if e != nil {
			t.Fatal(e)
		}
		v.resolveChances()
	}
	do(rewind(*v, 8))
	if v.Board != boards[8] || !slices.Equal(v.Chances, original[:9]) {
		t.Fatal("wrong branch position")
	}
	different := v.Legal[0]
	if different == line[8] {
		different = v.Legal[1]
	}
	do(play(*v, different.From, different.To))
	if len(v.Chances) != 10 || v.History[8].Move != different || !slices.Equal(v.Chances[:9], original[:9]) {
		t.Fatal("branch lost earlier line")
	}
	do(action(*v, "undo"))
	for i := 6; i >= 0; i -= 2 {
		do(action(*v, "undo"))
		if v.Turn != "red" || v.Board != boards[i] || len(v.History) != i || !slices.Equal(v.Chances, original[:i+1]) {
			t.Fatalf("bad undo to ply %d", i)
		}
	}
	if v.Undo != 0 {
		t.Fatal("still able to undo at opening")
	}
	for _, m := range [][2]int{{70, 67}, {3, 13}, {67, 31}, {13, 3}, {64, 37}, {1, 20}, {37, 40}} {
		if !r.game.Play(chess.Move{From: m[0], To: m[1]}) {
			t.Fatal("invalid mate fixture")
		}
		r.trackPosition()
	}
	if r.game.Result != "mate" {
		t.Fatal("expected actual mate")
	}
	do(action(*v, "undo"))
	if v.Result != "" || len(v.History) != 6 || len(v.Chances) != 7 || len(v.Legal) == 0 || v.Turn != "red" {
		t.Fatal("a finished practice game must become playable after undo")
	}
}
