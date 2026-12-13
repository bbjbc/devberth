package supervisor

import (
	"os"
	"os/exec"
	"path/filepath"

	"github.com/bbjbc/devberth/internal/paths"
)

// StartDetached runs devberth itself with args in the background, the same way helpers run:
// in its own session (Unix) or without a console and outside the terminal's job (Windows), so
// closing the terminal or the SSH session does not stop it. Its output goes to logPath; each
// launch starts a fresh file and keeps the previous one as "<logPath>.1".
//
// The caller may Wait on the returned command to notice an early exit.
func StartDetached(args []string, logPath string) (*exec.Cmd, error) {
	exe, err := helperExe()
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Dir(logPath), 0o755); err != nil {
		return nil, err
	}
	_ = os.Remove(logPath + ".1")
	_ = os.Rename(logPath, logPath+".1")
	out, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return nil, err
	}
	defer out.Close() // the child has its own handle

	build := func(breakaway bool) *exec.Cmd {
		c := exec.Command(exe, args...)
		// Not the caller's folder: on Windows a process keeps its working folder from being deleted.
		c.Dir = paths.StateDir()
		c.Stdout, c.Stderr = out, out
		detach(c, breakaway)
		return c
	}
	c := build(true)
	if err := c.Start(); err != nil {
		// Some parents forbid leaving their job (Windows); try again without breaking away.
		c = build(false)
		if err2 := c.Start(); err2 != nil {
			return nil, err
		}
	}
	return c, nil
}
