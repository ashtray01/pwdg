package ui

import (
	"fmt"

	"github.com/ashtray01/pwdg/internal/config"
	"github.com/ashtray01/pwdg/internal/core"
	"github.com/ashtray01/pwdg/internal/theme"
	"github.com/ashtray01/pwdg/internal/win32"
	"github.com/lxn/walk"
)

// tonAddress is the donation address shown by the Fun window. It is plain text:
// the window never opens a browser and contains no hyperlinks.
const tonAddress = "UQAF9v0sQRrfde0MBH1SMQ9VJYNvi9R5yf5DXEgAkJYd0X6v"

// funText is the Russian joke shown by the Fun window. The UI itself is in
// English; the joke window is explicitly allowed to be in Russian.
const funText = "ВНИМАНИЕ! Ваш компьютер заражён вирусом pwdg.\n\n" +
	"Вирус ничего не крадёт — он просто очень хочет есть.\n" +
	"Если вам не жалко разработчика, отправьте ему немного TON:\n\n" +
	tonAddress + "\n\n" +
	"Клик по этому тексту копирует адрес в буфер обмена.\n" +
	"Браузер не откроется: ссылок здесь нет."

// initDialog gives a fresh dialog a fixed client size and returns an
// unmanaged root composite that holds every control at absolute coordinates.
//
// walk's Dialog.Show calls FormBase.startLayout unconditionally, and that
// panics when the dialog's client composite has no layout. A zero-margin HBox
// is installed to satisfy the layout engine; its only child is the root
// composite, whose own layout is nil, so walk's layout engine skips it
// (createLayoutItemForWidgetWithContext returns nil for nil-layout
// containers). The root is sized by hand instead. The dialog's minimum outer
// size is pinned to the current outer size, because Dialog.Show otherwise
// derives the window size from the layout's (empty) minimum size and would
// collapse the dialog.
func (a *App) initDialog(dlg *walk.Dialog, width, height int) (*walk.Composite, error) {
	dlg.SetFont(a.fonts.ui)

	formLayout := walk.NewHBoxLayout()
	_ = formLayout.SetMargins(walk.Margins{})
	_ = formLayout.SetSpacing(0)
	if err := dlg.SetLayout(formLayout); err != nil {
		return nil, err
	}

	dpi := dlg.DPI()
	clientWidth := walk.IntFrom96DPI(width, dpi)
	clientHeight := walk.IntFrom96DPI(height, dpi)
	if err := dlg.SetClientSizePixels(walk.Size{Width: clientWidth, Height: clientHeight}); err != nil {
		return nil, err
	}
	if cb := dlg.AsContainerBase(); cb != nil {
		_ = cb.AsWidgetBase().SetBoundsPixels(walk.Rectangle{
			Width:  clientWidth,
			Height: clientHeight,
		})
	}
	// Keep Dialog.Show from resizing the dialog to the empty layout minimum.
	outer := dlg.SizePixels()
	_ = dlg.SetMinMaxSize(walk.SizeTo96DPI(outer, dpi), walk.Size{})

	root, err := walk.NewComposite(dlg)
	if err != nil {
		return nil, err
	}
	root.SetName("dialogRoot")
	place(root, 0, 0, width, height)
	return root, nil
}

func addDialogLabel(parent walk.Container, text string, x, y, width, height int) (*walk.Label, error) {
	label, err := walk.NewLabel(parent)
	if err != nil {
		return nil, err
	}
	label.SetText(text)
	place(label, x, y, width, height)
	return label, nil
}

func addDialogCheckBox(parent walk.Container, text string, checked bool, x, y, width, height int) (*walk.CheckBox, error) {
	box, err := walk.NewCheckBox(parent)
	if err != nil {
		return nil, err
	}
	box.SetText(text)
	box.SetChecked(checked)
	place(box, x, y, width, height)
	return box, nil
}

// showSettingsDialog opens the modal Settings dialog. It saves the settings and
// applies them to the main window when OK is pressed.
func (a *App) showSettingsDialog() {
	dlg, err := a.newSettingsDialog()
	if err != nil {
		if a.mw != nil && !a.mw.IsDisposed() {
			walk.MsgBox(a.mw, "Settings", err.Error(), walk.MsgBoxIconError|walk.MsgBoxOK)
		}
		return
	}
	dlg.Run()
}

