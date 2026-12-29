package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"testing"
	"testing/fstest"

	"xiangqi/internal/chess"
)

func TestLessonsAreReadOnly(t *testing.T) {
	s := New(fstest.MapFS{}, nil)
	defer s.Close()
	for _, method := range []string{"GET", "POST"} {
		r := httptest.NewRequest(method, "/lessons", nil)
		r.RemoteAddr = "127.0.0.1:2345"
		w := httptest.NewRecorder()
		s.ServeHTTP(w, r)
		if method == "GET" {
			var lessons []chess.Lesson
			if w.Code != http.StatusOK || json.Unmarshal(w.Body.Bytes(), &lessons) != nil || !reflect.DeepEqual(lessons, chess.Course()) {
				t.Fatal("incomplete course response")
			}
		} else if w.Code != http.StatusMethodNotAllowed {
			t.Fatal("course should be read-only")
		}
	}
	if len(s.hub.rooms) != 0 {
		t.Fatal("opening the course must not create a room")
	}
}

func TestCoachIsPrivateAndOptional(t *testing.T) {
	a, b, _ := players(t)
	game := a.call(command{Action: "create", Mode: "ai", Side: "red", Level: chess.Easy}, 200)
	if game.Advice != nil {
		t.Fatal("unsolicited advice")
	}
	b.call(action(game, "coach"), 403)
	got := a.call(action(game, "coach"), 200)
	if got.Advice == nil || !slices.Contains(game.Legal, got.Advice.Suggestion.Move) || len(got.Advice.Exposed) == 0 {
		t.Fatal("missing advice")
	}
	if !reflect.DeepEqual(got.Advice, a.call(action(game, "coach"), 200).Advice) {
		t.Fatal("same position should return the same advice")
	}
	got.Advice = nil
	if !reflect.DeepEqual(game, got) || !reflect.DeepEqual(game, a.call(action(game, "state"), 200)) {
		t.Fatal("hint modified session or leaked into a later snapshot")
	}
	stale := action(game, "coach")
	stale.Version--
	a.call(stale, 409)
	move := action(game, "move")
	move.Move = &game.Legal[0]
	a.call(move, 200)
	a.call(action(game, "coach"), 400)
	host := a.call(command{Action: "create", Previous: game.Room, Mode: "lan", Side: "red"}, 200)
	guest := b.call(action(host, "join"), 200)
	a.call(action(guest, "coach"), 400)
	b.call(action(guest, "coach"), 400)
}
