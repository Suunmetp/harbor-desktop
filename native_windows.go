package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

var user = windows.NewLazySystemDLL("user32.dll")
var shell = windows.NewLazySystemDLL("shell32.dll")
var show = user.NewProc("ShowWindow")
var post = user.NewProc("PostMessageW")

func ptr(s string) *uint16 { p, _ := windows.UTF16PtrFromString(s); return p }
func open(path string) error {
	if strings.IndexByte(path, 0) >= 0 || path == "" {
		return errors.New("无效路径")
	}
	return windows.ShellExecute(0, ptr("open"), ptr(path), nil, nil, 1)
}
func documents() string {
	d, e := windows.KnownFolderPath(windows.FOLDERID_Documents, 0)
	if e != nil {
		d = filepath.Join(os.Getenv("USERPROFILE"), "Documents")
	}
	return d
}

const startupKey = "Software\\Microsoft\\Windows\\CurrentVersion\\Run"
const valueName = "HarborGo"

func (a *app) startup(change *bool) (bool, error) {
	cmd := "\"" + a.exe + "\" --background"
	rights := uint32(registry.QUERY_VALUE)
	if change != nil {
		rights |= registry.SET_VALUE
	}
	k, e := registry.OpenKey(registry.CURRENT_USER, startupKey, rights)
	if e != nil {
		return false, e
	}
	defer k.Close()
	prev, _, e := k.GetStringValue(valueName)
	if e != nil && e != registry.ErrNotExist {
		return false, e
	}
	if prev != "" && !strings.EqualFold(prev, cmd) {
		return false, errors.New("其他路径已占用 HarborGo 自启项，请先从旧路径关闭")
	}
	if change == nil || *change == (prev != "") {
		return prev != "", nil
	}
	if !*change {
		return false, k.DeleteValue(valueName)
	}
	if len(cmd) > 260 {
		return false, errors.New("程序路径过长")
	}
	return true, k.SetStringValue(valueName, cmd)
}

func legacyFRP() bool {
	h, e := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if e != nil {
		return false
	}
	defer windows.CloseHandle(h)
	var p windows.ProcessEntry32
	p.Size = uint32(unsafe.Sizeof(p))
	for err := windows.Process32First(h, &p); err == nil; err = windows.Process32Next(h, &p) {
		x := strings.ToLower(windows.UTF16ToString(p.ExeFile[:]))
		if x == "frpc.exe" || x == "frp-local-gui.exe" || x == "frpc-"+frpcHash[:10]+".exe" {
			return true
		}
	}
	return false
}

func (a *app) folder() string {
	type browse struct {
		Owner, Root     uintptr
		Display, Title  *uint16
		Flags           uint32
		Callback, Param uintptr
		Image           int32
	}
	var path [260]uint16
	b := browse{Owner: a.hwnd, Title: ptr("选择文件夹"), Flags: 0x51}

	// SHBrowseForFolder returns an allocated PIDL; free it in the same apartment.
	p, _, _ := shell.NewProc("SHBrowseForFolderW").Call(uintptr(unsafe.Pointer(&b)))
	if p == 0 {
		return ""
	}

	defer windows.NewLazySystemDLL("ole32.dll").NewProc("CoTaskMemFree").Call(p)
	ok, _, _ := shell.NewProc("SHGetPathFromIDListW").Call(p, uintptr(unsafe.Pointer(&path[0])))
	if ok == 0 {
		return ""
	}
	return windows.UTF16ToString(path[:])
}

func (a *app) exportName() string {
	type choose struct {
		Size                            uint32
		Owner, Instance                 uintptr
		Filter, Custom                  *uint16
		MaxCustom, Index                uint32
		File                            *uint16
		MaxFile                         uint32
		FileTitle                       *uint16
		MaxTitle                        uint32
		Dir, Title                      *uint16
		Flags                           uint32
		Offset, Ext                     uint16
		DefaultExt                      *uint16
		Param, Hook, Template, Reserved uintptr
		Reserved2, Extra                uint32
	}
	var buf [1024]uint16
	copy(buf[:], windows.StringToUTF16("frpc.toml"))
	filter := append(windows.StringToUTF16("FRP 配置 (*.toml)"), windows.StringToUTF16("*.toml")...)
	filter = append(filter, 0)
	c := choose{Owner: a.hwnd, Filter: &filter[0], Index: 1, File: &buf[0], MaxFile: uint32(len(buf)), Title: ptr("导出配置 · 包含明文令牌"), Flags: 0x80a, DefaultExt: ptr("toml")}
	c.Size = uint32(unsafe.Sizeof(c))
	ok, _, _ := windows.NewLazySystemDLL("comdlg32.dll").NewProc("GetSaveFileNameW").Call(uintptr(unsafe.Pointer(&c)))
	if ok == 0 {
		return ""
	}
	return windows.UTF16ToString(buf[:])
}

func reveal(h uintptr) {
	show.Call(h, 9)
	user.NewProc("SetForegroundWindow").Call(h)
}

type trayData struct {
	Size               uint32
	Window             uintptr
	ID, Flags, Message uint32
	Icon               uintptr
	Tip                [128]uint16
	State, Mask        uint32
	Info               [256]uint16
	Version            uint32
	Title              [64]uint16
	InfoFlags          uint32
	GUID               windows.GUID
	Balloon            uintptr
}

func (a *app) installTray() func() {
	const notify = 0x8032
	var module windows.Handle
	windows.GetModuleHandleEx(0, nil, &module)
	ico, _, _ := user.NewProc("LoadIconW").Call(uintptr(module), 1)
	if ico == 0 {
		ico, _, _ = user.NewProc("LoadIconW").Call(0, 32512)
	}
	tray := trayData{Window: a.hwnd, ID: 1, Flags: 7, Message: notify, Icon: ico}
	copy(tray.Tip[:], windows.StringToUTF16("栖港 Harbor · 单击打开，右击退出"))
	tray.Size = uint32(unsafe.Sizeof(tray))
	call := shell.NewProc("Shell_NotifyIconW")
	set := user.NewProc("SetWindowLongPtrW")
	var prev uintptr
	callback := windows.NewCallback(func(h, msg, wp, lp uintptr) uintptr {
		switch msg {
		case notify:
			switch lp {
			case 0x202:
				reveal(h)
			case 0x205:
				if a.ask("退出栖港并停止托管的服务？") {
					a.quitting = true
					post.Call(h, 0x10, 0, 0)
				}
			}
			return 0
		case 0x10:
			if a.hasTray && !a.quitting && a.cfg.Tray && (a.link != nil || a.frp.running() || a.share.running() || a.image.running() || a.receive.running()) {
				show.Call(h, 0)
				return 0
			}
			call.Call(2, uintptr(unsafe.Pointer(&tray)))
		}
		result, _, _ := user.NewProc("CallWindowProcW").Call(prev, h, msg, wp, lp)
		return result
	})
	prev, _, _ = set.Call(a.hwnd, ^uintptr(3), callback)
	if prev != 0 {
		r, _, _ := call.Call(0, uintptr(unsafe.Pointer(&tray)))
		a.hasTray = r != 0
	}
	return func() { call.Call(2, uintptr(unsafe.Pointer(&tray))) }
}

func (a *app) ask(msg string) bool {
	answer, _ := windows.MessageBox(windows.HWND(a.hwnd), ptr(msg), ptr("栖港 · Harbor"), 0x124)
	return answer == 6
}
