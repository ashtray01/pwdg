package config

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/ashtray01/pwdg/internal/platform"
)

// fakePaths pins the settings directory to a temporary folder so the tests
// never touch the real %APPDATA% / XDG location.
type fakePaths struct{ dir string }

func (f fakePaths) SettingsDir() (string, error) { return f.dir, nil }

func withTempDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	SetPaths(fakePaths{dir: dir})
	t.Cleanup(func() { SetPaths(nil) })
	return dir
}

func TestDirUsesInjectedPaths(t *testing.T) {
	dir := withTempDir(t)
	got, err := Dir()
	if err != nil {
		t.Fatalf("Dir: %v", err)
	}
	if got != dir {
		t.Fatalf("Dir = %q, want %q", got, dir)
	}
	path, err := Path()
	if err != nil {
		t.Fatalf("Path: %v", err)
	}
	if want := filepath.Join(dir, "settings.json"); path != want {
		t.Fatalf("Path = %q, want %q", path, want)
	}
}

func TestLoadDefaultsWhenMissing(t *testing.T) {
	withTempDir(t)
	got := Load()
	if got != Default() {
		t.Fatalf("Load on empty dir = %+v, want default", got)
	}
}

func TestSaveLoadRoundTrip(t *testing.T) {
	withTempDir(t)

	want := Default()
	want.Theme = "Light"
	want.Length = 24
	want.Special = true
	want.ClipboardTTLSeconds = 45
	want.StartMinimized = true

	if err := want.Save(); err != nil {
		t.Fatalf("Save: %v", err)
	}
	got := Load()
	if got != want {
		t.Fatalf("round trip mismatch:\n got %+v\nwant %+v", got, want)
	}
}

func TestLoadBrokenJSONFallsBackToDefaults(t *testing.T) {
	dir := withTempDir(t)
	if err := os.WriteFile(filepath.Join(dir, "settings.json"), []byte("{not json"), 0o600); err != nil {
		t.Fatalf("write broken file: %v", err)
	}
	if got := Load(); got != Default() {
		t.Fatalf("Load on broken file = %+v, want default", got)
	}
}

func TestLoadNormalizesOutOfRangeValues(t *testing.T) {
	dir := withTempDir(t)
	raw := []byte(`{"schema":1,"theme":"","length":100,"clipboard_ttl_sec":0,
		"upper":false,"lower":false,"digits":false,"special":false}`)
	if err := os.WriteFile(filepath.Join(dir, "settings.json"), raw, 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}

	got := Load()
	if got.Length != 64 {
		t.Errorf("Length = %d, want 64", got.Length)
	}
	if got.Theme != "Dark" {
		t.Errorf("Theme = %q, want Dark", got.Theme)
	}
	if got.ClipboardTTLSeconds != 30 {
		t.Errorf("ClipboardTTLSeconds = %d, want 30", got.ClipboardTTLSeconds)
	}
	if !got.Upper || !got.Lower || !got.Digits {
		t.Errorf("character classes were not restored: %+v", got)
	}
}

func TestSaveIsPrivateAndAtomic(t *testing.T) {
	dir := withTempDir(t)
	if err := Default().Save(); err != nil {
		t.Fatalf("Save: %v", err)
	}

	if _, err := os.Stat(filepath.Join(dir, "settings.json.tmp")); !os.IsNotExist(err) {
		t.Errorf("temporary file left behind: %v", err)
	}
	if runtime.GOOS == "windows" {
		return // Windows does not honour POSIX modes.
	}
	info, err := os.Stat(filepath.Join(dir, "settings.json"))
	if err != nil {
		t.Fatalf("stat settings: %v", err)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Errorf("settings.json mode = %o, want 600", perm)
	}
}

// TestSetPathsNilRestoresDefault keeps the process state clean: after a test
// resets the locator, Dir must fall back to the platform default rather than
// keep pointing at a deleted temporary directory.
func TestSetPathsNilRestoresDefault(t *testing.T) {
	withTempDir(t)
	SetPaths(nil)
	got, err := Dir()
	if err != nil {
		if errors.Is(err, platform.ErrUnavailable) {
			t.Skip("no platform settings location on this machine")
		}
		t.Fatalf("Dir: %v", err)
	}
	if got == "" {
		t.Fatal("Dir returned an empty path")
	}
}

var _ platform.Paths = fakePaths{}
