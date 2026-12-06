//go:build !windows

// Package console is Windows-only. This stub keeps go build ./... and
// go vet ./... green on other platforms, where the graphical front end is a
// separate package (see docs/plan/LINUX-PORT.md).
package console
