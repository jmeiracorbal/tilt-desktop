#!/usr/bin/env bash
set -euo pipefail

[[ $# -eq 1 ]] || { echo "Usage: $0 <output-directory>" >&2; exit 2; }
[[ "$(uname -s)" == Linux && "$(uname -m)" == x86_64 ]] || { echo "Linux x86_64 required" >&2; exit 1; }
output=$(realpath -m "$1")
mkdir -p "$output"
repo=$(cd "$(dirname "$0")/../.." && pwd)
cd "$repo"
version=0.0.1
if [[ "${GITHUB_REF_TYPE:-}" == tag ]]; then
  tag=${GITHUB_REF_NAME:?}
  [[ "$tag" =~ ^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)(-[0-9A-Za-z-]+(\.[0-9A-Za-z-]+)*)?$ ]] || { echo "Invalid release tag" >&2; exit 1; }
  version=${tag#v}
fi
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
payload="$work/payload"
mkdir -p "$payload/usr/bin" "$payload/usr/share/applications" "$payload/usr/share/pixmaps"
CGO_ENABLED=1 go build -trimpath -o "$payload/usr/bin/tilt-desktop" ./cmd/tilt-desktop
install -m 0644 packaging/linux/tilt-desktop.desktop "$payload/usr/share/applications/tilt-desktop.desktop"
install -m 0644 cmd/tilt-desktop/Icon.png "$payload/usr/share/pixmaps/tilt-desktop.png"
desktop-file-validate "$payload/usr/share/applications/tilt-desktop.desktop"

debversion=${version/-/~}
cp -a "$payload" "$work/deb"
mkdir -p "$work/deb/DEBIAN" "$work/debian"
cp packaging/linux/debian/control "$work/debian/control"
depends=$(cd "$work" && dpkg-shlibdeps -O -e"$payload/usr/bin/tilt-desktop")
[[ "$depends" == shlibs:Depends=* && -n "${depends#shlibs:Depends=}" ]]
awk '!/^Source:/ && NF { print }' packaging/linux/debian/control > "$work/deb/DEBIAN/control"
printf 'Version: %s\nDepends: %s\n' "$debversion" "${depends#shlibs:Depends=}" >> "$work/deb/DEBIAN/control"
dpkg-deb --root-owner-group --build "$work/deb" "$output/TiltDesktop-linux-amd64.deb"

# Build the RPM using Fedora's dependency generators and packaging macros.
# The shared executable is built on Ubuntu 24.04; target compatibility is
# verified separately by the native package managers.
docker run --rm \
  -v "$payload:/payload:ro" \
  -v "$repo/packaging/linux:/packaging:ro" \
  -v "$output:/output" \
  -e "PACKAGE_VERSION=$version" -e "OUTPUT_UID=$(id -u)" -e "OUTPUT_GID=$(id -g)" \
  fedora:44 bash /packaging/rpm/build.sh
