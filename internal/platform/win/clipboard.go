//go:build windows

package win

import (
	"time"

	"github.com/ashtray01/pwdg/internal/platform"
	"github.com/ashtray01/pwdg/internal/win32"
)

// clipboard adapts internal/win32's Win32 clipboard calls to the platform
// contracts K1–K3.
type clipboard struct{}

func (clipboard) SetSecret(text string) error { return win32.CopyToClipboard(text) }

func (clipboard) ReadText() (string, bool) { return win32.ReadClipboard() }

// ClearIfUnchanged refuses to touch the clipboard before notBefore, delegates
// the read-compare-empty dance to win32 (which swallows its own errors), then
// verifies the outcome instead of trusting a silent call.
func (clipboard) ClearIfUnchanged(text string, notBefore time.Time) bool {
	if time.Now().Before(notBefore) {
		return false
	}
	if current, ok := win32.ReadClipboard(); !ok || current != text {
		return false
	}
	win32.ClearClipboardIfEquals(text)
	got, ok := win32.ReadClipboard()
	return !ok || got != text
}

// Compile-time check that the adapter keeps the contract's shape.
var _ platform.Clipboard = clipboard{}
