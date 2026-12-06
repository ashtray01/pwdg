//go:build windows

package main

import (
	_ "embed"
	"fmt"
	"os"

	"github.com/ashtray01/pwdg/internal/config"
	"github.com/ashtray01/pwdg/internal/platform"
	platformhost "github.com/ashtray01/pwdg/internal/platform/host"
	"github.com/ashtray01/pwdg/internal/ui"
	"github.com/ashtray01/pwdg/internal/version"
)

//go:embed icon/icon.ico
var iconData []byte

// Tray action identifiers. They travel through platform.TrayEvent, so they are
// part of the contract between main and the platform implementation.
const (
	trayGenerate = "generate"
	trayToggle   = "toggle"
	traySettings = "settings"
	trayFun      = "fun"
	trayExit     = "exit"
)

func runGUI() error {
	host := platformhost.New()

	// DPI awareness must be settled before the first window exists. A failure
	// here is not fatal: the manifest already declares permonitorv2.
	if err := host.Prepare(); err != nil {
		fmt.Fprintf(os.Stderr, "pwdg: prepare: %v\n", err)
	}

	// The tray icon is created before the walk window: creating it after the
	// main window has been shown makes Shell_NotifyIcon fail with
	// ERROR_ACCESS_DENIED on this Windows build.
	trayIcon, trayErr := host.NewTray(
		platform.IconSet{ICO: iconData},
		"pwdg "+version.Value,
		trayMenu(),
	)
	if trayErr != nil {
		fmt.Fprintf(os.Stderr, "pwdg: tray unavailable: %v\n", trayErr)
	} else {
		defer trayIcon.Dispose()
	}

	// Settings location comes from the platform seam: %APPDATA%\pwdg on
	// Windows, ${XDG_CONFIG_HOME:-~/.config}/pwdg on Linux.
	config.SetPaths(host.Paths())
	cfg := config.Load()
	app, err := ui.NewApp(host, &cfg)
	if err != nil {
		return err
	}

	// Window icon: ICON_BIG for the taskbar and Alt+Tab, ICON_SMALL for the
	// title bar. The embedded .ico already carries the right sizes.
	app.SetIconSet(platform.IconSet{ICO: iconData})

	if trayIcon != nil {
		go serveTray(trayIcon.Events(), app)
	}

	// A refused hotkey is not fatal: the window still works, and the user is
	// told why the magic key does nothing (K4 in PLATFORM-SEAM).
	hotkey, err := host.RegisterHotkey(platform.HotkeySpec{
		Mods: platform.ModCtrl | platform.ModAlt,
		Key:  'P',
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "pwdg: hotkey Ctrl+Alt+P unavailable: %v\n", err)
	} else {
		defer hotkey.Close()
		go func() {
			for range hotkey.C() {
				app.Show()
				app.GenerateAndCopy()
			}
		}()
	}

	return app.Run()
}

// trayMenu lists the notification-area actions. Only IDs and order are binding:
// the Windows implementation renders its own compiled-in labels, and a mismatched
// ID set is rejected at startup instead of silently ignoring a menu entry.
func trayMenu() []platform.MenuItem {
	return []platform.MenuItem{
		{ID: trayGenerate, Label: "Generate & Copy"},
		{ID: trayToggle, Label: "Show / Hide"},
		{Separator: true},
		{ID: traySettings, Label: "Settings\u2026"},
		{ID: trayFun, Label: "Fun"},
		{Separator: true},
		{ID: trayExit, Label: "Exit"},
	}
}

// serveTray turns tray events into app calls. It runs on its own goroutine; the
// App methods marshal themselves onto the UI thread.
func serveTray(events <-chan platform.TrayEvent, app *ui.App) {
	for ev := range events {
		switch ev.MenuItemID {
		case trayGenerate:
			app.GenerateAndCopy()
		case trayToggle:
			app.ToggleVisible()
		case traySettings:
			app.Show()
			app.ShowSettings()
		case trayFun:
			app.Show()
			app.ShowFun()
		case trayExit:
			app.Exit()
			return
		}
	}
}
