// Package paths decides where devberth keeps its settings, run records and logs.
package paths

import (
	"os"
	"path/filepath"
	"runtime"
)

// ConfigDir holds personal settings, the access token and user recipes.
//   - Windows: %AppData%\devberth
//   - macOS / Linux: $XDG_CONFIG_HOME/devberth or ~/.config/devberth
func ConfigDir() string {
	if v := os.Getenv("DEVBERTH_CONFIG_DIR"); v != "" {
		return v
	}
	if runtime.GOOS == "windows" {
		if d, err := os.UserConfigDir(); err == nil {
			return filepath.Join(d, "devberth")
		}
	}
	if v := os.Getenv("XDG_CONFIG_HOME"); v != "" {
		return filepath.Join(v, "devberth")
	}
	return filepath.Join(home(), ".config", "devberth")
}

// StateDir holds run records and logs.
//   - Windows: %LOCALAPPDATA%\devberth
//   - macOS / Linux: $XDG_STATE_HOME/devberth or ~/.local/state/devberth
func StateDir() string {
	if v := os.Getenv("DEVBERTH_STATE_DIR"); v != "" {
		return v
	}
	if runtime.GOOS == "windows" {
		if v := os.Getenv("LOCALAPPDATA"); v != "" {
			return filepath.Join(v, "devberth")
		}
	}
	if v := os.Getenv("XDG_STATE_HOME"); v != "" {
		return filepath.Join(v, "devberth")
	}
	return filepath.Join(home(), ".local", "state", "devberth")
}

// RunDir holds one record per running (or recently exited) server.
func RunDir() string { return filepath.Join(StateDir(), "run") }

// LogDir holds one log file per server.
func LogDir() string { return filepath.Join(StateDir(), "logs") }

func home() string {
	h, err := os.UserHomeDir()
	if err != nil {
		return "."
	}
	return h
}
