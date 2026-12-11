package supervisor

import (
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/bbjbc/devberth/internal/procinfo"
)

// TestMain lets the test binary play every part, so the tests start real
// processes on any OS without node or python:
//
//	_run <spec>              the detached helper (what "devberth _run" does)
//	_fakeserver <port> <out> a dev server: listens, spawns a child, records itself
//	_fakechild               the child of the fake server: just waits
//	_exit <code>             prints a line and exits with code
//	_touch <file>            creates a file (used as an install step)
func TestMain(m *testing.M) {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "_run":
			os.Exit(RunHelper(os.Args[2]))
		case "_fakeserver":
			os.Exit(fakeServer(os.Args[2], os.Args[3]))
		case "_fakechild":
			time.Sleep(time.Hour)
			return
		case "_exit":
			code, _ := strconv.Atoi(os.Args[2])
			fmt.Println("fake exiting with", code)
			os.Exit(code)
		case "_touch":
			_ = os.WriteFile(os.Args[2], []byte("ok"), 0o644)
			fmt.Println("installed", os.Args[2])
			return
		}
	}

	state, err := os.MkdirTemp("", "devberth-test-")
	if err != nil {
		panic(err)
	}
	os.Setenv("DEVBERTH_STATE_DIR", state)
	// An AI agent's session variables must never reach a dev server.
	os.Setenv("CLAUDECODE", "1")
	os.Setenv("AI_AGENT", "test")
	code := m.Run()
	_ = os.RemoveAll(state)
	os.Exit(code)
}

type fakeInfo struct {
	PID        int    `json:"pid"`
	ChildPID   int    `json:"childPid"`
	ChildStart int64  `json:"childStart"`
	ClaudeCode string `json:"claudeCode"`
	AIAgent    string `json:"aiAgent"`
	Extra      string `json:"extra"`
}

func fakeServer(port, out string) int {
	ln, err := net.Listen("tcp", "127.0.0.1:"+port)
	if err != nil {
		fmt.Println("listen:", err)
		return 1
	}
	exe, _ := os.Executable()
	child := exec.Command(exe, "_fakechild")
	if err := child.Start(); err != nil {
		fmt.Println("child:", err)
		return 1
	}
	start, _ := procinfo.StartTime(child.Process.Pid)
	info := fakeInfo{
		PID:        os.Getpid(),
		ChildPID:   child.Process.Pid,
		ChildStart: start,
		ClaudeCode: os.Getenv("CLAUDECODE"),
		AIAgent:    os.Getenv("AI_AGENT"),
		Extra:      os.Getenv("DEVBERTH_TEST_EXTRA"),
	}
	data, _ := json.Marshal(info)
	_ = os.WriteFile(out+".tmp", data, 0o644)
	_ = os.Rename(out+".tmp", out)
	fmt.Println("fake listening on", port)
	_ = http.Serve(ln, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, "ok")
	}))
	return 0
}

// cmdLine builds a shell command that runs the test binary in one of its roles.
func cmdLine(t *testing.T, args ...string) string {
	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	parts := []string{`"` + exe + `"`}
	for _, a := range args {
		parts = append(parts, `"`+a+`"`)
	}
	return strings.Join(parts, " ")
}

func freePort(t *testing.T) int {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	return ln.Addr().(*net.TCPAddr).Port
}

func waitFor(t *testing.T, what string, timeout time.Duration, ok func() bool) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if ok() {
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Fatalf("timed out after %s waiting for %s", timeout, what)
}

func portOpen(port int) bool {
	c, err := net.DialTimeout("tcp", "127.0.0.1:"+strconv.Itoa(port), 300*time.Millisecond)
	if err != nil {
		return false
	}
	c.Close()
	return true
}

func status(id string) string {
	u, err := Get(id)
	if err != nil {
		return "missing"
	}
	return u.Status
}

func readLog(t *testing.T, id string) string {
	t.Helper()
	b, _ := os.ReadFile(LogPath(id))
	return string(b)
}

// startFake starts the fake server and waits until it serves.
func startFake(t *testing.T, app string, extraEnv map[string]string) (*Unit, fakeInfo) {
	t.Helper()
	port := freePort(t)
	out := filepath.Join(t.TempDir(), "info.json")
	u, err := Start(Spec{
		App:      app,
		Worktree: "main",
		Dir:      t.TempDir(),
		Port:     port,
		Cmd:      cmdLine(t, "_fakeserver", strconv.Itoa(port), out),
		Env:      extraEnv,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = Stop(u.ID) })

	waitFor(t, "the fake server to listen", 20*time.Second, func() bool {
		_, err := os.Stat(out)
		return err == nil && portOpen(port)
	})
	waitFor(t, "status running", 5*time.Second, func() bool { return status(u.ID) == StatusRunning })

	var info fakeInfo
	data, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &info); err != nil {
		t.Fatal(err)
	}
	return u, info
}

