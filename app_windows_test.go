package main

import (
	"bytes"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"harbor/internal/profile"
)

func fresh(t *testing.T) *app {
	t.Helper()
	a, e := newApp(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(a.close)
	return a
}
func TestDefaults(t *testing.T) {
	a := fresh(t)
	if len(a.saved) > 0 || a.cfg.Project != "" || a.cfg.Bridge.IP != "127.0.0.1" {
		t.Fatal("unexpected inherited settings")
	}
	c := a.cfg
	c.Web = c.API
	if a.apiConfig(c) == nil {
		t.Fatal("duplicate ports")
	}
	for _, p := range []int{0, 65536, 7866, 7867, 38651, 38650, 8787} {
		if a.permit(p) == nil {
			t.Fatal("allowed reserved port", p)
		}
	}
	c = a.cfg
	c.API = 51234
	c.Web = 51235
	if _, e := a.action("api", request{C: c}); e != nil {
		t.Fatal(e)
	}
	next, e := newApp(a.base)
	if e != nil {
		t.Fatal(e)
	}
	defer next.close()
	if next.cfg.API != 51234 || next.cfg.Web != 51235 {
		t.Fatal("custom ports were not saved")
	}
	for _, p := range []string{a.base, filepath.Join(a.base, "bin"), documents(), os.Getenv("USERPROFILE"), "C:\\", "relative"} {
		if _, e := safeFolder(p, a.base); e == nil {
			t.Fatal("protected folder accepted", p)
		}
	}
}
func TestUIEmbedded(t *testing.T) {
	html := page("test-capability")
	for _, s := range []string{"__FONT__", "__CSS__", "__CAPABILITY__", "__SCRIPT__"} {
		if bytes.Contains([]byte(html), []byte(s)) {
			t.Fatal("unexpanded", s)
		}
	}
	if len(html) > 2<<20 || !bytes.Contains([]byte(html), []byte("test-capability")) {
		t.Fatal("invalid webview document")
	}
}

func needsFRP(t *testing.T) {
	if _, e := components.Open("assets/components/frpc.exe.gz"); e != nil {
		t.Skip("run scripts/build.ps1 to include frpc")
	}
}

func TestSaveImportAndRestore(t *testing.T) {
	needsFRP(t)
	a := fresh(t)
	f := profile.Form{Server: "127.0.0.1", Port: 7000, Token: "fixture-only", Host: "127.0.0.1", Name: "web", Local: 18080, Domains: "one.example.test"}
	if _, e := a.action("saveFrp", request{F: f}); e != nil {
		t.Fatal(e)
	}
	before := a.saved
	f.Local = 18081
	f.Domains = "two.example.test"
	b, e := profile.Render(f, nil)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = a.action("import", request{Text: string(b)}); e != nil || !bytes.Equal(a.saved, before) {
		t.Fatal(e)
	}
	if _, e = a.action("import", request{Text: "invalid"}); e == nil || !bytes.Equal(a.source, b) {
		t.Fatal("draft mutated")
	}
	if _, e = a.action("saveFrp", request{F: f}); e != nil {
		t.Fatal(e)
	}
	if _, e = a.action("restore", request{}); e != nil {
		t.Fatal(e)
	}
	bak, e := os.ReadFile(filepath.Join(a.base, "frpc.toml.bak"))
	if e != nil || !bytes.Equal(a.saved, before) || !bytes.Equal(bak, b) {
		t.Fatal("restore mismatch", e)
	}
	if e = os.WriteFile(filepath.Join(a.base, "frpc.toml"), b, 0600); e != nil {
		t.Fatal(e)
	}
	if e = a.commit(before); e == nil {
		t.Fatal("overwrote concurrent edit")
	}
}

func freePort(t *testing.T) int {
	l, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port
}

// An isolated client and server use random loopback ports. No user config or startup changes.
func TestFRPLoopback(t *testing.T) {
	server := os.Getenv("HARBOR_TEST_FRPS")
	if server == "" {
		t.Skip("set HARBOR_TEST_FRPS to a trusted frps.exe")
	}
	needsFRP(t)
	a := fresh(t)
	controlPort, front := freePort(t), freePort(t)
	config := fmt.Sprintf("bindAddr='127.0.0.1'\nproxyBindAddr='127.0.0.1'\nbindPort=%d\nvhostHTTPPort=%d\nauth.method='token'\nauth.token='local-test-only'\ntransport.tls.force=true\n", controlPort, front)
	if e := os.WriteFile(filepath.Join(a.base, "frps.toml"), []byte(config), 0600); e != nil {
		t.Fatal(e)
	}
	srv, e := a.spawn(server, "-c", "frps.toml")
	if e != nil {
		t.Fatal(e)
	}
	defer srv.stop()
	wait := func(check func() bool) {
		t.Helper()
		for range 90 {
			if check() {
				return
			}
			time.Sleep(60 * time.Millisecond)
		}
		t.Fatal("timeout")
	}
	wait(func() bool { return listening(controlPort) })
	exe, e := a.frpc()
	if e != nil {
		t.Fatal(e)
	}
	for _, name := range []string{"first", "second"} {
		func() {
			svc := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, name) }))
			defer svc.Close()
			p := svc.Listener.Addr().(*net.TCPAddr).Port
			f := profile.Form{Server: "127.0.0.1", Port: controlPort, Token: "local-test-only", Host: "127.0.0.1", Name: name, Local: p, Domains: name + ".example.test"}
			if _, err := a.action("saveFrp", request{F: f}); err != nil {
				t.Fatal(err)
			}
			client, e := a.spawn(exe, "-c", "frpc.toml")
			if e != nil {
				t.Fatal(e)
			}
			defer client.stop()
			wait(func() bool {
				r, _ := http.NewRequest("GET", origin(front), nil)
				r.Host = f.Domains
				resp, err := control.Do(r)
				if err != nil {
					return false
				}
				defer resp.Body.Close()
				b, _ := io.ReadAll(resp.Body)
				return resp.StatusCode == 200 && string(b) == name
			})
			t.Logf("PASS %s -> 127.0.0.1:%d", f.Domains, p)
		}()
	}
}
