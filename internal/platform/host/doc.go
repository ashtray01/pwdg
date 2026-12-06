// Package host selects the platform.Host implementation for the target OS.
//
// It exists because platform cannot import its own implementations without an
// import cycle (win and linux must import platform for the interface types).
// Callers construct the host once and inject it:
//
//	h := host.New()
//	a := ui.NewApp(h)
package host

// New is defined per OS in host_windows.go, host_linux.go and host_other.go.
