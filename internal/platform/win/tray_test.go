//go:build windows

package win

import (
	"testing"

	"github.com/ashtray01/pwdg/internal/platform"
)

// TestTrayMenuMatchesAdapter pins the contract between main.trayMenu and the
// Win32 popup: the adapter accepts exactly these IDs in this order and rejects
// anything else, so a drifting menu fails at startup rather than silently
// swallowing a click.
func TestTrayMenuMatchesAdapter(t *testing.T) {
	menu := []platform.MenuItem{
		{ID: "generate", Label: "Generate & Copy"},
		{ID: "toggle", Label: "Show / Hide"},
		{Separator: true},
		{ID: "settings", Label: "Settings\u2026"},
		{ID: "fun", Label: "Fun"},
		{Separator: true},
		{ID: "exit", Label: "Exit"},
	}
	if !sameIDs(menu) {
		t.Fatal("the canonical menu was rejected")
	}
}

func TestSameIDsRejectsDrift(t *testing.T) {
	base := func() []platform.MenuItem {
		return []platform.MenuItem{
			{ID: trayGenerate},
			{ID: trayToggle},
			{ID: traySettings},
			{ID: trayFun},
			{ID: trayExit},
		}
	}

	tests := []struct {
		name string
		menu []platform.MenuItem
		want bool
	}{
		{name: "canonical", menu: base(), want: true},
		{name: "extra item", menu: append(base(), platform.MenuItem{ID: "theme"}), want: false},
		{name: "missing item", menu: base()[:4], want: false},
		{name: "renamed id", menu: []platform.MenuItem{
			{ID: "generate"}, {ID: "toggle"}, {ID: "prefs"}, {ID: "fun"}, {ID: "exit"},
		}, want: false},
		{name: "reordered", menu: []platform.MenuItem{
			{ID: trayToggle}, {ID: trayGenerate}, {ID: traySettings}, {ID: trayFun}, {ID: trayExit},
		}, want: false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := sameIDs(test.menu); got != test.want {
				t.Fatalf("sameIDs = %v, want %v", got, test.want)
			}
		})
	}
}

// TestSameIDsIgnoresSeparators keeps the adapter tolerant of the cosmetic
// separators main inserts: they carry no identity.
func TestSameIDsIgnoresSeparators(t *testing.T) {
	menu := []platform.MenuItem{
		{Separator: true},
		{ID: trayGenerate},
		{ID: trayToggle},
		{Separator: true},
		{ID: traySettings},
		{ID: trayFun},
		{ID: trayExit},
		{Separator: true},
	}
	if !sameIDs(menu) {
		t.Fatal("separators changed the verdict")
	}
}
