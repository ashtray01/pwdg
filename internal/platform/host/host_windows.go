//go:build windows

package host

import (
	"github.com/ashtray01/pwdg/internal/platform"
	"github.com/ashtray01/pwdg/internal/platform/win"
)

// New returns the Windows Host.
func New() platform.Host { return win.New() }
