//go:build windows

// Package tray owns the notification-area icon of pwdg and its context menu.
//
// It talks to the shell directly: the 2021 walk version builds an outdated
// NOTIFYICONDATA layout that Windows 11 rejects, and getlantern/systray fails
// to initialise here. The struct below matches NOTIFYICONDATAW V4, which the
// shell accepts.
package tray

import (
	"errors"
	"fmt"
	"runtime"
	"sync"
	"time"
	"unsafe"

	"github.com/ashtray01/pwdg/internal/win32"
	"golang.org/x/sys/windows"
)

const (
	nimAdd    = 0x00000000
	nimDelete = 0x00000002

	nifMessage = 0x00000001
	nifIcon    = 0x00000002
	nifTip     = 0x00000004

	trayCallbackMessage = 0x8001 // WM_APP + 1

	wmLButtonUp = 0x0202
	wmRButtonUp = 0x0205
	wmCommand   = 0x0111
	wmDestroy   = 0x0002

	tpmRightButton = 0x0002
	tpmReturnCmd   = 0x0100
	tpmNoNotify    = 0x0080

	mfString    = 0x0000
	mfSeparator = 0x0800
)

const (
	cmdGenerate = 1001
	cmdToggle   = 1002
	cmdSettings = 1003
	cmdFun      = 1004
	cmdExit     = 1005
)

// Handlers are the tray actions. They run on their own goroutines, never
// inside the window procedure.
type Handlers struct {
	Generate func()
	Toggle   func()
	Settings func()
	Fun      func()
	Exit     func()
}

// notifyIconData mirrors NOTIFYICONDATAW.
type notifyIconData struct {
	cbSize           uint32
	hwnd             windows.HWND
	uid              uint32
	uFlags           uint32
	uCallbackMessage uint32
	hIcon            windows.Handle
	szTip            [128]uint16
	dwState          uint32
	dwStateMask      uint32
	szInfo           [256]uint16
	uVersion         uint32
	szInfoTitle      [64]uint16
	dwInfoFlags      uint32
	guidItem         windows.GUID
	hBalloonIcon     windows.Handle
}

var (
	user32   = windows.NewLazySystemDLL("user32.dll")
	shell32  = windows.NewLazySystemDLL("shell32.dll")
	kernel32 = windows.NewLazySystemDLL("kernel32.dll")

	procRegisterClassExW  = user32.NewProc("RegisterClassExW")
	procCreateWindowExW   = user32.NewProc("CreateWindowExW")
	procDefWindowProcW    = user32.NewProc("DefWindowProcW")
	procDestroyWindow     = user32.NewProc("DestroyWindow")
	procCreatePopupMenu   = user32.NewProc("CreatePopupMenu")
	procAppendMenuW       = user32.NewProc("AppendMenuW")
	procTrackPopupMenu    = user32.NewProc("TrackPopupMenu")
	procDestroyMenu       = user32.NewProc("DestroyMenu")
	procSetForegroundWnd  = user32.NewProc("SetForegroundWindow")
	procGetCursorPos      = user32.NewProc("GetCursorPos")
	procRegisterWindowMsg = user32.NewProc("RegisterWindowMessageW")
	procShellNotifyIconW  = shell32.NewProc("Shell_NotifyIconW")
	procGetModuleHandleW  = kernel32.NewProc("GetModuleHandleW")
)

type wndClassEx struct {
	cbSize        uint32
	style         uint32
	lpfnWndProc   uintptr
	cbClsExtra    int32
	cbWndExtra    int32
	hInstance     windows.Handle
	hIcon         windows.Handle
	hCursor       windows.Handle
	hbrBackground windows.Handle
	lpszMenuName  *uint16
	lpszClassName *uint16
	hIconSm       windows.Handle
}

type point struct {
	x, y int32
}

var (
	classOnce sync.Once
	classErr  error

	activeMu sync.Mutex
	active   *Tray
)

