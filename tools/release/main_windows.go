//go:build windows && amd64

// Command release packages a portable application and signs the Windows
// artifacts locally. It does not publish, fetch data or access Git credentials.
package main

import (
	"archive/zip"
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"debug/pe"
	"encoding/base64"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"

	"xiangqi/internal/update"
)

const (
	exeName     = "象棋.exe"
	archiveName = "象棋-Windows.zip"
	zipAsset    = "xiangqi-windows-amd64.zip"
	demoAsset   = "xiangqi-demo.mp4"
	demoPath    = "docs/demo.mp4"
	learnAsset  = "xiangqi-learn.mp4"
	learnPath   = "docs/learn.mp4"
)

func main() {
	log.SetFlags(0)
	initKey := flag.Bool("init", false, "首次创建独立的 Windows 账户加密密钥并显示公钥")
	pub := flag.Bool("public", false, "仅显示本机发布公钥")
	sign := flag.Bool("sign", false, "在 release 子目录生成公开发行文件")
	dir := flag.String("dir", "dist", "已编译的象棋.exe 所在目录")
	flag.Parse()
	if *initKey || *pub {
		key, err := signingKey(*initKey)
		if err != nil {
			log.Fatal(err)
		}
		defer clear(key)
		fmt.Println(base64.StdEncoding.EncodeToString(key.Public().(ed25519.PublicKey)))
		return
	}
	if err := packageFiles(*dir, *sign); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("象棋 v%s 已打包到 %s\n", update.Version, *dir)
}

func packageFiles(dir string, sign bool) error {
	dir, err := filepath.Abs(dir)
	if err != nil {
		return err
	}
	exe := filepath.Join(dir, exeName)
	image, err := pe.Open(exe)
	if err != nil {
		return err
	}
	image.Close()
	if image.Machine != pe.IMAGE_FILE_MACHINE_AMD64 || image.Characteristics&pe.IMAGE_FILE_DLL != 0 {
		return errors.New("发行文件必须是 Windows x64 应用程序")
	}
	if err := checkVersion(exe); err != nil {
		return fmt.Errorf("无法核对 %s 的版本信息，%w", exe, err)
	}
	archive := filepath.Join(dir, archiveName)
	if err = makeArchive(exe, archive); err != nil || !sign {
		return err
	}
	key, err := signingKey(false)
	if err != nil {
		return fmt.Errorf("无法读取本机发布密钥，%w", err)
	}
	defer clear(key)
	out := filepath.Join(dir, "release")
	if err = os.MkdirAll(out, 0755); err != nil {
		return err
	}
	raw, err := os.ReadFile(exe)
	if err != nil {
		return err
	}
	digest, n, err := update.Digest(bytes.NewReader(raw))
	if err != nil {
		return err
	}
	m := update.Manifest{Version: update.Version, Platform: update.Platform, Size: n, SHA256: digest, Notes: update.Notes()}
	payload, err := m.Payload()
	if err != nil {
		return err
	}
	m.Signature = base64.StdEncoding.EncodeToString(ed25519.Sign(key, payload))
	if err = m.Verify(); err != nil {
		return errors.New("本机发布密钥不匹配内置公钥")
	}
	manifest, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	z, err := os.ReadFile(archive)
	if err != nil {
		return err
	}
	demo, err := os.ReadFile(demoPath)
	if err != nil {
		return err
	}
	learn, err := os.ReadFile(learnPath)
	if err != nil {
		return err
	}
	var sums strings.Builder
	for _, item := range []struct {
		name string
		data []byte
	}{
		{update.Asset, raw}, {zipAsset, z}, {demoAsset, demo}, {learnAsset, learn},
		{update.ManifestName, append(manifest, '\n')},
	} {
		if err = os.WriteFile(filepath.Join(out, item.name), item.data, 0644); err != nil {
			return err
		}
		fmt.Fprintf(&sums, "%x  %s\n", sha256.Sum256(item.data), item.name)
	}
	return os.WriteFile(filepath.Join(out, "SHA256SUMS.txt"), []byte(sums.String()), 0644)
}

// Whitelist the archive contents, never walk a development or output folder.
func makeArchive(exe, dest string) (err error) {
	file, err := os.Create(dest)
	if err != nil {
		return err
	}
	defer func() {
		if e := file.Close(); err == nil {
			err = e
		}
	}()
	w := zip.NewWriter(file)
	defer func() {
		if e := w.Close(); err == nil {
			err = e
		}
	}()
	files := []string{
		exe, "README.md", "internal/update/CHANGELOG.md", "web/third-party.txt",
		demoPath, "docs/demo.gif", learnPath, "docs/learn.gif", "docs/ai-practice.gif",
		"docs/odds.md", "docs/odds-report.html",
	}
	doc, err := filepath.Glob("docs/*.png")
	if err != nil {
		return err
	}
	for _, name := range append(files, doc...) {
		path := filepath.ToSlash(name)
		if name == exe {
			path = exeName
		}
		entry, err := w.Create(path)
		if err != nil {
			return err
		}
		f, err := os.Open(name)
		if err != nil {
			return err
		}
		_, err = io.Copy(entry, f)
		f.Close()
		if err != nil {
			return err
		}
	}
	return nil
}

func checkVersion(exe string) error {
	var handle windows.Handle
	n, err := windows.GetFileVersionInfoSize(exe, &handle)
	if err != nil {
		return err
	}
	data := make([]byte, n)
	if err = windows.GetFileVersionInfo(exe, 0, n, unsafe.Pointer(&data[0])); err != nil {
		return err
	}
	var info *windows.VS_FIXEDFILEINFO
	var size uint32
	if err = windows.VerQueryValue(unsafe.Pointer(&data[0]), `\`, unsafe.Pointer(&info), &size); err != nil {
		return err
	}
	if info == nil || uintptr(size) < unsafe.Sizeof(*info) {
		return errors.New("无法检查 EXE 版本")
	}
	version := fmt.Sprintf("%d.%d.%d", info.ProductVersionMS>>16, info.ProductVersionMS&0xffff, info.ProductVersionLS>>16)
	if version != update.Version || info.ProductVersionLS&0xffff != 0 || len(update.Notes()) == 0 {
		return errors.New("请将版本、更新记录与 packaging/app.rc 对齐后执行 go generate .")
	}
	return nil
}
