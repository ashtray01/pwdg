//go:build windows

package win

import (
	"errors"

	"github.com/ashtray01/pwdg/internal/platform"
	"github.com/ashtray01/pwdg/internal/tray"
)

// Command identifiers that main passes in the tray menu. The Windows
// implementation builds its menu from these five entries; a different menu is
// rejected rather than silently replaced by the fixed one.
const (
	trayGenerate = "generate"
	trayToggle   = "toggle"
	traySettings = "settings"
	trayFun      = "fun"
	trayExit     = "exit"
)

// trayMenu is the canonical menu; main passes it to NewTray.
func trayMenu() []platform.MenuItem {
	return []platform.MenuItem{
		{ID: trayGenerate, Label: "Generate & Copy"},
		{ID: trayToggle, Label: "Show / Hide"},
		{ID: "", Separator: true},
		{ID: traySettings, Label: "Settings\u2026"},
		{ID: trayFun, Label: "Fun"},
		{ID: "", Separator: true},
		{ID: trayExit, Label: "Exit"},
	}
}

func (host) NewTray(icon platform.IconSet, tooltip string, menu []platform.MenuItem) (platform.Tray, error) {
	if len(icon.ICO) == 0 {
		return nil, platform.ErrUnavailable
	}
	if !sameIDs(menu) {
		// The Win32 tray builds its popup from compiled-in labels; a caller
		// that wants other items needs a dynamic menu implementation.
		return nil, platform.ErrUnsupported
	}

	t, err := tray.New(icon.ICO, tooltip)
	if err != nil {
		if errors.Is(err, tray.ErrUnavailable) {
			return nil, platform.ErrUnavailable
		}
		return nil, err
	}

	events := make(chan platform.TrayEvent, 16)
	emit := func(ev platform.TrayEvent) {
		select {
		case events <- ev:
		default: // the UI is slow; the newest action is enough
		}
	}
	t.SetHandlers(tray.Handlers{
		Generate: func() { emit(platform.TrayEvent{MenuItemID: trayGenerate}) },
		Toggle:   func() { emit(platform.TrayEvent{MenuItemID: trayToggle}) },
		Settings: func() { emit(platform.TrayEvent{MenuItemID: traySettings}) },
		Fun:      func() { emit(platform.TrayEvent{MenuItemID: trayFun}) },
		Exit:     func() { emit(platform.TrayEvent{MenuItemID: trayExit}) },
	})

	return winTray{t: t, events: events}, nil
}

// sameIDs compares the caller's menu with the actions the Win32 popup renders.
// Labels are not compared: they live in internal/tray, which owns the popup.
// Separators carry no identity and are skipped.
func sameIDs(menu []platform.MenuItem) bool {
	want := []string{trayGenerate, trayToggle, traySettings, trayFun, trayExit}
	got := make([]string, 0, len(menu))
	for _, item := range menu {
		if !item.Separator {
			got = append(got, item.ID)
		}
	}
	if len(got) != len(want) {
		return false
	}
	for i := range got {
		if got[i] != want[i] {
			return false
		}
	}
	return true
}

type winTray struct {
	t      *tray.Tray
	events chan platform.TrayEvent
}

func (w winTray) Events() <-chan platform.TrayEvent { return w.events }

func (w winTray) Dispose() error {
	w.t.Dispose()
	return nil
}

var _ platform.Tray = winTray{}
