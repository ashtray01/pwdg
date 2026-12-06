//go:build windows

// Package win is the Windows implementation of platform.
//
// It is a thin adapter: every capability delegates to the package that already
// owns it (internal/win32, internal/hotkey, internal/console) so that migrating
// the call sites cannot change behaviour. It deliberately does not import walk
// or lxn/win: the window arrives as a platform.WindowID.
//
// Capabilities that are not wired yet (tray, window operations, icons) report
// platform.ErrUnsupported; the seam migration adds them in steps S4 and S5 of
// docs/design/PLATFORM-SEAM.md.
package win

import (
	"github.com/ashtray01/pwdg/internal/platform"
	"github.com/ashtray01/pwdg/internal/win32"
)

// New returns the Windows Host.
func New() platform.Host { return host{} }

type host struct{}

// Prepare enables per-monitor DPI awareness. The manifest already declares
// permonitorv2, so this is the belt-and-braces call the seam document asks for;
// console attach stays in main because only CLI mode needs it.
func (host) Prepare() error {
	return win32.EnablePerMonitorDPI()
}

func (host) Clipboard() platform.Clipboard { return clipboard{} }

func (host) Paths() platform.Paths { return settingsPaths{} }

func (host) Window(id platform.WindowID) platform.Window { return window{id: id} }
