@echo off
echo ===================================================
echo   Go Backend Build and Quality Check
echo ===================================================

echo [1/2] Running Go Vet...
go vet ./...
if errorlevel 1 (
    echo [ERROR] Vet check failed!
    exit /b 1
)
echo [PASS] Go Vet passed cleanly.

echo.
echo [2/2] Testing Binary Compilations...
if not exist tmp mkdir tmp
go build -o tmp\api_check.exe .
if errorlevel 1 (
    echo [ERROR] API build failed!
    exit /b 1
)
go build -o tmp\migrate_check.exe .\cmd\migrate
if errorlevel 1 (
    echo [ERROR] Build check failed!
    exit /b 1
)
del /q tmp\api_check.exe tmp\migrate_check.exe >nul 2>&1
echo [PASS] All target binaries compile successfully.

echo.
echo ===================================================
echo   [SUCCESS] Vet and builds passed.
echo ===================================================
