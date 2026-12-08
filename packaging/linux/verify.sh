#!/usr/bin/env bash
set -euo pipefail
[[ $# -eq 1 ]] || exit 2
packages=$(realpath "$1")
repo=$(cd "$(dirname "$0")/../.." && pwd)
# The package managers run in disposable target-system containers.
for image in ubuntu:24.04 debian:13 fedora:44; do
  docker run --rm \
    -v "$packages:/packages:ro" \
    -v "$repo/packaging/linux:/tests:ro" \
    "$image" bash /tests/tests/install.sh
done
