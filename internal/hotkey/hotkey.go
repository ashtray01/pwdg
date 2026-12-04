//go:build windows

// Package hotkey registers a system-wide hotkey on a dedicated, locked OS
// thread with its own message loop. Keeping the hotkey off the walk UI thread
// means it works even while a modal dialog is open.
package hotkey

import (
	"errors"
	"fmt"
	"runtime"
	"sync"
	"unsafe"

	"golang.org/x/sys/windows"

	"github.com/lxn/win"
)

// Modifier flags for RegisterHotKey.
const (
	ModAlt     uint32 = 0x0001
	ModControl uint32 = 0x0002
	ModShift   uint32 = 0x0004
	ModWin     uint32 = 0x0008
)

const (
	wmHotkey = 0x0312
	wmQuit   = 0x0012
)

var (
	user32               = windows.NewLazySystemDLL("user32.dll")
	procRegisterHotKey   = user32.NewProc("RegisterHotKey")
	procUnregisterHotKey = user32.NewProc("UnregisterHotKey")
	procGetMessage       = user32.NewProc("GetMessageW")
	procPostThreadMsg    = user32.NewProc("PostThreadMessageW")
)

// Hotkey is a registered global hotkey.
type Hotkey struct {
	events chan struct{}
	once   sync.Once
	id     int
	thread uint32
}

// Register installs id with the given modifiers and virtual-key code.
func Register(id int, mods, vk uint32) (*Hotkey, error) {
	hk := &Hotkey{id: id, events: make(chan struct{}, 1)}
	ready := make(chan error, 1)

	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		hk.thread = windows.GetCurrentThreadId()

		if r, _, err := procRegisterHotKey.Call(0, uintptr(id), uintptr(mods), uintptr(vk)); r == 0 {
			ready <- fmt.Errorf("hotkey: RegisterHotKey failed: %w", err)
			return
		}
		ready <- nil

		var msg win.MSG
		for {
			r, _, err := procGetMessage.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
			switch int32(r) {
			case -1:
				procUnregisterHotKey.Call(0, uintptr(id))
				return
			case 0: // WM_QUIT
				procUnregisterHotKey.Call(0, uintptr(id))
				return
			}
			_ = err
			if msg.Message == wmHotkey {
				select {
				case hk.events <- struct{}{}:
				default:
				}
			}
		}
	}()

	if err := <-ready; err != nil {
		return nil, err
	}
	return hk, nil
}

// C delivers one value per hotkey press.
func (h *Hotkey) C() <-chan struct{} { return h.events }

// Close unregisters the hotkey and stops its message loop.
func (h *Hotkey) Close() {
	if h == nil {
		return
	}
	h.once.Do(func() {
		if h.thread == 0 {
			return
		}
		if r, _, err := procPostThreadMsg.Call(uintptr(h.thread), wmQuit, 0, 0); r == 0 {
			_ = err
		}
	})
}

// ErrUnsupported reports that no hotkey could be registered.
var ErrUnsupported = errors.New("hotkey: not supported")
