package ui

import (
	"os"

	"github.com/ashtray01/pwdg/internal/win32"
	"github.com/lxn/walk"
	"github.com/lxn/win"
)

// appTitle is both the visible title bar caption and the window title.
const appTitle = "pwdg 27.2"

// titleBarState holds the mouse state used to drag the frameless window and to
// arm the close glyph. It is only touched from the UI goroutine.
type titleBarState struct {
	closeHover   bool
	closePressed bool
	dragging     bool
	dragStartX   int
	dragStartY   int
	windowStartX int
	windowStartY int
}

// buildWindow creates the frameless main window, paints its title bar and lays
// out the body. The window is not shown here; Run decides whether it starts
// visible or minimised.
func (a *App) buildWindow() error {
	mw, err := walk.NewMainWindow()
	if err != nil {
		return err
	}
	a.mw = mw

	// walk persists form bounds by default; the exact geometry is defined by
	// the spec, so disable it.
	mw.SetPersistent(false)
	mw.SetTitle(appTitle)

	// walk.MainWindow always creates a menu bar. An empty one would still
	// reserve non-client space, and the layout is measured from the client
	// origin, so detach it before sizing the window.
	win.SetMenu(mw.Handle(), 0)

	// There is no walk.SetSizable in this walk version (the task mentioned
	// one): a fixed-size form is a form without WS_THICKFRAME, which is what
	// stripWindowFrame below removes.
	stripWindowFrame(mw)

	// Default position and client size, in logical pixels scaled to the
	// window's current DPI.
	dpi := mw.DPI()
	if err := mw.SetBoundsPixels(walk.RectangleFrom96DPI(walk.Rectangle{
		X:      windowDefaultX,
		Y:      windowDefaultY,
		Width:  windowWidth,
		Height: windowHeight,
	}, dpi)); err != nil {
		return err
	}
	if err := mw.SetClientSizePixels(walk.SizeFrom96DPI(walk.Size{
		Width:  windowWidth,
		Height: windowHeight,
	}, dpi)); err != nil {
		return err
	}

	// The client composite is sized explicitly before any child is created; the
	// layout installed below only serves as a non-nil layout for walk's form
	// machinery and never moves the unmanaged root composite.
	dpi = mw.DPI()
	clientRect := walk.RectangleFrom96DPI(walk.Rectangle{
		Width:  windowWidth,
		Height: windowHeight,
	}, dpi)
	if cb := mw.AsContainerBase(); cb != nil {
		_ = cb.AsWidgetBase().SetBoundsPixels(clientRect)
	}

	// The window is fixed size; the limits are kept for completeness. walk only
	// enforces the minimum track size, but a frameless window has no resize
	// border, so the maximum cannot be reached anyway.
	_ = mw.SetMinMaxSize(
		walk.Size{Width: windowWidth, Height: windowMinHeight},
		walk.Size{Width: windowWidth, Height: windowMaxHeight},
	)

	// walk calls FormBase.startLayout unconditionally when a form is shown
	// (WM_WINDOWPOSCHANGED with SWP_SHOWWINDOW). With a nil layout that path
	// panics inside ContainerBase.CreateLayoutItem, so the form needs a real
	// layout. An empty zero-margin HBox is enough: its first child below is a
	// plain Composite with a nil layout, and walk's layout engine deliberately
	// skips nil-layout containers (createLayoutItemForWidgetWithContext
	// returns nil for them). Everything inside that root keeps the absolute
	// coordinates assigned with SetBoundsPixels.
	formLayout := walk.NewHBoxLayout()
	_ = formLayout.SetMargins(walk.Margins{})
	_ = formLayout.SetSpacing(0)
	if err := mw.SetLayout(formLayout); err != nil {
		return err
	}

	// The UI font is inherited by every native child created below.
	mw.SetFont(a.fonts.ui)

	// root is not managed by the form layout; it covers the full client area
	// and holds the title bar and the body with fixed positions.
	a.root, err = walk.NewComposite(mw)
	if err != nil {
		return err
	}
	a.root.SetName("root")
	place(a.root, 0, 0, windowWidth, windowHeight)
	a.watch(a.root)

	// Title bar: painted by hand at (0, 0, 185, 27).
	a.titleState = &titleBarState{}
	a.titleBar, err = walk.NewCustomWidgetPixels(a.root, 0, a.paintTitleBar)
	if err != nil {
		return err
	}
	place(a.titleBar, 0, 0, windowWidth, titleBarHeight)
	a.watch(a.titleBar)
	a.titleBar.MouseDown().Attach(a.onTitleBarMouseDown)
	a.titleBar.MouseMove().Attach(a.onTitleBarMouseMove)
	a.titleBar.MouseUp().Attach(a.onTitleBarMouseUp)

	if err := a.buildLayout(); err != nil {
		return err
	}

	// Alt+F4 and the taskbar close request are routed through the same hide
	// policy as the painted close glyph.
	mw.Closing().Attach(func(canceled *bool, _ walk.CloseReason) {
		a.mu.Lock()
		quitting := a.quitting
		hideToTray := a.HideToTray || a.HideRequested != nil
		a.mu.Unlock()
		if quitting || !hideToTray {
			return
		}
		*canceled = true
		a.reveal = false
		mw.Hide()
		if cb := a.HideRequested; cb != nil {
			cb()
		}
	})
	mw.Disposing().Attach(func() {
		a.mu.Lock()
		a.closed = true
		a.mu.Unlock()
	})

	// Keep the generated password out of screen captures where Windows allows
	// it. Failure is expected on older systems and is not an error.
	// PWDG_ALLOW_CAPTURE=1 disables the protection so documentation
	// screenshots can be taken.
	if os.Getenv("PWDG_ALLOW_CAPTURE") != "1" {
		win32.ExcludeFromCapture(uintptr(mw.Handle()))
	}

	return nil
}

