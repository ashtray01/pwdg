# UI implementation notes (internal/ui)

Package `ui` implements the walk-based GUI for pwdg 27.2.1. This file
records the walk behaviours we had to adapt to and the deliberate deviations
from the task/SPEC wording.

## Files

- `app.go` — `App` state, `NewApp`/`Run`/`Show`/`Hide`/`GenerateAndCopy`/
  `CurrentPassword`, generation, clipboard, flash timing, hover throttle,
  settings application and theme resources.
- `window.go` — frameless `walk.MainWindow`, title bar painting, close glyph,
  drag handling, capture exclusion.
- `layout.go` — absolute layout constants, `place`, custom-painted buttons and
  check boxes, password painting.
- `theme_popup.go` — frameless 10-theme chooser next to the main window.
- `dialogs.go` — native framed Settings dialog (with live entropy) and the Fun
  window.
- `contextmenu.go` — right-click menu Generate / Copy / Settings… / Fun / Exit.

## walk APIs used

- `walk.NewMainWindow`, `SetWindowLong`/`SetWindowPos` (via `lxn/win`) to remove
  `WS_CAPTION`, `WS_SYSMENU`, `WS_THICKFRAME`, `WS_MINIMIZEBOX`,
  `WS_MAXIMIZEBOX`.
- `walk.NewComposite` with **nil layout** plus `SetBoundsPixels` for the body and
  every block; every child is positioned with `SetBoundsPixels`.
- `walk.NewCustomWidgetPixels` for the title bar, password row, themed buttons,
  themed check boxes and theme-popup entries.
- `walk.NewLabel`, `walk.NewSliderWithCfg`, `walk.NewLineEdit`,
  `walk.NewComboBox`, `walk.NewNumberEdit`, `walk.NewPushButton`,
  `walk.NewTextEdit` for native controls.
- `walk.ShortcutActions` for Ctrl+G / Ctrl+C / Esc, `walk.NewMenu` for the
  context menu, `WindowBase.Synchronize` to marshal tray/hotkey calls onto the
  UI goroutine, `walk.NewDialogWithFixedSize` for dialogs.
- `internal/win32.CopyToClipboard`, `ClearClipboardIfEquals`,
  `ExcludeFromCapture`; `internal/core.Generate`, `EntropyBits`.

## walk limitations found and workarounds

1. **No `SetSizable`/`RestoreStyle`.** The pinned walk version has neither, so
   the window is made non-resizable by clearing the frame style bits directly.
2. **Nil layouts panic on show.** `FormBase.startLayout` is called
   unconditionally on `WM_WINDOWPOSCHANGED` with `SWP_SHOWWINDOW`
   (`Dialog.Show` calls it directly too). With a nil layout,
   `ContainerBase.CreateLayoutItem` dereferences a nil layout and crashes.
   Workaround: the form/dialog gets a zero-margin `HBoxLayout` with one child,
   a plain `Composite` root whose own layout is nil. walk's layout engine
   deliberately skips nil-layout containers, so the root keeps the
   hand-assigned bounds and all controls inside it keep absolute coordinates.
   The nil-layout composites themselves do paint their child windows normally,
   so the `CustomWidget` fallback suggested in the task was not needed.
3. **`Dialog.Show` shrinks layout-less dialogs.** With a layout installed, the
   dialog computes its size from `clientComposite.MinSizeHint()`; the skipped
   root makes that zero. The dialog's minimum outer size is pinned to its
   current outer size so it stays 340×414 (Settings) / 440×260 (Fun) /
   132×228 (theme popup) client pixels.
4. **The form's client composite is never sized without a layout.** It is sized
   by hand to the full client rectangle before children are created.
5. **Maximum size is not enforced.** `SetMinMaxSize` only feeds the minimum
   track size in this walk version. With no thick frame the window cannot be
   resized anyway, so the 185×500 maximum is informational only.
6. **Native buttons/check boxes cannot be themed.** Their text stays dark on
   the dark palettes (walk exposes no `SetTextColor` for them), so Generate,
   Copy, `+`, the four class check boxes and the theme entries are
   custom-painted widgets. The slider and special-characters entry remain
   native walk controls; the slider's chrome does not follow the palette.
7. **Title bar drag.** `WM_NCHITTEST → HTCAPTION` was not needed: walk captures
   the mouse for custom widgets on `WM_LBUTTONDOWN`, so the title bar drags the
   frame with `SetWindowPos` and `GetCursorPos`. This also makes the close
   glyph receive the matching button-up outside its rectangle.
