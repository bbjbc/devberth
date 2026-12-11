package engine

import (
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/bbjbc/devberth/internal/config"
)

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	// Some file systems keep coarse times; move the time on so every write is seen as a change.
	later := time.Now().Add(time.Duration(len(content)) * time.Second)
	_ = os.Chtimes(path, later, later)
}

func hasError(errs []string, part string) bool {
	for _, e := range errs {
		if strings.Contains(e, part) {
			return true
		}
	}
	return false
}

func TestSettingsChangesApplyWithoutRestart(t *testing.T) {
	cfgDir := t.TempDir()
	t.Setenv("DEVBERTH_CONFIG_DIR", cfgDir)
	root := filepath.Join(t.TempDir(), "repo")
	write(t, filepath.Join(root, ".git", "HEAD"), "ref: refs/heads/main\n")
	write(t, filepath.Join(root, "api", "main.py"), "from fastapi import FastAPI\napp = FastAPI()\n")
	rootJSON := `"` + filepath.ToSlash(root) + `"`
	settings := func(cmd string, port int) string {
		return `{"roots": [` + rootJSON + `], "port": ` + strconv.Itoa(port) + `, "apps": {"api": {"cmd": "` + cmd + ` --port {port}"}}}`
	}
	cfg := config.SettingsPath()
	write(t, cfg, settings("old", 5190))

	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	if a := e.Scan().Find("api"); a == nil || !strings.HasPrefix(a.Cmd, "old ") {
		t.Fatalf("first scan: %+v", a)
	}

	// An edited settings file is picked up by the next Scan, without Rescan or a restart.
	write(t, cfg, settings("newer", 5190))
	if a := e.Scan().Find("api"); a == nil || !strings.HasPrefix(a.Cmd, "newer ") {
		t.Fatalf("after edit: %+v", a)
	}

	// A file broken mid-edit keeps the last good settings and says so.
	write(t, cfg, `{"roots": [`+rootJSON+`], "apps": {`)
	res := e.Scan()
	if a := res.Find("api"); a == nil || !strings.HasPrefix(a.Cmd, "newer ") {
		t.Fatalf("broken file dropped the last good settings: %+v", a)
	}
	if !hasError(res.Errors, "still using the last settings") {
		t.Fatalf("errors: %v", res.Errors)
	}

	// The port belongs to the open listener: it stays, and the user is told to restart.
	write(t, cfg, settings("newer", 6123))
	res = e.Rescan()
	if e.Settings().Port != 5190 {
		t.Fatalf("port changed live to %d", e.Settings().Port)
	}
	if !hasError(res.Errors, "restart devberth") {
		t.Fatalf("errors: %v", res.Errors)
	}

	// A broken user recipe keeps the recipes that loaded before.
	write(t, filepath.Join(config.UserRecipesDir(), "bad.yaml"), "id: bad\n")
	res = e.Scan()
	if res.Find("api") == nil || !hasError(res.Errors, "still using the last recipes") {
		t.Fatalf("after a bad recipe: apps %d, errors %v", len(res.Apps), res.Errors)
	}
}

// serve --port overrides the file; that must not read as a pending change.
func TestFlagOverrideIsNotReportedAsAChange(t *testing.T) {
	t.Setenv("DEVBERTH_CONFIG_DIR", t.TempDir())
	write(t, config.SettingsPath(), `{"roots": []}`)
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	e.Settings().Port = 6200
	if res := e.Rescan(); hasError(res.Errors, "restart") {
		t.Fatalf("errors: %v", res.Errors)
	}
	if e.Settings().Port != 6200 {
		t.Fatalf("port %d", e.Settings().Port)
	}
}

func TestPublicHost(t *testing.T) {
	defer func(f func() string) { lanIPv4 = f }(lanIPv4)
	lan := "192.168.10.20"
	lanIPv4 = func() string { return lan }
	cases := []struct {
		name, host, public, lan, want string
	}{
		{"loopback", "127.0.0.1", "", lan, "localhost"},
		{"one address", "10.0.0.5", "", lan, "10.0.0.5"},
		{"all addresses uses the LAN address", "0.0.0.0", "", lan, lan},
		{"public_host wins", "0.0.0.0", "dev.example.internal", lan, "dev.example.internal"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			lan = tc.lan
			e := &Engine{settings: &config.Settings{Host: tc.host, PublicHost: tc.public}}
			if got := e.PublicHost(); got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}

	// Without a LAN address it falls back to the machine name.
	lan = ""
	e := &Engine{settings: &config.Settings{Host: "0.0.0.0"}}
	if h, _ := os.Hostname(); h != "" && e.PublicHost() != h {
		t.Fatalf("got %q, want hostname %q", e.PublicHost(), h)
	}
}

func TestLANIPv4IsUsable(t *testing.T) {
	ip := net.ParseIP(lanIPv4())
	if ip == nil {
		t.Skip("no network address on this machine")
	}
	if ip.To4() == nil || ip.IsLoopback() || ip.IsUnspecified() {
		t.Fatalf("unusable address %s", ip)
	}
}
