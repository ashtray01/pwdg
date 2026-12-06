//go:build !windows

package main

import "errors"

// runGUI reports that the graphical window is not available yet. The CLI stays
// fully functional, which is what a Linux build gets until the GTK4 front end
// lands (docs/plan/LINUX-PORT.md, волна 2).
func runGUI() error {
	return errors.New("the graphical window is not available on this platform yet; use --json, --passphrase or --pin")
}
