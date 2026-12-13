// Package supervisor starts, tracks and stops dev servers without systemd or any other
// service manager, so it behaves the same on Linux, macOS and Windows.
//
// Each server runs under a small detached helper ("devberth _run <spec>") that owns the
// log file and the process tree:
//   - Linux / macOS: the helper starts a new session (setsid), so stopping the process
//     group stops the package manager wrapper and every child it spawned.
//   - Windows: the helper puts itself in a named Job Object with kill-on-close,
//     so terminating the job stops the whole tree.
//
// Every server leaves two files in the run folder, keyed "<app>--<port>":
//   - <id>.json        what to run, plus the helper's pid and start time (written by devberth)
//   - <id>.state.json  status, child pid and exit code (written by the helper)
//
// The pid + start time pair lets devberth recognise its servers after a restart
// without mistaking a reused pid for one of them.
package supervisor

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"

	"github.com/bbjbc/devberth/internal/paths"
	"github.com/bbjbc/devberth/internal/procinfo"
)

// Status values.
const (
	StatusStarting   = "starting"
	StatusInstalling = "installing"
	StatusRunning    = "running"
	StatusExited     = "exited"
	StatusFailed     = "failed"
	StatusDead       = "dead" // the helper vanished without writing an exit status
	// StatusNoPort: the process is alive but its port has stayed closed past PortGrace,
	// e.g. a reloader whose server child crashed on import. Set only by CheckPorts.
	StatusNoPort = "no-port"
)

// PortGrace is how long a freshly started server may run before its port is expected to be open.
// Until then a closed port shows as starting, so slow starters are not flagged.
var PortGrace = 30 * time.Second

// Spec is what to run. It is written once by devberth when the server starts.
type Spec struct {
	ID               string            `json:"id"`
	App              string            `json:"app"`
	Worktree         string            `json:"worktree"`
	Dir              string            `json:"dir"`
	Port             int               `json:"port"`
	Cmd              string            `json:"cmd"`
	Env              map[string]string `json:"env,omitempty"`
	Install          string            `json:"install,omitempty"`
	InstallIfMissing string            `json:"installIfMissing,omitempty"`
	StopAt           string            `json:"stopAt,omitempty"` // worktree root, for the install check
	Toggles          []string          `json:"toggles,omitempty"`
	LinkTo           string            `json:"linkTo,omitempty"`
	Log              string            `json:"log"`
	ShimPID          int               `json:"shimPid,omitempty"`
	ShimStart        int64             `json:"shimStart,omitempty"`
	Created          time.Time         `json:"created"`
}

// State is written by the helper as the server moves along.
type State struct {
	Status   string    `json:"status"`
	ChildPID int       `json:"childPid,omitempty"`
	ExitCode *int      `json:"exitCode,omitempty"`
	Error    string    `json:"error,omitempty"`
	Started  time.Time `json:"started,omitzero"`
	Ended    time.Time `json:"ended,omitzero"`
}

// Unit is a server as seen from outside: its spec, its last state and whether it is alive.
type Unit struct {
	Spec
	State  State  `json:"state"`
	Alive  bool   `json:"alive"`
	Status string `json:"status"`
}

// ID builds the unit id for an app and port.
func ID(app string, port int) string {
	return fmt.Sprintf("%s--%d", safeName(app), port)
}

func safeName(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '-', r == '_', r == '.':
			b.WriteRune(r)
		default:
			b.WriteRune('_')
		}
	}
	return b.String()
}

func specPath(id string) string  { return filepath.Join(paths.RunDir(), id+".json") }
func statePath(id string) string { return filepath.Join(paths.RunDir(), id+".state.json") }

// LogPath is where a unit's output goes.
func LogPath(id string) string { return filepath.Join(paths.LogDir(), id+".log") }

