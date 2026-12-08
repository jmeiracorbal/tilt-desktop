#!/usr/bin/env bash
set -euo pipefail

dnf -y install rpm-build redhat-rpm-config
numeric=${PACKAGE_VERSION%%-*}
release=1
if [[ "$PACKAGE_VERSION" == *-* ]]; then
  release="0.${PACKAGE_VERSION#*-}"
  release=${release//-/.}
fi
rpmbuild -bb --define "package_version $numeric" --define "package_release $release" /packaging/tilt-desktop.spec
shopt -s nullglob
packages=(/root/rpmbuild/RPMS/x86_64/tilt-desktop-*.rpm)
test "${#packages[@]}" -eq 1
install -m 0644 "${packages[0]}" /output/TiltDesktop-linux-amd64.rpm
chown "$OUTPUT_UID:$OUTPUT_GID" /output/TiltDesktop-linux-amd64.rpm
