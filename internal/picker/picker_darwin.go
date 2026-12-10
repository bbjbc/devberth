//go:build darwin

package picker

import (
	"context"
	"os/exec"
	"strings"
)

func pick(ctx context.Context, title string) (string, error) {
	q := strings.ReplaceAll(title, `"`, `\"`)
	out, err := exec.CommandContext(ctx, "osascript", "-e",
		`POSIX path of (choose folder with prompt "`+q+`")`).Output()
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok && ee.ExitCode() == 1 {
			return "", ErrCancelled // user pressed Cancel
		}
		return "", err
	}
	return strings.TrimSuffix(strings.TrimSpace(string(out)), "/"), nil
}

func available() bool { return true }
