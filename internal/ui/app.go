//go:build windows

package ui

import (
	"errors"
	"sync"
	"time"

	"github.com/ashtray01/pwdg/internal/config"
	"github.com/ashtray01/pwdg/internal/core"
	"github.com/ashtray01/pwdg/internal/platform"
	"github.com/ashtray01/pwdg/internal/theme"
	"github.com/lxn/walk"
)

const (
	// hoverThrottle limits how often moving the mouse regenerates the password.
	hoverThrottle = 150 * time.Millisecond
	// flashDuration is how long the password label stays in Palette.Success
	// after a copy.
	flashDuration = 900 * time.Millisecond
	// copyFreeze keeps the just-copied password on screen. While it lasts the
	// pointer moving over the window must not replace the password that is in
	// the clipboard.
	copyFreeze = 3 * time.Second
	// generateCooldown keeps an explicitly generated password on screen for a
	// while, so a stray mouse movement cannot overwrite what the user asked for.
	generateCooldown = 10 * time.Second
	// hiddenPassword is shown instead of the password when HideByDefault is
	// set. The spec spells the mask as exactly six bullets.
	hiddenPassword = "\u2022\u2022\u2022\u2022\u2022\u2022"
)

// App owns the main window and its state. Public methods may be called from a
// tray icon or a global hotkey goroutine; the password and the settings are
// protected by mu, and every widget operation is marshalled onto the UI
// goroutine with walk's Synchronize.
type App struct {
	mu  sync.Mutex
	cfg *config.Settings
	// host is the OS seam: clipboard, hotkey, tray, window and paths. The UI
	// never calls Win32 directly (see docs/design/PLATFORM-SEAM.md).
	host platform.Host
	// platformWin is the OS window behind mw, used for the effects walk does
	// not expose portably: capture exclusion, foreground and dragging.
	platformWin platform.Window
	password    string
	frozenUntil time.Time
	closed      bool

	pal theme.Palette
	br  *paletteBrushes

	mw         *walk.MainWindow
	root       *walk.Composite
	titleBar   *walk.CustomWidget
	titleState *titleBarState
	body       *walk.Composite

	lengthLabel *walk.Label
	slider      *walk.Slider

	charsBlock *walk.Composite
	checks     map[core.Class]*themedCheckBox

	entryBlock  *walk.Composite
	specialEdit *walk.LineEdit

	buttonsBlock   *walk.Composite
	generateButton *themedButton
	copyButton     *themedButton
	plusButton     *themedButton

	passwordView *walk.CustomWidget

	// titleIcon is painted at the left of the custom caption bar.
	titleIcon *walk.Icon

	controls []walk.Window

	contextMenu *walk.Menu
	popup       *themePopup

	fonts struct {
		ui            *walk.Font
		uiBold        *walk.Font
		title         *walk.Font
		close         *walk.Font
		check         *walk.Font
		plus          *walk.Font
		password      *walk.Font
		passwordLarge *walk.Font
	}

	titleBrush      walk.Brush
	closeHoverBrush walk.Brush

	// The fields below are only touched from the UI goroutine.
	reveal       bool
	flash        bool
	lastHover    time.Time
	sliderActive bool
	dragging     bool
	suppress     bool
}

// NewApp builds the frameless window and its controls. host supplies every OS
// capability; the caller owns cfg and observes later edits (theme, length,
// classes, ...) through the same pointer.
func NewApp(host platform.Host, cfg *config.Settings) (*App, error) {
	if host == nil {
		return nil, errors.New("ui: platform host is required")
	}
	if cfg == nil {
		defaults := config.Default()
		cfg = &defaults
	}
	normalizeSettings(cfg)

	a := &App{
		host:   host,
		cfg:    cfg,
		pal:    theme.Get(cfg.Theme),
		checks: make(map[core.Class]*themedCheckBox),
	}
	if err := a.initResources(); err != nil {
		return nil, err
	}
	if err := a.buildWindow(); err != nil {
		if a.mw != nil {
			a.mw.Dispose()
		}
		return nil, err
	}

	a.applyTheme()

	if err := a.buildContextMenu(); err != nil {
		a.mw.Dispose()
		return nil, err
	}
	if err := a.installShortcuts(); err != nil {
		a.mw.Dispose()
		return nil, err
	}
	a.installInputHandlers()

	a.regeneratePassword()
	a.refreshPasswordView()
	return a, nil
}

