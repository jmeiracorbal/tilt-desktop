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
cat > "$work/deb/DEBIAN/control" <<EOF
Package: tilt-desktop
Version: $debversion
Architecture: amd64
Section: devel
Priority: optional
Maintainer: Tilt Desktop maintainers
Depends: ${depends#shlibs:Depends=}
Description: Local Kubernetes development environment manager
 Manage local k3d clusters and Tilt development sessions.
EOF
dpkg-deb --root-owner-group --build "$work/deb" "$output/TiltDesktop-linux-amd64.deb"

# Build the RPM using Fedora's dependency generators and packaging macros.
# The shared executable is built on Ubuntu 24.04; target compatibility is
# verified separately by the native package managers.
docker run --rm \
  -v "$payload:/payload:ro" \
  -v "$repo/packaging/linux/tilt-desktop.spec:/tilt-desktop.spec:ro" \
  -v "$output:/output" \
  -e "PACKAGE_VERSION=$version" -e "OUTPUT_UID=$(id -u)" -e "OUTPUT_GID=$(id -g)" \
  fedora:44 bash -euc '
    dnf -y install rpm-build redhat-rpm-config
    numeric=${PACKAGE_VERSION%%-*}
    release=1
    if [[ "$PACKAGE_VERSION" == *-* ]]; then release="0.${PACKAGE_VERSION#*-}"; release=${release//-/.}; fi
    rpmbuild -bb --define "package_version $numeric" --define "package_release $release" /tilt-desktop.spec
    shopt -s nullglob
    packages=(/root/rpmbuild/RPMS/x86_64/tilt-desktop-*.rpm)
    test "${#packages[@]}" -eq 1
    install -m 0644 "${packages[0]}" /output/TiltDesktop-linux-amd64.rpm
    chown "$OUTPUT_UID:$OUTPUT_GID" /output/TiltDesktop-linux-amd64.rpm
  '
