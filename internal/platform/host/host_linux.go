//go:build linux

package host

import (
	"github.com/ashtray01/pwdg/internal/platform"
	"github.com/ashtray01/pwdg/internal/platform/linux"
)

// New returns the Linux Host.
func New() platform.Host { return linux.New() }