func registerClass(className string) error {
	name, err := windows.UTF16PtrFromString(className)
	if err != nil {
		return err
	}
	hInstance, _, _ := procGetModuleHandleW.Call(0)
	wc := wndClassEx{
		cbSize:        uint32(unsafe.Sizeof(wndClassEx{})),
		lpfnWndProc:   windows.NewCallback(trayWndProc),
		hInstance:     windows.Handle(hInstance),
		lpszClassName: name,
	}
	if r, _, callErr := procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc))); r == 0 {
		return fmt.Errorf("register class: %w", callErr)
	}
	return nil
}

// Tray is a live notification-area icon.
type Tray struct {
	mu        sync.Mutex
	hwnd      windows.HWND
	icon      windows.Handle
	version   string
	handlers  Handlers
	added     bool
	taskbarID uint32
	closeOnce sync.Once
}

// New creates the tray icon and returns once the shell accepted it.
func New(icoData []byte, version string) (*Tray, error) {
	classOnce.Do(func() { classErr = registerClass("pwdgTrayWindow") })
	if classErr != nil {
		return nil, classErr
	}

	className, err := windows.UTF16PtrFromString("pwdgTrayWindow")
	if err != nil {
		return nil, err
	}
	title, err := windows.UTF16PtrFromString("pwdg tray")
	if err != nil {
		return nil, err
	}
	icon, err := win32.LoadIconFromICO(icoData)
	if err != nil {
		return nil, err
	}

	hwnd, _, callErr := procCreateWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(title)),
		0,
		0, 0, 0, 0, 0, 0, 0, 0,
	)
	if hwnd == 0 {
		return nil, fmt.Errorf("create window: %w", callErr)
	}

	t := &Tray{
		hwnd:    windows.HWND(hwnd),
		icon:    windows.Handle(icon),
		version: version,
	}
	if err := t.add(); err != nil {
		_, _, _ = procDestroyWindow.Call(hwnd)
		return nil, err
	}
	// The shell occasionally accepts NIM_ADD but keeps the icon hidden until it
	// is refreshed; re-adding the same icon after a moment makes it show up.
	time.AfterFunc(2*time.Second, func() { _ = t.add() })

	activeMu.Lock()
	active = t
	activeMu.Unlock()

	if name, err := windows.UTF16PtrFromString("TaskbarCreated"); err == nil {
		r, _, _ := procRegisterWindowMsg.Call(uintptr(unsafe.Pointer(name)))
		t.taskbarID = uint32(r)
	}
	return t, nil
}

// SetHandlers attaches the menu and click actions. It may be called after New,
// which lets the caller create the icon before the main window exists.
func (t *Tray) SetHandlers(h Handlers) {
	t.mu.Lock()
	t.handlers = h
	t.mu.Unlock()
}

func (t *Tray) add() error {
	nid := notifyIconData{
		hwnd:             t.hwnd,
		uid:              1,
		uFlags:           nifMessage | nifIcon | nifTip,
		uCallbackMessage: trayCallbackMessage,
		hIcon:            t.icon,
	}
	nid.cbSize = uint32(unsafe.Sizeof(nid))
	copyTip(&nid.szTip, "pwdg "+t.version)

	r, _, err := procShellNotifyIconW.Call(nimAdd, uintptr(unsafe.Pointer(&nid)))
	runtime.KeepAlive(&nid)
	if r == 0 {
		// While the taskbar is still initialising the shell can refuse the
		// first attempt, so retry a few times before giving up.
		for attempt := 0; attempt < 3 && r == 0; attempt++ {
			time.Sleep(150 * time.Millisecond)
			r, _, err = procShellNotifyIconW.Call(nimAdd, uintptr(unsafe.Pointer(&nid)))
			runtime.KeepAlive(&nid)
		}
	}
	if r == 0 {
		return fmt.Errorf("shell notify: %w", err)
	}
	t.mu.Lock()
	t.added = true
	t.mu.Unlock()
	return nil
}

