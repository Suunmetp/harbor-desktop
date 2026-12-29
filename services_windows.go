package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
	"harbor/internal/profile"
)

//go:embed assets/components docs/frps-guide.html licenses
var components embed.FS

const frpcHash = "d9a8cf8bc61bd5c8d57a2a4801316a18291f76d45dc5fd8aaf425bd91b57159d"

func writeSafe(dst string, b []byte) error {
	f, e := os.CreateTemp(filepath.Dir(dst), ".harbor-*.tmp")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	_, e = f.Write(b)
	ce := f.Close()
	if e != nil {
		return e
	}
	if ce != nil {
		return ce
	}
	return os.Rename(f.Name(), dst)
}

func (a *app) component(name string) (string, error) {
	b, e := components.ReadFile(name)
	if e != nil {
		return "", e
	}
	dst := filepath.Join(a.base, filepath.FromSlash(name))
	if e = os.MkdirAll(filepath.Dir(dst), 0700); e != nil {
		return "", e
	}
	return dst, writeSafe(dst, b)
}

func (a *app) frpc() (string, error) {
	dst := filepath.Join(a.base, "frpc-"+frpcHash[:10]+".exe")
	verified := func(b []byte) bool { return fmt.Sprintf("%x", sha256.Sum256(b)) == frpcHash }
	if b, e := os.ReadFile(dst); e == nil && verified(b) {
		return dst, nil
	}
	f, e := components.Open("assets/components/frpc.exe.gz")
	if e != nil {
		return "", errors.New("未打包 frpc，请使用 scripts/build.ps1 构建")
	}
	defer f.Close()
	r, e := gzip.NewReader(f)
	if e != nil {
		return "", e
	}
	defer r.Close()
	b, e := io.ReadAll(io.LimitReader(r, 20<<20))
	if e != nil || !verified(b) {
		return "", errors.New("内置 frpc 校验失败")
	}
	return dst, writeSafe(dst, b)
}

func (a *app) verify(b []byte) error {
	f, e := profile.Parse(b)
	if e != nil {
		return e
	}
	if e = a.permit(f.Local); e != nil {
		return e
	}
	exe, e := a.frpc()
	if e != nil {
		return e
	}
	tmp, e := os.CreateTemp(a.base, "check-*.toml")
	if e != nil {
		return e
	}
	defer os.Remove(tmp.Name())
	_, e = tmp.Write(b)
	ce := tmp.Close()
	if e != nil {
		return e
	}
	if ce != nil {
		return ce
	}
	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, exe, "verify", "-c", tmp.Name())
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	if cmd.Run() != nil {
		return errors.New("frpc 校验失败，请核对配置")
	}
	return nil
}

func (a *app) commit(b []byte) error {
	if e := a.verify(b); e != nil {
		return e
	}
	dst := filepath.Join(a.base, "frpc.toml")
	current, e := os.ReadFile(dst)
	if e != nil && !os.IsNotExist(e) {
		return e
	}
	if !bytes.Equal(a.saved, current) {
		return errors.New("磁盘配置已更改，请重启后再试")
	}
	if !bytes.Equal(current, b) {
		if len(current) > 0 {
			if e = writeSafe(dst+".bak", current); e != nil {
				return e
			}
		}
		if e = writeSafe(dst, b); e != nil {
			return e
		}
	}
	a.saved = b
	a.source = b
	return nil
}

// A Windows job owns only the child processes started by this desktop instance.
func newJob() (windows.Handle, error) {
	job, e := windows.CreateJobObject(nil, nil)
	if e != nil {
		return 0, e
	}
	var cfg windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION
	cfg.BasicLimitInformation.LimitFlags = windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE
	_, e = windows.SetInformationJobObject(job, windows.JobObjectExtendedLimitInformation, uintptr(unsafe.Pointer(&cfg)), uint32(unsafe.Sizeof(cfg)))
	if e != nil {
		windows.CloseHandle(job)
		return 0, e
	}
	return job, nil
}

type child struct {
	p          *os.Process
	done       chan struct{}
	registered atomic.Bool
	failed     bool // Read only after done is closed.
}

