package main

import (
	"syscall"
	"unsafe"
)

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
	title, _ := syscall.UTF16PtrFromString("轻表 · 协作服务")
	kernel.NewProc("SetConsoleTitleW").Call(uintptr(unsafe.Pointer(title)))
	user := syscall.NewLazyDLL("user32.dll")
	const showMinimizedWithoutActivating = 7
	user.NewProc("ShowWindowAsync").Call(window, showMinimizedWithoutActivating)
}