func TestStartAndStopWholeTree(t *testing.T) {
	u, info := startFake(t, "fake", map[string]string{"DEVBERTH_TEST_EXTRA": "hello"})

	got, err := Get(u.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !got.Alive || got.State.ChildPID == 0 {
		t.Fatalf("unit not alive or no child pid: %+v", got)
	}
	if info.Extra != "hello" {
		t.Fatalf("spec env not passed to the server: %+v", info)
	}
	if info.ClaudeCode != "" || info.AIAgent != "" {
		t.Fatalf("agent session variables leaked into the server: %+v", info)
	}
	if !procinfo.Alive(info.ChildPID, info.ChildStart) {
		t.Fatal("the server's child process is not running")
	}

	units, err := List()
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, x := range units {
		found = found || (x.ID == u.ID && x.Alive)
	}
	if !found {
		t.Fatalf("List does not show %s as alive", u.ID)
	}
	if !strings.Contains(readLog(t, u.ID), "fake listening on") {
		t.Fatalf("server output missing from log:\n%s", readLog(t, u.ID))
	}

	if err := Stop(u.ID); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "the port to close", 10*time.Second, func() bool { return !portOpen(u.Port) })
	waitFor(t, "the server and its child to exit", 10*time.Second, func() bool {
		return !procinfo.Alive(info.PID, 0) && !procinfo.Alive(info.ChildPID, info.ChildStart)
	})
	if _, err := Get(u.ID); err == nil {
		t.Fatal("record still present after Stop")
	}
	if _, err := os.Stat(LogPath(u.ID)); err != nil {
		t.Fatal("log should be kept after Stop")
	}
}

func TestStartRefusesDuplicate(t *testing.T) {
	u, _ := startFake(t, "dup", nil)
	_, err := Start(Spec{App: u.App, Port: u.Port, Dir: u.Dir, Cmd: u.Cmd})
	if err == nil || !strings.Contains(err.Error(), "already running") {
		t.Fatalf("second start on the same app and port: err = %v", err)
	}
}

func TestExitCodeIsRecorded(t *testing.T) {
	port := freePort(t)
	u, err := Start(Spec{App: "quits", Port: port, Dir: t.TempDir(), Cmd: cmdLine(t, "_exit", "3")})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = Stop(u.ID) })

	waitFor(t, "status failed", 15*time.Second, func() bool { return status(u.ID) == StatusFailed })
	got, _ := Get(u.ID)
	if got.Alive {
		t.Fatal("a finished server is reported alive")
	}
	if got.State.ExitCode == nil || *got.State.ExitCode != 3 {
		t.Fatalf("exit code = %v, want 3", got.State.ExitCode)
	}
	if !strings.Contains(readLog(t, u.ID), "exited with code 3") {
		t.Fatalf("log does not record the exit:\n%s", readLog(t, u.ID))
	}
	// A finished server can be forgotten.
	if err := Stop(u.ID); err != nil {
		t.Fatal(err)
	}
}

func TestInstallRunsOnlyWhenMissing(t *testing.T) {
	dir := t.TempDir()
	spec := func(port int) Spec {
		return Spec{
			App:              "needs-install",
			Port:             port,
			Dir:              dir,
			StopAt:           dir,
			Cmd:              cmdLine(t, "_exit", "0"),
			InstallIfMissing: "deps",
			Install:          cmdLine(t, "_touch", "deps"),
		}
	}

	first, err := Start(spec(freePort(t)))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = Stop(first.ID) })
	waitFor(t, "first run to finish", 15*time.Second, func() bool { return status(first.ID) == StatusExited })
	if _, err := os.Stat(filepath.Join(dir, "deps")); err != nil {
		t.Fatal("install step did not run")
	}
	if !strings.Contains(readLog(t, first.ID), "deps is missing") {
		t.Fatalf("log does not mention the install:\n%s", readLog(t, first.ID))
	}

	second, err := Start(spec(freePort(t)))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = Stop(second.ID) })
	waitFor(t, "second run to finish", 15*time.Second, func() bool { return status(second.ID) == StatusExited })
	if strings.Contains(readLog(t, second.ID), "deps is missing") {
		t.Fatal("install ran again although its marker exists")
	}
}