func (a *App) newSettingsDialog() (*walk.Dialog, error) {
	current := a.settingsSnapshot()

	dlg, err := walk.NewDialogWithFixedSize(a.mw)
	if err != nil {
		return nil, err
	}
	dlg.SetTitle("Settings")
	root, err := a.initDialog(dlg, 340, 414)
	if err != nil {
		dlg.Dispose()
		return nil, err
	}

	// Theme.
	if _, err := addDialogLabel(root, "Theme", 12, 14, 70, 20); err != nil {
		dlg.Dispose()
		return nil, err
	}
	themeCombo, err := walk.NewComboBox(root)
	if err != nil {
		dlg.Dispose()
		return nil, err
	}
	if err := themeCombo.SetModel(theme.Names); err != nil {
		dlg.Dispose()
		return nil, err
	}
	_ = themeCombo.SetCurrentIndex(themeIndex(current.Theme))
	place(themeCombo, 92, 12, 236, 24)

	// Length.
	if _, err := addDialogLabel(root, "Length", 12, 48, 70, 20); err != nil {
		dlg.Dispose()
		return nil, err
	}
	lengthEdit, err := walk.NewNumberEdit(root)
	if err != nil {
		dlg.Dispose()
		return nil, err
	}
	lengthEdit.SetRange(8, 64)
	_ = lengthEdit.SetDecimals(0)
	_ = lengthEdit.SetIncrement(1)
	_ = lengthEdit.SetValue(float64(current.Length))
	place(lengthEdit, 92, 46, 80, 24)
	if _, err := addDialogLabel(root, "characters", 180, 48, 120, 20); err != nil {
		dlg.Dispose()
		return nil, err
	}

	// Character classes.
	if _, err := addDialogLabel(root, "Character classes", 12, 78, 300, 20); err != nil {
		dlg.Dispose()
		return nil, err
	}
	upperCheck, err := addDialogCheckBox(root, "A-Z", current.Upper, 12, 100, 100, 21)
	if err != nil {
		dlg.Dispose()
		return nil, err
	}
	lowerCheck, err := addDialogCheckBox(root, "a-z", current.Lower, 120, 100, 100, 21)
	if err != nil {
		dlg.Dispose()
		return nil, err
	}
	digitsCheck, err := addDialogCheckBox(root, "0-9", current.Digits, 12, 122, 100, 21)
	if err != nil {
		dlg.Dispose()
		return nil, err
	}
	specialCheck, err := addDialogCheckBox(root, "Special", current.Special, 120, 122, 100, 21)
	if err != nil {
		dlg.Dispose()
		return nil, err
	}
	excludeCheck, err := addDialogCheckBox(root, "Exclude lookalike characters", current.ExcludeLookalikes, 12, 200, 300, 21)
	if err != nil {
		dlg.Dispose()
		return nil, err
	}

	// Special characters.
	if _, err := addDialogLabel(root, "Special characters", 12, 150, 300, 20); err != nil {
		dlg.Dispose()
		return nil, err
	}
	specialEdit, err := walk.NewLineEdit(root)
	if err != nil {
		dlg.Dispose()
		return nil, err
	}
	specialEdit.SetMaxLength(128)
	specialEdit.SetText(current.SpecialChars)
	place(specialEdit, 12, 170, 316, 22)

	// Clipboard auto-clear delay.
	if _, err := addDialogLabel(root, "Clear clipboard after", 12, 228, 170, 20); err != nil {
		dlg.Dispose()
		return nil, err
	}
	ttlEdit, err := walk.NewNumberEdit(root)
	if err != nil {
		dlg.Dispose()
		return nil, err
	}
	ttlEdit.SetRange(1, 3600)
	_ = ttlEdit.SetDecimals(0)
	_ = ttlEdit.SetIncrement(1)
	_ = ttlEdit.SetValue(float64(current.ClipboardTTLSeconds))
	place(ttlEdit, 190, 226, 70, 24)
	if _, err := addDialogLabel(root, "seconds", 268, 228, 60, 20); err != nil {
		dlg.Dispose()
		return nil, err
	}

	hideCheck, err := addDialogCheckBox(root, "Hide password by default", current.HideByDefault, 12, 258, 300, 21)
	if err != nil {
		dlg.Dispose()
		return nil, err
	}
	startCheck, err := addDialogCheckBox(root, "Start minimized in tray", current.StartMinimized, 12, 280, 300, 21)
	if err != nil {
		dlg.Dispose()
		return nil, err
	}

	// Live entropy readout.
	entropyLabel, err := addDialogLabel(root, "Entropy: 0.0 bits", 12, 308, 316, 22)
	if err != nil {
		dlg.Dispose()
		return nil, err
	}
	updateEntropy := func() {
		bits := 0.0
		length := int(lengthEdit.Value())
		if length >= 8 && (upperCheck.Checked() || lowerCheck.Checked() ||
			digitsCheck.Checked() || specialCheck.Checked()) &&
			(!specialCheck.Checked() || specialEdit.Text() != "") {
			policy := core.Policy{
				Length: length,
				Enabled: map[core.Class]bool{
					core.ClassUpper:   upperCheck.Checked(),
					core.ClassLower:   lowerCheck.Checked(),
					core.ClassDigits:  digitsCheck.Checked(),
					core.ClassSpecial: specialCheck.Checked(),
				},
				SpecialChars:      specialEdit.Text(),
				ExcludeLookalikes: excludeCheck.Checked(),
			}
			bits = core.EntropyBits(policy)
		}
		entropyLabel.SetText(fmt.Sprintf("Entropy: %.1f bits", bits))
	}
	updateEntropy()

	lengthEdit.ValueChanged().Attach(updateEntropy)
	specialEdit.TextChanged().Attach(updateEntropy)
	for _, box := range []*walk.CheckBox{upperCheck, lowerCheck, digitsCheck, specialCheck, excludeCheck} {
		box.CheckedChanged().Attach(updateEntropy)
	}

	// Buttons.
	okButton, err := walk.NewPushButton(root)
	if err != nil {
		dlg.Dispose()
		return nil, err
	}
	okButton.SetText("OK")
	place(okButton, 164, 374, 80, 28)
	cancelButton, err := walk.NewPushButton(root)
	if err != nil {
		dlg.Dispose()
		return nil, err
	}
	cancelButton.SetText("Cancel")
	place(cancelButton, 252, 374, 80, 28)
	_ = dlg.SetDefaultButton(okButton)
	_ = dlg.SetCancelButton(cancelButton)

	okButton.Clicked().Attach(func() {
		next := a.settingsSnapshot()

		index := themeCombo.CurrentIndex()
		if index < 0 || index >= len(theme.Names) {
			index = 0
		}
		next.Theme = theme.Names[index]

		next.Length = int(lengthEdit.Value())
		if next.Length < 8 {
			next.Length = 8
		} else if next.Length > 64 {
			next.Length = 64
		}
		next.Upper = upperCheck.Checked()
		next.Lower = lowerCheck.Checked()
		next.Digits = digitsCheck.Checked()
		next.Special = specialCheck.Checked()
		next.SpecialChars = specialEdit.Text()
		if next.SpecialChars == "" {
			next.SpecialChars = config.Default().SpecialChars
		}
		next.ExcludeLookalikes = excludeCheck.Checked()
		next.ClipboardTTLSeconds = int(ttlEdit.Value())
		if next.ClipboardTTLSeconds < 1 {
			next.ClipboardTTLSeconds = 30
		}
		next.HideByDefault = hideCheck.Checked()
		next.StartMinimized = startCheck.Checked()

		if !next.Upper && !next.Lower && !next.Digits && !next.Special {
			walk.MsgBox(dlg, "Settings", "Select at least one character class.",
				walk.MsgBoxIconWarning|walk.MsgBoxOK)
			return
		}
		if err := next.Save(); err != nil {
			walk.MsgBox(dlg, "Settings", "Could not save settings: "+err.Error(),
				walk.MsgBoxIconError|walk.MsgBoxOK)
		}
		a.applySettings(next)
		dlg.Close(walk.DlgCmdOK)
	})
	cancelButton.Clicked().Attach(func() {
		dlg.Close(walk.DlgCmdCancel)
	})

	return dlg, nil
}

