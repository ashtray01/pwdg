//go:build !js || !wasm

// Package main is the browser bridge (see main.go under the js && wasm tag).
//
// The real entry point only builds for WebAssembly, because it imports
// syscall/js. This stub keeps `go build ./...`, `go vet ./...` and `go test
// ./...` working on the host toolchain.
package main

func main() {}
