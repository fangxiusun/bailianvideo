#!/usr/bin/env bash
# ============================================================
#  bailianvideo - Multi-platform Build Script (Wails v2)
#  Usage:
#    ./build.sh                    # Build all 6 platforms
#    ./build.sh windows linux      # Build specified platforms
#    ./build.sh -v 1.2.3           # Set version
#    ./build.sh -o dist            # Custom output directory
#    ./build.sh -h                 # Show help
# ============================================================

set -euo pipefail

RED='\033[0;31m'; GREEN='\033[0;32m'; YELLOW='\033[1;33m'
CYAN='\033[0;36m'; BOLD='\033[1m'; NC='\033[0m'

info()  { echo -e "${CYAN}[INFO]${NC}  $*"; }
ok()    { echo -e "${GREEN}[ OK ]${NC}  $*"; }
warn()  { echo -e "${YELLOW}[WARN]${NC}  $*"; }
fail()  { echo -e "${RED}[FAIL]${NC}  $*"; exit 1; }

# Ensure GOPATH/bin is in PATH (wails, go tools)
GOPATH_BIN="$(go env GOPATH 2>/dev/null)/bin"
if [[ -d "$GOPATH_BIN" ]]; then
  export PATH="$GOPATH_BIN:$PATH"
fi

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
APP_NAME="$(grep -oP '"outputfilename"\s*:\s*"\K[^"]+' "$SCRIPT_DIR/wails.json" 2>/dev/null || echo "bailianvideo")"
VERSION="dev"
OUTPUT_DIR=""

declare -A PLATFORMS=(
  [windows/amd64]="Windows x64"
  [windows/arm64]="Windows ARM64"
  [darwin/amd64]="macOS x64 (Intel)"
  [darwin/arm64]="macOS ARM64 (Apple Silicon)"
  [linux/amd64]="Linux x64"
  [linux/arm64]="Linux ARM64"
)
ALL_PLATFORMS=(
  windows/amd64
  windows/arm64
  darwin/amd64
  darwin/arm64
  linux/amd64
  linux/arm64
)

usage() {
  cat <<EOF
${BOLD}Usage:${NC}
  ./build.sh [options] [platforms...]

${BOLD}Platforms:${NC}
  windows          Windows x64 + ARM64
  darwin / macos   macOS x64 + ARM64
  linux            Linux x64 + ARM64
  all              All platforms (default)

${BOLD}Options:${NC}
  -v, --version VER   Set version (default: dev)
  -o, --output DIR    Output directory (default: build/releases)
  -h, --help          Show help

${BOLD}Examples:${NC}
  ./build.sh                          # Build all
  ./build.sh windows                  # Windows only
  ./build.sh -v 1.0.0 windows linux   # Version + specific platforms
EOF
  exit 0
}

BUILD_LIST=()
while [[ $# -gt 0 ]]; do
  case "$1" in
    -h|--help)   usage ;;
    -v|--version) VERSION="$2"; shift 2 ;;
    -o|--output)  OUTPUT_DIR="$2"; shift 2 ;;
    windows)      BUILD_LIST+=(windows/amd64 windows/arm64); shift ;;
    darwin|macos) BUILD_LIST+=(darwin/amd64 darwin/arm64);   shift ;;
    linux)        BUILD_LIST+=(linux/amd64 linux/arm64);     shift ;;
    all)          BUILD_LIST=("${ALL_PLATFORMS[@]}");        shift ;;
    *)            fail "Unknown argument: $1 (use -h for help)" ;;
  esac
done
[[ ${#BUILD_LIST[@]} -eq 0 ]] && BUILD_LIST=("${ALL_PLATFORMS[@]}")

command -v wails >/dev/null 2>&1 || fail "wails CLI not found. Install: go install github.com/wailsapp/wails/v2/cmd/wails@latest"
command -v go    >/dev/null 2>&1 || fail "Go environment not found"

[[ -d "$SCRIPT_DIR/frontend/dist" ]] || warn "frontend/dist not found, build will not include frontend assets"

OUTPUT_DIR="${OUTPUT_DIR:-$SCRIPT_DIR/build/releases}"

echo ""
echo -e "${BOLD}=============================================${NC}"
echo -e "${BOLD}  ${APP_NAME} - Multi-platform Build  v${VERSION}${NC}"
echo -e "${BOLD}=============================================${NC}"
echo ""

mkdir -p "$OUTPUT_DIR"
TOTAL=${#BUILD_LIST[@]}
SUCCESS=0
FAILED=()
START_TIME=$(date +%s)

for ((i=0; i<TOTAL; i++)); do
  PLATFORM="${BUILD_LIST[$i]}"
  LABEL="${PLATFORMS[$PLATFORM]}"
  OS="${PLATFORM%%/*}"
  ARCH="${PLATFORM##*/}"

  if [[ "$OS" == "darwin" && "$(uname -s 2>/dev/null)" != "Darwin" ]]; then
    warn "[$((i+1))/$TOTAL] Skip $LABEL - macOS builds require macOS"
    continue
  fi

  echo -e "${CYAN}---------------------------------------------${NC}"
  info "[$((i+1))/$TOTAL] Build ${BOLD}${LABEL}${NC}  ($PLATFORM)"
  echo ""

  BIN_NAME="${APP_NAME}-${VERSION}-${OS}-${ARCH}"
  [[ "$OS" == "windows" ]] && BIN_NAME="${BIN_NAME}.exe"

  if wails build -platform "$PLATFORM" -o "$OUTPUT_DIR/$BIN_NAME" -s -ldflags "-s -w" -trimpath; then
    if [[ -f "$OUTPUT_DIR/$BIN_NAME" ]]; then
      SIZE=$(du -h "$OUTPUT_DIR/$BIN_NAME" | cut -f1)
      ok "Done -> $BIN_NAME  ($SIZE)"
      ((SUCCESS++))
    else
      warn "Build succeeded but binary not found: $OUTPUT_DIR/$BIN_NAME"
      FAILED+=("$LABEL")
    fi
  else
    warn "Build $LABEL failed"
    FAILED+=("$LABEL")
  fi
  echo ""
done

END_TIME=$(date +%s)
ELAPSED=$((END_TIME - START_TIME))
echo -e "${CYAN}---------------------------------------------${NC}"
echo -e "${BOLD}Done${NC}  Success: ${GREEN}${SUCCESS}${NC}/${TOTAL}  Elapsed: ${ELAPSED}s"
echo -e "Output: ${BOLD}${OUTPUT_DIR}${NC}"
ls -1 "$OUTPUT_DIR" 2>/dev/null || true
echo ""