#!/usr/bin/env bash
set -euo pipefail
[[ $# -eq 1 ]] || exit 2
packages=$(realpath "$1")
repo=$(cd "$(dirname "$0")/../.." && pwd)
# Test the installer with the actual built packages and a fixture HTTP client.
# Package managers are real, and execute inside disposable native containers.
for image in ubuntu:24.04 debian:13 fedora:44; do
  docker run --rm \
    -v "$packages:/packages:ro" \
    -v "$repo/packaging/linux:/tests:ro" \
    "$image" bash -euc '
      . /etc/os-release
      case "$ID" in
        ubuntu|debian) apt-get update; apt-get install -y --no-install-recommends ca-certificates curl; manager=apt-get ;;
        fedora) dnf -y install curl; manager=dnf ;;
        *) exit 2 ;;
      esac
      work=$(mktemp -d)
      trap "rm -rf \"$work\"" EXIT
      cp /packages/TiltDesktop-linux-amd64.* "$work/"
      (cd "$work" && sha256sum -- TiltDesktop-linux-amd64.deb TiltDesktop-linux-amd64.rpm > SHA256SUMS)
      mkdir "$work/bin"
      export INSTALLER_FIXTURE="$work"
      install -m 0755 /tests/test-curl.sh "$work/bin/curl"
      export PATH="$work/bin:$PATH"

      # A bad manifest must prevent installation.
      cp "$work/SHA256SUMS" "$work/good"
      sed -i "s/^[0-9a-f]\{64\}/$(printf "%064d" 0)/" "$work/SHA256SUMS"
      if bash /tests/install.sh; then echo "Bad checksum was accepted" >&2; exit 1; fi
      test ! -e /usr/bin/tilt-desktop
      mv "$work/good" "$work/SHA256SUMS"

      bash /tests/install.sh
      test -x /usr/bin/tilt-desktop
      test -s /usr/share/applications/tilt-desktop.desktop
      test -s /usr/share/pixmaps/tilt-desktop.png
      ldd /usr/bin/tilt-desktop > "$work/ldd"
      if grep -F "not found" "$work/ldd"; then exit 1; fi
      "$manager" remove -y tilt-desktop
      test ! -e /usr/bin/tilt-desktop
      test ! -e /usr/share/applications/tilt-desktop.desktop
      test ! -e /usr/share/pixmaps/tilt-desktop.png
    '
done
