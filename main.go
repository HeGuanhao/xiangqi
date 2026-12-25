// 轻表 · 无需外部服务的局域网中国象棋。
package main

import (
	"embed"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"sort"
	"strings"
	"time"

	"xiangqi/internal/server"
	"xiangqi/internal/update"
)

// Set by the portable release build only. Source checkouts must never be
// replaced with an upstream binary merely because someone ran go build.
var channel = "local"

//go:generate windres --codepage=65001 --target=pe-x86-64 -i packaging/app.rc -o resource_windows_amd64.syso
//go:embed web
var assets embed.FS

func virtual(name string) bool {
	for _, hint := range []string{"vethernet", "virtual", "vmnet", "vmware", "docker", "wsl", "vbox", "br-", "tailscale", "vpn", "tun", "虚拟"} {
		if strings.Contains(strings.ToLower(name), hint) {
			return true
		}
	}
	return false
}

func links(bind, port string) []server.Address {
	out := []server.Address{}
	ifaces, _ := net.Interfaces()
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 {
			continue
		}
		addrs, _ := iface.Addrs()
		for _, a := range addrs {
			ip, _, err := net.ParseCIDR(a.String())
			if err != nil || ip.To4() == nil || (!ip.IsPrivate() && !ip.IsLinkLocalUnicast()) {
				continue
			}
			if bind != "0.0.0.0" && bind != ip.String() {
				continue
			}
			out = append(out, server.Address{Name: iface.Name, URL: "http://" + net.JoinHostPort(ip.String(), port)})
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		return !virtual(out[i].Name) && virtual(out[j].Name)
	})
	return out
}

func openBrowser(url string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32.exe", "url.dll,FileProtocolHandler", url)
	case "darwin":
		cmd = exec.Command("open", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	if err := cmd.Run(); err != nil {
		log.Println("请手动访问", url)
	} else {
		browserOpened()
	}
}

func main() {
	addr := flag.String("addr", ":9128", "监听地址，如 127.0.0.1:9128 仅本机访问")
	open := flag.Bool("open", runtime.GOOS == "windows", "启动后打开默认浏览器")
	dev := flag.Bool("dev", false, "开发时从 web 目录加载页面")
	autoUpdate := flag.Bool("update", true, "Windows 正式版自动检查并安装更新，下次启动生效")
	version := flag.Bool("version", false, "显示版本并退出")
	flag.Parse()
	if *version {
		fmt.Printf("轻表 v%s (%s)\n", update.Version, channel)
		return
	}
	listener, err := net.Listen("tcp4", *addr)
	if err != nil {
		if *addr != ":9128" {
			log.Fatal("无法启动，请检查监听地址和端口：", err)
		}
		// Let a second copy run on a free port without disturbing the first.
		listener, err = net.Listen("tcp4", ":0")
		if err != nil {
			log.Fatal("无法启动：", err)
		}
	}
	bind, port, _ := net.SplitHostPort(listener.Addr().String())
	addresses := links(bind, port)
	if bind == "0.0.0.0" {
		bind = "127.0.0.1"
	}
	local := "http://" + net.JoinHostPort(bind, port)
	web, _ := fs.Sub(assets, "web")
	if *dev {
		web = os.DirFS("web")
	}
	app := server.New(web, addresses)
	defer app.Close()
	updater := update.New(channel == "stable" && !*dev, *autoUpdate)
	defer updater.Close()
	app.Updates = updater
	httpd := &http.Server{
		Handler: app, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second,
		WriteTimeout: 28 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 16384,
	}
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt)
	go func() { <-stop; _ = httpd.Close() }()
	fmt.Printf("\n  轻表  ·  协作服务  v%s\n\n  本机      %s\n", update.Version, local)
	for _, a := range addresses {
		fmt.Printf("  局域网    %s  (%s)\n", a.URL, a.Name)
	}
	fmt.Println("\n  可以最小化此窗口。关闭窗口或按 Ctrl+C 将停止服务并清空本次数据。")
	if *open {
		go openBrowser(local)
	}
	if err := httpd.Serve(listener); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
