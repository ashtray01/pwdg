//go:build windows

package win

import (
	"testing"

	"github.com/ashtray01/pwdg/internal/platform"
)

func TestModifierFlags(t *testing.T) {
	tests := []struct {
		name string
		mods platform.Modifier
		want uint32
		ok   bool
	}{
		{name: "ctrl+alt", mods: platform.ModCtrl | platform.ModAlt, want: modControl | modAlt, ok: true},
		{name: "all four", mods: platform.ModCtrl | platform.ModAlt | platform.ModShift | platform.ModSuper,
			want: modControl | modAlt | modShift | modWin, ok: true},
		{name: "none", mods: 0, want: 0, ok: true},
		{name: "unknown bit", mods: 0x80, want: 0, ok: false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, ok := modifierFlags(test.mods)
			if ok != test.ok {
				t.Fatalf("ok = %v, want %v", ok, test.ok)
			}
			if got != test.want {
				t.Fatalf("flags = %#x, want %#x", got, test.want)
			}
		})
	}
}

func TestVirtualKey(t *testing.T) {
	tests := []struct {
		key  rune
		want uint32
		ok   bool
	}{
		{key: 'P', want: 0x50, ok: true},
		{key: 'A', want: 0x41, ok: true},
		{key: '7', want: 0x37, ok: true},
		{key: 'p', ok: false}, // lower case is not a key code
		{key: '!', ok: false},
		{key: 'Ж', ok: false},
	}

	for _, test := range tests {
		got, ok := virtualKey(test.key)
		if ok != test.ok {
			t.Fatalf("%q: ok = %v, want %v", test.key, ok, test.ok)
		}
		if ok && got != test.want {
			t.Fatalf("%q: vk = %#x, want %#x", test.key, got, test.want)
		}
	}
}
