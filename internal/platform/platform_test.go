package platform

import (
	"errors"
	"path/filepath"
	"testing"
)

func TestXDGSettingsDir(t *testing.T) {
	xdg := t.TempDir()
	home := t.TempDir()

	tests := []struct {
		name    string
		env     map[string]string
		want    string
		wantErr error
	}{
		{
			name: "XDG_CONFIG_HOME wins",
			env:  map[string]string{"XDG_CONFIG_HOME": xdg, "HOME": home},
			want: filepath.Join(xdg, "pwdg"),
		},
		{
			name: "HOME fallback",
			env:  map[string]string{"HOME": home},
			want: filepath.Join(home, ".config", "pwdg"),
		},
		{
			name:    "relative XDG_CONFIG_HOME is ignored",
			env:     map[string]string{"XDG_CONFIG_HOME": "relative/dir", "HOME": home},
			wantErr: ErrUnavailable,
		},
		{
			name:    "no base directory",
			env:     map[string]string{},
			wantErr: ErrUnavailable,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			getenv := func(key string) string { return test.env[key] }
			got, err := XDGSettingsDir(getenv)
			if test.wantErr != nil {
				if !errors.Is(err, test.wantErr) {
					t.Fatalf("got error %v, want %v", err, test.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != test.want {
				t.Fatalf("got %q, want %q", got, test.want)
			}
		})
	}
}
