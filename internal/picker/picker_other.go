//go:build !windows && !darwin

package picker

import (
	"context"
	"os"
	"os/exec"
)

// pick uses zenity (GNOME and most desktops) or kdialog (KDE). Without a desktop session there is no dialog.
func pick(ctx context.Context, title string) (string, error) {
	if os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == "" {
		return "", ErrUnsupported
	}
	var cmd *exec.Cmd
	switch {
	case has("zenity"):
		cmd = exec.CommandContext(ctx, "zenity", "--file-selection", "--directory", "--title="+title)
	case has("kdialog"):
		cmd = exec.CommandContext(ctx, "kdialog", "--getexistingdirectory", os.Getenv("HOME"), "--title", title)
	default:
		return "", ErrUnsupported
	}
	out, err := cmd.Output()
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok && ee.ExitCode() == 1 {
			return "", ErrCancelled
		}
		return "", err
	}
	return string(out), nil
}

func has(name string) bool {
	_, err := exec.LookPath(name)
	return err == nil
}

// available reports whether a dialog can be shown here.
func available() bool {
	return (os.Getenv("DISPLAY") != "" || os.Getenv("WAYLAND_DISPLAY") != "") && (has("zenity") || has("kdialog"))
}
