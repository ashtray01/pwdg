// Package version holds the single version string of pwdg.
//
// It is stamped at build time so that the binary, the window title, the tray
// tooltip and the release artifacts all read the same value:
//
//	go build -ldflags "-X github.com/ashtray01/pwdg/internal/version.Value=27.2.3"
//
// The default is deliberately not a release number: a binary built without the
// flag must be recognisable as a local build in --version output.
package version

// Value is replaced by the linker in release builds.
var Value = "0.0.0-dev"
