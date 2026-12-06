@echo off
setlocal
set CGO_ENABLED=0
set GOOS=windows
set GOARCH=amd64

if not exist dist mkdir dist

ECHO Building pwdg.exe...
go build -trimpath -ldflags "-s -w -H=windowsgui -X github.com/ashtray01/pwdg/internal/version.Value=27.2.2" -o dist\pwdg.exe .
if errorlevel 1 (
    ECHO.
    ECHO Build failed.
    pause
    exit /b 1
)

ECHO.
ECHO Done: dist\pwdg.exe
pause
