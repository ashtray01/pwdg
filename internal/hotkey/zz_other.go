//go:build !windows

// Package hotkey is Windows-only. This stub keeps go build ./... and
// go vet ./... green on other platforms, where the graphical front end is a
// separate package (see docs/plan/LINUX-PORT.md).
package hotkey
