//go:build windows

package ui

import (
	"fmt"
	"math"

	"github.com/ashtray01/pwdg/internal/core"
	"github.com/ashtray01/pwdg/internal/theme"
	"github.com/lxn/walk"
)

// Geometry constants from SPEC section 2, all in logical pixels at 96 DPI.
//
// The main window is frameless, so its outer and client rectangles coincide.
// "body" below is the composite at (10, 37) that holds every interactive
// control. Coordinates inside the character, entry and button blocks are
// relative to those blocks, exactly like the tables in the specification.
const (
	windowWidth     = 185
	windowHeight    = 280
	windowMinHeight = 250
	windowMaxHeight = 500
	windowDefaultX  = 200
	windowDefaultY  = 200

	titleBarHeight = 27

	closeButtonX = 159
	closeButtonY = 1
	closeButtonW = 26
	closeButtonH = 25

	bodyX = 10
	bodyY = 37
	bodyW = 165
	bodyH = 233

	lengthLabelX = 53
	lengthLabelY = 5
	lengthLabelW = 59
	lengthLabelH = 19

	sliderX = 0
	sliderY = 24
	sliderW = 165
	sliderH = 16

	charsBlockX = 0
	charsBlockY = 50
	charsBlockW = 165
	charsBlockH = 42

	entryBlockX = 0
	entryBlockY = 100
	entryBlockW = 165
	entryBlockH = 31

	buttonsBlockX = 0
	buttonsBlockY = 141
	buttonsBlockW = 165
	buttonsBlockH = 31

	passwordX = 0
	passwordY = 187
	passwordW = 165
	passwordH = 21

	checkboxHeight = 21
)

// place positions w with absolute coordinates measured in logical pixels at
// 96 DPI. SetBoundsPixels expects native pixels, so the rectangle is scaled by
// the control's current DPI. Using pixels keeps the layout independent from
// walk's layout engine: every container involved has a nil layout.
func place(w walk.Window, x, y, width, height int) {
	dpi := w.DPI()
	_ = w.SetBoundsPixels(walk.RectangleFrom96DPI(walk.Rectangle{
		X:      x,
		Y:      y,
		Width:  width,
		Height: height,
	}, dpi))
}

// walkColor converts a "#rrggbb" theme colour into a walk.Color.
func walkColor(hex string) walk.Color {
	r, g, b := theme.RGB(hex)
	return walk.RGB(r, g, b)
}

// blendHex mixes two "#rrggbb" colours; t=0 yields base, t=1 yields other.
func blendHex(base, other string, t float64) string {
	br, bg, bb := theme.RGB(base)
	or, og, ob := theme.RGB(other)
	mix := func(a, b uint8) uint8 {
		return uint8(math.Round(float64(a)*(1-t) + float64(b)*t))
	}
	return fmt.Sprintf("#%02x%02x%02x", mix(br, or), mix(bg, og), mix(bb, ob))
}

// brush creates a solid brush, falling back to a null brush on the (practically
// impossible) GDI failure so painting can never dereference a nil brush.
func brush(hex string) walk.Brush {
	b, err := walk.NewSolidColorBrush(walkColor(hex))
	if err != nil {
		return walk.NullBrush()
	}
	return b
}

// paletteBrushes caches the brushes derived from one theme palette. They are
// rebuilt when the theme changes and disposed after the widgets have been
// pointed at the replacements.
type paletteBrushes struct {
	bg            walk.Brush
	entry         walk.Brush
	button        walk.Brush
	buttonPressed walk.Brush
	border        walk.Brush
	success       walk.Brush
}

func newPaletteBrushes(p theme.Palette) *paletteBrushes {
	return &paletteBrushes{
		bg:            brush(p.Background),
		entry:         brush(p.EntryBG),
		button:        brush(p.ButtonBG),
		buttonPressed: brush(blendHex(p.ButtonBG, p.Foreground, 0.18)),
		border:        brush(blendHex(p.ButtonBG, p.Foreground, 0.45)),
		success:       brush(p.Success),
	}
}

func (pb *paletteBrushes) dispose() {
	if pb == nil {
		return
	}
	for _, b := range []walk.Brush{pb.bg, pb.entry, pb.button, pb.buttonPressed, pb.border, pb.success} {
		if b != nil {
			b.Dispose()
		}
	}
}

