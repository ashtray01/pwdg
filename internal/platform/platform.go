// Package platform declares the OS-dependent capabilities pwdg needs.
//
// The package knows nothing about walk, layout or widget pixels: only OS
// effects. Implementations live in platform/win and platform/linux and are
// picked by build tags; New returns the one that matches the target. The
// contracts below are binding on every implementation — see
// docs/design/PLATFORM-SEAM.md for the reasoning behind each guarantee.
package platform

import (
	"errors"
	"time"
)

// Modifier is a hotkey modifier, deliberately not a Win32 flag value.
type Modifier uint8

// Hotkey modifiers. They are OR-ed together in HotkeySpec.Mods.
const (
	ModCtrl Modifier = 1 << iota
	ModAlt
	ModShift
	ModSuper
)

// HotkeySpec is a key combination. Key is an upper-case Latin letter or digit
// ('P', '1'); other runes are rejected with ErrUnavailable.
type HotkeySpec struct {
	Mods Modifier
	Key  rune
}

// Hotkey delivers one event per press on C.
//
// Contract (K4): events arrive while the application is unfocused and while a
// modal dialog is open; delivery never blocks (the channel is buffered with
// capacity 1, so bursts collapse to the latest press); after Close no further
// values arrive; Close is idempotent and needs no window handle.
type Hotkey interface {
	C() <-chan struct{}
	Close() error
}

// Clipboard is the only path to the system clipboard (K1–K3). Secrets must not
// be logged, cached or persisted by an implementation.
type Clipboard interface {
	// SetSecret replaces the clipboard contents. On error nothing changed, so
	// the caller must not flash success or arm the TTL.
	SetSecret(text string) error
	// ReadText exists for comparison only: ok is false when the clipboard has
	// no text or cannot be read.
	ReadText() (text string, ok bool)
	// ClearIfUnchanged empties the clipboard only when it still holds text,
	// never touches somebody else's data, and does nothing before notBefore
	// (returns false). It reports whether the clipboard is now empty.
	ClearIfUnchanged(text string, notBefore time.Time) bool
}

// MenuItem is one entry of the tray menu. Separator ignores Label and ID.
type MenuItem struct {
	ID        string
	Label     string
	Separator bool
	Disabled  bool
}

// TrayClick reports a click on the icon itself rather than a menu choice.
type TrayClick uint8

// Tray clicks. ClickNone means the event came from the menu.
const (
	ClickNone TrayClick = iota
	ClickLeft
)

// TrayEvent is what the user did with the tray icon: either a menu choice
// (MenuItemID is set) or a click on the icon (Click is set).
type TrayEvent struct {
	MenuItemID string
	Click      TrayClick
}

// Tray is the notification-area icon (K5). Implementations must tolerate being
// created before the main window and must restore the icon after the shell
// restarts. Events are delivered on their own goroutine, never inside a window
// procedure, and delivery never blocks: a burst may collapse to the last event.
// Dispose is idempotent.
type Tray interface {
	Events() <-chan TrayEvent
	Dispose() error
}

// WindowID is an opaque native window identifier: HWND on Windows, XID on
// X11, 0 on Wayland (where the control is not exposed to clients).
type WindowID uintptr

// Rect is a rectangle in physical screen pixels.
type Rect struct{ X, Y, W, H int }

// Window covers what the GUI toolkit cannot do portably (K7, K8, K10).
type Window interface {
	// ExcludeFromCapture hides the window from screen capture, best effort.
	// false means "not excluded"; the caller keeps working silently.
	ExcludeFromCapture() bool
	// Foreground may be refused by the OS (foreground lock, focus stealing
	// prevention); that is not an error.
	Foreground() bool
	// MoveTo moves the window without resizing it or changing z-order.
	MoveTo(x, y int) bool
	ScreenRect() (Rect, bool)
	CursorPos() (x, y int, ok bool)
	// SetIcon installs the big (32 px) and small (16 px) icons and returns the
	// small native handle for the custom title bar; 0 means "no icon", and the
	// title draws without one.
	SetIcon(set IconSet) (small uintptr, err error)
}

// IconSet carries the application icons in a portable shape. ICO is used by
// Windows, PNG by the rest; a missing variant is not an error.
type IconSet struct {
	ICO    []byte
	PNG16  []byte
	PNG32  []byte
	PNG48  []byte
	PNG256 []byte
}

// Paths holds application directories (K9). Only settings, never secrets.
type Paths interface {
	// SettingsDir returns the directory for settings.json, creating it with
	// 0755 if needed.
	SettingsDir() (string, error)
}

// Host is the aggregate of OS capabilities; New picks the implementation.
type Host interface {
	// Prepare sets up DPI awareness and the console once, before any window
	// exists. It is idempotent and its failures are logged, not fatal.
	Prepare() error
	Clipboard() Clipboard
	RegisterHotkey(spec HotkeySpec) (Hotkey, error)
	NewTray(icon IconSet, tooltip string, menu []MenuItem) (Tray, error)
	Window(id WindowID) Window
	Paths() Paths
	ScreenSize() (width, height int)
}

// Errors returned by implementations. Their text is English (SPEC §0.6).
var (
	ErrUnsupported = errors.New("platform: unsupported on this system")
	ErrDenied      = errors.New("platform: denied by system")
	ErrUnavailable = errors.New("platform: unavailable")
)
