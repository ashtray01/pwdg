//go:build windows

package win32

// wdaExcludeFromCapture is WDA_EXCLUDEFROMCAPTURE: the window is rendered
// normally for the user but is omitted from every screen capture. It requires
// Windows 10 version 2004 (build 19041) or newer.
const wdaExcludeFromCapture = 0x00000011

// procSetWindowDisplayAffinity is user32!SetWindowDisplayAffinity.
var procSetWindowDisplayAffinity = modUser32.NewProc("SetWindowDisplayAffinity")

// ExcludeFromCapture asks DWM to omit hwnd from screen captures and screen
// recording. It reports whether the request was accepted; callers must treat
// false as "capture is not excluded" and continue normally, because the API is
// missing on older Windows versions and is refused for some windows.
func ExcludeFromCapture(hwnd uintptr) bool {
	if hwnd == 0 {
		return false
	}
	if err := resolve(procSetWindowDisplayAffinity); err != nil {
		return false
	}
	ok, _, _ := procSetWindowDisplayAffinity.Call(hwnd, wdaExcludeFromCapture)
	return ok != 0
}
