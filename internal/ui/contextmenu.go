//go:build windows

package ui

import "github.com/lxn/walk"

// buildContextMenu creates the right-click menu and attaches it to every
// window in the main window tree. walk only consults the context menu of the
// window that received WM_CONTEXTMENU, so a shared menu is installed on each
// control explicitly.
func (a *App) buildContextMenu() error {
	menu, err := walk.NewMenu()
	if err != nil {
		return err
	}

	add := func(text string, handler func()) error {
		action := walk.NewAction()
		if err := action.SetText(text); err != nil {
			return err
		}
		action.Triggered().Attach(handler)
		return menu.Actions().Add(action)
	}
	items := []struct {
		text    string
		handler func()
	}{
		{"Generate", a.onGenerate},
		{"Copy", a.onCopy},
		{"Settings\u2026", a.showSettingsDialog},
		{"Fun", a.showFunDialog},
		{"Exit", a.exit},
	}
	for _, item := range items {
		if err := add(item.text, item.handler); err != nil {
			menu.Dispose()
			return err
		}
	}

	a.contextMenu = menu
	if a.mw != nil {
		a.mw.SetContextMenu(menu)
	}
	for _, w := range a.controls {
		if w != nil && !w.IsDisposed() {
			w.SetContextMenu(menu)
		}
	}
	return nil
}
