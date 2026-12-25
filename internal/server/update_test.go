package server

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"xiangqi/internal/update"
)

type testUpdates struct{ calls int }

func (u *testUpdates) Check() { u.calls++ }
func (u *testUpdates) Status() update.Status {
	return update.Status{Phase: "latest", Version: update.Version}
}

func TestOnlyLocalPageCanUpdate(t *testing.T) {
	s := New(fstest.MapFS{}, nil)
	defer s.Close()
	u := new(testUpdates)
	s.Updates = u
	const host = "127.0.0.1:9128"
	const origin = "http://" + host
	const self = "127.0.0.1"
	const guest = "192.168.1.34"
	for _, tc := range []struct {
		name, method, remote, local, host, origin, header, body string
		status                                                  int
	}{
		{"local read", "GET", self, self, host, "", "", "", 200},
		{"check", "POST", self, self, host, origin, "1", "", 200},
		{"localhost", "POST", self, self, "localhost:9128", "http://localhost:9128", "1", "", 200},
		{"remote status", "GET", guest, self, host, "", "", "", 404},
		{"forged host", "POST", guest, self, host, origin, "1", "", 404},
		{"nonlocal interface", "POST", self, guest, host, origin, "1", "", 404},
		{"rebound address", "POST", self, self, "example.org:9128", "http://example.org:9128", "1", "", 404},
		{"wrong listener", "POST", self, self, "127.0.0.1:7777", "http://127.0.0.1:7777", "1", "", 404},
		{"no origin", "POST", self, self, host, "", "1", "", 403},
		{"cross origin", "POST", self, self, host, "https://example.org", "1", "", 403},
		{"no custom header", "POST", self, self, host, origin, "", "", 403},
		{"parameters", "POST", self, self, host, origin, "1", "untrusted", 403},
		{"other verb", "PUT", self, self, host, origin, "1", "", 405},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest(tc.method, "http://"+tc.host+"/update", strings.NewReader(tc.body))
			r.RemoteAddr = net.JoinHostPort(tc.remote, "19876")
			r = r.WithContext(context.WithValue(r.Context(), http.LocalAddrContextKey, &net.TCPAddr{IP: net.ParseIP(tc.local), Port: 9128}))
			r.Header.Set("Origin", tc.origin)
			r.Header.Set("X-Update-Check", tc.header)
			w := httptest.NewRecorder()
			before := u.calls
			s.ServeHTTP(w, r)
			if got := w.Code; got != tc.status {
				t.Fatalf("got %d; want %d", got, tc.status)
			}
			shouldStart := tc.method == "POST" && tc.status == 200
			if (u.calls == before+1) != shouldStart {
				t.Fatal("unexpected update action")
			}
		})
	}
}
