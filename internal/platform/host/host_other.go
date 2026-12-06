//go:build !windows && !linux

package host

import (
	"time"

	"github.com/ashtray01/pwdg/internal/platform"
)

// New returns a Host whose every capability reports ErrUnsupported. The project
// targets Windows and Linux; anything else must still compile so that tooling
// and tests do not break on exotic GOOS values.
func New() platform.Host { return unsupportedHost{} }

type unsupportedHost struct{}

func (unsupportedHost) Prepare() error                { return platform.ErrUnsupported }
func (unsupportedHost) Clipboard() platform.Clipboard { return unsupportedClipboard{} }
func (unsupportedHost) RegisterHotkey(platform.HotkeySpec) (platform.Hotkey, error) {
	return nil, platform.ErrUnsupported
}
func (unsupportedHost) NewTray(platform.IconSet, string, []platform.MenuItem) (platform.Tray, error) {
	return nil, platform.ErrUnsupported
}
func (unsupportedHost) Window(platform.WindowID) platform.Window { return unsupportedWindow{} }
func (unsupportedHost) Paths() platform.Paths                    { return unsupportedPaths{} }
func (unsupportedHost) ScreenSize() (int, int)                   { return 0, 0 }

type unsupportedClipboard struct{}

func (unsupportedClipboard) SetSecret(string) error                  { return platform.ErrUnsupported }
func (unsupportedClipboard) ReadText() (string, bool)                { return "", false }
func (unsupportedClipboard) ClearIfUnchanged(string, time.Time) bool { return false }

type unsupportedPaths struct{}

func (unsupportedPaths) SettingsDir() (string, error) { return "", platform.ErrUnsupported }

type unsupportedWindow struct{}

func (unsupportedWindow) ExcludeFromCapture() bool          { return false }
func (unsupportedWindow) Foreground() bool                  { return false }
func (unsupportedWindow) MoveTo(int, int) bool              { return false }
func (unsupportedWindow) ScreenRect() (platform.Rect, bool) { return platform.Rect{}, false }
func (unsupportedWindow) CursorPos() (int, int, bool)       { return 0, 0, false }
func (unsupportedWindow) SetIcon(platform.IconSet) (uintptr, error) {
	return 0, platform.ErrUnsupported
}
