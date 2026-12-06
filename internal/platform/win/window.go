//go:build windows

package win

import (
	"unsafe"

	"github.com/ashtray01/pwdg/internal/platform"
	"github.com/ashtray01/pwdg/internal/win32"
	"golang.org/x/sys/windows"
)

// user32 entry points the seam needs. They are resolved lazily so a missing
// export degrades to "false, not an error" instead of failing at startup.
var (
	user32                  = windows.NewLazySystemDLL("user32.dll")
	procGetSystemMetrics    = user32.NewProc("GetSystemMetrics")
	procSetForegroundWindow = user32.NewProc("SetForegroundWindow")
	procSetWindowPos        = user32.NewProc("SetWindowPos")
	procGetWindowRect       = user32.NewProc("GetWindowRect")
	procGetCursorPos        = user32.NewProc("GetCursorPos")
	procSendMessage         = user32.NewProc("SendMessageW")
)

const (
	smCXScreen = 0
	smCYScreen = 1

	swpNoSize     = 0x0001
	swpNoZOrder   = 0x0004
	swpNoActivate = 0x0010

	wmSetIcon     = 0x0080
	iconSmall     = 0
	iconBig       = 1
	iconSmallSize = 16
	iconBigSize   = 32
)

type rect struct {
	left, top, right, bottom int32
}

type point struct {
	x, y int32
}

// ScreenSize returns the primary monitor's size in physical pixels; the theme
// popup uses it to flip itself away from the screen edge.
func (host) ScreenSize() (int, int) {
	width, _, _ := procGetSystemMetrics.Call(smCXScreen)
	height, _, _ := procGetSystemMetrics.Call(smCYScreen)
	return int(width), int(height)
}

// window implements platform.Window over a plain HWND. The GUI toolkit owns the
// widget tree; this type only performs the window-level effects the toolkit
// does not expose portably.
type window struct {
	id platform.WindowID
}

func (w window) hwnd() uintptr { return uintptr(w.id) }

// ExcludeFromCapture hides the window from screen capture. false means the
// effect did not happen (old Windows, refused window) and is never an error.
func (w window) ExcludeFromCapture() bool {
	if w.id == 0 {
		return false
	}
	return win32.ExcludeFromCapture(w.hwnd())
}

// Foreground may be refused by the foreground lock; that is not an error.
func (w window) Foreground() bool {
	if w.id == 0 {
		return false
	}
	ok, _, _ := procSetForegroundWindow.Call(w.hwnd())
	return ok != 0
}

// MoveTo moves the window without resizing it, changing z-order or activating
// it — the exact combination the title-bar drag needs.
func (w window) MoveTo(x, y int) bool {
	if w.id == 0 {
		return false
	}
	ok, _, _ := procSetWindowPos.Call(w.hwnd(), 0,
		uintptr(int32(x)), uintptr(int32(y)), 0, 0,
		swpNoSize|swpNoZOrder|swpNoActivate)
	return ok != 0
}

func (w window) ScreenRect() (platform.Rect, bool) {
	if w.id == 0 {
		return platform.Rect{}, false
	}
	var r rect
	if ok, _, _ := procGetWindowRect.Call(w.hwnd(), uintptr(unsafe.Pointer(&r))); ok == 0 {
		return platform.Rect{}, false
	}
	return platform.Rect{
		X: int(r.left),
		Y: int(r.top),
		W: int(r.right - r.left),
		H: int(r.bottom - r.top),
	}, true
}

func (w window) CursorPos() (int, int, bool) {
	var p point
	if ok, _, _ := procGetCursorPos.Call(uintptr(unsafe.Pointer(&p))); ok == 0 {
		return 0, 0, false
	}
	return int(p.x), int(p.y), true
}

// SetIcon installs the big (Alt+Tab, taskbar) and small (title bar) icons and
// returns the small HICON so the caller can paint it into its custom caption.
// A missing ICO yields ErrUnavailable and the window simply has no icon.
func (w window) SetIcon(set platform.IconSet) (uintptr, error) {
	if w.id == 0 || len(set.ICO) == 0 {
		return 0, platform.ErrUnavailable
	}
	big, err := win32.LoadIconFromICOSize(set.ICO, iconBigSize)
	if err != nil {
		return 0, err
	}
	small, err := win32.LoadIconFromICOSize(set.ICO, iconSmallSize)
	if err != nil {
		small = 0
	}
	_, _, _ = procSendMessage.Call(w.hwnd(), wmSetIcon, iconBig, big)
	if small != 0 {
		_, _, _ = procSendMessage.Call(w.hwnd(), wmSetIcon, iconSmall, small)
	}
	return small, nil
}

var _ platform.Window = window{}