// stripWindowFrame removes the caption, system menu and resize border so the
// window has no system frame at all. The caller owns the client area and paints
// the title bar itself.
func stripWindowFrame(w walk.Window) {
	hwnd := w.Handle()
	style := uint32(win.GetWindowLong(hwnd, win.GWL_STYLE))
	style &^= win.WS_CAPTION | win.WS_SYSMENU | win.WS_THICKFRAME |
		win.WS_MINIMIZEBOX | win.WS_MAXIMIZEBOX
	win.SetWindowLong(hwnd, win.GWL_STYLE, int32(style))
	win.SetWindowPos(hwnd, 0, 0, 0, 0, 0,
		win.SWP_FRAMECHANGED|win.SWP_NOMOVE|win.SWP_NOSIZE|win.SWP_NOZORDER|win.SWP_NOACTIVATE)
}

// closeButtonRect returns the close glyph rectangle in native pixels.
func closeButtonRect(dpi int) walk.Rectangle {
	return walk.RectangleFrom96DPI(walk.Rectangle{
		X:      closeButtonX,
		Y:      closeButtonY,
		Width:  closeButtonW,
		Height: closeButtonH,
	}, dpi)
}

func inCloseButton(x, y, dpi int) bool {
	r := closeButtonRect(dpi)
	return x >= r.X && y >= r.Y && x < r.X+r.Width && y < r.Y+r.Height
}

