//go:build windows

package win32

import (
	"fmt"
	"strings"

	"golang.org/x/sys/windows"
)

// DPI awareness values used by EnablePerMonitorDPI and its fallbacks.
const (
	// dpiAwarenessContextPerMonitorAwareV2 is the pseudo-handle -4
	// (DPI_AWARENESS_CONTEXT_PER_MONITOR_AWARE_V2). It is passed through a
	// uintptr argument, so the two's complement representation is used.
	dpiAwarenessContextPerMonitorAwareV2 = ^uintptr(3)

	// processPerMonitorDpiAware is PROCESS_PER_MONITOR_DPI_AWARE, the value
	// expected by shcore!SetProcessDpiAwareness.
	processPerMonitorDpiAware = 2
)

// DPI awareness procedures.
var (
	modShcore = windows.NewLazySystemDLL("shcore.dll")

	procSetProcessDpiAwarenessContext = modUser32.NewProc("SetProcessDpiAwarenessContext")
	procSetProcessDpiAwareness        = modShcore.NewProc("SetProcessDpiAwareness")
	procSetProcessDPIAware            = modUser32.NewProc("SetProcessDPIAware")
)

// EnablePerMonitorDPI opts the process into per-monitor DPI awareness so that
// the window is not bitmap-stretched on high-DPI or mixed-DPI setups. It tries
// SetProcessDpiAwarenessContext(PER_MONITOR_AWARE_V2) first, then falls back to
// shcore!SetProcessDpiAwareness (Windows 8.1) and finally to the legacy
// user32!SetProcessDPIAware. It returns nil when any of the three succeeded.
func EnablePerMonitorDPI() error {
	var failures []string

	if err := resolve(procSetProcessDpiAwarenessContext); err != nil {
		failures = append(failures, err.Error())
	} else if r, _, lastErr := procSetProcessDpiAwarenessContext.Call(dpiAwarenessContextPerMonitorAwareV2); r != 0 {
		return nil
	} else {
		failures = append(failures, callError("SetProcessDpiAwarenessContext", lastErr).Error())
	}

	// SetProcessDpiAwareness returns an HRESULT: success is any non-negative
	// value (S_OK is zero), not simply a non-zero value.
	if err := resolve(procSetProcessDpiAwareness); err != nil {
		failures = append(failures, err.Error())
	} else if hr, _, lastErr := procSetProcessDpiAwareness.Call(processPerMonitorDpiAware); int32(hr) >= 0 {
		return nil
	} else {
		failures = append(failures, callError("SetProcessDpiAwareness", lastErr).Error())
	}

	if err := resolve(procSetProcessDPIAware); err != nil {
		failures = append(failures, err.Error())
	} else if r, _, lastErr := procSetProcessDPIAware.Call(); r != 0 {
		return nil
	} else {
		failures = append(failures, callError("SetProcessDPIAware", lastErr).Error())
	}

	return fmt.Errorf("EnablePerMonitorDPI: no DPI awareness API accepted the request: %s", strings.Join(failures, "; "))
}
