//go:build linux

// Package linux is the Linux implementation of platform.
//
// It is cgo-free on purpose: X11, Wayland and the XDG portals are reached
// through x/sys/unix or pure-Go protocol packages, so the layer can be built
// and vetted on any machine (`GOOS=linux CGO_ENABLED=0 go build
// ./internal/platform/...`). Only the settings location works so far; the rest
// reports platform.ErrUnsupported until wave 2 (docs/design/LINUX-CAPS.md)
// implements it.
package linux

import (
	"os"
	"time"

	"github.com/ashtray01/pwdg/internal/platform"
)

// New returns the Linux Host.
func New() platform.Host { return host{} }

type host struct{}

// Prepare is a no-op: DPI and console setup belong to the GUI toolkit on
// Linux, and there is no manifest to pre-declare awareness in.
func (host) Prepare() error { return nil }

func (host) Clipboard() platform.Clipboard { return clipboard{} }

func (host) RegisterHotkey(platform.HotkeySpec) (platform.Hotkey, error) {
	return nil, platform.ErrUnsupported
}

func (host) NewTray(platform.IconSet, string, []platform.MenuItem) (platform.Tray, error) {
	return nil, platform.ErrUnsupported
}

func (host) Window(platform.WindowID) platform.Window { return window{} }

func (host) Paths() platform.Paths { return settingsPaths{} }

func (host) ScreenSize() (int, int) { return 0, 0 }

type clipboard struct{}

func (clipboard) SetSecret(string) error                  { return platform.ErrUnsupported }
func (clipboard) ReadText() (string, bool)                { return "", false }
func (clipboard) ClearIfUnchanged(string, time.Time) bool { return false }

type settingsPaths struct{}

func (settingsPaths) SettingsDir() (string, error) {
	dir, err := platform.XDGSettingsDir(os.Getenv)
	if err != nil {
		return "", err
	}
	if err := platform.EnsureDir(dir); err != nil {
		return "", err
	}
	return dir, nil
}

type window struct{}

func (window) ExcludeFromCapture() bool { return false }

func (window) Foreground() bool { return false }

func (window) MoveTo(int, int) bool { return false }

func (window) ScreenRect() (platform.Rect, bool) { return platform.Rect{}, false }

func (window) CursorPos() (int, int, bool) { return 0, 0, false }

func (window) SetIcon(platform.IconSet) (uintptr, error) {
	return 0, platform.ErrUnsupported
}
