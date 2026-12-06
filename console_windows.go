//go:build windows

package main

import "github.com/ashtray01/pwdg/internal/console"

// attachConsole re-attaches stdout/stderr to the parent console. The binary is
// built with the windowsgui subsystem, so a CLI run started from Explorer or a
// terminal usually has no usable stdout at all.
func attachConsole() { console.Attach() }
