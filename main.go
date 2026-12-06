// Command pwdg is an offline password and passphrase generator.
//
// This file is the cross-platform entry point: argument dispatch and the CLI.
// The graphical window lives in gui_windows.go; other platforms currently get
// the CLI and a clear message instead of a window (see gui_other.go).
package main

import (
	"fmt"
	"os"

	"github.com/ashtray01/pwdg/internal/cli"
	"github.com/ashtray01/pwdg/internal/version"
)

func main() {
	args := os.Args[1:]

	if len(args) == 1 && (args[0] == "--version" || args[0] == "-v") {
		attachConsole()
		fmt.Printf("pwdg %s\n", version.Value)
		return
	}

	if len(args) > 0 && !hasFlag(args, "--gui") {
		attachConsole()
		os.Exit(cli.Run(args, os.Stdout))
	}

	if err := runGUI(); err != nil {
		fmt.Fprintf(os.Stderr, "pwdg: %v\n", err)
		os.Exit(1)
	}
}

func hasFlag(args []string, name string) bool {
	for _, a := range args {
		if a == name {
			return true
		}
	}
	return false
}