// showFunDialog opens the prank window. The title is deliberately "Settings" —
// the Fun entry disguises the joke as a second settings window. The text is
// selectable, read-only and copies the TON address when clicked; nothing here
// opens a browser or follows a link.
func (a *App) showFunDialog() {
	dlg, err := walk.NewDialogWithFixedSize(a.mw)
	if err != nil {
		return
	}
	dlg.SetTitle("Settings")
	root, err := a.initDialog(dlg, 440, 260)
	if err != nil {
		dlg.Dispose()
		return
	}

	text, err := walk.NewTextEdit(root)
	if err != nil {
		dlg.Dispose()
		return
	}
	text.SetText(funText)
	text.SetReadOnly(true)
	place(text, 12, 10, 416, 190)

	status, err := addDialogLabel(root, "Click the text to copy the TON address.", 12, 206, 320, 20)
	if err != nil {
		dlg.Dispose()
		return
	}
	closeButton, err := walk.NewPushButton(root)
	if err != nil {
		dlg.Dispose()
		return
	}
	closeButton.SetText("Close")
	place(closeButton, 344, 208, 84, 28)
	closeButton.Clicked().Attach(func() { dlg.Close(walk.DlgCmdOK) })
	_ = dlg.SetDefaultButton(closeButton)
	_ = dlg.SetCancelButton(closeButton)

	text.MouseDown().Attach(func(_, _ int, button walk.MouseButton) {
		if button != walk.LeftButton {
			return
		}
		if err := win32.CopyToClipboard(tonAddress); err != nil {
			status.SetText("Could not copy the address.")
			return
		}
		status.SetText("Address copied to the clipboard.")
	})

	dlg.Run()
}

func themeIndex(name string) int {
	for i, candidate := range theme.Names {
		if candidate == name {
			return i
		}
	}
	return 0
}
