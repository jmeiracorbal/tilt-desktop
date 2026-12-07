#!/bin/bash
set -euo pipefail

if [[ $# -ne 3 ]]; then
  echo "Usage: bash packaging/macos/build.sh <macos-arm64|macos-amd64> <output.dmg> <development|release>" >&2
  exit 2
fi

target=$1
output=$2
mode=$3
case "$mode" in
  development) ;;
  release)
    : "${MACOS_SIGNING_KEYCHAIN:?}" "${MACOS_APP_IDENTITY:?}"
    ;;
  *) echo "Unsupported signing mode: $mode" >&2; exit 2 ;;
esac
case "$target" in
  macos-arm64) arch=arm64 ;;
  macos-amd64) arch=x86_64 ;;
  *) echo "Unsupported macOS target: $target" >&2; exit 2 ;;
esac

if [[ "$(uname -m)" != "$arch" ]]; then
  echo "Native $arch runner required" >&2
  exit 1
fi

version=0.0.1
if [[ "${GITHUB_REF_TYPE:-}" == tag ]]; then
  tag=${GITHUB_REF_NAME:?}
  if [[ ! "$tag" =~ ^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)(-[0-9A-Za-z-]+(\.[0-9A-Za-z-]+)*)?$ ]]; then
    echo "Invalid release tag: $tag" >&2
    exit 1
  fi
  version=${tag#v}
  version=${version%%-*}
fi

work=$(mktemp -d)
mounted=false
cleanup() {
  local status=$?
  trap - EXIT
  if [[ "$mounted" == true ]]; then
    if ! hdiutil detach "$work/mount"; then
      echo "Unable to detach temporary disk image" >&2
      exit 1
    fi
  fi
  if ! rm -rf "$work"; then status=1; fi
  exit "$status"
}
trap cleanup EXIT

mkdir "$work/root"
ditto TiltDesktop.app "$work/root/TiltDesktop.app"
bundle="$work/root/TiltDesktop.app"
plist="$bundle/Contents/Info.plist"
executable=$(/usr/libexec/PlistBuddy -c 'Print :CFBundleExecutable' "$plist")
lipo "$bundle/Contents/MacOS/$executable" -verify_arch "$arch"
plutil -replace CFBundleShortVersionString -string "$version" "$plist"
plutil -replace CFBundleVersion -string "$version" "$plist"

# Metadata changes invalidate the original signature. Development builds are
# explicitly ad-hoc signed; release builds must use Developer ID.
case "$mode" in
  development)
    codesign --force --sign - --timestamp=none "$bundle"
    ;;
  release)
    codesign --force --sign "$MACOS_APP_IDENTITY" --keychain "$MACOS_SIGNING_KEYCHAIN" \
      --options runtime --timestamp "$bundle"
    ;;
esac
codesign --verify --strict "$bundle"

# Reuse the app's signed bundle icon on the mounted volume, without adding
# a second graphic asset or requiring Finder scripting in the build runner.
icon=$(/usr/libexec/PlistBuddy -c 'Print :CFBundleIconFile' "$plist")
case "$icon" in
  *.icns) ;;
  *) icon="$icon.icns" ;;
esac
test -s "$bundle/Contents/Resources/$icon"
ditto "$bundle/Contents/Resources/$icon" "$work/root/.VolumeIcon.icns"
ln -s /Applications "$work/root/Applications"

# Construct a writable staging image for volume metadata, then distribute a
# read-only compressed image. No package receipts, install hooks or scripts.
hdiutil create -srcfolder "$work/root" -volname "Tilt Desktop" \
  -fs HFS+ -format UDRW "$work/staging.dmg"
mkdir "$work/mount"
hdiutil attach "$work/staging.dmg" -nobrowse -mountpoint "$work/mount"
mounted=true
xcrun SetFile -a C "$work/mount"
hdiutil detach "$work/mount"
mounted=false
hdiutil convert "$work/staging.dmg" -format UDZO -o "$output"
test -s "$output"

if [[ "$mode" == release ]]; then
  codesign --force --sign "$MACOS_APP_IDENTITY" --keychain "$MACOS_SIGNING_KEYCHAIN" \
    --timestamp --identifier dev.tilt-desktop.dmg "$output"
  codesign --verify --strict "$output"
fi
hdiutil verify "$output"
