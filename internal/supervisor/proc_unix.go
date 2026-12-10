//go:build !windows

package supervisor

import (
	"errors"
	"os/exec"
	"syscall"
	"time"
)

// detach starts the helper in its own session so it outlives devberth and the terminal.
func detach(cmd *exec.Cmd, _ bool) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
}

func shellCmd(line string) *exec.Cmd {
	return exec.Command("/bin/sh", "-c", line)
}

// enterJob is a no-op: the session started by detach already groups the tree.
func enterJob(string) error { return nil }

// killTree sends SIGTERM to the helper's process group, then SIGKILL if it lingers.
func killTree(u *Unit) error {
	pgid := u.ShimPID
	if err := syscall.Kill(-pgid, syscall.SIGTERM); err != nil && !errors.Is(err, syscall.ESRCH) {
		return err
	}
	if groupGone(pgid, 5*time.Second) {
		return nil
	}
	_ = syscall.Kill(-pgid, syscall.SIGKILL)
	groupGone(pgid, 2*time.Second)
	return nil
}

func groupGone(pgid int, timeout time.Duration) bool {
	deadline := time.Now().Add(timeout)
	for {
		if err := syscall.Kill(-pgid, 0); errors.Is(err, syscall.ESRCH) {
			return true
		}
		if time.Now().After(deadline) {
			return false
		}
		time.Sleep(100 * time.Millisecond)
	}
}