// strokeRect draws a t-pixel border inside r using b.
func strokeRect(canvas *walk.Canvas, b walk.Brush, r walk.Rectangle, t int) error {
	if t <= 0 || r.Width <= 0 || r.Height <= 0 {
		return nil
	}
	rects := []walk.Rectangle{
		{X: r.X, Y: r.Y, Width: r.Width, Height: t},
		{X: r.X, Y: r.Y + r.Height - t, Width: r.Width, Height: t},
		{X: r.X, Y: r.Y, Width: t, Height: r.Height},
		{X: r.X + r.Width - t, Y: r.Y, Width: t, Height: r.Height},
	}
	for _, rect := range rects {
		if err := canvas.FillRectanglePixels(b, rect); err != nil {
			return err
		}
	}
	return nil
}

// themedButton is a custom-painted push button. Native walk buttons ignore the
// theme palette (their text stays dark on a dark background), so the main
// window paints its own buttons to keep every palette readable.
type themedButton struct {
	app     *App
	cw      *walk.CustomWidget
	text    string
	font    *walk.Font
	width   int
	height  int
	pressed bool
	onClick func()
}

func newThemedButton(a *App, parent walk.Container, text string, font *walk.Font, x, y, width, height int, onClick func()) (*themedButton, error) {
	b := &themedButton{
		app:     a,
		text:    text,
		font:    font,
		width:   width,
		height:  height,
		onClick: onClick,
	}
	cw, err := walk.NewCustomWidgetPixels(parent, 0, b.paint)
	if err != nil {
		return nil, err
	}
	b.cw = cw
	place(cw, x, y, width, height)

	cw.MouseDown().Attach(func(_, _ int, button walk.MouseButton) {
		if button != walk.LeftButton {
			return
		}
		b.pressed = true
		_ = cw.Invalidate()
	})
	cw.MouseUp().Attach(func(x, y int, button walk.MouseButton) {
		if button != walk.LeftButton || !b.pressed {
			return
		}
		b.pressed = false
		_ = cw.Invalidate()
		if b.hit(x, y) && b.onClick != nil {
			b.onClick()
		}
	})
	return b, nil
}

func (b *themedButton) hit(x, y int) bool {
	dpi := b.cw.DPI()
	return x >= 0 && y >= 0 &&
		x < walk.IntFrom96DPI(b.width, dpi) &&
		y < walk.IntFrom96DPI(b.height, dpi)
}

func (b *themedButton) invalidate() {
	if b != nil && b.cw != nil {
		_ = b.cw.Invalidate()
	}
}

func (b *themedButton) paint(canvas *walk.Canvas, _ walk.Rectangle) error {
	dpi := canvas.DPI()
	r := walk.Rectangle{
		Width:  walk.IntFrom96DPI(b.width, dpi),
		Height: walk.IntFrom96DPI(b.height, dpi),
	}
	bg := b.app.br.button
	if b.pressed {
		bg = b.app.br.buttonPressed
	}
	if err := canvas.FillRectanglePixels(bg, r); err != nil {
		return err
	}
	if err := strokeRect(canvas, b.app.br.border, r, walk.IntFrom96DPI(1, dpi)); err != nil {
		return err
	}
	return canvas.DrawTextPixels(b.text, b.font, walkColor(b.app.pal.ButtonFG), r,
		walk.TextCenter|walk.TextVCenter|walk.TextSingleLine|walk.TextNoPrefix)
}

// themedCheckBox is a custom-painted check box. Like themedButton it exists so
// the label colour follows the palette on dark themes.
type themedCheckBox struct {
	app      *App
	cw       *walk.CustomWidget
	label    string
	checked  bool
	width    int
	height   int
	onToggle func(bool)
}

func newThemedCheckBox(a *App, parent walk.Container, label string, x, y, width, height int, onToggle func(bool)) (*themedCheckBox, error) {
	b := &themedCheckBox{
		app:      a,
		label:    label,
		width:    width,
		height:   height,
		onToggle: onToggle,
	}
	cw, err := walk.NewCustomWidgetPixels(parent, 0, b.paint)
	if err != nil {
		return nil, err
	}
	b.cw = cw
	place(cw, x, y, width, height)

	cw.MouseUp().Attach(func(x, y int, button walk.MouseButton) {
		if button != walk.LeftButton || !b.hit(x, y) {
			return
		}
		b.checked = !b.checked
		_ = cw.Invalidate()
		if b.onToggle != nil {
			b.onToggle(b.checked)
		}
	})
	return b, nil
}

