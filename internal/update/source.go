package update

import (
	"context"
	"crypto/ed25519"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	apiURL = "https://api.github.com/repos/" + Project + "/releases/"
	webURL = "https://github.com/" + Project + "/releases/"
)

var errNetwork = errors.New("暂时无法连接 GitHub，可以稍后重试")

// Requests are anonymous, without any Git credentials, cookies or game data.
// A redirect can reach GitHub's asset CDN but cannot select arbitrary hosts.
func allowed(u *url.URL) bool {
	if u == nil || u.Scheme != "https" || u.User != nil || u.Fragment != "" || u.Opaque != "" || !strings.HasPrefix(u.Path, "/") {
		return false
	}
	switch u.Host {
	case "github.com", "api.github.com", "release-assets.githubusercontent.com", "objects.githubusercontent.com", "github-releases.githubusercontent.com":
		return true
	}
	return false
}

var client = &http.Client{
	Transport: &http.Transport{
		Proxy:                  updateProxy,
		DialContext:            (&net.Dialer{Timeout: 6 * time.Second}).DialContext,
		TLSHandshakeTimeout:    8 * time.Second,
		ResponseHeaderTimeout:  12 * time.Second,
		IdleConnTimeout:        10 * time.Second,
		MaxResponseHeaderBytes: 64 << 10,
		DisableCompression:     true,
	},
	CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) >= 6 || !allowed(req.URL) {
			return ErrIntegrity
		}
		req.Header.Del("Referer")
		return nil
	},
}

type fetch func(context.Context, string) (io.ReadCloser, error)

func openURL(ctx context.Context, address string) (io.ReadCloser, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil || !allowed(req.URL) {
		return nil, ErrIntegrity
	}
	req.Header.Set("User-Agent", "Xiangqi-Update")
	req.Header.Set("Cache-Control", "no-cache")
	req.Header.Set("Accept", "application/octet-stream")
	if strings.HasPrefix(address, apiURL) && !strings.HasPrefix(address, apiURL+"assets/") {
		req.Header.Set("Accept", "application/vnd.github+json")
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, errNetwork
	}
	return resp.Body, nil
}

func small(ctx context.Context, get fetch, location string, limit int64) ([]byte, error) {
	r, err := get(ctx, location)
	if err != nil {
		return nil, err
	}
	defer r.Close()
	b, err := io.ReadAll(io.LimitReader(r, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(b)) > limit {
		return nil, ErrIntegrity
	}
	return b, ctx.Err()
}

type source struct {
	get fetch
	key ed25519.PublicKey
}

// Use numeric asset IDs from the fixed repo only. Never follow a URL supplied
// by a release description, JSON metadata or a local browser.
func (s source) api(ctx context.Context, release, asset string) (io.ReadCloser, error) {
	b, err := small(ctx, s.get, apiURL+release, 256<<10)
	if err != nil {
		return nil, err
	}
	var meta struct {
		Assets []struct {
			ID   int64
			Name string
		}
	}
	if json.Unmarshal(b, &meta) != nil {
		return nil, errNetwork
	}
	for _, a := range meta.Assets {
		if a.ID > 0 && a.Name == asset {
			return s.get(ctx, fmt.Sprintf("%sassets/%d", apiURL, a.ID))
		}
	}
	return nil, errNetwork
}

func (s source) asset(ctx context.Context, version, name string) (io.ReadCloser, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	api, web := "latest", "latest/download/"
	if version != "" {
		if _, err := parseVersion(version); err != nil {
			return nil, err
		}
		api, web = "tags/v"+version, "download/v"+version+"/"
	}
	r, err := s.api(ctx, api, name)
	if err == nil || ctx.Err() != nil || errors.Is(err, ErrIntegrity) {
		return r, err
	}
	return s.get(ctx, webURL+web+name)
}

func (s source) latest(ctx context.Context, current string) (*Manifest, error) {
	ctx, cancel := context.WithTimeout(ctx, 40*time.Second)
	defer cancel()
	r, err := s.asset(ctx, "", ManifestName)
	if err != nil {
		return nil, err
	}
	defer r.Close()
	b, err := io.ReadAll(io.LimitReader(r, maxMetadata+1))
	if err != nil {
		return nil, err
	}
	var m Manifest
	if len(b) > maxMetadata || json.Unmarshal(b, &m) != nil || m.verify(s.key) != nil {
		return nil, ErrIntegrity
	}
	if ok, e := newer(m.Version, current); e != nil || !ok {
		return nil, e
	}
	return &m, ctx.Err()
}
