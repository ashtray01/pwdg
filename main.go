// Command pwdg is an offline password and passphrase generator for Windows.
package main

import (
	_ "embed"
	"fmt"
	"os"

	"github.com/ashtray01/pwdg/internal/cli"
	"github.com/ashtray01/pwdg/internal/config"
	"github.com/ashtray01/pwdg/internal/console"
	"github.com/ashtray01/pwdg/internal/hotkey"
	"github.com/ashtray01/pwdg/internal/tray"
	"github.com/ashtray01/pwdg/internal/ui"
	"github.com/ashtray01/pwdg/internal/win32"
)

// Version is stamped into the binary; override with
// -ldflags "-X main.Version=27.1".
var Version = "27.1"

//go:embed icon/icon.ico
var iconData []byte

func main() {
	args := os.Args[1:]

	if len(args) == 1 && (args[0] == "--version" || args[0] == "-v") {
		console.Attach()
		fmt.Printf("pwdg %s\n", Version)
		return
	}

	if len(args) > 0 && !hasFlag(args, "--gui") {
		console.Attach()
		os.Exit(cli.Run(args, os.Stdout))
	}

	if err := runGUI(); err != nil {
		fmt.Fprintf(os.Stderr, "pwdg: %v\n", err)
		os.Exit(1)
	}
}

func runGUI() error {
	// The tray icon is created before the walk window: creating it after the
	// main window has been shown makes Shell_NotifyIcon fail with
	// ERROR_ACCESS_DENIED on this Windows build.
	trayIcon, trayErr := tray.New(iconData, Version)
	if trayErr != nil {
		fmt.Fprintf(os.Stderr, "pwdg: tray unavailable: %v\n", trayErr)
	} else {
		defer trayIcon.Dispose()
	}

	cfg := config.Load()
	app, err := ui.NewApp(&cfg)
	if err != nil {
		return err
	}
	app.HideToTray = trayErr == nil

	// Window icon: ICON_BIG for the taskbar and Alt+Tab, ICON_SMALL for the
	// title bar. The embedded .ico already carries the right sizes.
	if big, err := win32.LoadIconFromICOSize(iconData, 32); err == nil {
		small, _ := win32.LoadIconFromICOSize(iconData, 16)
		app.SetWindowIcon(big, small)
	}

	if trayIcon != nil {
		trayIcon.SetHandlers(tray.Handlers{
			Generate: app.GenerateAndCopy,
			Toggle:   app.ToggleVisible,
			Settings: func() { app.Show(); app.ShowSettings() },
			Fun:      func() { app.Show(); app.ShowFun() },
			Exit:     app.Exit,
		})
	}

	if hk, err := hotkey.Register(1, hotkey.ModControl|hotkey.ModAlt, 'P'); err == nil {
		defer hk.Close()
		go func() {
			for range hk.C() {
				app.Show()
				app.GenerateAndCopy()
			}
		}()
	}

	return app.Run()
}

func hasFlag(args []string, name string) bool {
	for _, a := range args {
		if a == name {
			return true
		}
	}
	return false
}
