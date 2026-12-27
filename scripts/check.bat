@echo off
echo ===================================================
echo   Go Backend Sanity and Quality Check
echo ===================================================

echo [1/3] Running Go Vet...
go vet ./...
if errorlevel 1 (
    echo [ERROR] Vet check failed!
    exit /b 1
)
echo [PASS] Go Vet passed cleanly.

echo.
echo [2/3] Running Unit Tests...
go test -v ./...
if errorlevel 1 (
    echo [ERROR] Unit tests failed!
    exit /b 1
)
echo [PASS] All unit tests passed.

echo.
echo [3/3] Testing Binary Compilations...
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
echo   [SUCCESS] Tests, vet, and builds passed.
echo ===================================================
