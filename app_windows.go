package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"golang.org/x/sys/windows"
	"harbor/internal/bridge"
	"harbor/internal/profile"
)

type config struct {
	Bridge              bridge.Config
	Share, Project      string
	SharePort, API, Web int
	Tray, Motion        bool
}

type app struct {
	base, exe                  string
	hwnd                       uintptr
	job                        windows.Handle
	cfg                        config
	link                       *bridge.Bridge
	frp, share, image, receive *child
	saved, source              []byte
	logs                       []string
	quitting, hasTray          bool
}

func newApp(base string) (*app, error) {
	if e := os.MkdirAll(base, 0700); e != nil {
		return nil, e
	}
	exe, e := os.Executable()
	if e != nil {
		return nil, e
	}
	job, e := newJob()
	if e != nil {
		return nil, e
	}
	a := &app{base: base, exe: exe, job: job}
	a.cfg = config{Bridge: bridge.Config{IP: "127.0.0.1", TargetIP: "127.0.0.1", Outside: 8081, Local: 8080}, Share: filepath.Join(documents(), "Harbor", "Shared"), SharePort: 8787, API: 38650, Web: 38651, Tray: true, Motion: true}
	if b, e := os.ReadFile(filepath.Join(base, "settings.json")); e == nil {
		c := a.cfg
		if json.Unmarshal(b, &c) == nil {
			a.cfg = c
		} else {
			a.log("设置损坏，已使用默认值")
		}
	}
	a.saved, _ = os.ReadFile(filepath.Join(base, "frpc.toml"))
	if len(a.saved) > 0 {
		if _, e := profile.Parse(a.saved); e == nil {
			a.source = a.saved
		} else {
			a.log("FRP 配置无效，请重新导入")
		}
	}
	a.log("工作台已就绪")
	return a, nil
}
func (a *app) close() {
	if a.link != nil {
		a.link.Close()
	}
	windows.CloseHandle(a.job)
	os.Remove(filepath.Join(a.base, "active.toml"))
}
func (a *app) save(c config) error {
	b, e := json.MarshalIndent(c, "", "  ")
	if e != nil {
		return e
	}
	if e = writeSafe(filepath.Join(a.base, "settings.json"), b); e == nil {
		a.cfg = c
	}
	return e
}
func (a *app) log(s string) {
	a.logs = append([]string{time.Now().Format("15:04:05") + "  " + s}, a.logs...)
	if len(a.logs) > 150 {
		a.logs = a.logs[:150]
	}
}
func (a *app) event(s string, e error) error {
	if e == nil {
		a.log(s)
	}
	return e
}

type status struct {
	Bridge, FRP, Share, Image, Registered, Auto, Backup, Receiving, API, Web, Project bool
	Active, Total                                                                     int64
	File, Gallery                                                                     info
	Logs                                                                              []string
}

func (a *app) status() status {
	for name, c := range map[string]**child{"FRP": &a.frp, "文件共享": &a.share, "生图工作台": &a.image, "接收助手": &a.receive} {
		if *c != nil && !(*c).running() {
			switch {
			case (*c).failed:
				a.log(name + " 异常退出，请检查地址、权限和端口")
			case name == "接收助手":
				a.log("接收完成 · 文档 / Harbor / Received")
			default:
				a.log(name + " 已退出")
			}
			*c = nil
		}
	}
	s := status{Bridge: a.link != nil, FRP: a.frp.running(), Share: a.share.running(), Image: a.image.running(), Receiving: a.receive.running(), Logs: a.logs}
	s.Auto, _ = a.startup(nil)
	_, e := os.Stat(filepath.Join(a.base, "frpc.toml.bak"))
	s.Backup = e == nil
	if s.Bridge {
		s.Active = a.link.Active.Load()
		s.Total = a.link.Total.Load()
	}
	if s.FRP {
		s.Registered = a.frp.registered.Load()
	}
	if s.Share {
		s.File, _ = query(a.cfg.SharePort, "/info")
	}
	if s.Image {
		s.Gallery, _ = query(7866, "/status")
	}
	s.API, s.Web = listening(a.cfg.API), listening(a.cfg.Web)
	s.Project = projectOK(a.cfg.Project)
	return s
}

func (a *app) startFRP() error {
	if a.frp.running() {
		return errors.New("FRP 已在运行")
	}
	if len(a.saved) == 0 {
		return errors.New("请先保存配置")
	}
	if legacyFRP() {
		return errors.New("检测到其他 FRP 客户端，请先手动退出以避免重复注册")
	}
	if e := a.verify(a.saved); e != nil {
		return e
	}
	exe, e := a.frpc()
	if e != nil {
		return e
	}
	// Only run a validated snapshot, never an unverified edit on disk.
	path := filepath.Join(a.base, "active.toml")
	if e = writeSafe(path, a.saved); e != nil {
		return e
	}
	a.frp, e = a.spawn(exe, "-c", path)
	return a.event("正在连接 FRP 服务器", e)
}

