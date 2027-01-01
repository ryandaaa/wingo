@echo off
setlocal
pushd "%~dp0" || exit /b 1
if not exist Measure-WinGo.exe (
  echo Measure-WinGo.exe must be beside this script.
  pause
  exit /b 1
)
echo Choose the mode currently running. This does not change any settings.
choice /c SBO /m "Stock Explorer (S), WinGo Brutal (B), WinGo Overlay (O)"
if errorlevel 4 exit /b 1
if errorlevel 3 (
  set "MODE=overlay"
) else if errorlevel 2 (
  set "MODE=brutal"
) else if errorlevel 1 (
  set "MODE=stock"
) else (
  exit /b 1
)
Measure-WinGo.exe -mode %MODE%
echo.
pause
popd
