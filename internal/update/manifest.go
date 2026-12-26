// Package update verifies and installs the portable Windows release of 象棋.
package update

import (
	"crypto/ed25519"
	"crypto/sha256"
	_ "embed"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"strconv"
	"strings"
	"unicode"
)

const (
	Version      = "1.3.0"
	Project      = "HeGuanhao/xiangqi"
	Platform     = "windows-amd64"
	Asset        = "xiangqi.exe"
	ManifestName = "xiangqi-update.json"
	MaxSize      = 64 << 20
	maxMetadata  = 8192
)

var ErrIntegrity = errors.New("更新校验未通过，已保留当前版本")

//go:embed CHANGELOG.md
var history string

// Notes is shared by the local About view and the release publisher.
func Notes() []string {
	var result []string
	for _, line := range strings.Split(history, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "## v") {
			if line != "## v"+Version {
				break
			}
		} else if strings.HasPrefix(line, "- ") {
			result = append(result, strings.TrimPrefix(line, "- "))
		}
	}
	return result
}

type Manifest struct {
	Version   string   `json:"version"`
	Platform  string   `json:"platform"`
	Size      int64    `json:"size"`
	SHA256    string   `json:"sha256"`
	Notes     []string `json:"notes"`
	Signature string   `json:"signature,omitempty"`
}

func parseVersion(s string) ([3]uint64, error) {
	var v [3]uint64
	parts := strings.Split(s, ".")
	if len(parts) != len(v) {
		return v, ErrIntegrity
	}
	for i, p := range parts {
		n, err := strconv.ParseUint(p, 10, 16)
		if err != nil || strconv.FormatUint(n, 10) != p {
			return v, ErrIntegrity
		}
		v[i] = n
	}
	return v, nil
}

func newer(candidate, current string) (bool, error) {
	a, err := parseVersion(candidate)
	if err != nil {
		return false, err
	}
	b, err := parseVersion(current)
	if err != nil {
		return false, err
	}
	for i := range a {
		if a[i] != b[i] {
			return a[i] > b[i], nil
		}
	}
	return false, nil
}

// Payload binds the repository and file name as well as version, size, hash
// and release notes. No path, command or URL comes from the manifest.
func (m Manifest) Payload() ([]byte, error) {
	if _, err := parseVersion(m.Version); err != nil {
		return nil, err
	}
	if m.Platform != Platform || m.Size < 2 || m.Size > MaxSize || len(m.SHA256) != 64 || strings.ToLower(m.SHA256) != m.SHA256 {
		return nil, ErrIntegrity
	}
	if _, err := hex.DecodeString(m.SHA256); err != nil {
		return nil, ErrIntegrity
	}
	if len(m.Notes) == 0 || len(m.Notes) > 12 {
		return nil, ErrIntegrity
	}
	for _, line := range m.Notes {
		if len(line) > 440 || strings.TrimSpace(line) == "" || strings.IndexFunc(line, unicode.IsControl) >= 0 {
			return nil, ErrIntegrity
		}
	}
	m.Signature = ""
	raw, err := json.Marshal(m)
	if err != nil || len(raw) > maxMetadata-256 {
		return nil, ErrIntegrity
	}
	return append([]byte("Xiangqi/v1\n"+Project+"\n"+Asset+"\n"), raw...), nil
}

func publicKey() ed25519.PublicKey {
	b, _ := base64.StdEncoding.DecodeString(keyBase64)
	return ed25519.PublicKey(b)
}

func (m Manifest) verify(key ed25519.PublicKey) error {
	b, err := m.Payload()
	if err != nil {
		return err
	}
	sig, err := base64.StdEncoding.DecodeString(m.Signature)
	if err != nil || len(key) != ed25519.PublicKeySize || !ed25519.Verify(key, b, sig) {
		return ErrIntegrity
	}
	return nil
}

func (m Manifest) Verify() error { return m.verify(publicKey()) }

func Digest(src io.Reader) (string, int64, error) {
	h := sha256.New()
	n, err := io.Copy(h, io.LimitReader(src, MaxSize+1))
	if n > MaxSize {
		return "", 0, ErrIntegrity
	}
	return hex.EncodeToString(h.Sum(nil)), n, err
}