// initResources creates the fonts and the fixed title bar brushes.
func (a *App) initResources() error {
	var err error
	if a.fonts.ui, err = walk.NewFont("Segoe UI", 9, 0); err != nil {
		return err
	}
	if a.fonts.uiBold, err = walk.NewFont("Segoe UI", 9, walk.FontBold); err != nil {
		return err
	}
	if a.fonts.title, err = walk.NewFont("Segoe UI", 10, walk.FontBold); err != nil {
		return err
	}
	if a.fonts.close, err = walk.NewFont("Segoe UI Symbol", 9, walk.FontBold); err != nil {
		return err
	}
	if a.fonts.check, err = walk.NewFont("Segoe UI", 9, walk.FontBold); err != nil {
		return err
	}
	if a.fonts.plus, err = walk.NewFont("Segoe UI", 12, walk.FontBold); err != nil {
		return err
	}
	if a.fonts.password, err = walk.NewFont("Consolas", 10, walk.FontBold); err != nil {
		return err
	}
	if a.fonts.passwordLarge, err = walk.NewFont("Consolas", 14, walk.FontBold); err != nil {
		return err
	}

	// The title bar is always #333333 with white text, independent of theme.
	a.titleBrush = brush("#333333")
	a.closeHoverBrush = brush("#c42b1c")
	return nil
}

// Run starts the blocking message loop. When StartMinimized is set the window
// stays hidden and the owner's tray icon is the only entry point.
func (a *App) Run() error {
	a.mu.Lock()
	mw := a.mw
	startMinimized := a.cfg.StartMinimized
	a.mu.Unlock()
	if mw == nil {
		return errors.New("ui: main window is not initialised")
	}
	if !startMinimized {
		mw.Show()
		a.platformWin.Foreground()
	}
	mw.Run()
	a.mu.Lock()
	a.closed = true
	a.mu.Unlock()
	return nil
}

// Show brings the window back from the tray.
func (a *App) Show() {
	a.runOnUI(func() {
		if a.mw == nil || a.mw.IsDisposed() {
			return
		}
		a.mw.Show()
		a.platformWin.Foreground()
	})
}

// Hide sends the window to the tray without terminating the process.
func (a *App) Hide() {
	a.runOnUI(func() {
		a.mu.Lock()
		a.reveal = false
		a.mu.Unlock()
		if a.mw != nil && !a.mw.IsDisposed() {
			a.mw.Hide()
		}
	})
}

// CurrentPassword returns the password currently displayed by the window.
func (a *App) CurrentPassword() string {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.password
}

// GenerateAndCopy generates a fresh password and copies it, for the tray menu
// and the global hotkey. It does not change the window visibility.
func (a *App) GenerateAndCopy() {
	if !a.regeneratePassword() {
		return
	}
	a.blockHover(generateCooldown)
	a.runOnUI(a.refreshPasswordView)
	a.copyCurrentPassword()
}

// runOnUI marshals f onto the window's message loop.
func (a *App) runOnUI(f func()) {
	a.mu.Lock()
	mw := a.mw
	closed := a.closed
	a.mu.Unlock()
	if closed || mw == nil || mw.IsDisposed() {
		return
	}
	mw.Synchronize(f)
}

// watch remembers a widget so context menus and input handlers can be attached
// to every control after construction.
func (a *App) watch(w walk.Window) {
	if w != nil {
		a.controls = append(a.controls, w)
	}
}

// installInputHandlers wires the "anywhere in the window" gestures: hover
// regenerates (throttled) and the middle button generates.
func (a *App) installInputHandlers() {
	for _, w := range a.controls {
		if w == nil {
			continue
		}
		w.MouseMove().Attach(a.onHover)
		w.MouseDown().Attach(a.onGlobalMouseDown)
	}
	// The client composite is the empty background between and around controls.
	if cb := a.mw.AsContainerBase(); cb != nil {
		background := cb.AsWidgetBase()
		background.MouseMove().Attach(a.onHover)
		background.MouseDown().Attach(a.onGlobalMouseDown)
	}
}

