//go:build windows && amd64

package update

import (
	"context"
	"crypto/rand"
	"debug/pe"
	"encoding/hex"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/sys/windows"
)

const supported = true

func (e engine) run(ctx context.Context, notify report) error {
	if !strings.EqualFold(filepath.Ext(e.target), ".exe") {
		return errDisk
	}
	e.cleanup()
	// Capture the identity before any network I/O. A different instance
	// could install a newer version while this check is still running.
	original, err := os.Lstat(e.target)
	if err != nil || !original.Mode().IsRegular() {
		return errBusy
	}
	m, err := e.latest(ctx, e.current)
	if err != nil {
		return err
	}
	if m == nil {
		notify("latest", nil, 0)
		return nil
	}
	old, err := fileDigest(e.target)
	if err != nil || !unchanged(e.target, original) {
		return errBusy
	}
	notify("downloading", m, 0)
	ctx, cancel := context.WithTimeout(ctx, 4*time.Minute)
	defer cancel()
	f, err := newStage(e.target)
	if err != nil {
		return errDisk
	}
	defer func() {
		if f != nil {
			f.Close()
		}
	}()
	body, err := e.asset(ctx, m.Version, Asset)
	if err != nil {
		return err
	}
	defer body.Close()
	if err = download(ctx, body, f, m, notify); err != nil {
		return err
	}
	if err = ctx.Err(); err != nil {
		return err
	}
	notify("installing", m, 100)
	if err = e.install(f, *m, original, old); err != nil {
		return err
	}
	err = f.Close()
	f = nil
	if err != nil {
		return errDisk
	}
	notify("installed", m, 100)
	return nil
}

func download(ctx context.Context, body io.Reader, f *os.File, m *Manifest, notify report) error {
	var n int64
	last := 0
	buf := make([]byte, 64<<10)
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		k, err := body.Read(buf)
		if k > 0 {
			n += int64(k)
			if n > m.Size {
				return ErrIntegrity
			}
			if _, e := f.Write(buf[:k]); e != nil {
				return errDisk
			}
			if percent := int(n * 100 / m.Size); percent > last {
				last = percent
				notify("downloading", m, percent)
			}
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		if k == 0 {
			return errNetwork
		}
	}
	if n != m.Size {
		return ErrIntegrity
	}
	if f.Sync() != nil {
		return errDisk
	}
	return nil
}

// Re-read the exact bytes on disk through the still-exclusive handle.
func verifyFile(f *os.File, m Manifest) error {
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return errDisk
	}
	hash, n, err := Digest(f)
	if err != nil || hash != m.SHA256 || n != m.Size {
		return ErrIntegrity
	}
	image, err := pe.NewFile(f)
	if err != nil {
		return ErrIntegrity
	}
	defer image.Close()
	if image.Machine != pe.IMAGE_FILE_MACHINE_AMD64 || image.Characteristics&pe.IMAGE_FILE_EXECUTABLE_IMAGE == 0 || image.Characteristics&pe.IMAGE_FILE_DLL != 0 {
		return ErrIntegrity
	}
	return nil
}

// Create a private staging handle in the target folder. Windows discards
// incomplete downloads even if the console is closed during a transfer.
func newStage(exe string) (*os.File, error) {
	var id [12]byte
	if _, err := rand.Read(id[:]); err != nil {
		return nil, err
	}
	name := exe + "." + hex.EncodeToString(id[:]) + ".tmp"
	path, err := windows.UTF16PtrFromString(name)
	if err != nil {
		return nil, err
	}
	h, err := windows.CreateFile(path, windows.GENERIC_READ|windows.GENERIC_WRITE|windows.DELETE, 0, nil, windows.CREATE_NEW, windows.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		return nil, err
	}
	f := os.NewFile(uintptr(h), name)
	if err = discardOnClose(f, true); err != nil {
		f.Close()
		os.Remove(name)
		return nil, err
	}
	return f, nil
}

func discardOnClose(f *os.File, enable bool) error {
	var flag [4]byte
	if enable {
		flag[0] = 1
	}
	return windows.SetFileInformationByHandle(windows.Handle(f.Fd()), windows.FileDispositionInfo, &flag[0], 4)
}
