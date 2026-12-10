// Package picker opens the operating system's own folder chooser on the machine running devberth.
// Browsers never reveal absolute paths, so the screen asks devberth to show the dialog instead.
// It only makes sense when the screen and devberth are on the same machine (loopback).
package picker

import (
	"context"
	"errors"
	"strings"
	"sync"
	"time"
)

// ErrCancelled means the user closed the dialog without choosing.
var ErrCancelled = errors.New("cancelled")

// ErrBusy means a dialog is already open.
var ErrBusy = errors.New("a folder dialog is already open")

// ErrUnsupported means no dialog tool is available on this system.
var ErrUnsupported = errors.New("no folder dialog available on this system")

var mu sync.Mutex

// PickFolder shows a folder chooser and returns the chosen absolute path.
func PickFolder(title string) (string, error) {
	if !mu.TryLock() {
		return "", ErrBusy
	}
	defer mu.Unlock()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	p, err := pick(ctx, title)
	if err != nil {
		return "", err
	}
	p = strings.TrimSpace(p)
	if p == "" {
		return "", ErrCancelled
	}
	return p, nil
}

// Available reports whether this system can show a folder dialog.
func Available() bool { return available() }
