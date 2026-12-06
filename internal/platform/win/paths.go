//go:build windows

package win

import (
	"os"
	"path/filepath"

	"github.com/ashtray01/pwdg/internal/platform"
)

// settingsPaths mirrors internal/config's Windows location until step S6 moves
// config onto platform.Paths. %APPDATA% is the only supported base: a portable
// fallback next to the exe would break the "nothing but settings on disk"
// promise on machines where the profile is redirected.
type settingsPaths struct{}

func (settingsPaths) SettingsDir() (string, error) {
	appData := os.Getenv("APPDATA")
	if appData == "" {
		return "", platform.ErrUnavailable
	}
	dir := filepath.Join(appData, "pwdg")
	if err := platform.EnsureDir(dir); err != nil {
		return "", err
	}
	return dir, nil
}

var _ platform.Paths = settingsPaths{}
