//go:build windows && amd64

package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"errors"
	"os"
	"path/filepath"
	"unsafe"

	"golang.org/x/sys/windows"
)

// The publisher is a separate program. No private key handling is linked
// into the distributed game. DPAPI uses the current user's profile.
func protect(data []byte, encrypt bool) ([]byte, error) {
	if len(data) == 0 || len(data) > 4096 {
		return nil, errors.New("发布密钥文件无效")
	}
	in := windows.DataBlob{Size: uint32(len(data)), Data: &data[0]}
	var out windows.DataBlob
	var err error
	if encrypt {
		err = windows.CryptProtectData(&in, nil, nil, 0, nil, windows.CRYPTPROTECT_UI_FORBIDDEN, &out)
	} else {
		err = windows.CryptUnprotectData(&in, nil, nil, 0, nil, windows.CRYPTPROTECT_UI_FORBIDDEN, &out)
	}
	if err != nil {
		return nil, err
	}
	defer windows.LocalFree(windows.Handle(unsafe.Pointer(out.Data)))
	buf := unsafe.Slice(out.Data, out.Size)
	defer clear(buf)
	return append([]byte(nil), buf...), nil
}

func signingKey(initKey bool) (ed25519.PrivateKey, error) {
	root, err := os.UserCacheDir()
	if err != nil {
		return nil, err
	}
	path := filepath.Join(root, "HeGuanhao", "Xiangqi", "release-key.dpapi")
	if initKey {
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			return nil, err
		}
		seed := make([]byte, ed25519.SeedSize)
		defer clear(seed)
		if _, err = rand.Read(seed); err != nil {
			return nil, err
		}
		sealed, err := protect(seed, true)
		if err != nil {
			return nil, err
		}
		f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if err != nil {
			return nil, err
		}
		_, err = f.Write(sealed)
		if err == nil {
			err = f.Sync()
		}
		if e := f.Close(); err == nil {
			err = e
		}
		if err != nil {
			return nil, err
		}
	}
	sealed, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	seed, err := protect(sealed, false)
	if err != nil {
		return nil, err
	}
	defer clear(seed)
	if len(seed) != ed25519.SeedSize {
		return nil, errors.New("发布密钥长度异常")
	}
	return ed25519.NewKeyFromSeed(seed), nil
}
