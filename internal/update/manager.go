package update

import (
	"context"
	"errors"
	"os"
	"sync"
	"time"
)

var (
	errDisk    = errors.New("程序目录不可写，请把 EXE 放在可写的本地文件夹")
	errBusy    = errors.New("程序文件已变动或被占用，请关闭其他副本后重试")
	errRestore = errors.New("请保留程序目录中的 .previous 备份，并将它改回原来的 EXE 文件名")
)

// Status deliberately omits local paths, transport errors and signed CDN URLs.
type Status struct {
	Phase   string   `json:"phase"`
	Version string   `json:"version"`
	Latest  string   `json:"latest,omitempty"`
	Size    int64    `json:"size,omitempty"`
	Notes   []string `json:"notes"`
	Percent int      `json:"percent,omitempty"`
	Message string   `json:"message,omitempty"`
}

type engine struct {
	source
	target, current string
}

type Manager struct {
	mu        sync.Mutex
	status    Status
	last      time.Time
	work      engine
	installed *Manifest
	ctx       context.Context
	cancel    context.CancelFunc
	wg        sync.WaitGroup
}

// Only deliberately marked portable releases can replace their own EXE. A
// normal go run, development server or fork never checks the official feed.
func New(release, enabled bool) *Manager {
	ctx, cancel := context.WithCancel(context.Background())
	m := &Manager{ctx: ctx, cancel: cancel, status: Status{Version: Version, Phase: "local", Notes: Notes()}}
	if !release || !supported {
		return m
	}
	if !enabled {
		m.status.Phase = "off"
		return m
	}
	target, err := os.Executable()
	if err != nil {
		m.status.Message = errDisk.Error()
		return m
	}
	m.work = engine{source: source{get: openURL, key: publicKey()}, target: target, current: Version}
	m.Check()
	return m
}

func (m *Manager) Status() Status {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.status
}

func (m *Manager) Check() {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.work.target == "" || m.ctx.Err() != nil || time.Since(m.last) < 5*time.Second {
		return
	}
	switch m.status.Phase {
	case "checking", "downloading", "installing", "installed":
		return
	}
	m.last = time.Now()
	m.status = Status{Phase: "checking", Version: m.work.current, Notes: Notes()}
	m.wg.Add(1)
	go func() {
		defer m.wg.Done()
		err := m.work.run(m.ctx, func(phase string, manifest *Manifest, progress int) {
			m.mu.Lock()
			defer m.mu.Unlock()
			m.status.Phase = phase
			m.status.Percent = progress
			if manifest != nil {
				m.status.Latest = manifest.Version
				m.status.Size = manifest.Size
				m.status.Notes = manifest.Notes
				if phase == "installed" {
					m.installed = manifest
				}
			}
		})
		if err == nil {
			return
		}
		m.mu.Lock()
		defer m.mu.Unlock()
		m.status.Phase = "failed"
		m.status.Message = errNetwork.Error()
		for _, e := range []error{ErrIntegrity, errBusy, errDisk, errRestore} {
			if errors.Is(err, e) {
				m.status.Message = e.Error()
				break
			}
		}
	}()
}

// Avoid interrupting the short rename/rollback section on a normal exit.
func (m *Manager) Close() {
	m.mu.Lock()
	m.cancel()
	m.mu.Unlock()
	m.wg.Wait()
}

type report func(phase string, manifest *Manifest, percent int)
