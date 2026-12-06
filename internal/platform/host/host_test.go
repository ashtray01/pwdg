package host

import "testing"

// TestNew checks the build-tagged selection: whatever the target OS, New must
// return a usable Host rather than nil.
func TestNew(t *testing.T) {
	h := New()
	if h == nil {
		t.Fatal("New() returned nil")
	}
	if h.Paths() == nil {
		t.Fatal("Paths() returned nil")
	}
	if h.Clipboard() == nil {
		t.Fatal("Clipboard() returned nil")
	}
	if h.Window(0) == nil {
		t.Fatal("Window() returned nil")
	}
}
