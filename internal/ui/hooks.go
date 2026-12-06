//go:build windows

package ui

import (
	"github.com/ashtray01/pwdg/internal/platform"
	"github.com/lxn/walk"
	"github.com/lxn/win"
)

// Form exposes the main window so the owner can attach a tray icon and other
// window-scoped Win32 features.
func (a *App) Form() *walk.MainWindow {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.mw
}

// ShowSettings opens the real settings dialog.
func (a *App) ShowSettings() {
	a.runOnUI(a.showSettingsDialog)
}

// ShowFun opens the joke window.
func (a *App) ShowFun() {
	a.runOnUI(a.showFunDialog)
}

// Exit closes the application.
func (a *App) Exit() {
	a.runOnUI(a.exit)
}

// ToggleVisible hides the window when it is visible and shows it otherwise.
func (a *App) ToggleVisible() {
	mw := a.Form()
	if mw == nil || mw.IsDisposed() {
		return
	}
	if mw.Visible() {
		a.Hide()
		return
	}
	a.Show()
}

// SetIconSet installs the application icons through the platform seam and keeps
// the small one for the custom caption. The caller does not deal with HICON
// handles: the conversion to a walk icon stays inside ui.
func (a *App) SetIconSet(set platform.IconSet) {
	small, err := a.platformWin.SetIcon(set)
	if err != nil || small == 0 {
		return
	}
	icon, err := walk.NewIconFromHICON(win.HICON(small))
	if err != nil {
		return
	}
	a.mu.Lock()
	old := a.titleIcon
	a.titleIcon = icon
	titleBar := a.titleBar
	a.mu.Unlock()
	if old != nil {
		old.Dispose()
	}
	if titleBar != nil && !titleBar.IsDisposed() {
		_ = titleBar.Invalidate()
	}
}

// Visible reports whether the main window is currently shown.
func (a *App) Visible() bool {
	mw := a.Form()
	if mw == nil || mw.IsDisposed() {
		return false
	}
	return mw.Visible()
}
