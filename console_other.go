//go:build !windows

package main

// attachConsole is a no-op away from Windows: the process keeps whatever
// stdout the shell gave it.
func attachConsole() {}
