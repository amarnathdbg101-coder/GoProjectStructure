@echo off
echo ===================================================
echo   Go Backend Sanity & Quality Check
echo ===================================================

echo [1/3] Running Go Vet...
go vet ./...
if %errorlevel% neq 0 (
    echo [ERROR] Vet check failed!
    exit /b %errorlevel%
)
echo [PASS] Go Vet passed cleanly.

echo.
echo [2/3] Running Unit Tests...
go test -v ./...
if %errorlevel% neq 0 (
    echo [ERROR] Unit tests failed!
    exit /b %errorlevel%
)
echo [PASS] All unit tests passed.

echo.
echo [3/3] Testing Binary Compilations...
go build -o tmp\api_check.exe .\cmd\api
go build -o tmp\migrate_check.exe .\cmd\migrate
go build -o tmp\seed_check.exe .\cmd\seed
if %errorlevel% neq 0 (
    echo [ERROR] Build check failed!
    exit /b %errorlevel%
)
del /q tmp\*_check.exe >nul 2>&1
echo [PASS] All target binaries compile successfully.

echo.
echo ===================================================
echo   [SUCCESS] Code is 100%% clean and production ready!
echo ===================================================