// installShortcuts registers the window-local keyboard shortcuts. walk routes
// shortcut actions from the focused child up to the form, so they work while a
// native control (slider, entry, dialog) has focus.
func (a *App) installShortcuts() error {
	actions := a.mw.ShortcutActions()
	add := func(mods walk.Modifiers, key walk.Key, handler func()) error {
		action := walk.NewAction()
		if err := action.SetShortcut(walk.Shortcut{Modifiers: mods, Key: key}); err != nil {
			return err
		}
		action.Triggered().Attach(handler)
		return actions.Add(action)
	}
	if err := add(walk.ModControl, walk.KeyG, a.onGenerate); err != nil {
		return err
	}
	if err := add(walk.ModControl, walk.KeyC, a.onCopy); err != nil {
		return err
	}
	return add(0, walk.KeyEscape, a.onEscape)
}

func (a *App) onEscape() {
	a.Hide()
}

// policyLocked builds a core policy from the current settings. The caller must
// hold a.mu.
func (a *App) policyLocked() core.Policy {
	return core.Policy{
		Length: a.cfg.Length,
		Enabled: map[core.Class]bool{
			core.ClassUpper:   a.cfg.Upper,
			core.ClassLower:   a.cfg.Lower,
			core.ClassDigits:  a.cfg.Digits,
			core.ClassSpecial: a.cfg.Special,
		},
		SpecialChars:      a.cfg.SpecialChars,
		ExcludeLookalikes: a.cfg.ExcludeLookalikes,
	}
}

// regeneratePassword draws a new password from core. It reports whether a
// password was produced; an invalid class selection leaves the old one intact.
func (a *App) regeneratePassword() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	password, err := core.Generate(a.policyLocked())
	if err != nil {
		return false
	}
	a.password = password
	return true
}

func (a *App) refreshPasswordView() {
	if a.passwordView == nil || a.passwordView.IsDisposed() {
		return
	}
	_ = a.passwordView.Invalidate()
}

// copyCurrentPassword copies the displayed password, flashes the label and
// schedules the clipboard auto-clear.
func (a *App) copyCurrentPassword() {
	password := a.CurrentPassword()
	if password == "" {
		return
	}
	if err := a.host.Clipboard().SetSecret(password); err != nil {
		return
	}
	// Freeze the displayed password for a moment: the pointer is usually still
	// over the window right after the click, and hover regeneration would
	// otherwise replace the password that was just copied.
	a.blockHover(copyFreeze)
	a.flashPassword()

	ttl := a.clipboardTTL()
	if ttl <= 0 {
		return
	}
	// The deadline is passed into the clear so a timer that fires early — a
	// suspended machine waking up, a skewed wall clock — cannot wipe the
	// clipboard before the user was promised.
	deadline := time.Now().Add(time.Duration(ttl) * time.Second)
	time.AfterFunc(time.Duration(ttl)*time.Second, func() {
		a.host.Clipboard().ClearIfUnchanged(password, deadline)
	})
}

// flashPassword paints the label in Palette.Success for 900 ms.
func (a *App) flashPassword() {
	a.mu.Lock()
	a.flash = true
	a.mu.Unlock()
	a.runOnUI(a.refreshPasswordView)

	time.AfterFunc(flashDuration, func() {
		a.runOnUI(func() {
			a.mu.Lock()
			a.flash = false
			a.mu.Unlock()
			a.refreshPasswordView()
		})
	})
}

func (a *App) clipboardTTL() int {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.cfg.ClipboardTTLSeconds
}

// paintPassword renders the password row. It switches to Consolas 14 bold for
// eight-character passwords, masks the text when HideByDefault is active and
// uses the success colour while a copy is being acknowledged.
func (a *App) paintPassword(canvas *walk.Canvas, _ walk.Rectangle) error {
	dpi := canvas.DPI()
	bounds := walk.Rectangle{
		Width:  walk.IntFrom96DPI(passwordW, dpi),
		Height: walk.IntFrom96DPI(passwordH, dpi),
	}
	if err := canvas.FillRectanglePixels(a.br.bg, bounds); err != nil {
		return err
	}

	a.mu.Lock()
	password := a.password
	hidden := a.cfg.HideByDefault && !a.reveal
	flash := a.flash
	a.mu.Unlock()

	text := password
	if hidden && password != "" {
		text = hiddenPassword
	}
	font := a.fonts.password
	if len([]rune(password)) == 8 {
		font = a.fonts.passwordLarge
	}
	color := walkColor(a.pal.Foreground)
	if flash {
		color = walkColor(a.pal.Success)
	}
	return canvas.DrawTextPixels(text, font, color, bounds,
		walk.TextCenter|walk.TextVCenter|walk.TextSingleLine|walk.TextNoPrefix|walk.TextEndEllipsis)
}

