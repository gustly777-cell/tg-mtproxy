#!/usr/bin/env bash
set -euo pipefail

BIN="dist"
mkdir -p "$BIN"

build() {
    local os=$1 arch=$2 ext=${3:-""}
    local out="$BIN/tg-mtproxy_${os}_${arch}${ext}"
    echo "Building $out ..."
    GOOS=$os GOARCH=$arch go build -ldflags="-s -w" -o "$out" .
}

build windows amd64 .exe
build windows 386   .exe
build linux   amd64
build linux   arm64
build linux   386
build linux   arm

echo -e "\nDone. Binaries are in ./$BIN/"