func TestNewLaunchStartsFreshLog(t *testing.T) {
	port := freePort(t)
	run := func(code string) {
		u, err := Start(Spec{App: "relaunch", Port: port, Dir: t.TempDir(), Cmd: cmdLine(t, "_exit", code)})
		if err != nil {
			t.Fatal(err)
		}
		waitFor(t, "run to finish", 15*time.Second, func() bool {
			s := status(u.ID)
			return s == StatusExited || s == StatusFailed
		})
	}
	run("0")
	run("4")
	id := ID("relaunch", port)
	t.Cleanup(func() { _ = Stop(id) })

	cur := readLog(t, id)
	prev, _ := os.ReadFile(LogPath(id) + ".1")
	if !strings.Contains(cur, "code 4") || strings.Contains(cur, "code 0") {
		t.Fatalf("current log should only hold the latest run:\n%s", cur)
	}
	if !strings.Contains(string(prev), "code 0") {
		t.Fatalf("previous run's log not kept:\n%s", prev)
	}
}

func TestStartValidates(t *testing.T) {
	if _, err := Start(Spec{App: "x", Port: 1234, Cmd: "true"}); err == nil {
		t.Fatal("missing dir accepted")
	}
	if _, err := Start(Spec{App: "x", Port: 1234, Cmd: "true", Dir: filepath.Join(t.TempDir(), "nope")}); err == nil {
		t.Fatal("nonexistent dir accepted")
	}
}

func TestIDIsFileSafe(t *testing.T) {
	if got := ID("@scope/web app", 5173); got != "_scope_web_app--5173" {
		t.Fatalf("ID = %q", got)
	}
}

func TestCheckPorts(t *testing.T) {
	old := time.Now().Add(-time.Hour)
	unit := func(port int, alive bool, status string, started time.Time) *Unit {
		return &Unit{Spec: Spec{Port: port, Created: started}, Alive: alive, Status: status, State: State{Started: started}}
	}
	cases := []struct {
		name string
		u    *Unit
		want string
	}{
		{"port open", unit(8000, true, StatusRunning, old), StatusRunning},
		{"closed, just started", unit(8001, true, StatusRunning, time.Now()), StatusStarting},
		{"closed past the grace period", unit(8001, true, StatusRunning, old), StatusNoPort},
		{"no start time falls back to created", &Unit{Spec: Spec{Port: 8001, Created: old}, Alive: true, Status: StatusRunning}, StatusNoPort},
		{"installing is left alone", unit(8001, true, StatusInstalling, old), StatusInstalling},
		{"failed is left alone", unit(8001, false, StatusFailed, old), StatusFailed},
		{"dead is left alone", unit(8001, false, StatusDead, old), StatusDead},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			CheckPorts([]*Unit{tc.u}, []procinfo.Listener{{Port: 8000}})
			if tc.u.Status != tc.want {
				t.Fatalf("status %q, want %q", tc.u.Status, tc.want)
			}
		})
	}
}

// A process that stays alive but never listens (like uvicorn's reloader after its
// server child crashed) must not be reported as running.
func TestAliveButNotListeningIsNoPort(t *testing.T) {
	defer func(g time.Duration) { PortGrace = g }(PortGrace)
	PortGrace = 500 * time.Millisecond

	port := freePort(t)
	u, err := Start(Spec{App: "silent", Worktree: "main", Dir: t.TempDir(), Port: port, Cmd: cmdLine(t, "_fakechild")})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = Stop(u.ID) })
	waitFor(t, "helper status running", 10*time.Second, func() bool { return status(u.ID) == StatusRunning })

	checked := func() string {
		got, err := Get(u.ID)
		if err != nil {
			t.Fatal(err)
		}
		ls, err := procinfo.Listeners()
		if err != nil {
			t.Fatal(err)
		}
		CheckPorts([]*Unit{got}, ls)
		if !got.Alive {
			t.Fatal("process should still be alive")
		}
		return got.Status
	}
	waitFor(t, "status no-port", 10*time.Second, func() bool { return checked() == StatusNoPort })

	// Once something listens on the port, it reads as running again.
	ln, err := net.Listen("tcp", "127.0.0.1:"+strconv.Itoa(port))
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	waitFor(t, "status running", 10*time.Second, func() bool { return checked() == StatusRunning })
}
