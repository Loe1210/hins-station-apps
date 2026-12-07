package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"unsafe"

	"github.com/jchv/go-webview2"
)

const (
	appURL   = "https://gift.junehins.cn/app"
	appTitle = "Hins 的灵感续杯站"
)

var (
	user32                  = syscall.NewLazyDLL("user32.dll")
	procGetSystemMetrics    = user32.NewProc("GetSystemMetrics")
	procMoveWindow          = user32.NewProc("MoveWindow")
	procGetWindowRect       = user32.NewProc("GetWindowRect")
	procSetProcessDpiAware  = user32.NewProc("SetProcessDPIAware")
)

type rect struct {
	Left, Top, Right, Bottom int32
}

func centerWindow(hwnd uintptr) {
	if hwnd == 0 {
		return
	}
	var r rect
	ret, _, _ := procGetWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&r)))
	if ret == 0 {
		return
	}
	w := r.Right - r.Left
	h := r.Bottom - r.Top
	sw, _, _ := procGetSystemMetrics.Call(0) // SM_CXSCREEN
	sh, _, _ := procGetSystemMetrics.Call(1) // SM_CYSCREEN
	x := (int32(sw) - w) / 2
	y := (int32(sh) - h) / 2
	if x < 0 {
		x = 0
	}
	if y < 0 {
		y = 0
	}
	procMoveWindow.Call(hwnd, uintptr(x), uintptr(y), uintptr(w), uintptr(h), 1)
}

func fallbackOpenBrowser() {
	_ = exec.Command("cmd", "/c", "start", "", appURL).Start()
}

func main() {
	procSetProcessDpiAware.Call()

	dataDir := ""
	if localAppData, err := os.UserConfigDir(); err == nil {
		dataDir = filepath.Join(localAppData, "HinsStation", "WebView2")
		_ = os.MkdirAll(dataDir, 0o755)
	}

	w := webview2.NewWithOptions(webview2.WebViewOptions{
		Debug:     false,
		AutoFocus: true,
		DataPath:  dataDir,
		WindowOptions: webview2.WindowOptions{
			Title:  appTitle,
			Width:  1280,
			Height: 820,
			IconId: 1,
			Center: true,
		},
	})
	if w == nil {
		fallbackOpenBrowser()
		return
	}
	defer w.Destroy()

	w.SetSize(1280, 820, webview2.HintNone)
	centerWindow(uintptr(w.Window()))
	w.Navigate(appURL)
	w.Run()
}