8. **Screen capture.** `walk.Window.Screenshot()` uses `WM_PRINT`, which walk
   widgets do not implement (only native controls paint); it returns a blank
   image. Painting was verified by calling the paint functions directly into a
   96-DPI `walk.Bitmap` canvas instead.

## Environment notes

- walk requires a Common Controls 6 application manifest. The final `pwdg.exe`
  must embed/lie next to one (`rsrc.syso` or `pwdg.exe.manifest`), otherwise
  `walk.NewMainWindow` fails with `TTM_ADDTOOL failed`.
- In this build session windows are created successfully (`IsWindowVisible` is
  true) but are not presentable on the interactive desktop: even a plain Win32
  window is not returned by `WindowFromPoint` and does not appear in a screen
  capture. Geometry and behaviour were therefore verified programmatically
  (`BoundsPixels`, style bits, dialog sizes, running message loop and normal
  close path, direct paint renders), not with a live screenshot.

## Geometry verification (96 DPI, measured through walk)

Main window client `185×280` at `200,200`; title bar `0,0,185,27`; body
`10,37,165,233`; length label `53,5,59,19`; slider `0,24,165,16`; class boxes
`0,0,41,21` / `41,0,37,21` / `0,21,38,21` / `41,21,58,21`; entry
`0,5,132,21` and `+` `137,0,28,31`; Generate `0,0,82,31` and Copy
`84,0,81,31`; password `0,187,165,21`. The close hit rectangle is exactly
`159,1,26,25`. `SetBoundsPixels` receives rectangles scaled from 96-DPI
logical pixels by the control's current DPI.

## Deliberate deviations / open points

- **DPI changes after creation** do not reflow the absolute layout; sizes are
  computed from the DPI at construction. Moving the window to a monitor with a
  different scale keeps the original pixel layout.
- **Hidden password mask** is the six bullets spelled out in the SPEC
  (`••••••`), independent of the password length.
- **Tray support is external.** The ui package owns the window and the
  `Esc`/`Show`/`Hide` behaviour; the ✖ glyph and Alt+F4 close the form, which
  disposes it and ends the process. The tray icon and its menu belong to the
  owner (`main.go`/`internal/tray`); `Exit` in the tray menu calls the same
  close path.
- **Fun window title is "Settings"** as requested, and its read-only text edit
  copies the TON address on left click; it never opens a browser and contains
  no links.
- Settings are saved after theme changes, class toggles, slider release and
  special-character edits, in addition to the Settings dialog's OK button.

## Tray and global hotkey

- **walk's `NotifyIcon` does not work on Windows 11.** It builds
  `NOTIFYICONDATA` with `cbSize = sizeof(struct) - sizeof(HICON)`, a 2021-era
  layout the shell now rejects; `walk.NewNotifyIcon` fails with
  `Shell_NotifyIcon`.
- **`getlantern/systray` v1.2.2 also failed here** (`Unable to init instance:
  Access is denied`), so it was removed again.
- The final implementation is `internal/tray`: a private window class with a
  WndProc callback, `Shell_NotifyIconW` and a `NOTIFYICONDATAW` V4 struct
  declared explicitly. It handles `WM_LBUTTONUP` (toggle), `WM_RBUTTONUP`
  (popup menu), `TaskbarCreated` (Explorer restart) and `WM_COMMAND`.
- **Known limitation of the build environment:** processes started by the
  coding agent get `ERROR_ACCESS_DENIED` from `Shell_NotifyIcon` (the job
  object restricts shell UI), so the icon itself could not be verified there.
  Window creation and icon loading succeed; only the shell call is refused.
  When the icon cannot be created the window still works; the ✖ glyph always
  closes the app, while `Esc` is the only hide-to-tray entry point.
- **OneDrive blocks the tray icon.** The very same `pwdg.exe` returns
  `ERROR_ACCESS_DENIED` from `Shell_NotifyIcon` when it is started from a
  OneDrive-synced folder and succeeds immediately when copied to a local folder
  (`C:\Users\ashtr\pdgtest`). Run pwdg from a local directory if the icon does
  not appear.
- **Cooldowns.** An explicit generation (Generate, Ctrl+G, middle click,
  Ctrl+Alt+P) blocks hover regeneration for 10 s; a copy blocks it for 3 s. The
  longer pending block always wins, so the password on screen stays the one the
  user asked for.

- The global hotkey (`Ctrl+Alt+P`) runs `RegisterHotKey` on a dedicated,
  locked OS thread with its own `GetMessage` loop (`internal/hotkey`), so it
  keeps working while a modal dialog is open.


## Build checks

```
gofmt -l internal/ui   # no output
go build ./internal/ui/ # ok
go vet ./internal/ui/   # ok
```
