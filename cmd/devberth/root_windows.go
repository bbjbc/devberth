//go:build windows

package main

// isRoot is false on Windows: there is no single superuser account to refuse.
func isRoot() bool { return false }
