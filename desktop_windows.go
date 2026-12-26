//go:build windows && amd64

package main

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"unsafe"

	"github.com/lxn/win"
	"github.com/wailsapp/go-webview2/pkg/edge"
	"github.com/wailsapp/go-webview2/webviewloader"
	"golang.org/x/sys/windows"

	"xiangqi/internal/update"
)

const desktopClass = "HeGuanhao.Xiangqi.Window"
const applyUpdate = win.WM_APP + 1

func utf16ptr(text string) *uint16 {
	p, _ := windows.UTF16PtrFromString(text)
	return p
}

// WebView messages are strictly local. There is no generic JS-to-Go bridge,
// restart command on the network, or user-specified executable path.
func trustedWindow(origin, source string) bool {
	u, err := url.Parse(source)
	if err != nil || u.Scheme != "http" || u.User != nil || u.RawQuery != "" || u.Path != "/" {
		return false
	}
	return "http://"+u.Host == origin && u.Hostname() == "127.0.0.1"
}

type gameWindow struct {
	view      *edge.Chromium
	hwnd      win.HWND
	module    win.HINSTANCE
	ready     bool
	activeLAN func() bool
	restart   string
}

func (w *gameWindow) title(covered bool) {
	label, id := "象棋", uintptr(1)
	if covered {
		label, id = "项目排期表", 2
	}
	p := utf16ptr(label)
	win.SendMessage(w.hwnd, win.WM_SETTEXT, 0, uintptr(unsafe.Pointer(p)))
	runtime.KeepAlive(p)
	icon := win.LoadIcon(w.module, win.MAKEINTRESOURCE(id))
	for i := uintptr(0); i <= 1; i++ {
		win.SendMessage(w.hwnd, win.WM_SETICON, i, uintptr(icon))
	}
}

func (w *gameWindow) scale() {
	if controller := w.view.GetController().GetICoreWebView2Controller3(); controller != nil {
		_ = controller.PutRasterizationScale(float64(win.GetDpiForWindow(w.hwnd)) / 96)
	}
	w.view.Resize()
}

func (w *gameWindow) procedure(hwnd win.HWND, msg uint32, wp, lp uintptr) uintptr {
	switch msg {
	case win.WM_CLOSE:
		if w.ready && w.activeLAN() {
			choice := win.MessageBox(hwnd, utf16ptr("局域网还有玩家正在对弈。退出会解散本机的所有房间，确定退出吗？"), utf16ptr("退出象棋"), win.MB_ICONWARNING|win.MB_OKCANCEL|win.MB_DEFBUTTON2)
			if choice != win.IDOK {
				return 0
			}
		}
		win.DestroyWindow(hwnd)
		return 0
	case applyUpdate:
		// Only the trusted WebView callback can set a verified target.
		if w.restart != "" {
			win.DestroyWindow(hwnd)
		}
		return 0
	case win.WM_DESTROY:
		w.ready = false
		w.view.ShuttingDown()
		win.PostQuitMessage(0)
		return 0
	}
	if w.ready {
		switch msg {
		case win.WM_SIZE:
			if win.IsIconic(hwnd) {
				_ = w.view.Hide()
			} else {
				_ = w.view.Show()
				w.view.Resize()
			}
		case win.WM_MOVE:
			_ = w.view.NotifyParentWindowPositionChanged()
		case win.WM_SETFOCUS:
			w.view.Focus()
		case win.WM_DPICHANGED:
			w.scale()
		}
	}
	return win.DefWindowProc(hwnd, msg, wp, lp)
}

