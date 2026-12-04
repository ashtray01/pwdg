//go:build windows

package win32

import "fmt"

// Hotkey modifiers accepted by RegisterHotKey.
const (
	MOD_ALT     uint32 = 0x0001
	MOD_CONTROL uint32 = 0x0002
	MOD_SHIFT   uint32 = 0x0004
	MOD_WIN     uint32 = 0x0008
)

// WM_HOTKEY is the window message posted when a registered hotkey is pressed.
const WM_HOTKEY uint32 = 0x0312

// Global hotkey procedures.
var (
	procRegisterHotKey   = modUser32.NewProc("RegisterHotKey")
	procUnregisterHotKey = modUser32.NewProc("UnregisterHotKey")
)

// RegisterGlobalHotkey registers a system-wide hotkey. When the combination of
// modifiers and virtual-key code is pressed, WM_HOTKEY is posted to hwnd with
// wParam set to id. The caller is responsible for a matching
// UnregisterGlobalHotkey call, typically on shutdown.
func RegisterGlobalHotkey(hwnd uintptr, id int, mods, vk uint32) error {
	// A nil window would register a thread-wide hotkey that the walk message
	// loop does not route to the application window.
	if hwnd == 0 {
		return fmt.Errorf("RegisterGlobalHotkey: nil window handle")
	}
	// Windows accepts identifiers in the range 0x0000 through 0xBFFF; the API
	// itself rejects larger values.
	if id < 0 {
		return fmt.Errorf("RegisterGlobalHotkey: invalid hotkey id %d", id)
	}
	if err := resolve(procRegisterHotKey); err != nil {
		return err
	}
	if r, _, lastErr := procRegisterHotKey.Call(hwnd, uintptr(id), uintptr(mods), uintptr(vk)); r == 0 {
		return callError("RegisterHotKey", lastErr)
	}
	return nil
}

// UnregisterGlobalHotkey releases a hotkey registered with
// RegisterGlobalHotkey. Both the window handle and the id must match the
// registration.
func UnregisterGlobalHotkey(hwnd uintptr, id int) error {
	if err := resolve(procUnregisterHotKey); err != nil {
		return err
	}
	if r, _, lastErr := procUnregisterHotKey.Call(hwnd, uintptr(id)); r == 0 {
		return callError("UnregisterHotKey", lastErr)
	}
	return nil
}
