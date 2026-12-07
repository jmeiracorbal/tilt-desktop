#!/bin/bash
set -euo pipefail

if [[ $# -ne 3 ]]; then
  echo "Usage: bash packaging/macos/verify.sh <macos-arm64|macos-amd64> <image.dmg> <development|release>" >&2
  exit 2
fi
case "$1" in
  macos-arm64) arch=arm64 ;;
  macos-amd64) arch=x86_64 ;;
  *) echo "Unsupported macOS target: $1" >&2; exit 2 ;;
esac
case "$3" in
  development|release) ;;
  *) echo "Unsupported verification mode: $3" >&2; exit 2 ;;
esac
test "$(uname -m)" = "$arch"
hdiutil verify "$2"
if [[ "$3" == release ]]; then
  codesign --verify --strict "$2"
  xcrun stapler validate "$2"
  spctl --assess --type open --context context:primary-signature --verbose=2 "$2"
fi

work=$(mktemp -d)
mounted=false
cleanup() {
  local status=$?
  trap - EXIT
  if [[ "$mounted" == true ]]; then
    if ! hdiutil detach "$work/mount"; then
      echo "Unable to detach verification disk image" >&2
      exit 1
    fi
  fi
  if ! rm -rf "$work"; then status=1; fi
  exit "$status"
}
trap cleanup EXIT
mkdir "$work/mount" "$work/Applications"
hdiutil attach "$2" -readonly -nobrowse -mountpoint "$work/mount"
mounted=true

test -d "$work/mount/TiltDesktop.app"
test -L "$work/mount/Applications"
test "$(readlink "$work/mount/Applications")" = /Applications
test -s "$work/mount/.VolumeIcon.icns"

# Reproduce the app copy without touching the runner's /Applications.
ditto "$work/mount/TiltDesktop.app" "$work/Applications/TiltDesktop.app"
hdiutil detach "$work/mount"
mounted=false
bundle="$work/Applications/TiltDesktop.app"
plist="$bundle/Contents/Info.plist"
test "$(/usr/libexec/PlistBuddy -c 'Print :CFBundleIdentifier' "$plist")" = dev.tilt-desktop
executable=$(/usr/libexec/PlistBuddy -c 'Print :CFBundleExecutable' "$plist")
test -x "$bundle/Contents/MacOS/$executable"
lipo "$bundle/Contents/MacOS/$executable" -verify_arch "$arch"
codesign --verify --strict "$bundle"
if [[ "$3" == release ]]; then
  spctl --assess --type execute --verbose=2 "$bundle"
fi
