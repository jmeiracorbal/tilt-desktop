#!/bin/bash
set -euo pipefail

if [[ $# -ne 2 ]]; then
  echo "Usage: bash packaging/macos/release.sh <macos-arm64|macos-amd64> <output.pkg>" >&2
  exit 2
fi
if [[ "${GITHUB_REF_TYPE:-}" != tag || "${GITHUB_EVENT_NAME:-}" != push ]]; then
  echo "Signed release packaging requires a tag push" >&2
  exit 1
fi

: "${APPLE_CERTIFICATES_P12_BASE64:?Missing signing certificates}"
: "${APPLE_CERTIFICATES_PASSWORD:?Missing certificate password}"
: "${APPLE_NOTARY_KEY_BASE64:?Missing notarization API key}"
: "${APPLE_NOTARY_KEY_ID:?Missing notarization key ID}"
: "${APPLE_NOTARY_ISSUER_ID:?Missing notarization issuer ID}"
: "${MACOS_APP_IDENTITY:?Missing Developer ID Application identity}"
: "${MACOS_INSTALLER_IDENTITY:?Missing Developer ID Installer identity}"

case "$MACOS_APP_IDENTITY" in
  "Developer ID Application: "*) ;;
  *) echo "Invalid application signing identity" >&2; exit 2 ;;
esac
case "$MACOS_INSTALLER_IDENTITY" in
  "Developer ID Installer: "*) ;;
  *) echo "Invalid installer signing identity" >&2; exit 2 ;;
esac

git merge-base --is-ancestor HEAD origin/main

script_dir=$(cd "$(dirname "$0")" && pwd)
umask 077
work=$(mktemp -d)
keychain="$work/signing.keychain-db"
cleanup() {
  local status=$?
  trap - EXIT
  set +e
  if [[ -f "$keychain" ]]; then
    security delete-keychain "$keychain"
    if [[ $? -ne 0 ]]; then status=1; fi
  fi
  rm -rf "$work"
  if [[ $? -ne 0 ]]; then status=1; fi
  exit "$status"
}
trap cleanup EXIT

printf '%s' "$APPLE_CERTIFICATES_P12_BASE64" | base64 -D > "$work/certificates.p12"
printf '%s' "$APPLE_NOTARY_KEY_BASE64" | base64 -D > "$work/notary.p8"
unset APPLE_CERTIFICATES_P12_BASE64 APPLE_NOTARY_KEY_BASE64
password=$(openssl rand -hex 32)
security create-keychain -p "$password" "$keychain"
security set-keychain-settings -lut 3600 "$keychain"
security unlock-keychain -p "$password" "$keychain"
security import "$work/certificates.p12" -k "$keychain" -P "$APPLE_CERTIFICATES_PASSWORD" \
  -T /usr/bin/codesign -T /usr/bin/productbuild -T /usr/bin/productsign
security set-key-partition-list -S apple-tool:,apple:,codesign: -s -k "$password" "$keychain" >/dev/null
rm "$work/certificates.p12"
unset password APPLE_CERTIFICATES_PASSWORD

export MACOS_SIGNING_KEYCHAIN="$keychain"
bash "$script_dir/build.sh" "$1" "$2" release

xcrun notarytool submit "$2" --key "$work/notary.p8" \
  --key-id "$APPLE_NOTARY_KEY_ID" --issuer "$APPLE_NOTARY_ISSUER_ID" \
  --wait --timeout 20m --output-format json > "$work/notary.json"
cat "$work/notary.json"
status=$(plutil -extract status raw -o - "$work/notary.json")
if [[ "$status" != Accepted ]]; then
  echo "Apple notarization did not return Accepted: $status" >&2
  exit 1
fi

xcrun stapler staple "$2"
xcrun stapler validate "$2"
pkgutil --check-signature "$2"
spctl --assess --type install --verbose=2 "$2"
