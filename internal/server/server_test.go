package server

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"xiangqi/internal/chess"
)

const (
	alice = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	bob   = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	carol = "cccccccccccccccccccccccccccccccc"
)

type client struct {
	t      *testing.T
	url    string
	player string
}

func (c client) call(cmd command, status int) snapshot {
	c.t.Helper()
	body, _ := json.Marshal(cmd)
	req, _ := http.NewRequest("POST", c.url+"/api", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", c.url)
	req.Header.Set("X-Player", c.player)
	httpc := &http.Client{Timeout: 5 * time.Second}
	resp, err := httpc.Do(req)
	if err != nil {
		c.t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != status {
		c.t.Fatalf("action %s got %d: %s, want %d", cmd.Action, resp.StatusCode, b, status)
	}
	if bytes.Contains(b, []byte(alice)) || bytes.Contains(b, []byte(bob)) {
		c.t.Fatal("seat token disclosure")
	}
	var v snapshot
	if status == 200 {
		if err := json.Unmarshal(b, &v); err != nil {
			c.t.Fatal(err)
		}
	}
	return v
}

func players(t *testing.T) (client, client, client) {
	s := New(fstest.MapFS{}, nil)
	ts := httptest.NewServer(s)
	t.Cleanup(func() { ts.Close(); s.Close() })
	return client{t, ts.URL, alice}, client{t, ts.URL, bob}, client{t, ts.URL, carol}
}

func action(s snapshot, kind string) command {
	return command{Action: kind, Room: s.Room, Version: s.Version, Seen: s.Sequence}
}

func TestDesktopExitWarning(t *testing.T) {
	s := New(fstest.MapFS{}, nil)
	defer s.Close()
	ts := httptest.NewServer(s)
	defer ts.Close()
	a, b := client{t, ts.URL, alice}, client{t, ts.URL, bob}
	host := a.call(command{Action: "create", Mode: "lan", Side: "red"}, 200)
	if s.ActiveLAN() {
		t.Fatal("unoccupied room should not block closing")
	}
	guest := b.call(action(host, "join"), 200)
	guest = b.call(action(guest, "away"), 200)
	if !s.ActiveLAN() {
		t.Fatal("a temporarily absent player is still in the game")
	}
	b.call(action(guest, "resign"), 200)
	if s.ActiveLAN() {
		t.Fatal("finished game should not block closing")
	}
}

func TestAwayAndReturn(t *testing.T) {
	a, b, c := players(t)
	solo := a.call(command{Action: "create", Mode: "ai", Side: "red", Level: chess.Medium}, 200)
	a.call(action(solo, "away"), 400)
	host := a.call(command{Action: "create", Mode: "lan", Side: "black", Previous: solo.Room}, 200)
	a.call(action(host, "away"), 400)
	guest := b.call(action(host, "join"), 200)
	host = a.call(action(guest, "state"), 200)
	c.call(action(host, "away"), 403)
	away := a.call(action(host, "away"), 200)
	if !away.Away || away.OpponentAway || away.Version != host.Version || away.Sequence != host.Sequence+1 {
		t.Fatal("presence should only update the notification sequence")
	}
	if retry := a.call(action(host, "away"), 200); retry.Sequence != away.Sequence || !retry.Away {
		t.Fatal("retry should preserve the same status")
	}
	got := b.call(action(guest, "wait"), 200)
	if got.Away || !got.OpponentAway || len(got.Legal) != 44 || got.Board != guest.Board || len(got.History) != 0 {
		t.Fatal("opponent should see the notice without any change to play")
	}
	if !a.call(action(host, "state"), 200).Away {
		t.Fatal("refresh lost status")
	}
	// A simultaneous move from the other player still works.
	guest = b.call(play(guest, 54, 45), 200)
	if !guest.OpponentAway {
		t.Fatal("opponent's move cleared status")
	}
	guest = b.call(action(guest, "away"), 200)
	if !guest.Away || !guest.OpponentAway {
		t.Fatal("both seats may step out independently")
	}
	host = a.call(action(away, "back"), 200)
	guest = b.call(action(guest, "wait"), 200)
	if host.Away || !host.OpponentAway || guest.OpponentAway || !guest.Away {
		t.Fatal("return cleared the wrong seat")
	}
	host = a.call(action(host, "away"), 200)
	host = a.call(play(host, 27, 36), 200)
	if host.Away || !host.OpponentAway {
		t.Fatal("moving should mark only the mover back")
	}
	host = a.call(action(host, "reset"), 200)
	guest = b.call(action(host, "accept"), 200)
	if guest.Away || guest.OpponentAway || guest.Side != "black" {
		t.Fatal("stale presence after swapping colours")
	}
	guest = b.call(action(guest, "away"), 200)
	host = a.call(action(guest, "resign"), 200)
	if host.OpponentAway || host.Away {
		t.Fatal("stale presence after game over")
	}
	b.call(action(host, "away"), 400)
}

func play(s snapshot, from, to int) command {
	c := action(s, "move")
	c.Move = &chess.Move{From: from, To: to}
	return c
}

func TestLANFlow(t *testing.T) {
	a, b, c := players(t)
	host := a.call(command{Action: "create", Mode: "lan", Side: "red"}, 200)
	if host.Ready || len(host.Room) != 6 || len(host.Legal) != 0 {
		t.Fatal("invalid waiting room")
	}
	a.call(play(host, 54, 45), 400)
	guest := b.call(action(host, "join"), 200)
	if guest.Side != "black" || !guest.Ready || len(guest.Legal) != 0 {
		t.Fatal("invalid guest seat")
	}
	c.call(action(host, "join"), 409)
	c.call(action(host, "state"), 403)
	a.call(play(host, 54, 45), 409)
	host = a.call(action(host, "wait"), 200)
	if len(host.Legal) != 44 {
		t.Fatal("host did not receive valid opening moves")
	}
	b.call(play(guest, 27, 36), 400)
	a.call(play(host, 54, 80), 400)
	host = a.call(play(host, 54, 45), 200)
	guest = b.call(action(guest, "wait"), 200)
	if host.Board != guest.Board || len(guest.History) != 1 || len(guest.Legal) == 0 || len(host.Legal) > 0 {
		t.Fatal("views differ")
	}
	guest = b.call(play(guest, 27, 36), 200)
	host = a.call(action(host, "state"), 200)
	if host.Undo != 2 || guest.Undo != 1 {
		t.Fatal("wrong rollback counts")
	}
	host = a.call(action(host, "undo"), 200)
	if host.Request == nil || host.Request.Count != 2 {
		t.Fatal("missing consent request")
	}
	a.call(action(host, "accept"), 400)
	a.call(play(host, 45, 36), 400)
	guest = b.call(action(host, "decline"), 200)
	if len(guest.History) != 2 {
		t.Fatal("decline rolled back a move")
	}
	guest = b.call(action(guest, "undo"), 200)
	host = a.call(action(guest, "accept"), 200)
	if len(host.History) != 1 || host.Turn != "black" {
		t.Fatal("undo did not return to requester")
	}
	host = a.call(action(host, "draw"), 200)
	guest = b.call(action(host, "accept"), 200)
	if guest.Result != "agreed" || guest.Winner != "" {
		t.Fatal("draw not applied")
	}
	guest = b.call(action(guest, "reset"), 200)
	host = a.call(action(guest, "accept"), 200)
	if host.Side != "black" || len(host.History) != 0 || host.Result != "" {
		t.Fatal("rematch must swap colours")
	}
	guest = b.call(action(guest, "join"), 200)
	if guest.Side != "red" || len(guest.Legal) == 0 {
		t.Fatal("lost seat on refresh")
	}
	guest = b.call(action(guest, "resign"), 200)
	if guest.Result != "resigned" || guest.Winner != "black" {
		t.Fatal("resignation failed")
	}
	a.call(command{Action: "create", Previous: host.Room, Mode: "ai", Side: "red", Level: chess.Medium}, 200)
	guest = b.call(action(guest, "state"), 200)
	if !guest.Closed || guest.Result != "resigned" {
		t.Fatal("leaving after a result should preserve it")
	}
}

func TestComputerAndUndo(t *testing.T) {
	a, b, _ := players(t)
	v := a.call(command{Action: "create", Mode: "ai", Side: "red", Level: chess.Easy}, 200)
	b.call(action(v, "join"), 404)
	b.call(action(v, "state"), 403)
	v = a.call(play(v, 54, 45), 200)
	if v.Undo != 1 || v.Turn != "black" {
		t.Fatal("should be thinking")
	}
	v = a.call(action(v, "wait"), 200)
	if v.Undo != 2 || v.Turn != "red" || len(v.History) != 2 {
		t.Fatal("missing computer reply")
	}
	v = a.call(action(v, "undo"), 200)
	if len(v.History) != 0 || v.Undo != 0 {
		t.Fatal("undo did not roll back both moves")
	}
	cmd := action(v, "level")
	cmd.Level = "super"
	a.call(cmd, 400)
	cmd.Level = chess.Hard
	v = a.call(cmd, 200)
	v = a.call(play(v, 54, 45), 200)
	v = a.call(action(v, "undo"), 200)
	if v.Turn != "red" || v.Level != chess.Hard {
		t.Fatal("undo while thinking failed")
	}
	cmd = action(v, "level")
	cmd.Level = chess.Medium
	v = a.call(cmd, 200)
	cmd = action(v, "reset")
	cmd.Side = "black"
	v = a.call(cmd, 200)
	v = a.call(action(v, "wait"), 200)
	if len(v.History) != 1 || v.Undo != 0 || v.Side != "black" || v.Turn != "black" {
		t.Fatal("computer opening failed")
	}
}

func TestSimultaneousJoinAndMove(t *testing.T) {
	h := newHub()
	defer h.close()
	ctx := context.Background()
	v, _ := h.do(ctx, alice, command{Action: "create", Side: "black", Mode: "lan"})
	done := make(chan *problem, 2)
	for _, id := range []string{bob, carol} {
		go func(id string) { _, err := h.do(ctx, id, action(*v, "join")); done <- err }(id)
	}
	x, y := <-done, <-done
	if (x == nil) == (y == nil) {
		t.Fatal("only one guest may get a seat")
	}
	winner := h.rooms[v.Room].guest
	state, _ := h.do(ctx, winner, action(*v, "state"))
	for i := 0; i < 2; i++ {
		go func() { _, err := h.do(ctx, winner, play(*state, 54, 45)); done <- err }()
	}
	x, y = <-done, <-done
	if (x == nil) == (y == nil) {
		t.Fatal("duplicate move was not rejected")
	}
	final, _ := h.do(ctx, alice, action(*state, "state"))
	if len(final.History) != 1 || final.Turn != "black" {
		t.Fatal("invalid final position")
	}
}

func TestPollCancellationAndExpiration(t *testing.T) {
	h := newHub()
	defer h.close()
	ctx, cancel := context.WithCancel(context.Background())
	s, _ := h.do(ctx, alice, command{Action: "create", Mode: "lan", Side: "red"})
	cancel()
	if v, err := h.do(ctx, alice, action(*s, "wait")); v != nil || err != nil {
		t.Fatal("wait ignored cancellation")
	}
	h.rooms[s.Room].active = time.Now().Add(-13 * time.Hour)
	h.prune()
	if _, err := h.do(context.Background(), bob, action(*s, "join")); err == nil {
		t.Fatal("expired game still accessible")
	}
}

func TestTomatoesAndSimultaneousMoves(t *testing.T) {
	a, b, _ := players(t)
	host := a.call(command{Action: "create", Mode: "lan", Side: "red"}, 200)
	a.call(action(host, "tomato"), 400)
	guest := b.call(action(host, "join"), 200)
	host = a.call(action(host, "state"), 200)
	toss := a.call(action(host, "tomato"), 200)
	if toss.Version != host.Version || len(toss.Tomatoes) != 1 || toss.Tomatoes[0].To != 4 || toss.Tomatoes[0].From != 85 {
		t.Fatal("bad opening reaction")
	}
	reloaded := a.call(action(toss, "state"), 200)
	if toss.TomatoWaitMS > 2500 || reloaded.TomatoWaitMS <= 0 || reloaded.TomatoWaitMS > toss.TomatoWaitMS {
		t.Fatal("a reload should resume the remaining cooldown")
	}
	a.call(action(host, "tomato"), 429)
	other := b.call(action(guest, "wait"), 200)
	if other.TomatoWaitMS != 0 {
		t.Fatal("a reaction should never block the other seat")
	}
	if other.Sequence != 1 || other.Board != host.Board || len(other.History) != 0 {
		t.Fatal("reaction not synchronized independently")
	}
	host = a.call(play(host, 54, 45), 200)
	guest = b.call(action(guest, "tomato"), 200)
	if len(guest.Tomatoes) != 2 || guest.Tomatoes[1].To != 45 || len(guest.Legal) == 0 || guest.Version != host.Version {
		t.Fatal("simultaneous move/throw was lost")
	}
	guest = b.call(play(guest, 27, 36), 200)
	guest = b.call(action(guest, "reset"), 200)
	host = a.call(action(guest, "accept"), 200)
	if host.TomatoWaitMS != 0 || len(host.Tomatoes) != 0 {
		t.Fatal("rematch retained a reaction from the previous game")
	}
	a.call(action(host, "tomato"), 200)
}

func TestTomatoWhileComputerIsThinking(t *testing.T) {
	a, _, _ := players(t)
	v := a.call(command{Action: "create", Mode: "ai", Level: chess.Easy, Side: "red"}, 200)
	v = a.call(play(v, 54, 45), 200)
	v = a.call(action(v, "tomato"), 200)
	c := action(v, "wait")
	c.Seen = v.Sequence
	v = a.call(c, 200)
	if len(v.History) != 2 || v.Turn != "red" {
		t.Fatal("reaction interrupted the computer")
	}
}

func TestRequestValidation(t *testing.T) {
	s := New(fstest.MapFS{}, []Address{{"LAN", "http://192.168.1.2:9128"}})
	defer s.Close()
	for _, tc := range []struct {
		ip, origin, token, body string
		status                  int
	}{
		{"127.0.0.1", "http://unrelated.test", alice, "{}", 403},
		{"203.0.113.9", "http://example.test", alice, "{}", 403},
		{"127.0.0.1", "http://example.test", "short", "{}", 400},
		{"192.168.1.3", "http://example.test", alice, "{}{}", 400},
		{"192.168.1.3", "http://example.test", alice, strings.Repeat(" ", 2050) + "{}", 400},
	} {
		r := httptest.NewRequest("POST", "http://example.test/api", strings.NewReader(tc.body))
		r.RemoteAddr = tc.ip + ":25870"
		r.Header.Set("Origin", tc.origin)
		r.Header.Set("X-Player", tc.token)
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		s.ServeHTTP(w, r)
		if w.Code != tc.status {
			t.Errorf("got %d, want %d", w.Code, tc.status)
		}
	}
	r := httptest.NewRequest("GET", "http://example.test/addresses", nil)
	r.RemoteAddr = "10.0.0.22:25870"
	w := httptest.NewRecorder()
	s.ServeHTTP(w, r)
	if strings.Contains(w.Body.String(), "192.168") {
		t.Fatal("remote peer saw host addresses")
	}
}
