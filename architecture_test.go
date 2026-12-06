package main

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// This file enforces the dependency rule of the platform seam
// (docs/design/PLATFORM-SEAM.md §4). Go's compiler cannot express it, so a small
// architecture test does: one import added out of habit is enough to make the
// Linux port depend on Win32 again, and the mistake would only surface much
// later, on a machine that has GTK.
//
// The files are parsed as text, so the rule holds on every GOOS even though most
// of these packages only build on Windows.

const modulePrefix = "github.com/ashtray01/pwdg/"

// forbiddenForUI lists packages the GUI must reach through platform.Host only.
var forbiddenForUI = map[string]string{
	modulePrefix + "internal/win32":          "use platform.Window/Clipboard instead",
	modulePrefix + "internal/tray":           "use platform.Tray instead",
	modulePrefix + "internal/hotkey":         "use platform.Hotkey instead",
	modulePrefix + "internal/console":        "console is main's business",
	modulePrefix + "internal/platform/win":   "implementations are chosen by platform/host",
	modulePrefix + "internal/platform/linux": "implementations are chosen by platform/host",
}

// forbiddenForPlatform lists what the OS-agnostic layer must never import.
var forbiddenForPlatform = map[string]string{
	"github.com/lxn/walk":            "platform knows nothing about the GUI toolkit",
	modulePrefix + "internal/ui":     "platform is a dependency of ui, not the other way round",
	modulePrefix + "internal/config": "config depends on platform, not the reverse",
}

func TestUIImportsOnlyThroughTheSeam(t *testing.T) {
	checkImports(t, "internal/ui", forbiddenForUI)
}

func TestPlatformStaysToolkitFree(t *testing.T) {
	checkImports(t, "internal/platform", forbiddenForPlatform)
}

// checkImports walks the non-test Go files of dir and fails on any import whose
// path is in forbidden.
func checkImports(t *testing.T, dir string, forbidden map[string]string) {
	t.Helper()

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read %s: %v", dir, err)
	}

	checked := 0
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		path := filepath.Join(dir, name)
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
		if err != nil {
			t.Fatalf("parse %s: %v", path, err)
		}
		checked++
		for _, spec := range file.Imports {
			imported, err := strconv.Unquote(spec.Path.Value)
			if err != nil {
				t.Fatalf("%s: bad import path %q", path, spec.Path.Value)
			}
			if reason, banned := forbidden[imported]; banned {
				t.Errorf("%s imports %s: %s", path, imported, reason)
			}
		}
	}

	if checked == 0 {
		t.Fatalf("no Go files found in %s: the rule would pass vacuously", dir)
	}
}
