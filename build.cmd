@echo off
setlocal enabledelayedexpansion

REM ============================================================
REM  bailianvideo - Multi-platform Build Script (Wails v2)
REM  Usage:
REM    build.cmd                     Build all platforms
REM    build.cmd windows linux       Build specified platforms only
REM    build.cmd -v 1.2.3            Set version
REM    build.cmd -o dist             Custom output directory
REM    build.cmd -h                  Show help
REM ============================================================

set "SCRIPT_DIR=%~dp0"
if "%SCRIPT_DIR:~-1%"=="\" set "SCRIPT_DIR=%SCRIPT_DIR:~0,-1%"
set "APP_NAME=bailianvideo"
set "VERSION=dev"
set "OUTPUT_DIR="
set "BUILD_COUNT=0"
set "SUCCESS_COUNT=0"

REM Ensure GOPATH\bin is in PATH
for /f "delims=" %%G in ('go env GOPATH 2^>nul') do set "GOPATH_BIN=%%G\bin"
if defined GOPATH_BIN if not "!GOPATH_BIN!"=="" set "PATH=%GOPATH_BIN%;%PATH%"

:parse_args
if "%~1"=="" goto :check_platforms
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
if /i "%~1"=="windows" (
    set "BUILD_WINDOWS=1"
    shift
    goto :parse_args
)
if /i "%~1"=="darwin" (
    set "BUILD_DARWIN=1"
    shift
    goto :parse_args
)
if /i "%~1"=="macos" (
    set "BUILD_DARWIN=1"
    shift
    goto :parse_args
)
if /i "%~1"=="linux" (
    set "BUILD_LINUX=1"
    shift
    goto :parse_args
)
if /i "%~1"=="all" (
    set "BUILD_WINDOWS=1"
    set "BUILD_DARWIN=1"
    set "BUILD_LINUX=1"
    shift
    goto :parse_args
)
echo [FAIL] Unknown argument: %~1
echo Use -h for help
exit /b 1

:check_platforms
if not defined BUILD_WINDOWS if not defined BUILD_DARWIN if not defined BUILD_LINUX (
    set "BUILD_WINDOWS=1"
    set "BUILD_DARWIN=1"
    set "BUILD_LINUX=1"
)
if "%OUTPUT_DIR%"=="" set "OUTPUT_DIR=%SCRIPT_DIR%\build\releases"

wails version >nul 2>&1
if errorlevel 1 (
    echo [FAIL] wails CLI not found. Install: go install github.com/wailsapp/wails/v2/cmd/wails@latest
    exit /b 1
)
go version >nul 2>&1
if errorlevel 1 (
    echo [FAIL] Go environment not found
    exit /b 1
)
if not exist "%SCRIPT_DIR%\frontend\dist" (
    echo [WARN] frontend\dist not found, build will not include frontend assets
)

echo.
echo  =============================================
echo    %APP_NAME% - Multi-platform Build v%VERSION%
echo  =============================================
echo.

if not exist "%OUTPUT_DIR%" mkdir "%OUTPUT_DIR%"

if defined BUILD_WINDOWS (
    call :build_platform windows amd64 "Windows x64"
    call :build_platform windows arm64 "Windows ARM64"
)

if defined BUILD_DARWIN (
    echo  [WARN] macOS builds require macOS. Skipped on Windows.
    echo  [INFO] Use build.sh on macOS to build macOS binaries.
)

if defined BUILD_LINUX (
    call :build_platform linux amd64 "Linux x64"
    call :build_platform linux arm64 "Linux ARM64"
)

echo.
echo  ---------------------------------------------
echo   Done  Success: %SUCCESS_COUNT%/%BUILD_COUNT%
echo   Output: %OUTPUT_DIR%
echo  ---------------------------------------------
dir /b "%OUTPUT_DIR%\*%APP_NAME%*" 2>nul
echo.
exit /b 0

:build_platform
set "OS=%~1"
set "ARCH=%~2"
set "LABEL=%~3"
set /a BUILD_COUNT+=1

echo  ---------------------------------------------
echo   [%BUILD_COUNT%] Building %LABEL% (%OS%/%ARCH%)
echo.

set "BIN_NAME=%APP_NAME%-%VERSION%-%OS%-%ARCH%.exe"

set "WAILS_OUT=%APP_NAME%-%OS%-%ARCH%.exe"
wails build -platform "%OS%/%ARCH%" -o "!WAILS_OUT!" -s -ldflags "-s -w" -trimpath
if errorlevel 1 (
    echo   [FAIL] Build %LABEL% failed
    echo.
    goto :eof
)

set "WAILS_BIN=build\bin\!WAILS_OUT!"
if not exist "!WAILS_BIN!" (
    echo   [FAIL] Build succeeded but binary not found at !WAILS_BIN!
    echo.
    goto :eof
)
copy /y "!WAILS_BIN!" "%OUTPUT_DIR%\!BIN_NAME!" >nul
if not exist "%OUTPUT_DIR%\!BIN_NAME!" (
    echo   [FAIL] Failed to copy binary to output directory
    echo.
    goto :eof
)

for %%F in ("%OUTPUT_DIR%\!BIN_NAME!") do (
    set "FSIZE=%%~zF"
    set /a SIZE_MB=!FSIZE! / 1048576
    echo   [OK] !BIN_NAME!  ^(!SIZE_MB! MB^)
)
set /a SUCCESS_COUNT+=1
echo.
goto :eof

:usage
echo.
echo  Usage:
echo    build.cmd [options] [platforms...]
echo.
echo  Platforms:
echo    windows          Windows x64 + ARM64
echo    darwin / macos   macOS x64 + ARM64 (requires macOS)
echo    linux            Linux x64 + ARM64
echo    all              All platforms (default)
echo.
echo  Options:
echo    -v, --version VER   Set version (default: dev)
echo    -o, --output DIR    Output directory (default: build\releases)
echo    -h, --help          Show help
echo.
echo  Examples:
echo    build.cmd                          Build all platforms
echo    build.cmd windows                  Windows only
echo    build.cmd -v 1.0.0 windows linux   Version + specific platforms
echo.
exit /b 0