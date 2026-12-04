//go:build windows

// Package win32 wraps the small set of Windows user32/kernel32 calls that pwdg
// needs: clipboard access, global hotkeys, DPI awareness, screen-capture
// exclusion and icon loading. Every call goes through lazily resolved DLL
// procedures, so the package builds with CGO_ENABLED=0.
package win32

import (
	"fmt"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Clipboard format and memory flags.
const (
	// cfUnicodeText is the CF_UNICODETEXT clipboard format.
	cfUnicodeText = 13

	// gmemMoveable allocates moveable memory, which SetClipboardData requires.
	gmemMoveable = 0x0002
)

// Clipboard lock retry policy. Another application may hold the clipboard open
// for a few dozen milliseconds, so a short retry loop is usually enough.
const (
	clipboardOpenRetries = 5
	clipboardOpenDelay   = 20 * time.Millisecond
)

// maxClipboardChars limits how much text ReadClipboard copies, so that a huge
// foreign clipboard payload cannot exhaust memory. Passwords are tiny.
const maxClipboardChars = 1 << 20

// DLL handles and procedures shared by every file in this package.
var (
	modUser32   = windows.NewLazySystemDLL("user32.dll")
	modKernel32 = windows.NewLazySystemDLL("kernel32.dll")

	procOpenClipboard    = modUser32.NewProc("OpenClipboard")
	procCloseClipboard   = modUser32.NewProc("CloseClipboard")
	procEmptyClipboard   = modUser32.NewProc("EmptyClipboard")
	procGetClipboardData = modUser32.NewProc("GetClipboardData")
	procSetClipboardData = modUser32.NewProc("SetClipboardData")

	procGlobalAlloc   = modKernel32.NewProc("GlobalAlloc")
	procGlobalFree    = modKernel32.NewProc("GlobalFree")
	procGlobalLock    = modKernel32.NewProc("GlobalLock")
	procGlobalSize    = modKernel32.NewProc("GlobalSize")
	procGlobalUnlock  = modKernel32.NewProc("GlobalUnlock")
	procRtlMoveMemory = modKernel32.NewProc("RtlMoveMemory")
)

// resolve verifies that proc exists in its DLL. LazyProc.Call panics when a
// procedure is missing, so every call site resolves first and reports the
// failure instead.
func resolve(proc *windows.LazyProc) error {
	if err := proc.Find(); err != nil {
		return fmt.Errorf("%s: %w", proc.Name, err)
	}
	return nil
}

// callError converts the trailing error returned by LazyProc.Call into a
// useful error. Call always returns a non-nil error, often Errno(0), which
// must not be reported as the reason for a failure.
func callError(op string, lastErr error) error {
	if lastErr == nil {
		return fmt.Errorf("%s failed", op)
	}
	if errno, ok := lastErr.(windows.Errno); ok && errno == 0 {
		return fmt.Errorf("%s failed", op)
	}
	return fmt.Errorf("%s failed: %w", op, lastErr)
}

// CopyToClipboard replaces the clipboard contents with text as Unicode text.
// On success the memory block ownership has been transferred to the system.
func CopyToClipboard(text string) error {
	// UTF16FromString appends the terminating NUL that CF_UNICODETEXT needs.
	utf16Text, err := windows.UTF16FromString(text)
	if err != nil {
		return fmt.Errorf("CopyToClipboard: %w", err)
	}
	if err := openClipboardWithRetry(); err != nil {
		return err
	}
	defer closeClipboard()
	return writeClipboardText(utf16Text)
}

// ReadClipboard returns the clipboard's Unicode text. The boolean is false
// when the clipboard is empty, holds no text, or cannot be opened.
func ReadClipboard() (string, bool) {
	if err := openClipboardWithRetry(); err != nil {
		return "", false
	}
	defer closeClipboard()
	return readClipboardText()
}

// ClearClipboardIfEquals empties the clipboard if it still contains text,
// which is how the UI removes an expired password without destroying whatever
// the user copied in the meantime. It is best effort and never panics.
func ClearClipboardIfEquals(text string) {
	if text == "" {
		return
	}
	if err := openClipboardWithRetry(); err != nil {
		return
	}
	defer closeClipboard()
	current, ok := readClipboardText()
	if !ok || current != text {
		return
	}
	if err := resolve(procEmptyClipboard); err != nil {
		return
	}
	procEmptyClipboard.Call()
}

// openClipboardWithRetry opens the clipboard for the current task, retrying
// briefly while another application keeps it open.
func openClipboardWithRetry() error {
	if err := resolve(procOpenClipboard); err != nil {
		return err
	}
	var lastErr error
	for attempt := 0; attempt < clipboardOpenRetries; attempt++ {
		if attempt > 0 {
			time.Sleep(clipboardOpenDelay)
		}
		r, _, err := procOpenClipboard.Call(0)
		if r != 0 {
			return nil
		}
		lastErr = err
	}
	return callError("OpenClipboard", lastErr)
}

// closeClipboard releases the clipboard opened by openClipboardWithRetry.
func closeClipboard() {
	if err := resolve(procCloseClipboard); err != nil {
		return
	}
	procCloseClipboard.Call()
}

// writeClipboardText stores text (UTF-16, including the terminating NUL) in
// the open clipboard. The clipboard must already be open. On success the
// system owns the memory block and the caller must not free it.
func writeClipboardText(text []uint16) error {
	if len(text) == 0 {
		return fmt.Errorf("writeClipboardText: empty buffer")
	}
	size := uintptr(len(text)) * 2

	if err := resolve(procGlobalAlloc); err != nil {
		return err
	}
	hMem, _, lastErr := procGlobalAlloc.Call(gmemMoveable, size)
	if hMem == 0 {
		return callError("GlobalAlloc", lastErr)
	}

	if err := resolve(procGlobalLock); err != nil {
		freeGlobalMemory(hMem)
		return err
	}
	ptr, _, lastErr := procGlobalLock.Call(hMem)
	if ptr == 0 {
		freeGlobalMemory(hMem)
		return callError("GlobalLock", lastErr)
	}
	if err := copyMemory(ptr, uintptr(unsafe.Pointer(&text[0])), size); err != nil {
		unlockGlobalMemory(hMem)
		freeGlobalMemory(hMem)
		return err
	}
	// The block must be unlocked before it is handed to the system.
	unlockGlobalMemory(hMem)

	if err := resolve(procEmptyClipboard); err != nil {
		freeGlobalMemory(hMem)
		return err
	}
	if r, _, err := procEmptyClipboard.Call(); r == 0 {
		freeGlobalMemory(hMem)
		return callError("EmptyClipboard", err)
	}

	if err := resolve(procSetClipboardData); err != nil {
		freeGlobalMemory(hMem)
		return err
	}
	if r, _, err := procSetClipboardData.Call(cfUnicodeText, hMem); r == 0 {
		freeGlobalMemory(hMem)
		return callError("SetClipboardData", err)
	}
	return nil
}

// readClipboardText reads CF_UNICODETEXT from the open clipboard.
func readClipboardText() (string, bool) {
	if err := resolve(procGetClipboardData); err != nil {
		return "", false
	}
	hMem, _, _ := procGetClipboardData.Call(cfUnicodeText)
	if hMem == 0 {
		return "", false
	}

	if err := resolve(procGlobalLock); err != nil {
		return "", false
	}
	ptr, _, _ := procGlobalLock.Call(hMem)
	if ptr == 0 {
		return "", false
	}
	// Unlock before returning: ClearClipboardIfEquals empties the clipboard
	// right after a successful read, which frees the block.
	text, ok := readLockedText(ptr, globalMemorySize(hMem))
	unlockGlobalMemory(hMem)
	return text, ok
}

// readLockedText copies a locked CF_UNICODETEXT block into a Go string. The
// block can be larger than the string it holds, so the end of the text is
// located by scanning for the terminating NUL.
func readLockedText(ptr, size uintptr) (string, bool) {
	if size < 2 {
		return "", false
	}
	chars := size / 2
	if chars > maxClipboardChars {
		chars = maxClipboardChars
	}
	buf := make([]uint16, chars)
	if err := copyMemory(uintptr(unsafe.Pointer(&buf[0])), ptr, chars*2); err != nil {
		return "", false
	}
	for i, ch := range buf {
		if ch == 0 {
			return windows.UTF16ToString(buf[:i]), true
		}
	}
	return windows.UTF16ToString(buf), true
}

// globalMemorySize returns the size in bytes of a global memory block.
func globalMemorySize(hMem uintptr) uintptr {
	if err := resolve(procGlobalSize); err != nil {
		return 0
	}
	size, _, _ := procGlobalSize.Call(hMem)
	return size
}

// copyMemory moves size bytes between raw addresses with RtlMoveMemory. Going
// through kernel32 keeps uintptr-to-pointer conversions out of Go code, which
// go vet's unsafeptr check would otherwise flag.
func copyMemory(dst, src, size uintptr) error {
	if err := resolve(procRtlMoveMemory); err != nil {
		return err
	}
	procRtlMoveMemory.Call(dst, src, size)
	return nil
}

// freeGlobalMemory releases a block allocated with GlobalAlloc. A failure is
// ignored: the block is unreachable afterwards either way.
func freeGlobalMemory(hMem uintptr) {
	if err := resolve(procGlobalFree); err != nil {
		return
	}
	procGlobalFree.Call(hMem)
}

// unlockGlobalMemory unlocks a block locked with GlobalLock. GlobalUnlock
// returns zero once the lock count reaches zero, which is not an error.
func unlockGlobalMemory(hMem uintptr) {
	if err := resolve(procGlobalUnlock); err != nil {
		return
	}
	procGlobalUnlock.Call(hMem)
}
