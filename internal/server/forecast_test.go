package server

import (
	"slices"
	"testing"
)

func TestLANForecastFollowsHistory(t *testing.T) {
	a, b, _ := players(t)
	host := a.call(command{Action: "create", Mode: "lan", Side: "red"}, 200)
	guest := b.call(action(host, "join"), 200)
	if len(guest.Chances) != 1 {
		t.Fatal("missing opening estimate")
	}
	start := guest.Chances
	host = a.call(play(guest, 54, 45), 200)
	guest = b.call(play(host, 27, 36), 200)
	timeline := guest.Chances
	if len(timeline) != 3 || !slices.Equal(timeline[:2], host.Chances) {
		t.Fatal("a new move replaced an earlier estimate")
	}
	host = a.call(action(guest, "away"), 200)
	guest = b.call(action(host, "join"), 200)
	if !slices.Equal(timeline, host.Chances) || !slices.Equal(timeline, guest.Chances) {
		t.Fatal("different trend after a presence change or a reconnect")
	}
	host = a.call(action(guest, "back"), 200)
	host = a.call(action(host, "undo"), 200)
	guest = b.call(action(host, "accept"), 200)
	if !slices.Equal(guest.Chances, start) {
		t.Fatal("stale estimates after undo")
	}
	host = a.call(play(guest, 70, 67), 200)
	if len(host.Chances) != 2 || host.Chances[1] == timeline[1] {
		t.Fatal("a different move must start a new line")
	}
	guest = b.call(action(host, "draw"), 200)
	draw := a.call(action(guest, "accept"), 200)
	if draw.Result != "agreed" || !slices.Equal(draw.Chances, host.Chances) {
		t.Fatal("an agreed draw must not rewrite a prediction")
	}
	guest = b.call(action(draw, "reset"), 200)
	host = a.call(action(guest, "accept"), 200)
	if host.Side != "black" || !slices.Equal(host.Chances, start) {
		t.Fatal("wrong estimates after changing seats")
	}
}

func TestMateDoesNotLeakIntoForecast(t *testing.T) {
	a, b, _ := players(t)
	s := a.call(command{Action: "create", Mode: "lan", Side: "red"}, 200)
	s = b.call(action(s, "join"), 200)
	for i, m := range [][2]int{{70, 67}, {3, 13}, {67, 31}, {13, 3}, {64, 37}, {1, 20}, {37, 40}} {
		prev := s.Chances
		s = []client{a, b}[i%2].call(play(s, m[0], m[1]), 200)
		if i == 6 && (s.Result != "mate" || len(prev) != 7 || !slices.Equal(s.Chances, prev)) {
			t.Fatalf("mate should keep only pre-result predictions: %s %v", s.Result, s.Chances)
		}
	}
}
