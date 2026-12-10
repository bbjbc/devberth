package supervisor

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

const maxLogSize = 5 << 20

// RunHelper is the body of "devberth _run <spec>": it runs the install step (if needed)
// and the server command, writes output to the log, and records status changes.
// It returns the process exit code.
func RunHelper(specFile string) int {
	var s Spec
	if err := readJSON(specFile, &s); err != nil {
		fmt.Fprintln(os.Stderr, "devberth helper:", err)
		return 2
	}
	// Catch (rather than ignore) stop signals: caught handlers are not inherited by the
	// child, so the server still gets the default behaviour, and we live to record its exit.
	signal.Notify(make(chan os.Signal, 1), os.Interrupt, syscall.SIGTERM)

	// Each launch starts a fresh log; the previous run is kept next to it as "<log>.1".
	_ = os.Remove(s.Log + ".1")
	_ = os.Rename(s.Log, s.Log+".1")
	logw, err := openRotLog(s.Log, maxLogSize)
	if err != nil {
		fmt.Fprintln(os.Stderr, "devberth helper:", err)
		return 2
	}
	defer logw.Close()

	st := State{Status: StatusStarting, Started: time.Now()}
	save := func() { _ = writeJSON(statePath(s.ID), st) }
	fail := func(code int, msg string) int {
		st.Status, st.Error, st.Ended = StatusFailed, msg, time.Now()
		st.ExitCode = &code
		fmt.Fprintf(logw, "[devberth] %s\n", msg)
		save()
		return 1
	}
	save()

	if err := enterJob(s.ID); err != nil {
		fmt.Fprintf(logw, "[devberth] warning: could not group processes: %v\n", err)
	}

	env := mergeEnv(withoutAgentEnv(os.Environ()), s.Env)
	fmt.Fprintf(logw, "\n[devberth] %s  %s:%d  (%s)\n", time.Now().Format(time.RFC3339), s.App, s.Port, s.Worktree)
	fmt.Fprintf(logw, "[devberth] dir  %s\n", s.Dir)

	if s.Install != "" && s.InstallIfMissing != "" && missing(s.Dir, s.StopAt, s.InstallIfMissing) {
		st.Status = StatusInstalling
		save()
		fmt.Fprintf(logw, "[devberth] %s is missing, running: %s\n", s.InstallIfMissing, s.Install)
		ic := shellCmd(s.Install)
		ic.Dir, ic.Env, ic.Stdout, ic.Stderr = s.Dir, env, logw, logw
		if err := ic.Run(); err != nil {
			return fail(exitCode(err), "install failed: "+err.Error())
		}
	}

	fmt.Fprintf(logw, "[devberth] run  %s\n", s.Cmd)
	cmd := shellCmd(s.Cmd)
	cmd.Dir, cmd.Env, cmd.Stdout, cmd.Stderr = s.Dir, env, logw, logw
	if err := cmd.Start(); err != nil {
		return fail(127, "could not start: "+err.Error())
	}
	st.Status, st.ChildPID = StatusRunning, cmd.Process.Pid
	save()

	err = cmd.Wait()
	code := exitCode(err)
	st.ExitCode, st.Ended = &code, time.Now()
	if code == 0 {
		st.Status = StatusExited
	} else {
		st.Status, st.Error = StatusFailed, fmt.Sprintf("exited with code %d", code)
	}
	fmt.Fprintf(logw, "[devberth] exited with code %d\n", code)
	save()
	return 0
}

func exitCode(err error) int {
	if err == nil {
		return 0
	}
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		return ee.ExitCode()
	}
	return 1
}

// missing reports whether name exists neither in dir nor in any parent up to stopAt
// (so a hoisted monorepo node_modules counts).
func missing(dir, stopAt, name string) bool {
	p := dir
	for {
		if _, err := os.Stat(filepath.Join(p, name)); err == nil {
			return false
		}
		if stopAt == "" || strings.EqualFold(filepath.Clean(p), filepath.Clean(stopAt)) {
			return true
		}
		parent := filepath.Dir(p)
		if parent == p {
			return true
		}
		p = parent
	}
}

// agentEnv marks variables an AI coding agent sets for its own session. Dev servers outlive
// that session and are meant for people, so they must not inherit them: some tools change
// behaviour when they see them (Next.js stops to address the agent), and some are session tokens.
var agentEnv = []string{"AI_AGENT", "CLAUDECODE", "CLAUDE_CODE_", "CLAUDE_AGENT_SDK_", "CLAUDE_PID", "CLAUDE_EFFORT", "CODEX_", "CURSOR_AGENT", "GEMINI_CLI"}

func withoutAgentEnv(env []string) []string {
	out := env[:0:0]
	for _, kv := range env {
		k, _, _ := strings.Cut(kv, "=")
		drop := false
		for _, p := range agentEnv {
			if strings.HasPrefix(strings.ToUpper(k), p) {
				drop = true
				break
			}
		}
		if !drop {
			out = append(out, kv)
		}
	}
	return out
}

// mergeEnv overrides base with extra, matching keys case-insensitively on Windows.
func mergeEnv(base []string, extra map[string]string) []string {
	if len(extra) == 0 {
		return base
	}
	fold := filepath.Separator == '\\'
	same := func(a, b string) bool {
		if fold {
			return strings.EqualFold(a, b)
		}
		return a == b
	}
	out := make([]string, 0, len(base)+len(extra))
	for _, kv := range base {
		k, _, _ := strings.Cut(kv, "=")
		overridden := false
		for ek := range extra {
			if same(k, ek) {
				overridden = true
				break
			}
		}
		if !overridden {
			out = append(out, kv)
		}
	}
	for k, v := range extra {
		out = append(out, k+"="+v)
	}
	return out
}
