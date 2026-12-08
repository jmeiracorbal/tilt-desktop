#!/usr/bin/env bash
set -euo pipefail

. /etc/os-release
case "$ID" in
  ubuntu|debian) apt-get update; manager=apt-get ;;
  fedora) manager=dnf ;;
  *) exit 2 ;;
esac
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
cp /packages/TiltDesktop-linux-amd64.deb /packages/TiltDesktop-linux-amd64.rpm "$work/"
(cd "$work" && sha256sum -- TiltDesktop-linux-amd64.deb TiltDesktop-linux-amd64.rpm > SHA256SUMS)
mkdir "$work/bin"
install -m 0755 /tests/tests/curl.sh "$work/bin/curl"

run_installer() {
  PATH="$work/bin:$PATH" INSTALLER_FIXTURE="$work" bash /tests/install.sh "$@"
}

# A bad or absent checksum must prevent installation.
cp "$work/SHA256SUMS" "$work/good"
sed -i "s/^[0-9a-f]\{64\}/$(printf "%064d" 0)/" "$work/SHA256SUMS"
if run_installer; then echo "Bad checksum was accepted" >&2; exit 1; fi
test ! -e /usr/bin/tilt-desktop
: > "$work/SHA256SUMS"
if run_installer v0.0.1; then echo "Missing checksum was accepted" >&2; exit 1; fi
test ! -e /usr/bin/tilt-desktop
mv "$work/good" "$work/SHA256SUMS"

run_installer
test -x /usr/bin/tilt-desktop
test -s /usr/share/applications/tilt-desktop.desktop
test -s /usr/share/pixmaps/tilt-desktop.png
ldd /usr/bin/tilt-desktop > "$work/ldd"
if grep -F "not found" "$work/ldd"; then exit 1; fi
"$manager" remove -y tilt-desktop
test ! -e /usr/bin/tilt-desktop
test ! -e /usr/share/applications/tilt-desktop.desktop
test ! -e /usr/share/pixmaps/tilt-desktop.png
