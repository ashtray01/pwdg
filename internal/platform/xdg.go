package platform

import (
	"os"
	"path/filepath"
)

// XDGSettingsDir resolves the settings directory on Linux per the XDG Base
// Directory specification, with "pwdg" appended. getenv is injected so the
// resolution is testable on any OS.
//
// A relative XDG_CONFIG_HOME is ignored by the specification, so it is treated
// as unavailable rather than silently resolved against the working directory.
func XDGSettingsDir(getenv func(string) string) (string, error) {
	base := getenv("XDG_CONFIG_HOME")
	if base == "" {
		home := getenv("HOME")
		if home == "" {
			return "", ErrUnavailable
		}
		base = filepath.Join(home, ".config")
	}
	if !filepath.IsAbs(base) {
		return "", ErrUnavailable
	}
	return filepath.Join(base, "pwdg"), nil
}

// EnsureDir creates dir (and parents) with 0755. Settings directories are not
// secrets, so world-readable is acceptable here; settings.json itself is 0600.
func EnsureDir(dir string) error { return os.MkdirAll(dir, 0o755) }
