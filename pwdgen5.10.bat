@echo off
ECHO Building monolithic pwdg5.10.exe...

:: Создаём виртуальное окружение
python -m venv venv
call venv\Scripts\activate.bat

:: Устанавливаем зависимости
:: pip install pyinstaller openpyxl colorama configparser requests 

:: Сборка exe (монолитный)
pyinstaller ^
  --noconfirm ^
  --clean ^
  --onefile ^
  --windowed ^
  --name pwdg ^
  pwdg5.10.py

:: Деактивируем окружение
call venv\Scripts\deactivate.bat

ECHO.
ECHO Build completed! The monolithic EXE is in the dist folder.
pause