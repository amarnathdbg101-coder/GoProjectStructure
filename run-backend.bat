@echo off
title Go Backend API Server
cd /d "%~dp0"
cls
echo ===================================================
echo             Go Backend API Server
echo ===================================================
echo.

REM 1. Auto-create .env from .env.example if missing
if not exist ".env" (
    echo [INFO] .env not found. Creating default .env from .env.example...
    copy .env.example .env >nul
    echo [OK] Created .env successfully.
    echo.
)

REM 2. Create bin folder if not exists
if not exist "bin" mkdir bin

REM 3. Build backend binary
echo Building latest backend binary...
go build -o bin\api.exe .\cmd\api
if %errorlevel% neq 0 (
    echo [ERROR] Backend compilation failed! Please fix errors above.
    pause
    exit /b %errorlevel%
)

echo [OK] Build successful!
echo.
echo ===================================================
echo Server starting on:
echo   - Localhost : http://localhost:8080
echo   - Health API: http://localhost:8080/health
echo ===================================================
echo Press Ctrl+C anytime to stop the server.
echo.

bin\api.exe
pause
