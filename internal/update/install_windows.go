//go:build windows && amd64

package update

import (
	"encoding/json"
	"errors"
	"os"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	backupSuffix  = ".previous"
	receiptSuffix = ".xiangqi-update"
)

type receipt struct {
	OldHash string
	Release Manifest
}

// RestartTarget is used only by the desktop window. The path is fixed when
// the EXE starts. The browser cannot supply a command, arguments or a path.
func (m *Manager) RestartTarget() (string, error) {
	m.mu.Lock()
	installed, work := m.installed, m.work
	m.mu.Unlock()
	if installed == nil || installed.verify(work.key) != nil {
		return "", ErrIntegrity
	}
	hash, err := fileDigest(work.target)
	if err != nil || hash != installed.SHA256 {
		return "", ErrIntegrity
	}
	return work.target, nil
}

func unchanged(path string, original os.FileInfo) bool {
	info, err := os.Lstat(path)
	return err == nil && info.Mode().IsRegular() && os.SameFile(info, original) && info.Size() == original.Size() && info.ModTime() == original.ModTime()
}

func fileDigest(path string) (string, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() {
		return "", errBusy
	}
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	hash, _, err := Digest(f)
	return hash, err
}

func move(src, dest string) error {
	a, err := windows.UTF16PtrFromString(src)
	if err != nil {
		return err
	}
	b, err := windows.UTF16PtrFromString(dest)
	if err != nil {
		return err
	}
	// Deliberately omit REPLACE_EXISTING. Never overwrite a competing file.
	return windows.MoveFileEx(a, b, windows.MOVEFILE_WRITE_THROUGH)
}

// FILE_RENAME_INFO lets Windows rename the verified handle itself. There is
// no interval in which another process can modify or swap the staged file.
func renameStage(f *os.File, dest string) error {
	name, err := windows.UTF16FromString(dest)
	if err != nil || len(name) > 32768 {
		return errDisk
	}
	info := new(struct {
		Flags  uint32
		Root   windows.Handle
		Length uint32
		Name   [32768]uint16
	})
	info.Length = uint32(len(name)-1) * 2
	copy(info.Name[:], name)
	size := uint32(unsafe.Offsetof(info.Name)) + uint32(len(name))*2
	return windows.SetFileInformationByHandle(windows.Handle(f.Fd()), windows.FileRenameInfo, (*byte)(unsafe.Pointer(info)), size)
}

func (e engine) install(f *os.File, m Manifest, original os.FileInfo, old string) error {
	if ok, err := newer(m.Version, e.current); err != nil || !ok || m.verify(e.key) != nil {
		return ErrIntegrity
	}
	if err := verifyFile(f, m); err != nil {
		return err
	}
	backup, record := e.target+backupSuffix, e.target+receiptSuffix
	if _, err := os.Lstat(backup); !errors.Is(err, os.ErrNotExist) {
		return errBusy
	}
	if hash, err := fileDigest(e.target); err != nil || hash != old || !unchanged(e.target, original) {
		return errBusy
	}
	// Exclusive receipt creation also serializes installers from this folder.
	meta, err := os.OpenFile(record, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return errBusy
	}
	keep := false
	defer func() {
		if !keep {
			os.Remove(record)
		}
	}()
	err = json.NewEncoder(meta).Encode(receipt{OldHash: old, Release: m})
	if err == nil {
		err = meta.Sync()
	}
	if closeErr := meta.Close(); err != nil || closeErr != nil {
		return errDisk
	}
	if !unchanged(e.target, original) {
		return errBusy
	}
	err = replace(e.target, func() error {
		if err := discardOnClose(f, false); err != nil {
			return err
		}
		if err := renameStage(f, e.target); err != nil {
			discardOnClose(f, true)
			return err
		}
		return nil
	})
	keep = err == nil || err == errRestore
	return err
}

func replace(target string, promote func() error) error {
	backup := target + backupSuffix
	if move(target, backup) != nil {
		return errBusy
	}
	// This is the only critical section. No network requests, shell commands
	// or user interaction occur between the two same-directory renames.
	if promote() != nil {
		if move(backup, target) != nil {
			return errRestore
		}
		return errBusy
	}
	return nil
}

// Only a successfully started, matching release may retire its own backup.
// No paths from the receipt are used for file operations.
func (e engine) cleanup() {
	backup, record := e.target+backupSuffix, e.target+receiptSuffix
	i, err := os.Lstat(record)
	if err != nil || !i.Mode().IsRegular() || i.Size() > maxMetadata {
		return
	}
	b, err := os.ReadFile(record)
	var meta receipt
	if err != nil || json.Unmarshal(b, &meta) != nil || meta.Release.Version != e.current || meta.Release.verify(e.key) != nil {
		return
	}
	if hash, err := fileDigest(e.target); err != nil || hash != meta.Release.SHA256 {
		return
	}
	hash, err := fileDigest(backup)
	if errors.Is(err, os.ErrNotExist) || (err == nil && hash == meta.OldHash && os.Remove(backup) == nil) {
		os.Remove(record)
	}
}