func (w *gameWindow) create() bool {
	name := utf16ptr(desktopClass)
	icon := win.LoadIcon(w.module, win.MAKEINTRESOURCE(1))
	class := win.WNDCLASSEX{
		HInstance: w.module, LpszClassName: name,
		LpfnWndProc:   windows.NewCallback(w.procedure),
		HCursor:       win.LoadCursor(0, win.MAKEINTRESOURCE(win.IDC_ARROW)),
		HbrBackground: win.COLOR_WINDOW + 1, HIcon: icon, HIconSm: icon,
	}
	class.CbSize = uint32(unsafe.Sizeof(class))
	if win.RegisterClassEx(&class) == 0 {
		return false
	}
	w.hwnd = win.CreateWindowEx(0, name, utf16ptr("象棋"), win.WS_OVERLAPPEDWINDOW|win.WS_CLIPCHILDREN|win.WS_CLIPSIBLINGS,
		win.CW_USEDEFAULT, win.CW_USEDEFAULT, 1152, 814, 0, 0, w.module, nil)
	if w.hwnd == 0 {
		return false
	}
	var mi win.MONITORINFO
	mi.CbSize = uint32(unsafe.Sizeof(mi))
	if win.GetMonitorInfo(win.MonitorFromWindow(w.hwnd, win.MONITOR_DEFAULTTONEAREST), &mi) {
		r := mi.RcWork
		dpi := int32(win.GetDpiForWindow(w.hwnd))
		a, b := r.Right-r.Left, r.Bottom-r.Top
		width, height := min(a, 1152*dpi/96), min(b, 844*dpi/96)
		win.SetWindowPos(w.hwnd, 0, r.Left+(a-width)/2, r.Top+(b-height)/2, width, height, win.SWP_NOZORDER|win.SWP_NOACTIVATE)
	}
	return true
}

// Desktop and LAN clients use the exact same embedded HTML and game state.
// Missing runtime or a read-only profile falls back to the browser launcher.
func runDesktop(local string, updater *update.Manager, activeLAN func() bool) (bool, string) {
	if !strings.HasPrefix(local, "http://127.0.0.1:") {
		return false, ""
	}
	root, err := os.UserCacheDir()
	if err != nil {
		return false, ""
	}
	data := filepath.Join(root, "HeGuanhao", "Xiangqi", "WebView")
	if os.MkdirAll(data, 0700) != nil {
		return false, ""
	}
	version, err := webviewloader.GetAvailableCoreWebView2BrowserVersionString("")
	if version == "" || err != nil {
		return false, ""
	}

	// edge initializes an STA on the main thread. All controller and window
	// calls, including shutdown, stay on that thread.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	v := edge.NewChromium()
	w := &gameWindow{view: v, module: win.GetModuleHandle(nil), activeLAN: activeLAN}
	if !w.create() {
		return false, ""
	}
	v.DataPath = data
	v.SetGlobalPermission(edge.CoreWebView2PermissionStateDeny)
	v.SetErrorCallback(func(err error) {
		reportFailure(fmt.Errorf("内嵌窗口无法启动。请尝试用 -browser 打开象棋。%w", err))
		if !w.ready {
			win.PostQuitMessage(1)
		}
	})
	v.MessageCallback = func(msg string, sender *edge.ICoreWebView2, args *edge.ICoreWebView2WebMessageReceivedEventArgs) {
		source, e := args.GetSource()
		if e != nil || !w.ready || !trustedWindow(local, source) {
			return
		}
		switch msg {
		case "board", "cover":
			w.title(msg == "cover")
		case "restart":
			target, e := updater.RestartTarget()
			if e != nil {
				_ = sender.PostWebMessageAsString("restart-error")
				return
			}
			w.restart = target
			win.PostMessage(w.hwnd, applyUpdate, 0, 0)
		}
	}
	if !v.Embed(uintptr(w.hwnd)) {
		win.DestroyWindow(w.hwnd)
		return false, ""
	}
	if settings, err := v.GetSettings(); err == nil {
		_ = settings.PutAreDevToolsEnabled(false)
		_ = settings.PutIsStatusBarEnabled(false)
		_ = settings.PutAreHostObjectsAllowed(false)
		_ = settings.PutAreBrowserAcceleratorKeysEnabled(false)
	}
	_ = v.AllowExternalDrag(false)
	_ = v.PutIsPasswordAutosaveEnabled(false)
	_ = v.PutIsGeneralAutofillEnabled(false)
	w.ready = true
	w.scale()
	v.Navigate(local + "/")
	win.ShowWindow(w.hwnd, win.SW_SHOWDEFAULT)
	if win.IsWindowVisible(w.hwnd) {
		v.Focus()
	}
	if redirected() {
		fmt.Printf("象棋 v%s  %s\n", update.Version, local)
	}
	var msg win.MSG
	for win.GetMessage(&msg, 0, 0, 0) > 0 {
		win.TranslateMessage(&msg)
		win.DispatchMessage(&msg)
	}
	runtime.KeepAlive(v)
	return true, w.restart
}
