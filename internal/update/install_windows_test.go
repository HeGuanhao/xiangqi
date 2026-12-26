//go:build windows && amd64

package update

import (
	"bufio"
	"bytes"
	"context"
	"crypto/ed25519"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

func localEngine(t *testing.T, path string, manifest Manifest, key ed25519.PublicKey, data []byte) engine {
	t.Helper()
	raw, err := json.Marshal(manifest)
	if err != nil {
		t.Fatal(err)
	}
	return engine{target: path, current: "1.1.0", source: source{key: key, get: func(ctx context.Context, address string) (io.ReadCloser, error) {
		switch address {
		case apiURL + "latest", apiURL + "tags/v" + manifest.Version:
			return nil, errNetwork
		case webURL + "latest/download/" + ManifestName:
			return reader(raw), nil
		case webURL + "download/v" + manifest.Version + "/" + Asset:
			return reader(data), nil
		}
		return nil, fmt.Errorf("unexpected URL: %s", address)
	}}}
}

func ignoreStatus(string, *Manifest, int) {}

func TestVerifiedRestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "象棋.exe")
	next := executableForTest(t)
	manifest, key := signed(t, next, "1.4.0")
	put(t, path, []byte("previous build"))
	manager := New(false, false)
	defer manager.Close()
	manager.work = localEngine(t, path, manifest, key, next)
	wantRefusal := func() {
		t.Helper()
		if target, err := manager.RestartTarget(); !errors.Is(err, ErrIntegrity) || target != "" {
			t.Fatalf("unexpected restart: %q, %v", target, err)
		}
	}
	wantRefusal()
	manager.Check()
	manager.wg.Wait()
	if s := manager.Status(); s.Phase != "installed" || s.Size != int64(len(next)) || s.Latest != manifest.Version {
		t.Fatalf("install status: %+v", s)
	}
	if target, err := manager.RestartTarget(); err != nil || target != path {
		t.Fatalf("verified restart: %q, %v", target, err)
	}
	manager.installed.Version = "1.4.1"
	wantRefusal()
	manager.installed.Version = manifest.Version
	next[len(next)-1] ^= 1
	put(t, path, next)
	wantRefusal()
}

func TestManualProxySettings(t *testing.T) {
	for _, tc := range []struct{ settings, bypass, want string }{
		{"127.0.0.1:8888", "", "http://127.0.0.1:8888"},
		{"http=host:8000;https=proxy:8443", "<local>", "http://proxy:8443"},
		{"http=ignored:8080", "", ""},
		{"https=proxy:8080", "*.github.com;localhost", ""},
	} {
		u, err := systemProxy("api.github.com", tc.settings, tc.bypass)
		if err != nil || (u == nil && tc.want != "") || (u != nil && u.String() != tc.want) {
			t.Fatalf("%s: %v, %v", tc.settings, u, err)
		}
	}
}

func TestSingleUpdateAndShutdown(t *testing.T) {
	path := filepath.Join(t.TempDir(), "app.exe")
	put(t, path, []byte("test"))
	started := make(chan struct{})
	var requests atomic.Int64
	work := engine{target: path, current: Version, source: source{get: func(ctx context.Context, uri string) (io.ReadCloser, error) {
		if requests.Add(1) == 1 {
			close(started)
		}
		<-ctx.Done()
		return nil, ctx.Err()
	}}}
	ctx, cancel := context.WithCancel(context.Background())
	m := &Manager{work: work, ctx: ctx, cancel: cancel}
	defer m.Close()
	m.Check()
	select {
	case <-started:
	case <-time.After(5 * time.Second):
		t.Fatal("check did not start")
	}
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); m.Check(); m.Status() }()
	}
	wg.Wait()
	if m.Status().Phase != "checking" {
		t.Fatal("lost active check")
	}
	m.Close()
	m.Check()
	if requests.Load() != 1 {
		t.Fatal("overlapping checks")
	}
	requireFiles(t, path, 1)
}

func TestRenameRollback(t *testing.T) {
	target := filepath.Join(t.TempDir(), "old.exe")
	put(t, target, []byte("original"))
	err := replace(target, func() error { return os.ErrPermission })
	if !errors.Is(err, errBusy) || string(read(t, target)) != "original" {
		t.Fatalf("rollback failed: %v", err)
	}
	requireFiles(t, target, 1)
	// Even during rollback, do not overwrite an unrelated new file.
	err = replace(target, func() error {
		put(t, target, []byte("competing process"))
		return os.ErrExist
	})
	if !errors.Is(err, errRestore) || string(read(t, target+backupSuffix)) != "original" || string(read(t, target)) != "competing process" {
		t.Fatalf("backup was lost: %v", err)
	}
}