// Start launches a server in the background and returns as soon as the helper is running.
func Start(s Spec) (*Unit, error) {
	if s.App == "" || s.Port <= 0 || s.Cmd == "" || s.Dir == "" {
		return nil, errors.New("app, port, cmd and dir are required")
	}
	if st, err := os.Stat(s.Dir); err != nil || !st.IsDir() {
		return nil, fmt.Errorf("folder %s does not exist", s.Dir)
	}
	if err := os.MkdirAll(paths.RunDir(), 0o755); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(paths.LogDir(), 0o755); err != nil {
		return nil, err
	}
	s.ID = ID(s.App, s.Port)
	if u, err := Get(s.ID); err == nil && u.Alive {
		return nil, fmt.Errorf("%s is already running", s.ID)
	}
	_ = os.Remove(statePath(s.ID))
	s.Log = LogPath(s.ID)
	s.Created = time.Now()
	if err := writeJSON(specPath(s.ID), s); err != nil {
		return nil, err
	}

	exe, err := helperExe()
	if err != nil {
		return nil, err
	}
	pid, err := spawnHelper(exe, specPath(s.ID), s.Dir)
	if err != nil {
		_ = os.Remove(specPath(s.ID))
		return nil, fmt.Errorf("start helper: %w", err)
	}
	s.ShimPID = pid
	s.ShimStart, _ = procinfo.StartTime(pid)
	if err := writeJSON(specPath(s.ID), s); err != nil {
		return nil, err
	}
	// Give the helper a moment to record its first status so callers see something useful.
	deadline := time.Now().Add(1500 * time.Millisecond)
	for time.Now().Before(deadline) {
		if _, err := os.Stat(statePath(s.ID)); err == nil {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	return Get(s.ID)
}

// helperExe returns a copy of the devberth binary for helpers to run from.
// On Windows a running program cannot be overwritten, so helpers that run for days would
// otherwise block rebuilding or updating devberth. The copy is keyed by size and time, so a
// new devberth gets a new copy; older copies are removed once no helper uses them.
func helperExe() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	if runtime.GOOS != "windows" {
		return exe, nil // Unix can replace a running binary in place
	}
	st, err := os.Stat(exe)
	if err != nil {
		return "", err
	}
	dir := filepath.Join(paths.StateDir(), "bin")
	if filepath.Dir(exe) == dir {
		return exe, nil // already a copy (devberth running in the background starts helpers)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	name := fmt.Sprintf("devberth-helper-%x-%x.exe", st.Size(), st.ModTime().UnixNano())
	dst := filepath.Join(dir, name)
	if _, err := os.Stat(dst); err != nil {
		if err := copyFile(exe, dst); err != nil {
			return exe, nil // fall back to the original binary
		}
	}
	if old, _ := filepath.Glob(filepath.Join(dir, "devberth-helper-*.exe")); len(old) > 1 {
		for _, o := range old {
			if o != dst {
				_ = os.Remove(o) // fails while a helper still runs from it; fine
			}
		}
	}
	return dst, nil
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	tmp := dst + ".tmp"
	out, err := os.Create(tmp)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		os.Remove(tmp)
		return err
	}
	if err := out.Close(); err != nil {
		return err
	}
	return os.Rename(tmp, dst)
}

func spawnHelper(exe, spec, dir string) (int, error) {
	cmd := exec.Command(exe, "_run", spec)
	cmd.Dir = dir
	detach(cmd, true)
	if err := cmd.Start(); err != nil {
		// Some parents forbid leaving their job (Windows); try again without breaking away.
		cmd = exec.Command(exe, "_run", spec)
		cmd.Dir = dir
		detach(cmd, false)
		if err2 := cmd.Start(); err2 != nil {
			return 0, err
		}
	}
	pid := cmd.Process.Pid
	// Reap the helper when it exits. On Unix an unreaped child stays a zombie
	// for as long as this process lives (devberth serve runs for days), and a
	// zombie still looks like a running process.
	go func() { _ = cmd.Wait() }()
	return pid, nil
}

// Get reads one unit.
func Get(id string) (*Unit, error) {
	var s Spec
	if err := readJSON(specPath(id), &s); err != nil {
		return nil, err
	}
	u := &Unit{Spec: s}
	_ = readJSON(statePath(id), &u.State)
	u.Alive = procinfo.Alive(s.ShimPID, s.ShimStart)
	switch {
	case u.Alive && u.State.Status == "":
		u.Status = StatusStarting
	case u.Alive:
		u.Status = u.State.Status
	case u.State.Status == StatusExited || u.State.Status == StatusFailed:
		u.Status = u.State.Status
	case s.ShimPID == 0 && time.Since(s.Created) < 5*time.Second:
		u.Status = StatusStarting
	default:
		u.Status = StatusDead
	}
	return u, nil
}

// CheckPorts refines the status of running units with what is actually listening:
// a running unit whose port is closed shows as starting during PortGrace, then as no-port.
// listeners must be a complete port table (procinfo.Listeners); skip the call when it failed.
func CheckPorts(units []*Unit, listeners []procinfo.Listener) {
	open := make(map[int]bool, len(listeners))
	for _, l := range listeners {
		open[l.Port] = true
	}
	for _, u := range units {
		if !u.Alive || u.Status != StatusRunning || open[u.Port] {
			continue
		}
		since := u.State.Started
		if since.IsZero() {
			since = u.Created
		}
		if time.Since(since) < PortGrace {
			u.Status = StatusStarting
		} else {
			u.Status = StatusNoPort
		}
	}
}

// List returns every recorded unit, alive or not.
func List() ([]*Unit, error) {
	entries, err := os.ReadDir(paths.RunDir())
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []*Unit
	for _, e := range entries {
		n := e.Name()
		if e.IsDir() || !strings.HasSuffix(n, ".json") || strings.HasSuffix(n, ".state.json") {
			continue
		}
		if u, err := Get(strings.TrimSuffix(n, ".json")); err == nil {
			out = append(out, u)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].App != out[j].App {
			return out[i].App < out[j].App
		}
		return out[i].Port < out[j].Port
	})
	return out, nil
}

// Stop stops a unit (if alive) and forgets it. The log file is kept.
func Stop(id string) error {
	u, err := Get(id)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("no server %s", id)
		}
		return err
	}
	if u.Alive {
		if err := killTree(u); err != nil {
			return err
		}
	}
	_ = os.Remove(statePath(id))
	return os.Remove(specPath(id))
}

// waitGone polls until the helper is gone or the timeout passes.
func waitGone(u *Unit, timeout time.Duration) bool {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if !procinfo.Alive(u.ShimPID, u.ShimStart) {
			return true
		}
		time.Sleep(100 * time.Millisecond)
	}
	return !procinfo.Alive(u.ShimPID, u.ShimStart)
}

func writeJSON(path string, v any) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	tmp := fmt.Sprintf("%s.%d.tmp", path, os.Getpid())
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	// On Windows the rename can fail briefly while another process reads the file.
	for i := 0; ; i++ {
		err = os.Rename(tmp, path)
		if err == nil || i >= 20 {
			break
		}
		time.Sleep(25 * time.Millisecond)
	}
	if err != nil {
		_ = os.Remove(tmp)
	}
	return err
}

func readJSON(path string, v any) error {
	var (
		data []byte
		err  error
	)
	for i := 0; i < 5; i++ {
		data, err = os.ReadFile(path)
		if err == nil || errors.Is(err, os.ErrNotExist) {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if err != nil {
		return err
	}
	return json.Unmarshal(data, v)
}
