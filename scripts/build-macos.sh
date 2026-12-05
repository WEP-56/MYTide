#!/usr/bin/env bash
# Builds MYTide for macOS with the MyGo version pinned in go.mod, writing
# build/darwin-<arch>/MYTide.app and the disk image beside it. Pass amd64,
# arm64 or universal; the default is the architecture of this Mac.
#
# MyGo needs no cgo and no Xcode project: the .app, its .icns icon, the
# ad-hoc signature and the dmg all come from `go tool mygo build` on macOS.
set -euo pipefail

cd "$(dirname "$0")/.."

case "${1:-}" in
  "") arch="$(uname -m)"
      case "$arch" in
        x86_64) arch="amd64" ;;
        arm64) arch="arm64" ;;
        *) echo "unsupported architecture: $arch" >&2; exit 2 ;;
      esac ;;
  amd64 | arm64 | universal) arch="$1" ;;
  *) echo "usage: $0 [amd64|arm64|universal]" >&2; exit 2 ;;
esac

export CGO_ENABLED=0
go tool mygo build -platform "darwin/$arch"

# The licence files ship beside the app, as the Windows build puts them
# beside the exe; copying them into the bundle would break its signature.
output="build/darwin-$arch"
cp LICENSE THIRD_PARTY_NOTICES.md README.md CHANGELOG.md "$output/"
echo "Built $output/MYTide.app"