func projectOK(p string) bool {
	if !filepath.IsAbs(p) || len(filepath.VolumeName(p)) != 2 {
		return false
	}
	for _, f := range []string{"start-windows.bat", "scripts/launch.mjs"} {
		st, e := os.Stat(filepath.Join(p, f))
		if e != nil || !st.Mode().IsRegular() {
			return false
		}
	}
	return true
}
func (a *app) apiConfig(c config) error {
	if c.API == c.Web {
		return errors.New("管理与后端端口不能相同")
	}
	for _, p := range []int{c.API, c.Web} {
		if p < 1 || p > 65535 || p == 7866 || p == 7867 || p == c.SharePort || p == c.Bridge.Local || p == c.Bridge.Outside {
			return errors.New("端口无效或与其他服务冲突")
		}
		if f, e := profile.Parse(a.saved); e == nil && p == f.Local {
			return errors.New("该端口已用于 FRP")
		}
	}
	if c.Project != "" && !projectOK(c.Project) {
		return errors.New("所选目录缺少 start-windows.bat 或 scripts/launch.mjs")
	}
	return nil
}
func (a *app) launchAPI() error {
	c := a.cfg
	if e := a.apiConfig(c); e != nil {
		return e
	}
	if !projectOK(c.Project) {
		return errors.New("请选择已有的本机 API 项目")
	}
	if listening(c.API) || listening(c.Web) {
		return errors.New("端口已被占用，请先退出原项目")
	}
	script := filepath.Join(c.Project, "start-windows.bat")
	if !a.ask("确认信任并启动以下脚本？它将在独立窗口运行。\n" + script) {
		return nil
	}
	args := fmt.Sprintf("--web-port %d --port %d --web-host 127.0.0.1 --api-host 127.0.0.1", c.Web, c.API)
	return a.event("已请求启动本机 API", windows.ShellExecute(windows.Handle(a.hwnd), ptr("open"), ptr(script), ptr(args), ptr(c.Project), 1))
}

type request struct {
	C    config
	F    profile.Form
	Text string
	On   bool
}

