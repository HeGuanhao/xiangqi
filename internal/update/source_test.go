package update

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

func signed(t *testing.T, data []byte, version string) (Manifest, ed25519.PublicKey) {
	t.Helper()
	k, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	hash, n, err := Digest(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	m := Manifest{Version: version, Platform: Platform, Size: n, SHA256: hash, Notes: []string{"测试版说明"}}
	b, err := m.Payload()
	if err != nil {
		t.Fatal(err)
	}
	m.Signature = base64.StdEncoding.EncodeToString(ed25519.Sign(private, b))
	return m, k
}

func reader(b []byte) io.ReadCloser { return io.NopCloser(bytes.NewReader(b)) }

func TestReleaseMetadata(t *testing.T) {
	if len(Notes()) == 0 || len(publicKey()) != ed25519.PublicKeySize {
		t.Fatal("missing release notes or key")
	}
	for _, tc := range []struct {
		value       string
		ok, invalid bool
	}{
		{"1.2.0", false, false}, {"1.2.1", true, false}, {"1.10.0", true, false}, {"2.0.0", true, false}, {"0.99.99", false, false},
		{"1.02.0", false, true}, {"1.2", false, true}, {"v1.2.1", false, true}, {"1.3.0-rc1", false, true}, {"65536.0.0", false, true}, {"1.2.3/..", false, true},
	} {
		ok, err := newer(tc.value, "1.2.0")
		if ok != tc.ok || (err != nil) != tc.invalid {
			t.Errorf("version %s: %t %v", tc.value, ok, err)
		}
	}
	m, k := signed(t, []byte("MZ fixture"), "1.3.0")
	if m.verify(k) != nil || m.Verify() == nil {
		t.Fatal("wrong release key")
	}
	for _, change := range []func(*Manifest){
		func(v *Manifest) { v.Version = "1.3.1" },
		func(v *Manifest) { v.Platform = "linux-amd64" },
		func(v *Manifest) { v.Size++ },
		func(v *Manifest) { v.Size = MaxSize + 1 },
		func(v *Manifest) { v.SHA256 = strings.Repeat("1", 64) },
		func(v *Manifest) { v.Notes = []string{"修改过的说明"} },
		func(v *Manifest) { v.Signature = "bad" },
	} {
		v := m
		change(&v)
		if v.verify(k) == nil {
			t.Fatal("accepted modified manifest")
		}
	}
}

func TestSourceBoundaries(t *testing.T) {
	for _, raw := range []string{
		"http://github.com/a", "https://login:pwd@github.com/a", "https://github.com.evil.invalid/a", "https://github.com:8443/upload",
		"https://127.0.0.1/path", "file:///tmp/update.exe", "https://objects.githubusercontent.com/a#fragment",
	} {
		u, _ := url.Parse(raw)
		if allowed(u) {
			t.Errorf("allowed %s", raw)
		}
	}
	req, _ := http.NewRequest(http.MethodGet, "https://release-assets.githubusercontent.com/a?t=x", nil)
	if client.CheckRedirect(req, nil) != nil || client.CheckRedirect(req, make([]*http.Request, 6)) == nil {
		t.Error("redirect limit")
	}
	testData := []byte("MZ fixture")
	m, k := signed(t, testData, "1.3.0")
	raw, _ := json.Marshal(m)
	// The fallback uses only the known repository and name. Metadata cannot
	// replace a download URL with a URL in the signed or unsigned response.
	for _, api := range []bool{true, false} {
		var urls []string
		src := source{key: k, get: func(ctx context.Context, address string) (io.ReadCloser, error) {
			urls = append(urls, address)
			switch address {
			case apiURL + "latest":
				if !api {
					return nil, errNetwork
				}
				return reader([]byte(`{"assets":[{"name":"xiangqi-update.json","id":31,"url":"https://example.org/evil"}]}`)), nil
			case apiURL + "assets/31", webURL + "latest/download/" + ManifestName:
				return reader(raw), nil
			default:
				t.Fatalf("unexpected address %s", address)
			}
			return nil, errNetwork
		}}
		for _, version := range []string{"1.2.0", "1.3.0", "1.3.1"} {
			v, err := src.latest(context.Background(), version)
			if err != nil || (v != nil) != (version == "1.2.0") {
				t.Fatalf("wrong discovery: %s, %v", version, err)
			}
		}
		if len(urls) != 6 {
			t.Fatalf("unexpected calls %v", urls)
		}
	}
	for _, invalid := range [][]byte{append(raw, 'x'), bytes.Repeat([]byte(" "), maxMetadata+1), []byte("{}")} {
		src := source{key: k, get: func(_ context.Context, uri string) (io.ReadCloser, error) {
			if uri == apiURL+"latest" {
				return nil, errNetwork
			}
			return reader(invalid), nil
		}}
		if _, err := src.latest(context.Background(), "1.2.0"); !errors.Is(err, ErrIntegrity) {
			t.Fatalf("untrusted metadata %v", err)
		}
	}
}

func TestLocalBuildNeverStartsAnUpdate(t *testing.T) {
	m := New(false, true)
	m.Check()
	m.Close()
	if m.Status().Phase != "local" || m.work.target != "" {
		t.Fatal("source builds must stay local")
	}
	m = New(true, false)
	m.Check()
	m.Close()
	if supported && m.Status().Phase != "off" || m.work.target != "" {
		t.Fatal("disabled updates must stay offline")
	}
}
