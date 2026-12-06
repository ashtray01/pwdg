//go:build windows

package win

import (
	"github.com/ashtray01/pwdg/internal/hotkey"
	"github.com/ashtray01/pwdg/internal/platform"
)

// Win32 modifier flags for RegisterHotKey.
const (
	modAlt     uint32 = 0x0001
	modControl uint32 = 0x0002
	modShift   uint32 = 0x0004
	modWin     uint32 = 0x0008
)

// hotkeyID is the identifier pwdg registers with the system. Only one hotkey
// exists, so the value is fixed.
const hotkeyID = 1

func (host) RegisterHotkey(spec platform.HotkeySpec) (platform.Hotkey, error) {
	mods, ok := modifierFlags(spec.Mods)
	if !ok {
		return nil, platform.ErrUnavailable
	}
	vk, ok := virtualKey(spec.Key)
	if !ok {
		return nil, platform.ErrUnavailable
	}
	h, err := hotkey.Register(hotkeyID, mods, vk)
	if err != nil {
		return nil, err
	}
	return winHotkey{h: h}, nil
}

// modifierFlags converts portable modifiers into the Win32 bit set. An unknown
// bit is a programming error, reported rather than dropped.
func modifierFlags(mods platform.Modifier) (uint32, bool) {
	var flags uint32
	known := platform.ModCtrl | platform.ModAlt | platform.ModShift | platform.ModSuper
	if mods & ^known != 0 {
		return 0, false
	}
	if mods&platform.ModCtrl != 0 {
		flags |= modControl
	}
	if mods&platform.ModAlt != 0 {
		flags |= modAlt
	}
	if mods&platform.ModShift != 0 {
		flags |= modShift
	}
	if mods&platform.ModSuper != 0 {
		flags |= modWin
	}
	return flags, true
}

// virtualKey maps an upper-case Latin letter or digit to its virtual-key code.
// For A–Z and 0–9 the ASCII value is the VK value.
func virtualKey(key rune) (uint32, bool) {
	switch {
	case key >= 'A' && key <= 'Z', key >= '0' && key <= '9':
		return uint32(key), true
	default:
		return 0, false
	}
}

type winHotkey struct {
	h *hotkey.Hotkey
}

func (w winHotkey) C() <-chan struct{} { return w.h.C() }

// Close is idempotent: internal/hotkey's Close already tolerates a second
// call, and the adapter never returns an error because there is nothing the
// caller could do about it.
func (w winHotkey) Close() error {
	w.h.Close()
	return nil
}