// paintTitleBar draws the fixed #333333 title bar, its caption and the close
// glyph. The title colour is always white, independently of the theme.
func (a *App) paintTitleBar(canvas *walk.Canvas, _ walk.Rectangle) error {
	dpi := canvas.DPI()
	bar := walk.Rectangle{
		Width:  walk.IntFrom96DPI(windowWidth, dpi),
		Height: walk.IntFrom96DPI(titleBarHeight, dpi),
	}
	if err := canvas.FillRectanglePixels(a.titleBrush, bar); err != nil {
		return err
	}

	closeRect := closeButtonRect(dpi)
	if a.titleState != nil && (a.titleState.closeHover || a.titleState.closePressed) {
		if err := canvas.FillRectanglePixels(a.closeHoverBrush, closeRect); err != nil {
			return err
		}
	}

	// The app icon sits at the left edge, the caption follows it. The drawing
	// rectangle is wide enough for the full string; the 83 px entry in the spec
	// table is the label's allocated width, not a hard clip.
	titleX := 8
	a.mu.Lock()
	titleIcon := a.titleIcon
	a.mu.Unlock()
	if titleIcon != nil {
		iconSize := walk.IntFrom96DPI(16, dpi)
		iconY := (bar.Height - iconSize) / 2
		if err := canvas.DrawImagePixels(titleIcon, walk.Point{
			X: walk.IntFrom96DPI(8, dpi),
			Y: iconY,
		}); err != nil {
			return err
		}
		titleX = 8 + 16 + 7
	}
	titleRect := walk.Rectangle{
		X:      walk.IntFrom96DPI(titleX, dpi),
		Width:  walk.IntFrom96DPI(closeButtonX-titleX, dpi),
		Height: bar.Height,
	}
	if err := canvas.DrawTextPixels(appTitle, a.fonts.title, walk.RGB(255, 255, 255), titleRect,
		walk.TextLeft|walk.TextVCenter|walk.TextSingleLine|walk.TextNoPrefix); err != nil {
		return err
	}
	return canvas.DrawTextPixels("\u2716", a.fonts.close, walk.RGB(255, 255, 255), closeRect,
		walk.TextCenter|walk.TextVCenter|walk.TextSingleLine|walk.TextNoPrefix)
}

// onTitleBarMouseDown starts either a window drag or arms the close glyph.
// walk captures the mouse for custom widgets on WM_LBUTTONDOWN and releases it
// on WM_LBUTTONUP, so drags and releases outside the widget are delivered here.
func (a *App) onTitleBarMouseDown(x, y int, button walk.MouseButton) {
	if button != walk.LeftButton || a.titleState == nil {
		return
	}
	if inCloseButton(x, y, a.titleBar.DPI()) {
		a.titleState.closePressed = true
		a.titleBar.Invalidate()
		return
	}

	var cursor win.POINT
	if !win.GetCursorPos(&cursor) {
		return
	}
	var bounds win.RECT
	if !win.GetWindowRect(a.mw.Handle(), &bounds) {
		return
	}
	a.titleState.dragging = true
	a.titleState.dragStartX = int(cursor.X)
	a.titleState.dragStartY = int(cursor.Y)
	a.titleState.windowStartX = int(bounds.Left)
	a.titleState.windowStartY = int(bounds.Top)
	a.dragging = true
}

// onTitleBarMouseMove drags the window with SetWindowPos while the title bar
// has mouse capture, and tracks the close glyph hover state otherwise.
func (a *App) onTitleBarMouseMove(x, y int, _ walk.MouseButton) {
	st := a.titleState
	if st == nil {
		return
	}
	if st.dragging {
		var cursor win.POINT
		if !win.GetCursorPos(&cursor) {
			return
		}
		nx := st.windowStartX + int(cursor.X) - st.dragStartX
		ny := st.windowStartY + int(cursor.Y) - st.dragStartY
		win.SetWindowPos(a.mw.Handle(), 0, int32(nx), int32(ny), 0, 0,
			win.SWP_NOSIZE|win.SWP_NOZORDER|win.SWP_NOACTIVATE)
		return
	}

	hover := inCloseButton(x, y, a.titleBar.DPI())
	if hover != st.closeHover {
		st.closeHover = hover
		_ = a.titleBar.Invalidate()
	}
}

// onTitleBarMouseUp finishes a drag or activates the close glyph.
func (a *App) onTitleBarMouseUp(x, y int, button walk.MouseButton) {
	st := a.titleState
	if st == nil || button != walk.LeftButton {
		return
	}
	if st.closePressed {
		st.closePressed = false
		_ = a.titleBar.Invalidate()
		if inCloseButton(x, y, a.titleBar.DPI()) {
			// Defer the close: hiding or destroying the main window from inside
			// a custom widget's mouse handler would destroy the widget while its
			// WndProc is still running.
			a.runOnUI(a.onCloseButton)
		}
	}
	if st.dragging {
		st.dragging = false
		a.dragging = false
	}
}
