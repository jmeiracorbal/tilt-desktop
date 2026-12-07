#!/bin/bash
set -euo pipefail

if [[ $# -ne 3 ]]; then
  echo "Usage: bash packaging/macos/build.sh <macos-arm64|macos-amd64> <output.pkg> <development|release>" >&2
  exit 2
fi

target=$1
output=$2
mode=$3
case "$mode" in
  development) ;;
  release)
    : "${MACOS_SIGNING_KEYCHAIN:?}" "${MACOS_APP_IDENTITY:?}" "${MACOS_INSTALLER_IDENTITY:?}"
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

pkgbuild --root "$work/root" \
  --component-plist "$script_dir/component.plist" \
  --identifier dev.tilt-desktop.pkg --version "$version" \
  --install-location /Applications "$work/desktop.pkg"

sed -e "s/@ARCH@/$arch/g" -e "s/@VERSION@/$version/g" \
  "$script_dir/distribution.xml" > "$work/distribution.xml"
mkdir "$work/resources"
cp "$script_dir/resources/"*.rtf "$work/resources/"
sips -Z 104 "$script_dir/../../cmd/tilt-desktop/Icon.png" --out "$work/resources/logo.png"
product_args=(--distribution "$work/distribution.xml" --package-path "$work" --resources "$work/resources")
if [[ "$mode" == release ]]; then
  product_args+=(--sign "$MACOS_INSTALLER_IDENTITY" --keychain "$MACOS_SIGNING_KEYCHAIN" --timestamp)
fi
productbuild "${product_args[@]}" "$output"
test -s "$output"