func (t *Tray) remove() {
	t.mu.Lock()
	added := t.added
	t.added = false
	hwnd := t.hwnd
	t.mu.Unlock()
	if !added || hwnd == 0 {
		return
	}
	nid := notifyIconData{hwnd: hwnd, uid: 1}
	nid.cbSize = uint32(unsafe.Sizeof(nid))
	_, _, _ = procShellNotifyIconW.Call(nimDelete, uintptr(unsafe.Pointer(&nid)))
	runtime.KeepAlive(&nid)
}

// Dispose removes the icon and destroys its message window.
func (t *Tray) Dispose() {
	if t == nil {
		return
	}
	t.closeOnce.Do(func() {
		t.remove()
		if t.hwnd != 0 {
			_, _, _ = procDestroyWindow.Call(uintptr(t.hwnd))
		}
		activeMu.Lock()
		if active == t {
			active = nil
		}
		activeMu.Unlock()
	})
}

func copyTip(dst *[128]uint16, s string) {
	src, err := windows.UTF16FromString(s)
	if err != nil {
		return
	}
	if len(src) > len(dst) {
		src = src[:len(dst)]
		src[len(src)-1] = 0
	}
	copy(dst[:], src)
}

func trayWndProc(hwnd windows.HWND, msg uint32, wparam, lparam uintptr) uintptr {
	activeMu.Lock()
	t := active
	activeMu.Unlock()

	if t != nil {
		if t.taskbarID != 0 && msg == t.taskbarID {
			_ = t.add()
			return 0
		}
		switch msg {
		case trayCallbackMessage:
			switch uint32(lparam) & 0xFFFF {
			case wmLButtonUp:
				t.run(t.handlers.Toggle)
				return 0
			case wmRButtonUp:
				t.showMenu()
				return 0
			}
		case wmCommand:
			t.command(int(uint32(wparam) & 0xFFFF))
			return 0
		case wmDestroy:
			return 0
		}
	}
	r, _, _ := procDefWindowProcW.Call(uintptr(hwnd), uintptr(msg), wparam, lparam)
	return r
}

func (t *Tray) run(fn func()) {
	if fn != nil {
		go fn()
	}
}

func (t *Tray) command(id int) {
	t.mu.Lock()
	h := t.handlers
	t.mu.Unlock()

	switch id {
	case cmdGenerate:
		t.run(h.Generate)
	case cmdToggle:
		t.run(h.Toggle)
	case cmdSettings:
		t.run(h.Settings)
	case cmdFun:
		t.run(h.Fun)
	case cmdExit:
		t.run(h.Exit)
	}
}

func (t *Tray) showMenu() {
	menu, _, _ := procCreatePopupMenu.Call()
	if menu == 0 {
		return
	}
	defer procDestroyMenu.Call(menu)

	appendItem(menu, cmdGenerate, "Generate && Copy")
	appendItem(menu, cmdToggle, "Show / Hide")
	appendSeparator(menu)
	appendItem(menu, cmdSettings, "Settings\u2026")
	appendItem(menu, cmdFun, "Fun")
	appendSeparator(menu)
	appendItem(menu, cmdExit, "Exit")

	_, _, _ = procSetForegroundWnd.Call(uintptr(t.hwnd))
	var pt point
	_, _, _ = procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	r, _, _ := procTrackPopupMenu.Call(
		menu,
		tpmRightButton|tpmReturnCmd|tpmNoNotify,
		uintptr(pt.x), uintptr(pt.y),
		0, uintptr(t.hwnd), 0,
	)
	if id := int(uint32(r)); id != 0 {
		t.command(id)
	}
}

func appendItem(menu uintptr, id int, text string) {
	label, err := windows.UTF16PtrFromString(text)
	if err != nil {
		return
	}
	_, _, _ = procAppendMenuW.Call(menu, mfString, uintptr(id), uintptr(unsafe.Pointer(label)))
}

func appendSeparator(menu uintptr) {
	_, _, _ = procAppendMenuW.Call(menu, mfSeparator, 0, 0)
}

// ErrUnavailable reports that the shell rejected the icon.
var ErrUnavailable = errors.New("tray: notification icon unavailable")
