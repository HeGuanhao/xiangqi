//go:build windows && amd64

package main

import "testing"

func TestTrustedWindow(t *testing.T) {
	const local = "http://127.0.0.1:9128"
	for _, u := range []string{local + "/", local + "/#room=ABC123"} {
		if !trustedWindow(local, u) {
			t.Errorf("rejected local board %q", u)
		}
	}
	for _, u := range []string{
		"", "about:blank", "http://localhost:9128/", "http://127.0.0.1:9129/",
		"http://127.0.0.1:9128@other.example/", "http://guest@127.0.0.1:9128/",
		"https://127.0.0.1:9128/", "http://192.168.1.2:9128/",
		local + "/update", local + "/?file=other.exe", local + "/%2F",
	} {
		if trustedWindow(local, u) {
			t.Errorf("accepted unrelated source %q", u)
		}
	}
}
