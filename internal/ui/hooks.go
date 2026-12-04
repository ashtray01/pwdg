package ui

import (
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

// SetWindowIcon installs the big (taskbar, Alt+Tab) and small (title bar) icons
// on the main window and keeps the small one for the custom caption. The HICON
// handles stay owned by the caller.
func (a *App) SetWindowIcon(big, small uintptr) {
	mw := a.Form()
	if mw == nil || mw.IsDisposed() {
		return
	}
	const (
		wmSetIcon = 0x0080
		iconSmall = 0
		iconBig   = 1
	)
	if big != 0 {
		win.SendMessage(mw.Handle(), wmSetIcon, iconBig, big)
	}
	if small != 0 {
		win.SendMessage(mw.Handle(), wmSetIcon, iconSmall, small)
		if icon, err := walk.NewIconFromHICON(win.HICON(small)); err == nil {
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