func (c *child) Write(b []byte) (int, error) {
	if bytes.Contains(b, []byte("start proxy success")) {
		c.registered.Store(true)
	}
	if bytes.Contains(b, []byte("reconnecting")) {
		c.registered.Store(false)
	}
	return len(b), nil
}
func (c *child) running() bool {
	if c == nil {
		return false
	}
	select {
	case <-c.done:
		return false
	default:
		return true
	}
}
func (c *child) stop() {
	if c.running() {
		c.p.Kill()
		<-c.done
	}
}
func (a *app) spawn(exe string, args ...string) (*child, error) {
	c := &child{done: make(chan struct{})}
	cmd := exec.Command(exe, args...)
	cmd.Dir = a.base
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	cmd.Stdout = c
	cmd.Stderr = c
	if e := cmd.Start(); e != nil {
		return nil, e
	}
	c.p = cmd.Process
	h, e := windows.OpenProcess(windows.PROCESS_SET_QUOTA|windows.PROCESS_TERMINATE, false, uint32(c.p.Pid))
	if e == nil {
		e = windows.AssignProcessToJobObject(a.job, h)
		windows.CloseHandle(h)
	}
	if e != nil {
		c.p.Kill()
		cmd.Wait()
		return nil, e
	}
	go func() { c.failed = cmd.Wait() != nil; close(c.done) }()
	return c, nil
}

func address(port int) string { return "127.0.0.1:" + strconv.Itoa(port) }
func origin(port int) string  { return "http://" + address(port) }
func listening(port int) bool {
	c, e := net.DialTimeout("tcp4", address(port), 120*time.Millisecond)
	if e != nil {
		return false
	}
	c.Close()
	return true
}

var control = &http.Client{Timeout: 700 * time.Millisecond, Transport: &http.Transport{}, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

type info struct {
	URLs          []string
	Model, LAN    string
	Ready, Upload bool
	Active        int
}

func query(port int, path string) (info, error) {
	var result info
	verb := "GET"
	if path != "/info" {
		verb = "POST"
	}
	url := origin(port)
	req, e := http.NewRequest(verb, url+path, nil)
	if e != nil {
		return result, e
	}
	req.Header.Set("Origin", url)
	if port == 7866 {
		req.Header.Set("X-Panel", "1")
	} else {
		req.Header.Set("X-Ferry", "1")
	}
	resp, e := control.Do(req)
	if e != nil {
		return result, e
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return result, errors.New("服务未就绪")
	}
	if strings.HasPrefix(path, "/toggle") {
		return result, nil
	}
	e = json.NewDecoder(io.LimitReader(resp.Body, 32768)).Decode(&result)
	return result, e
}

func (a *app) permit(port int) error {
	if port < 1 || port > 65535 {
		return errors.New("端口须在 1–65535 之间")
	}
	for _, p := range []int{7866, 7867, 38650, 38651, a.cfg.API, a.cfg.Web, a.cfg.SharePort} {
		if port == p {
			return fmt.Errorf("%d 已预留给文件、生图或本机 API 服务", port)
		}
	}
	return nil
}

func within(parent, child string) bool {
	rel, e := filepath.Rel(parent, child)
	return e == nil && filepath.IsLocal(rel)
}

func safeFolder(dir, base string) (string, error) {
	dir = filepath.Clean(dir)
	if !filepath.IsAbs(dir) || len(filepath.VolumeName(dir)) != 2 || len(dir) <= 3 || strings.ContainsAny(dir[2:], ":\"") {
		return "", errors.New("请选择本机磁盘中的专用子目录")
	}
	home, _ := os.UserHomeDir()
	for _, p := range []string{home, documents(), base, filepath.Dir(os.Args[0]), os.Getenv("APPDATA"), os.Getenv("LOCALAPPDATA"), os.Getenv("WINDIR")} {
		if p != "" && within(dir, p) {
			return "", errors.New("不得共享用户根目录、文档根目录或程序目录")
		}
	}
	for _, p := range []string{base, os.Getenv("LOCALAPPDATA"), os.Getenv("APPDATA"), os.Getenv("WINDIR"), os.Getenv("ProgramFiles")} {
		if p != "" && within(p, dir) {
			return "", errors.New("请勿共享设置或系统目录")
		}
	}
	for p := dir; len(p) > 3; p = filepath.Dir(p) {
		w, err := windows.UTF16PtrFromString(p)
		if err != nil {
			return "", err
		}
		attr, err := windows.GetFileAttributes(w)
		if err == nil && attr&windows.FILE_ATTRIBUTE_REPARSE_POINT != 0 {
			return "", errors.New("请勿共享链接目录")
		}
		if err != nil && !os.IsNotExist(err) {
			return "", err
		}
	}
	return dir, nil
}
