@echo off
if "%~1"=="" (
    echo [USAGE] .\scripts\new-resource.bat ResourceName
    echo Example: .\scripts\new-resource.bat Product
    exit /b 1
)

powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0new-resource.ps1" -Name "%~1"
exit /b %errorlevel%
