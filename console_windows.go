package main

import (
	"fmt"
	"os"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// A GUI release has no console on double-click. Preserve redirected output
// for launchers and attach a terminal only for CLI / browser operation.
func redirected() bool {
	t, err := windows.GetFileType(windows.Handle(os.Stdout.Fd()))
	return err == nil && (t == windows.FILE_TYPE_PIPE || t == windows.FILE_TYPE_DISK)
}

func prepareConsole() {
	if redirected() {
		return
	}
	kernel := windows.NewLazySystemDLL("kernel32.dll")
	if hwnd, _, _ := kernel.NewProc("GetConsoleWindow").Call(); hwnd != 0 {
		return
	}
	if ok, _, _ := kernel.NewProc("AttachConsole").Call(0xffffffff); ok == 0 {
		kernel.NewProc("AllocConsole").Call()
	}
	if out, err := os.OpenFile("CONOUT$", os.O_WRONLY, 0); err == nil {
		os.Stdout = out
		os.Stderr = out
	}
}

func reportFailure(err error) {
	if redirected() {
		fmt.Fprintln(os.Stderr, err)
		return
	}
	text, _ := windows.UTF16PtrFromString(err.Error())
	title, _ := windows.UTF16PtrFromString("象棋")
	windows.MessageBox(0, text, title, windows.MB_ICONERROR|windows.MB_OK)
}

// A double click from Explorer normally creates a dedicated console. Keep
// its Stop control available in the taskbar; leave shared terminals alone.
func browserOpened() {
	kernel := syscall.NewLazyDLL("kernel32.dll")
	var pids [2]uint32
	count, _, _ := kernel.NewProc("GetConsoleProcessList").Call(uintptr(unsafe.Pointer(&pids[0])), uintptr(len(pids)))
	if count != 1 {
		return
	}
	window, _, _ := kernel.NewProc("GetConsoleWindow").Call()
	if window == 0 {
		return
	}
	title, _ := syscall.UTF16PtrFromString("象棋 · 局域网服务")
	kernel.NewProc("SetConsoleTitleW").Call(uintptr(unsafe.Pointer(title)))
	user := syscall.NewLazyDLL("user32.dll")
	const showMinimizedWithoutActivating = 7
	user.NewProc("ShowWindowAsync").Call(window, showMinimizedWithoutActivating)
}
