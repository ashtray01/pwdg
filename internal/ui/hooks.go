package ui

import "github.com/lxn/walk"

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

// Visible reports whether the main window is currently shown.
func (a *App) Visible() bool {
	mw := a.Form()
	if mw == nil || mw.IsDisposed() {
		return false
	}
	return mw.Visible()
}