func read(t *testing.T, path string) []byte {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func put(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := os.WriteFile(path, data, 0700); err != nil {
		t.Fatal(err)
	}
}

func executableForTest(t *testing.T) []byte {
	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	return read(t, exe)
}

func requireFiles(t *testing.T, path string, n int) {
	t.Helper()
	files, err := os.ReadDir(filepath.Dir(path))
	if err != nil || len(files) != n {
		t.Fatalf("unexpected files %v: %v", files, err)
	}
}

// Run a real process from the old path. Its stdin remains open during the
// swap, then it must still answer after the signed replacement is in place.
func TestRunningExecutable(t *testing.T) {
	if os.Getenv("XIANGQI_UPDATE_TEST_CHILD") == "1" {
		fmt.Println("ready")
		_, err := io.ReadFull(os.Stdin, make([]byte, 1))
		if err != nil {
			t.Fatal(err)
		}
		fmt.Println("still running")
		return
	}
	path := filepath.Join(t.TempDir(), "象棋 测试.exe")
	old := executableForTest(t)
	next := append(bytes.Clone(old), []byte("test release")...)
	put(t, path, old)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, path, "-test.run=^TestRunningExecutable$")
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	cmd.Env = append(os.Environ(), "XIANGQI_UPDATE_TEST_CHILD=1")
	in, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if cmd.ProcessState == nil {
			cancel()
			cmd.Wait()
		}
	}()
	scan := bufio.NewScanner(out)
	if !scan.Scan() || scan.Text() != "ready" {
		t.Fatalf("child did not start: %s", scan.Text())
	}
	m, k := signed(t, next, "1.2.0")
	e := localEngine(t, path, m, k, next)
	var phases []string
	err = e.run(ctx, func(phase string, _ *Manifest, percent int) {
		if len(phases) == 0 || phases[len(phases)-1] != phase {
			phases = append(phases, phase)
		}
	})
	if err != nil {
		t.Fatalf("install: %v, phases %v", err, phases)
	}
	if strings.Join(phases, ",") != "downloading,installing,installed" {
		t.Fatal(phases)
	}
	if !bytes.Equal(read(t, path), next) || !bytes.Equal(read(t, path+backupSuffix), old) {
		t.Fatal("installed contents")
	}
	if _, err = in.Write([]byte{1}); err != nil {
		t.Fatal(err)
	}
	in.Close()
	if !scan.Scan() || scan.Text() != "still running" {
		t.Fatalf("old executable was interrupted: %s", scan.Text())
	}
	for scan.Scan() {
	}
	if err = cmd.Wait(); err != nil {
		t.Fatal(err)
	}
	e.cleanup()
	requireFiles(t, path, 3) // Old process may not clean a newer version's backup.
	e.current = m.Version
	put(t, path+backupSuffix, []byte("unrelated backup"))
	e.cleanup()
	requireFiles(t, path, 3)
	put(t, path+backupSuffix, old)
	if err = e.run(ctx, func(phase string, _ *Manifest, _ int) {
		if phase != "latest" {
			t.Errorf("same version should never download: %s", phase)
		}
	}); err != nil {
		t.Fatal(err)
	}
	requireFiles(t, path, 1)
}

func TestDamagedDownloadAndBusyDestination(t *testing.T) {
	data := executableForTest(t)
	m, k := signed(t, data, "1.2.0")
	changed := bytes.Clone(data)
	changed[len(changed)-1] ^= 1
	old := []byte("old executable")
	for name, b := range map[string][]byte{"corrupted": changed, "truncated": data[:1234], "oversized": append(bytes.Clone(data), 1)} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "test.exe")
			put(t, path, old)
			e := localEngine(t, path, m, k, b)
			if err := e.run(context.Background(), ignoreStatus); !errors.Is(err, ErrIntegrity) {
				t.Fatalf("unexpected %v", err)
			}
			requireFiles(t, path, 1)
			if !bytes.Equal(old, read(t, path)) {
				t.Fatal("original was changed")
			}
		})
	}
	for _, suffix := range []string{backupSuffix, receiptSuffix} {
		path := filepath.Join(t.TempDir(), "test.exe")
		put(t, path, old)
		put(t, path+suffix, []byte("reserved"))
		e := localEngine(t, path, m, k, data)
		if err := e.run(context.Background(), ignoreStatus); !errors.Is(err, errBusy) {
			t.Fatal(err)
		}
		if !bytes.Equal(old, read(t, path)) || string(read(t, path+suffix)) != "reserved" {
			t.Fatal("overwrote existing file")
		}
		requireFiles(t, path, 2)
	}
}

func TestBadPEAndCancellation(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.exe")
	old := []byte("unchanged")
	put(t, path, old)
	data := []byte("MZ not a program")
	m, k := signed(t, data, "1.2.0")
	e := localEngine(t, path, m, k, data)
	if err := e.run(context.Background(), ignoreStatus); !errors.Is(err, ErrIntegrity) {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	err := e.run(ctx, func(phase string, _ *Manifest, _ int) {
		if phase == "downloading" {
			cancel()
		}
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation, got %v", err)
	}
	requireFiles(t, path, 1)
	if !bytes.Equal(old, read(t, path)) {
		t.Fatal("lost original")
	}
}