func (b *themedCheckBox) hit(x, y int) bool {
	dpi := b.cw.DPI()
	return x >= 0 && y >= 0 &&
		x < walk.IntFrom96DPI(b.width, dpi) &&
		y < walk.IntFrom96DPI(b.height, dpi)
}

// setChecked updates the visual state without invoking the toggle callback.
func (b *themedCheckBox) setChecked(checked bool) {
	if b == nil || b.checked == checked {
		return
	}
	b.checked = checked
	b.invalidate()
}

func (b *themedCheckBox) invalidate() {
	if b != nil && b.cw != nil {
		_ = b.cw.Invalidate()
	}
}

func (b *themedCheckBox) paint(canvas *walk.Canvas, _ walk.Rectangle) error {
	dpi := canvas.DPI()
	w := walk.IntFrom96DPI(b.width, dpi)
	h := walk.IntFrom96DPI(b.height, dpi)
	if err := canvas.FillRectanglePixels(b.app.br.bg, walk.Rectangle{Width: w, Height: h}); err != nil {
		return err
	}

	boxSize := walk.IntFrom96DPI(13, dpi)
	box := walk.Rectangle{
		X:      0,
		Y:      (h - boxSize) / 2,
		Width:  boxSize,
		Height: boxSize,
	}
	if err := canvas.FillRectanglePixels(b.app.br.border, box); err != nil {
		return err
	}
	inner := walk.Rectangle{
		X:      box.X + 1,
		Y:      box.Y + 1,
		Width:  box.Width - 2,
		Height: box.Height - 2,
	}
	if err := canvas.FillRectanglePixels(b.app.br.entry, inner); err != nil {
		return err
	}
	if b.checked {
		if err := canvas.FillRectanglePixels(b.app.br.success, inner); err != nil {
			return err
		}
		if err := canvas.DrawTextPixels("\u2713", b.app.fonts.check, walk.RGB(255, 255, 255), inner,
			walk.TextCenter|walk.TextVCenter|walk.TextSingleLine|walk.TextNoPrefix); err != nil {
			return err
		}
	}

	text := walk.Rectangle{
		X:      box.Width + walk.IntFrom96DPI(4, dpi),
		Width:  w - box.Width - walk.IntFrom96DPI(4, dpi),
		Height: h,
	}
	return canvas.DrawTextPixels(b.label, b.app.fonts.ui, walkColor(b.app.pal.Foreground), text,
		walk.TextLeft|walk.TextVCenter|walk.TextSingleLine|walk.TextNoPrefix|walk.TextEndEllipsis)
}

// checkBoxRect returns the rectangle of a class check box relative to the
// character block, taken from the SPEC table.
func checkBoxRect(c core.Class) (x, y, width, height int) {
	switch c {
	case core.ClassUpper:
		return 0, 0, 41, checkboxHeight
	case core.ClassLower:
		return 41, 0, 37, checkboxHeight
	case core.ClassDigits:
		return 0, 21, 38, checkboxHeight
	case core.ClassSpecial:
		return 41, 21, 58, checkboxHeight
	}
	return 0, 0, 0, 0
}

func lengthText(n int) string {
	return "Length: " + fmt.Sprint(n)
}

