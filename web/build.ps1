# Builds the PWA assets. Run from the repository root:
#
#     pwsh -File web/build.ps1
#
# Produces web/pwdg.wasm and copies Go's wasm_exec.js, which must match the
# toolchain that built the module (Go refuses to run with a mismatched loader).
#Requires -Version 5
$ErrorActionPreference = 'Stop'

$root = Split-Path -Parent $PSScriptRoot
Push-Location $root
try {
    $env:CGO_ENABLED = '0'
    $env:GOOS = 'js'
    $env:GOARCH = 'wasm'

    Write-Host 'Building pwdg.wasm...'
    go build -trimpath -ldflags '-s -w' -o web/pwdg.wasm ./cmd/pwawasm
    if ($LASTEXITCODE -ne 0) { throw 'go build failed' }

    $goroot = go env GOROOT
    $loader = Join-Path $goroot 'lib/wasm/wasm_exec.js'
    if (-not (Test-Path $loader)) { throw "wasm_exec.js not found at $loader" }

    New-Item -ItemType Directory -Force -Path web/vendor | Out-Null
    Copy-Item $loader web/vendor/wasm_exec.js -Force

    $size = (Get-Item web/pwdg.wasm).Length
    Write-Host ("Done: web/pwdg.wasm ({0:N0} bytes, {1:N1} MB)" -f $size, ($size / 1MB))
}
finally {
    Pop-Location
}
