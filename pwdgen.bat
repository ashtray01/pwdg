@echo off
setlocal

rem Keep PyInstaller's cache inside the project so the build does not need AppData
set "PYINSTALLER_CONFIG_DIR=%CD%\.cache\pyinstaller"

set "PY=py -3"
%PY% -c "import sys" >nul 2>nul
if errorlevel 1 set "PY=python"
%PY% -c "import sys" >nul 2>nul
if errorlevel 1 (
    echo Python 3.10+ not found in PATH.
    pause
    exit /b 1
)

if not exist ".venv\Scripts\python.exe" (
    ECHO Creating virtual environment...
    %PY% -m venv .venv
    if errorlevel 1 (
        ECHO Failed to create .venv
        pause
        exit /b 1
    )
    ECHO Installing PyInstaller...
    ".venv\Scripts\python.exe" -m pip install --quiet --upgrade pip pyinstaller
    if errorlevel 1 (
        ECHO Failed to install PyInstaller
        pause
        exit /b 1
    )
)

ECHO Building pwdg.exe (onefile, windowed)...
".venv\Scripts\python.exe" -m PyInstaller --noconfirm --clean pwdg.spec
if errorlevel 1 (
    ECHO.
    ECHO Build failed.
    pause
    exit /b 1
)

ECHO.
ECHO Done: dist\pwdg.exe
pause
