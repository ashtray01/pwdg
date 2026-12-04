package ui

import (
	"github.com/ashtray01/pwdg/internal/theme"
	"github.com/lxn/walk"
	"github.com/lxn/win"
)

// Theme popup geometry, in logical pixels at 96 DPI.
const (
	themePopupWidth        = 132
	themePopupRowHeight    = 22
	themePopupPadding      = 4
	themePopupButtonWidth  = 124
	themePopupButtonHeight = 20
)

// themePopup is the frameless palette chooser opened by the "+" button.
type themePopup struct {
	app     *App
	dlg     *walk.Dialog
	buttons []*themeChoice
}

// themeChoice is one palette button. Each button is painted in its own theme
// so the list is also a live preview.
type themeChoice struct {
	app    *App
	cw     *walk.CustomWidget
	name   string
	pal    theme.Palette
	width  int
	height int
	onPick func(string)
}

func themePopupHeight() int {
	return themePopupPadding*2 + len(theme.Names)*themePopupRowHeight
}

// fillHex fills r with a solid colour. The brush is created and disposed per
// paint; the popup is short-lived and small, so caching is unnecessary.
func fillHex(canvas *walk.Canvas, hex string, r walk.Rectangle) error {
	b, err := walk.NewSolidColorBrush(walkColor(hex))
	if err != nil {
		return err
	}
	defer b.Dispose()
	return canvas.FillRectanglePixels(b, r)
}

func newThemeChoice(a *App, parent walk.Container, name string, pal theme.Palette, x, y, width, height int, onPick func(string)) (*themeChoice, error) {
	c := &themeChoice{
		app:    a,
		name:   name,
		pal:    pal,
		width:  width,
		height: height,
		onPick: onPick,
	}
	cw, err := walk.NewCustomWidgetPixels(parent, 0, c.paint)
	if err != nil {
		return nil, err
	}
	c.cw = cw
	place(cw, x, y, width, height)
	cw.MouseUp().Attach(func(px, py int, button walk.MouseButton) {
		if button != walk.LeftButton {
			return
		}
		dpi := cw.DPI()
		if px < 0 || py < 0 ||
			px >= walk.IntFrom96DPI(c.width, dpi) ||
			py >= walk.IntFrom96DPI(c.height, dpi) {
			return
		}
		if c.onPick != nil {
			// Defer closing the popup until the mouse message has been fully
			// handled; otherwise the clicked widget is destroyed from inside
			// its own handler.
			name := c.name
			c.app.runOnUI(func() { c.onPick(name) })
		}
	})
	return c, nil
}

func (c *themeChoice) paint(canvas *walk.Canvas, _ walk.Rectangle) error {
	dpi := canvas.DPI()
	bounds := walk.Rectangle{
		Width:  walk.IntFrom96DPI(c.width, dpi),
		Height: walk.IntFrom96DPI(c.height, dpi),
	}
	border := blendHex(c.pal.Background, c.pal.Foreground, 0.45)
	if err := fillHex(canvas, border, bounds); err != nil {
		return err
	}
	inner := walk.Rectangle{
		X:      1,
		Y:      1,
		Width:  bounds.Width - 2,
		Height: bounds.Height - 2,
	}
	if err := fillHex(canvas, c.pal.Background, inner); err != nil {
		return err
	}
	return canvas.DrawTextPixels(c.name, c.app.fonts.ui, walkColor(c.pal.Foreground), inner,
		walk.TextCenter|walk.TextVCenter|walk.TextSingleLine|walk.TextNoPrefix)
}

// showThemePopup opens (or reopens) the palette chooser next to the main
// window.
func (a *App) showThemePopup() {
	a.closeThemePopup()

	dlg, err := walk.NewDialogWithFixedSize(nil)
	if err != nil {
		return
	}
	dlg.SetTitle("Themes")
	stripWindowFrame(dlg)
	if err := dlg.SetOwner(a.mw); err != nil {
		dlg.Dispose()
		return
	}

	dpi := dlg.DPI()
	popupWidth := walk.IntFrom96DPI(themePopupWidth, dpi)
	popupHeight := walk.IntFrom96DPI(themePopupHeight(), dpi)
	root, err := a.initDialog(dlg, themePopupWidth, themePopupHeight())
	if err != nil {
		dlg.Dispose()
		return
	}

	popup := &themePopup{app: a, dlg: dlg}
	for i, name := range theme.Names {
		choice, cerr := newThemeChoice(a, root, name, theme.Get(name),
			themePopupPadding, themePopupPadding+i*themePopupRowHeight,
			themePopupButtonWidth, themePopupButtonHeight, a.pickTheme)
		if cerr != nil {
			dlg.Dispose()
			return
		}
		popup.buttons = append(popup.buttons, choice)
	}

	// Position to the right of the main window, falling back to the left side
	// when the screen edge is too close.
	mainBounds := a.mw.BoundsPixels()
	gap := walk.IntFrom96DPI(2, dpi)
	x := mainBounds.X + mainBounds.Width + gap
	y := mainBounds.Y + walk.IntFrom96DPI(bodyY, dpi)
	screenWidth := int(win.GetSystemMetrics(win.SM_CXSCREEN))
	screenHeight := int(win.GetSystemMetrics(win.SM_CYSCREEN))
	if x+popupWidth > screenWidth {
		x = mainBounds.X - popupWidth - gap
	}
	if x < 0 {
		x = 0
	}
	if y+popupHeight > screenHeight {
		y = screenHeight - popupHeight
	}
	if y < 0 {
		y = 0
	}
	if err := dlg.SetBoundsPixels(walk.Rectangle{
		X:      x,
		Y:      y,
		Width:  popupWidth,
		Height: popupHeight,
	}); err != nil {
		dlg.Dispose()
		return
	}

	// Deleting the popup synchronously from its own WM_ACTIVATE handler is
	// unsafe, so the close is deferred to the next main-loop iteration.
	dlg.Deactivating().Attach(func() { a.runOnUI(a.closeThemePopup) })
	a.popup = popup
	dlg.Show()
}

// pickTheme closes the popup before the palette change disposes the brushes
// the main window was using, then applies the new palette immediately.
func (a *App) pickTheme(name string) {
	a.closeThemePopup()
	a.setTheme(name)
}

// closeThemePopup closes the chooser if it is open.
func (a *App) closeThemePopup() {
	popup := a.popup
	if popup == nil {
		return
	}
	a.popup = nil
	if popup.dlg != nil && !popup.dlg.IsDisposed() {
		popup.dlg.Close(walk.DlgCmdNone)
	}
}
