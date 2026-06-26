@echo off
setlocal enabledelayedexpansion

REM ============================================================
REM  bailianvideo - Web Server Build Script
REM  Usage:
REM    build-web.cmd                 Build web server
REM    build-web.cmd -v 1.2.3        Set version
REM    build-web.cmd -o dist         Custom output directory
REM    build-web.cmd -h              Show help
REM ============================================================

set "SCRIPT_DIR=%~dp0"
if "%SCRIPT_DIR:~-1%"=="\" set "SCRIPT_DIR=%SCRIPT_DIR:~0,-1%"
set "APP_NAME=bailianvideo-web"
set "VERSION=dev"
set "OUTPUT_DIR="

REM Ensure GOPATH\bin is in PATH
for /f "delims=" %%G in ('go env GOPATH 2^>nul') do set "GOPATH_BIN=%%G\bin"
if defined GOPATH_BIN if not "!GOPATH_BIN!"=="" set "PATH=%GOPATH_BIN%;%PATH%"

:parse_args
if "%~1"=="" goto :build
if /i "%~1"=="-h" goto :usage
if /i "%~1"=="--help" goto :usage
if /i "%~1"=="-v" (
    set "VERSION=%~2"
    shift
    shift
    goto :parse_args
)
if /i "%~1"=="--version" (
    set "VERSION=%~2"
    shift
    shift
    goto :parse_args
)
if /i "%~1"=="-o" (
    set "OUTPUT_DIR=%~2"
    shift
    shift
    goto :parse_args
)
if /i "%~1"=="--output" (
    set "OUTPUT_DIR=%~2"
    shift
    shift
    goto :parse_args
)
echo [FAIL] Unknown argument: %~1
echo Use -h for help
exit /b 1

:build
if "%OUTPUT_DIR%"=="" set "OUTPUT_DIR=%SCRIPT_DIR%\build"

go version >nul 2>&1
if errorlevel 1 (
    echo [FAIL] Go environment not found
    exit /b 1
)

echo.
echo  =============================================
echo    %APP_NAME% - Web Server Build v%VERSION%
echo  =============================================
echo.

if not exist "%OUTPUT_DIR%" mkdir "%OUTPUT_DIR%"

set "BIN_NAME=%APP_NAME%.exe"

echo  Preparing frontend files...
if exist "%SCRIPT_DIR%\cmd\web\frontend" rmdir /s /q "%SCRIPT_DIR%\cmd\web\frontend"
xcopy /E /I /Q "%SCRIPT_DIR%\frontend" "%SCRIPT_DIR%\cmd\web\frontend" >nul

echo  Building web server (with embedded frontend)...
cd /d "%SCRIPT_DIR%"
go build -o "%OUTPUT_DIR%\!BIN_NAME!" -ldflags "-s -w" -trimpath ./cmd/web

REM Clean up copied frontend files
if exist "%SCRIPT_DIR%\cmd\web\frontend" rmdir /s /q "%SCRIPT_DIR%\cmd\web\frontend"

if errorlevel 1 (
    echo   [FAIL] Build failed
    exit /b 1
)

if not exist "%OUTPUT_DIR%\!BIN_NAME!" (
    echo   [FAIL] Build succeeded but binary not found
    exit /b 1
)

for %%F in ("%OUTPUT_DIR%\!BIN_NAME!") do (
    set "FSIZE=%%~zF"
    set /a SIZE_MB=!FSIZE! / 1048576
    echo   [OK] !BIN_NAME!  ^(!SIZE_MB! MB^)
)

echo.
echo  ---------------------------------------------
echo   Build successful!
echo   Output: %OUTPUT_DIR%\!BIN_NAME!
echo.
echo   Features:
echo     - Frontend files embedded in exe
echo     - Single file deployment
echo.
echo   Usage:
echo     !BIN_NAME! -addr :8080
echo     !BIN_NAME! -addr :8080 -embed=false
echo  ---------------------------------------------
echo.
exit /b 0

:usage
echo.
echo  Usage:
echo    build-web.cmd [options]
echo.
echo  Options:
echo    -v, --version VER   Set version (default: dev)
echo    -o, --output DIR    Output directory (default: build)
echo    -h, --help          Show help
echo.
echo  Examples:
echo    build-web.cmd                        Build with default settings
echo    build-web.cmd -v 1.0.0               Build with version
echo    build-web.cmd -o C:\dist             Custom output directory
echo.
exit /b 0
