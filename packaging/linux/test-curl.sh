#!/usr/bin/env bash
set -euo pipefail
output=
writeout=
url=
while [[ $# -gt 0 ]]; do
  case "$1" in
    --proto|--tlsv1.2) shift; if [[ "$1" == '=https' ]]; then shift; fi ;;
    --fail|--silent|--show-error|--location) shift ;;
    --output) output=$2; shift 2 ;;
    --write-out) writeout=$2; shift 2 ;;
    https://*) url=$1; shift ;;
    *) echo "Unexpected curl argument: $1" >&2; exit 1 ;;
  esac
done
base=https://github.com/jmeiracorbal/tilt-desktop/releases
if [[ "$url" == "$base/latest" && "$writeout" == '%{url_effective}' && "$output" == /dev/null ]]; then
  printf '%s' "$base/tag/v0.0.1"
  exit
fi
case "$url" in
  "$base/download/v0.0.1/SHA256SUMS"|"$base/download/v0.0.1/TiltDesktop-linux-amd64.deb"|"$base/download/v0.0.1/TiltDesktop-linux-amd64.rpm")
    cp "$INSTALLER_FIXTURE/${url##*/}" "$output" ;;
  *) echo "Unexpected download URL: $url" >&2; exit 1 ;;
esac
