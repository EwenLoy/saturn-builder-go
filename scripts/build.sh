#!/usr/bin/env sh
# Builds Saturn Builder on Linux and macOS.
#
# Fyne requires CGO. Install a C toolchain first:
#   Debian/Ubuntu: sudo apt install build-essential libgl1-mesa-dev xorg-dev \
#                  libwayland-dev libxkbcommon-dev
#   macOS:         xcode-select --install
set -eu

if [ -z "${CC:-}" ] && ! command -v gcc >/dev/null 2>&1 && ! command -v clang >/dev/null 2>&1; then
    echo "error: no C compiler found; Fyne requires CGO" >&2
    exit 1
fi

CGO_ENABLED=1
export CGO_ENABLED

output="${OUTPUT:-bin}"
mkdir -p "$output"

gui="$output/saturn"
if [ "$(uname -s)" = "Darwin" ]; then
    gui="$output/saturn.app/Contents/MacOS/saturn"
    mkdir -p "$(dirname "$gui")"
fi

go build -trimpath -ldflags "-s -w" -o "$gui" ./app

echo "Built $gui"
