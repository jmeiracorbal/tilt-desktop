#!/usr/bin/env bash
set -euo pipefail

# Download the selected published native package, verify its checksum, then
# delegate ownership, dependencies and removal to the system package manager.
main() {
  local base tag url asset manager work effective
  base=https://github.com/jmeiracorbal/tilt-desktop/releases
  [[ $# -le 1 ]] || { echo "Usage: install.sh [version-tag]" >&2; return 2; }
  [[ "$(uname -s)" == Linux && "$(uname -m)" == x86_64 ]] || { echo "Linux x86_64 required" >&2; return 1; }
  [[ -r /etc/os-release ]] || { echo "Missing /etc/os-release" >&2; return 1; }
  # shellcheck source=/etc/os-release
  . /etc/os-release
  case "${ID:-}" in
    debian|ubuntu) manager=apt-get; asset=TiltDesktop-linux-amd64.deb ;;
    fedora|rhel|rocky|almalinux|centos) manager=dnf; asset=TiltDesktop-linux-amd64.rpm ;;
    *) echo "Unsupported Linux distribution: ${ID:-unknown}" >&2; return 1 ;;
  esac
  for tool in curl sha256sum "$manager"; do
    command -v "$tool" >/dev/null || { echo "Required command unavailable: $tool" >&2; return 1; }
  done
  local elevation=()
  if [[ $EUID -ne 0 ]]; then
    command -v sudo >/dev/null || { echo "sudo is required to install the system package" >&2; return 1; }
    elevation=(sudo)
  fi
  local options=(--proto '=https' --tlsv1.2 --fail --silent --show-error --location)
  if [[ $# -eq 1 ]]; then
    tag=$1
  else
    effective=$(curl "${options[@]}" --output /dev/null --write-out '%{url_effective}' "$base/latest")
    [[ "$effective" == "$base/tag/"* ]] || { echo "No published stable release found" >&2; return 1; }
    tag=${effective#"$base/tag/"}
  fi
  [[ "$tag" =~ ^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)(-[0-9A-Za-z-]+(\.[0-9A-Za-z-]+)*)?$ ]] || { echo "Invalid release version: $tag" >&2; return 1; }
  url="$base/download/$tag"
  work=$(mktemp -d)
  # Use an EXIT trap with an expanded, shell-escaped path, including when
  # running the script through a pipe.
  trap "$(printf 'rm -rf -- %q' "$work")" EXIT
  curl "${options[@]}" --output "$work/SHA256SUMS" "$url/SHA256SUMS"
  curl "${options[@]}" --output "$work/$asset" "$url/$asset"
  awk -v file="$asset" '$2 == file && length($1) == 64 && $1 ~ /^[0-9a-f]+$/ && NF == 2 { print $1 "  " file; count++ } END { if (count != 1) exit 1 }' \
    "$work/SHA256SUMS" > "$work/package.sha256"
  (cd "$work" && sha256sum --strict --check package.sha256)
  chmod 0755 "$work"
  chmod 0644 "$work/$asset"
  "${elevation[@]}" "$manager" install -y "$work/$asset"
}
main "$@"