func (a *App) onGenerate() {
	if a.regeneratePassword() {
		a.blockHover(generateCooldown)
		a.refreshPasswordView()
	}
}

// blockHover keeps the pointer from regenerating the password until d has
// elapsed. A longer pending block is never shortened.
func (a *App) blockHover(d time.Duration) {
	a.mu.Lock()
	until := time.Now().Add(d)
	if until.After(a.frozenUntil) {
		a.frozenUntil = until
	}
	a.mu.Unlock()
}

func (a *App) onCopy() {
	a.copyCurrentPassword()
}

// onHover regenerates the password while the pointer moves over the window,
// at most once per hoverThrottle. It is deliberately silent.
func (a *App) onHover(_, _ int, _ walk.MouseButton) {
	if a.dragging || a.sliderActive {
		return
	}
	a.mu.Lock()
	frozen := time.Now().Before(a.frozenUntil)
	a.mu.Unlock()
	if frozen {
		return
	}
	now := time.Now()
	if !a.lastHover.IsZero() && now.Sub(a.lastHover) < hoverThrottle {
		return
	}
	a.lastHover = now
	if a.regeneratePassword() {
		a.refreshPasswordView()
	}
}

func (a *App) onGlobalMouseDown(_, _ int, button walk.MouseButton) {
	if button == walk.MiddleButton {
		a.onGenerate()
	}
}

func (a *App) onPasswordMouseDown(_, _ int, button walk.MouseButton) {
	if button != walk.LeftButton {
		return
	}
	a.mu.Lock()
	a.reveal = true
	a.mu.Unlock()
	a.refreshPasswordView()
}

func (a *App) onPasswordMouseUp(_, _ int, button walk.MouseButton) {
	if button != walk.LeftButton {
		return
	}
	a.mu.Lock()
	a.reveal = false
	a.mu.Unlock()
	a.refreshPasswordView()
}

// onSliderValueChanged keeps the "Length: N" label in sync while the thumb is
// dragged. Generation waits for the release, as the legacy UI did.
func (a *App) onSliderValueChanged() {
	if a.suppress {
		return
	}
	length := a.slider.Value()
	if length < 8 {
		length = 8
	} else if length > 64 {
		length = 64
	}
	a.mu.Lock()
	a.cfg.Length = length
	a.mu.Unlock()
	a.lengthLabel.SetText(lengthText(length))

	if a.sliderActive {
		return
	}
	a.onGenerate()
	_ = a.saveSettings()
}

// onSliderCommitted is called when the left button is released over the slider.
func (a *App) onSliderCommitted() {
	if a.suppress {
		return
	}
	length := a.slider.Value()
	a.mu.Lock()
	a.cfg.Length = length
	a.mu.Unlock()
	a.lengthLabel.SetText(lengthText(length))
	a.onGenerate()
	_ = a.saveSettings()
}

func (a *App) onClassToggled(class core.Class, checked bool) {
	if a.suppress {
		return
	}
	a.mu.Lock()
	if !checked && enabledCount(a.cfg) <= 1 {
		a.mu.Unlock()
		if check := a.checks[class]; check != nil {
			check.setChecked(true)
		}
		return
	}
	setClassEnabled(a.cfg, class, checked)
	a.mu.Unlock()

	a.onGenerate()
	_ = a.saveSettings()
}

func (a *App) onSpecialTextChanged() {
	if a.suppress {
		return
	}
	a.mu.Lock()
	a.cfg.SpecialChars = a.specialEdit.Text()
	special := a.cfg.Special
	a.mu.Unlock()
	if special {
		a.onGenerate()
	}
}

// onCloseButton implements the ✖ policy: close the window and end the process.
// Hiding to the tray is a separate gesture (Esc, or Show/Hide in the tray menu),
// so the close glyph always behaves like closing an ordinary application.
func (a *App) onCloseButton() {
	a.exit()
}

// exit terminates the process by closing the main form. Run returns once the
// form is disposed, which lets main remove the tray icon and unregister the
// hotkey before the process exits.
func (a *App) exit() {
	a.mu.Lock()
	mw := a.mw
	a.mu.Unlock()
	if mw != nil && !mw.IsDisposed() {
		_ = mw.Close()
	}
}