func (a *app) action(op string, r request) (any, error) {
	c := a.cfg
	var e error
	switch op {
	case "init":
		f := profile.Form{Port: 7000, Local: 8080, Name: "web", Host: "127.0.0.1"}
		if len(a.source) > 0 {
			f, _ = profile.Parse(a.source)
		}
		return map[string]any{"C": c, "F": f, "N": bridge.Interfaces(), "S": a.status(), "Other": legacyFRP()}, nil
	case "status":
		return a.status(), nil
	case "networks":
		return bridge.Interfaces(), nil
	case "pick":
		return a.folder(), nil
	case "bridge":
		if a.link != nil {
			a.link.Close()
			a.link = nil
			a.log("转发已停止")
			break
		}
		c.Bridge = r.C.Bridge
		for _, p := range []int{c.Bridge.Outside, c.Bridge.Local} {
			if e = a.permit(p); e != nil {
				return nil, e
			}
		}
		if c.Bridge.IP != "127.0.0.1" && !a.ask("入口将对指定的局域网设备或同一子网开放。确认所转发的服务适合共享？") {
			return nil, nil
		}
		link, err := bridge.Start(c.Bridge)
		if err != nil {
			return nil, err
		}
		if e = a.save(c); e != nil {
			link.Close()
			return nil, e
		}
		a.link = link
		a.log("局域网转发已启动")
	case "import":
		b := []byte(r.Text)
		if e = a.verify(b); e != nil {
			return nil, e
		}
		a.source = b
		a.log("已导入配置草稿，尚未保存")
		return profile.Parse(b)
	case "restore", "frp", "saveFrp", "export":
		if op == "frp" && a.frp.running() {
			a.frp.stop()
			a.frp = nil
			os.Remove(filepath.Join(a.base, "active.toml"))
			a.log("穿透已停止")
			break
		}
		var data []byte
		if op == "restore" {
			data, e = os.ReadFile(filepath.Join(a.base, "frpc.toml.bak"))
		} else {
			data, e = profile.Render(r.F, a.source)
		}
		if e != nil {
			return nil, e
		}
		if op == "export" {
			if e = a.verify(data); e != nil {
				return nil, e
			}
			dst := a.exportName()
			if dst == "" {
				return nil, nil
			}
			if !strings.EqualFold(filepath.Ext(dst), ".toml") || len(filepath.VolumeName(dst)) != 2 || strings.Contains(dst[2:], ":") || within(a.base, dst) || within(c.Share, dst) {
				return nil, errors.New("请导出到共享和配置目录之外的本机 .toml 文件")
			}
			return nil, a.event("已导出 TOML", writeSafe(dst, data))
		}
		if e = a.commit(data); e != nil {
			return nil, e
		}
		a.log("FRP 配置已通过校验并保存")
		if op == "frp" || a.frp.running() {
			a.frp.stop()
			a.frp = nil
			if e = a.startFRP(); e != nil {
				return nil, e
			}
		}
		return profile.Parse(data)
	case "auto":
		if r.On {
			if len(a.saved) == 0 {
				return nil, errors.New("请先保存 FRP 设置")
			}
			if legacyFRP() {
				return nil, errors.New("请先确认旧客户端及其自启设置已关闭")
			}
			if !a.ask("下次登录 Windows 时启动此路径的栖港并运行已保存的 FRP 配置？\n" + a.exe) {
				return nil, nil
			}
		}
		_, e = a.startup(&r.On)
		return nil, a.event("已更新登录启动设置", e)
	case "guide":
		path, err := a.component("docs/frps-guide.html")
		if err != nil {
			return nil, err
		}
		return nil, open(path)
	case "share":
		if a.share.running() {
			if a.ask("停止共享会中断当前传输，确定停止？") {
				a.share.stop()
				a.share = nil
				a.log("文件共享已停止")
			}
			break
		}
		dir, err := safeFolder(r.C.Share, a.base)
		if err != nil {
			return nil, err
		}
		p := r.C.SharePort
		if p < 1 || p > 65535 || p == 7866 || p == 7867 || p == c.API || p == c.Web || p == c.Bridge.Local || p == c.Bridge.Outside || listening(p) {
			return nil, errors.New("端口无效或已占用")
		}
		if f, err := profile.Parse(a.saved); err == nil && f.Local == p {
			return nil, errors.New("该端口已用于 FRP")
		}
		if !a.ask("同一私有子网的设备无需密码即可下载以下文件夹内的文件。确认启动？\n" + dir) {
			break
		}
		c.Share, c.SharePort = dir, p
		if e = a.save(c); e != nil {
			return nil, e
		}
		a.share, e = a.spawn(a.exe, "share", "-no-open", "-read-only", "-port", strconv.Itoa(p), "-dir", dir)
		return nil, a.event("正在启动只读共享", e)
	case "guest":
		if !a.share.running() {
			return nil, errors.New("请先启动共享")
		}
		v := "0"
		if r.On {
			if !a.ask("允许同一子网的访客上传文件？") {
				break
			}
			v = "1"
		}
		_, e = query(c.SharePort, "/toggle?on="+v)
		return nil, a.event("已更新访客权限", e)
	case "receive":
		if a.receive.running() {
			a.receive.stop()
			a.receive = nil
			a.log("接收已暂停")
			break
		}
		if strings.TrimSpace(r.Text) == "" {
			return nil, errors.New("请填写访客网址")
		}
		if !a.ask("从指定的局域网地址接收文件到 文档\\Harbor\\Received？仅接收可信文件。") {
			break
		}
		a.receive, e = a.spawn(a.exe, "receive", r.Text)
		return nil, a.event("已启动接收助手", e)
	case "image":
		if a.image.running() {
			a.image.stop()
			a.image = nil
			a.log("生图工作台已停止")
			break
		}
		if listening(7866) || listening(7867) {
			return nil, errors.New("7866 或 7867 已占用，请退出原工作台")
		}
		args := []string{"--quiet"}
		if !r.On {
			args = append(args, "--local")
		}
		a.image, e = a.spawn(a.exe, args...)
		return nil, a.event("正在启动生图工作台", e)
	case "panel", "gallery", "transfer", "web":
		p := c.Web
		if op == "transfer" && a.share.running() {
			p = c.SharePort
		} else if op == "panel" && a.image.running() {
			p = 7866
		} else if op == "gallery" && a.image.running() {
			p = 7867
		} else if op != "web" {
			return nil, errors.New("请先启动对应服务")
		}
		if !listening(p) {
			return nil, errors.New("服务尚未就绪")
		}
		return nil, open(origin(p) + "/")
	case "api":
		c.API, c.Web, c.Project = r.C.API, r.C.Web, r.C.Project
		if e = a.apiConfig(c); e != nil {
			return nil, e
		}
		return nil, a.event("本机 API 设置已保存", a.save(c))
	case "launch":
		return nil, a.launchAPI()
	case "prefs":
		c.Tray, c.Motion = r.C.Tray, r.C.Motion
		return nil, a.event("偏好设置已更新", a.save(c))
	case "clear":
		a.logs = nil
	case "data":
		return nil, open(a.base)
	case "licenses":
		list, err := components.ReadDir("licenses")
		if err != nil {
			return nil, err
		}
		for _, f := range list {
			if _, err = a.component("licenses/" + f.Name()); err != nil {
				return nil, err
			}
		}
		return nil, open(filepath.Join(a.base, "licenses"))
	case "hide":
		if !a.hasTray {
			return nil, errors.New("系统托盘不可用")
		}
		show.Call(a.hwnd, 0)
	case "quit":
		a.quitting = true
		post.Call(a.hwnd, 0x10, 0, 0)
	default:
		return nil, errors.New("未知操作")
	}
	return nil, nil
}
