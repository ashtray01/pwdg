//go:build windows

// Package console re-attaches stdout and stderr to a console.
//
// pwdg is built with the windowsgui subsystem so launching it from Explorer
// never flashes a console window. In CLI mode the process usually has no
// stdout at all, so we attach to the parent console (or allocate one) and point
// the standard streams at CONOUT$.
//
// When the caller redirected stdout (a pipe or a file), the inherited handle is
// already valid and must be kept: replacing it would send the output to the
// console instead of the pipe.
package console

import (
	"os"
	"syscall"
	"unsafe"
)

const (
	attachParentProcess = ^uintptr(0) // -1
	fileTypeUnknown     = 0
)

var (
	kernel32        = syscall.NewLazyDLL("kernel32.dll")
	procAttach      = kernel32.NewProc("AttachConsole")
	procAlloc       = kernel32.NewProc("AllocConsole")
	procGetFileType = kernel32.NewProc("GetFileType")
)

// Attach makes os.Stdout and os.Stderr usable. It is a no-op when the process
// already has a real handle on either stream.
func Attach() {
	if hasStream(os.Stdout) {
		return
	}

	if r, _, _ := procAttach.Call(attachParentProcess); r == 0 {
		procAlloc.Call()
	}

	out, err := os.OpenFile("CONOUT$", os.O_RDWR, 0)
	if err != nil {
		return
	}
	os.Stdout = out
	os.Stderr = out
}

func hasStream(f *os.File) bool {
	if f == nil {
		return false
	}
	h := f.Fd()
	if h == 0 || h == ^uintptr(0) {
		return false
	}
	t, _, _ := procGetFileType.Call(h)
	_ = unsafe.Pointer(nil)
	return uint32(t) != fileTypeUnknown
}