// applyTheme rebuilds the palette brushes and repaints every control. The new
// brushes are installed before the old ones are disposed.
func (a *App) applyTheme() {
	a.mu.Lock()
	name := a.cfg.Theme
	a.mu.Unlock()

	pal := theme.Get(name)
	brushes := newPaletteBrushes(pal)
	old := a.br
	a.pal = pal
	a.br = brushes

	if a.mw != nil {
		a.mw.SetBackground(brushes.bg)
	}
	if a.body != nil {
		a.body.SetBackground(brushes.bg)
	}
	if a.specialEdit != nil {
		a.specialEdit.SetBackground(brushes.entry)
		a.specialEdit.SetTextColor(walkColor(pal.EntryFG))
	}
	if a.slider != nil {
		a.slider.SetBackground(brushes.bg)
	}
	if a.lengthLabel != nil {
		a.lengthLabel.SetTextColor(walkColor(pal.Foreground))
	}
	if a.titleBar != nil {
		_ = a.titleBar.Invalidate()
	}
	for _, w := range a.controls {
		if w != nil && !w.IsDisposed() {
			_ = w.Invalidate()
		}
	}
	if a.mw != nil && !a.mw.IsDisposed() {
		_ = a.mw.Invalidate()
	}

	if old != nil {
		old.dispose()
	}
}

// setTheme applies a named theme immediately and persists the choice.
func (a *App) setTheme(name string) {
	if !isThemeName(name) {
		return
	}
	a.mu.Lock()
	a.cfg.Theme = name
	a.mu.Unlock()
	a.applyTheme()
	_ = a.saveSettings()
}

func (a *App) settingsSnapshot() config.Settings {
	a.mu.Lock()
	defer a.mu.Unlock()
	return *a.cfg
}

// applySettings adopts a whole settings value, which is what the Settings
// dialog produces, and refreshes every control from it.
func (a *App) applySettings(next config.Settings) {
	a.mu.Lock()
	themeChanged := a.cfg.Theme != next.Theme
	*a.cfg = next
	a.mu.Unlock()

	if themeChanged {
		a.applyTheme()
	}

	a.suppress = true
	if a.slider != nil {
		a.slider.SetValue(next.Length)
	}
	if a.specialEdit != nil && a.specialEdit.Text() != next.SpecialChars {
		_ = a.specialEdit.SetText(next.SpecialChars)
	}
	for class, check := range a.checks {
		check.setChecked(enabledIn(next, class))
	}
	a.suppress = false

	if a.lengthLabel != nil {
		a.lengthLabel.SetText(lengthText(next.Length))
	}
	a.onGenerate()
}

func (a *App) saveSettings() error {
	a.mu.Lock()
	cfg := *a.cfg
	a.mu.Unlock()
	return cfg.Save()
}

// normalizeSettings repairs zero values that would otherwise produce an
// unusable window. It mirrors config.normalize without changing the shared
// config package.
func normalizeSettings(cfg *config.Settings) {
	if cfg.Length < 8 {
		cfg.Length = 8
	}
	if cfg.Length > 64 {
		cfg.Length = 64
	}
	if cfg.SpecialChars == "" {
		cfg.SpecialChars = config.Default().SpecialChars
	}
	if cfg.ClipboardTTLSeconds < 1 {
		cfg.ClipboardTTLSeconds = 30
	}
	if cfg.Theme == "" || !isThemeName(cfg.Theme) {
		cfg.Theme = "Dark"
	}
	if !cfg.Upper && !cfg.Lower && !cfg.Digits && !cfg.Special {
		cfg.Upper, cfg.Lower, cfg.Digits = true, true, true
	}
}

func isThemeName(name string) bool {
	for _, candidate := range theme.Names {
		if candidate == name {
			return true
		}
	}
	return false
}

func enabledIn(s config.Settings, c core.Class) bool {
	switch c {
	case core.ClassUpper:
		return s.Upper
	case core.ClassLower:
		return s.Lower
	case core.ClassDigits:
		return s.Digits
	case core.ClassSpecial:
		return s.Special
	}
	return false
}

func setClassEnabled(s *config.Settings, c core.Class, enabled bool) {
	switch c {
	case core.ClassUpper:
		s.Upper = enabled
	case core.ClassLower:
		s.Lower = enabled
	case core.ClassDigits:
		s.Digits = enabled
	case core.ClassSpecial:
		s.Special = enabled
	}
}

func enabledCount(s *config.Settings) int {
	count := 0
	for _, class := range core.AllClasses {
		if enabledIn(*s, class) {
			count++
		}
	}
	return count
}

func (a *App) classEnabled(c core.Class) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return enabledIn(*a.cfg, c)
}