// buildLayout creates the body composite and every control inside it using
// absolute coordinates only. The body and its blocks all have a nil layout;
// the form's dummy layout never touches the unmanaged root, so composites with
// a nil layout paint their children normally and every child is positioned with
// SetBoundsPixels, which is what the legacy Tk place() layout requires.
func (a *App) buildLayout() error {
	var err error

	a.body, err = walk.NewComposite(a.root)
	if err != nil {
		return err
	}
	a.body.SetName("body")
	place(a.body, bodyX, bodyY, bodyW, bodyH)
	a.watch(a.body)

	// Length label (53, 5) and slider (0, 24).
	a.lengthLabel, err = walk.NewLabel(a.body)
	if err != nil {
		return err
	}
	a.lengthLabel.SetTextAlignment(walk.AlignCenter)
	a.lengthLabel.SetText(lengthText(a.cfg.Length))
	place(a.lengthLabel, lengthLabelX, lengthLabelY, lengthLabelW, lengthLabelH)
	a.watch(a.lengthLabel)

	a.slider, err = walk.NewSliderWithCfg(a.body, &walk.SliderCfg{
		Orientation:    walk.Horizontal,
		ToolTipsHidden: true,
	})
	if err != nil {
		return err
	}
	a.slider.SetRange(8, 64)
	a.slider.SetLineSize(1)
	a.slider.SetPageSize(8)
	a.slider.SetTracking(true)
	a.slider.SetValue(a.cfg.Length)
	place(a.slider, sliderX, sliderY, sliderW, sliderH)
	a.watch(a.slider)
	a.slider.ValueChanged().Attach(a.onSliderValueChanged)
	a.slider.MouseDown().Attach(func(_, _ int, button walk.MouseButton) {
		if button == walk.LeftButton {
			a.sliderActive = true
		}
	})
	a.slider.MouseUp().Attach(func(_, _ int, button walk.MouseButton) {
		if button == walk.LeftButton {
			a.sliderActive = false
			a.onSliderCommitted()
		}
	})

	// Character class check boxes at block coordinates (0, 50).
	a.charsBlock, err = walk.NewComposite(a.body)
	if err != nil {
		return err
	}
	a.charsBlock.SetName("chars")
	place(a.charsBlock, charsBlockX, charsBlockY, charsBlockW, charsBlockH)
	a.watch(a.charsBlock)

	a.checks = make(map[core.Class]*themedCheckBox, len(core.AllClasses))
	for _, class := range core.AllClasses {
		class := class
		x, y, width, height := checkBoxRect(class)
		check, cerr := newThemedCheckBox(a, a.charsBlock, class.Name(), x, y, width, height,
			func(checked bool) { a.onClassToggled(class, checked) })
		if cerr != nil {
			return cerr
		}
		check.setChecked(a.classEnabled(class))
		a.checks[class] = check
		a.watch(check.cw)
	}

	// Special character entry and the theme "+" button at (0, 100).
	a.entryBlock, err = walk.NewComposite(a.body)
	if err != nil {
		return err
	}
	a.entryBlock.SetName("entry")
	place(a.entryBlock, entryBlockX, entryBlockY, entryBlockW, entryBlockH)
	a.watch(a.entryBlock)

	a.specialEdit, err = walk.NewLineEdit(a.entryBlock)
	if err != nil {
		return err
	}
	a.specialEdit.SetMaxLength(128)
	a.specialEdit.SetText(a.cfg.SpecialChars)
	place(a.specialEdit, 0, 5, 132, 21)
	a.watch(a.specialEdit)
	a.specialEdit.TextChanged().Attach(a.onSpecialTextChanged)
	a.specialEdit.EditingFinished().Attach(func() { _ = a.saveSettings() })

	a.plusButton, err = newThemedButton(a, a.entryBlock, "+", a.fonts.plus, 137, 0, 28, 31, a.showThemePopup)
	if err != nil {
		return err
	}
	a.watch(a.plusButton.cw)

	// Generate and Copy buttons at (0, 141).
	a.buttonsBlock, err = walk.NewComposite(a.body)
	if err != nil {
		return err
	}
	a.buttonsBlock.SetName("buttons")
	place(a.buttonsBlock, buttonsBlockX, buttonsBlockY, buttonsBlockW, buttonsBlockH)
	a.watch(a.buttonsBlock)

	a.generateButton, err = newThemedButton(a, a.buttonsBlock, "Generate", a.fonts.ui, 0, 0, 82, 31, a.onGenerate)
	if err != nil {
		return err
	}
	a.watch(a.generateButton.cw)

	a.copyButton, err = newThemedButton(a, a.buttonsBlock, "Copy", a.fonts.ui, 84, 0, 81, 31, a.onCopy)
	if err != nil {
		return err
	}
	a.watch(a.copyButton.cw)

	// Password display at (0, 187).
	a.passwordView, err = walk.NewCustomWidgetPixels(a.body, 0, a.paintPassword)
	if err != nil {
		return err
	}
	place(a.passwordView, passwordX, passwordY, passwordW, passwordH)
	a.watch(a.passwordView)
	a.passwordView.MouseDown().Attach(a.onPasswordMouseDown)
	a.passwordView.MouseUp().Attach(a.onPasswordMouseUp)

	return nil
}
