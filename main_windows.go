// Harbor is a Windows desktop toolbox with isolated, self-hosted services.
package main

import (
	"crypto/rand"
	"embed"
	"encoding/base64"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"unsafe"

	webview "github.com/jchv/go-webview2"
	"github.com/jchv/go-webview2/webviewloader"
	"golang.org/x/sys/windows"
	"harbor/internal/ferry"
	"harbor/internal/gallery"
)

//go:embed ui assets/HarborUI-Bold.otf
var view embed.FS

const title = "栖港  ·  Harbor 2.0"

func page(key string) string {
	read := func(name string) []byte {
		b, err := view.ReadFile(name)
		if err != nil {
			panic(err)
		}
		return b
	}
	css := strings.ReplaceAll(string(read("ui/style.css")), "__FONT__", base64.StdEncoding.EncodeToString(read("assets/HarborUI-Bold.otf")))
	return strings.NewReplacer("__CSS__", css, "__SCRIPT__", string(read("ui/app.js")), "__CAPABILITY__", key).Replace(string(read("ui/index.html")))
}

func desktop(background bool) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	lock, e := windows.CreateMutex(nil, false, ptr("Local\\HarborGo.Desktop"))
	if lock != 0 {
		defer windows.CloseHandle(lock)
	}
	if e == windows.ERROR_ALREADY_EXISTS {
		h, _, _ := user.NewProc("FindWindowW").Call(0, uintptr(unsafe.Pointer(ptr(title))))
		if h == 0 {
			h, _, _ = user.NewProc("FindWindowW").Call(0, uintptr(unsafe.Pointer(ptr(title+" · 加载中"))))
		}
		if h != 0 {
			reveal(h)
		}
		return nil
	}
	if e != nil {
		return e
	}
	if v, err := webviewloader.GetInstalledVersion(); err != nil || v == "" {
		return errors.New("请安装 Microsoft Edge WebView2 Runtime")
	}
	root, e := windows.KnownFolderPath(windows.FOLDERID_LocalAppData, 0)
	if e != nil {
		return e
	}
	a, e := newApp(filepath.Join(root, "HarborGo"))
	if e != nil {
		return e
	}
	defer a.close()
	dpi, _, _ := user.NewProc("GetDpiForSystem").Call()
	scale := func(size uint) uint { return size * uint(dpi) / 96 }
	metrics := user.NewProc("GetSystemMetrics")
	sw, _, _ := metrics.Call(0)
	sh, _, _ := metrics.Call(1)
	width, height := min(scale(1136), uint(sw)), min(scale(772), uint(sh)*94/100)
	w := webview.NewWithOptions(webview.WebViewOptions{
		AutoFocus: true, DataPath: filepath.Join(a.base, "WebView"),
		WindowOptions: webview.WindowOptions{Title: title + " · 加载中", Width: width, Height: height, IconId: 1, Center: true},
	})
	if w == nil {
		return errors.New("请安装 Microsoft Edge WebView2 Runtime")
	}
	defer w.Destroy()
	w.SetSize(int(min(scale(800), width)), int(min(scale(560), height)), webview.HintMin)
	a.hwnd = uintptr(w.Window())
	dark := int32(1)
	windows.NewLazySystemDLL("dwmapi.dll").NewProc("DwmSetWindowAttribute").Call(a.hwnd, 20, uintptr(unsafe.Pointer(&dark)), 4)
	remove := a.installTray()
	defer remove()
	key := rand.Text()
	// The binding is installed on every navigation. Only our in-memory HTML
	// receives this instance's random capability. Never serve it over HTTP.
	e = w.Bind("harbor", func(token, op string, r request) (any, error) {
		if token != key {
			return nil, errors.New("无效请求")
		}
		if op == "ready" {
			w.SetTitle(title)
			return nil, nil
		}
		return a.action(op, r)
	})
	if e != nil {
		return e
	}
	if background {
		enabled, _ := a.startup(nil)
		if enabled {
			if e = a.startFRP(); e != nil {
				a.log(e.Error())
			} else if a.hasTray {
				show.Call(a.hwnd, 0)
			}
		}
	}
	w.SetHtml(page(key))
	w.Run()
	return nil
}

func main() {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "share", "receive":
			receive := os.Args[1] == "receive"
			if receive && os.Getenv("HARBOR_RECEIVE") == "" {
				os.Setenv("HARBOR_RECEIVE", filepath.Join(documents(), "Harbor"))
			}
			os.Args = append(os.Args[:1], os.Args[2:]...)
			ferry.Run(receive)
			return
		case "--quiet":
			gallery.Run()
			return
		case "--background":
		default:
			return
		}
	}
	if e := desktop(len(os.Args) > 1); e != nil {
		windows.MessageBox(0, ptr(e.Error()), ptr(title), 0x10)
	}
}
