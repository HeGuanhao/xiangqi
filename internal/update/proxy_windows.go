//go:build windows && amd64

package update

import (
	"net/http"
	"net/url"
	"os"
	"path"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	winHTTPProxy = windows.NewLazySystemDLL("winhttp.dll").NewProc("WinHttpGetIEProxyConfigForCurrentUser")
	globalFree   = windows.NewLazySystemDLL("kernel32.dll").NewProc("GlobalFree")
)

// Explorer launches often inherit no HTTPS_PROXY. Respect an explicit
// environment configuration first and otherwise use Windows' manual proxy
// settings. Do not fetch or execute PAC scripts, or request proxy passwords.
func updateProxy(req *http.Request) (*url.URL, error) {
	if os.Getenv("HTTPS_PROXY") != "" || os.Getenv("NO_PROXY") != "" {
		return http.ProxyFromEnvironment(req)
	}
	var config struct {
		autoDetect             int32
		autoURL, proxy, bypass *uint16
	}
	ok, _, _ := winHTTPProxy.Call(uintptr(unsafe.Pointer(&config)))
	if ok == 0 {
		return nil, nil
	}
	for _, s := range []*uint16{config.autoURL, config.proxy, config.bypass} {
		if s != nil {
			defer globalFree.Call(uintptr(unsafe.Pointer(s)))
		}
	}
	return systemProxy(req.URL.Hostname(), windows.UTF16PtrToString(config.proxy), windows.UTF16PtrToString(config.bypass))
}

func systemProxy(host, settings, except string) (*url.URL, error) {
	for _, rule := range strings.Split(strings.ToLower(except), ";") {
		if match, _ := path.Match(strings.TrimSpace(rule), host); match {
			return nil, nil
		}
	}
	for _, entry := range strings.Split(settings, ";") {
		name, value, specific := strings.Cut(strings.TrimSpace(entry), "=")
		if !specific {
			value = name
		} else if !strings.EqualFold(name, "https") {
			continue
		}
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		if !strings.Contains(value, "://") {
			value = "http://" + value
		}
		u, err := url.Parse(value)
		if err != nil || u.Hostname() == "" || u.User != nil || u.Path != "" || u.RawQuery != "" || u.Fragment != "" || (u.Scheme != "http" && u.Scheme != "https" && u.Scheme != "socks5") {
			return nil, errNetwork
		}
		return u, nil
	}
	return nil, nil
}
