#!/bin/bash
set -euo pipefail

if [[ $# -ne 2 ]]; then
  echo "Usage: bash packaging/macos/build.sh <macos-arm64|macos-amd64> <output.pkg>" >&2
  exit 2
fi

target=$1
output=$2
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

script_dir=$(cd "$(dirname "$0")" && pwd)
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

mkdir "$work/root"
ditto TiltDesktop.app "$work/root/TiltDesktop.app"
bundle="$work/root/TiltDesktop.app"
plist="$bundle/Contents/Info.plist"
executable=$(/usr/libexec/PlistBuddy -c 'Print :CFBundleExecutable' "$plist")
lipo "$bundle/Contents/MacOS/$executable" -verify_arch "$arch"
plutil -replace CFBundleShortVersionString -string "$version" "$plist"
plutil -replace CFBundleVersion -string "$version" "$plist"

# Metadata changes invalidate the original signature. Use only an ad-hoc
# signature for these development packages, not a Developer ID signature.
codesign --force --sign - --timestamp=none "$bundle"
codesign --verify --strict "$bundle"

pkgbuild --root "$work/root" \
  --component-plist "$script_dir/component.plist" \
  --identifier dev.tilt-desktop.pkg --version "$version" \
  --install-location /Applications "$work/desktop.pkg"

sed -e "s/@ARCH@/$arch/g" -e "s/@VERSION@/$version/g" \
  "$script_dir/distribution.xml" > "$work/distribution.xml"
productbuild --distribution "$work/distribution.xml" \
  --package-path "$work" "$output"
test -s "$output"
