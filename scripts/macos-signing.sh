#!/usr/bin/env bash
# Source from package-macos.sh. Uses the existing CI Developer ID bundle;
# Relay needs no provisioning profile or restricted entitlements.
relay_keychain=''
relay_old_keychains=()
relay_notary_key=''
relay_notary_id=''
relay_notary_issuer=''
relay_signing_init() {
  local work="$1"
  [ -n "${OPX_SIGNING_FILE:-}" ] || return 0
  : "${OPX_SIGNING_PASSWORD:?signing bundle password required}"
  mkdir -p "$work/signing"
  unzip -q "$OPX_SIGNING_FILE" -d "$work/signing"
  relay_notary_key="$work/signing/asc-api-key.p8"
  relay_notary_id="$(sed -n 's/^KEY_ID=\([A-Z0-9]\{10\}\)$/\1/p' "$work/signing/asc-api-key.txt")"
  relay_notary_issuer="$(grep -oiE '[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}' "$work/signing/asc-api-key.txt" | head -1)"
  [ -n "$relay_notary_id" ] && [ -n "$relay_notary_issuer" ] || { echo 'Invalid notarization key metadata' >&2; return 3; }
  while IFS= read -r path; do
    relay_old_keychains+=("$(printf '%s' "$path" | sed 's/^[[:space:]]*"//;s/"[[:space:]]*$//')")
  done < <(security list-keychains -d user)
  relay_keychain="$work/relay-signing.keychain-db"
  local password
  password="$(openssl rand -hex 32)"
  security create-keychain -p "$password" "$relay_keychain"
  security set-keychain-settings -lut 7200 "$relay_keychain"
  security unlock-keychain -p "$password" "$relay_keychain"
  security import "$work/signing/developer-id.p12" -k "$relay_keychain" -P "$OPX_SIGNING_PASSWORD" -T /usr/bin/codesign >/dev/null
  security set-key-partition-list -S apple-tool:,apple:,codesign: -s -k "$password" "$relay_keychain" >/dev/null
  security list-keychains -d user -s "$relay_keychain" "${relay_old_keychains[@]}"
  OPX_MACOS_SIGN_IDENTITY="$(security find-identity -v -p codesigning "$relay_keychain" | awk '/Developer ID Application/ {print $2; exit}')"
  [ -n "$OPX_MACOS_SIGN_IDENTITY" ] || { echo 'No Developer ID Application identity in bundle' >&2; return 4; }
}
relay_signing_cleanup() {
  if [ -n "$relay_keychain" ]; then
    security list-keychains -d user -s "${relay_old_keychains[@]}" >/dev/null 2>&1 || true
    security delete-keychain "$relay_keychain" >/dev/null 2>&1 || true
  fi
}
relay_notarize() {
  local target="$1" report="$2"
  if [ -n "$relay_notary_key" ]; then
    xcrun notarytool submit "$target" --key "$relay_notary_key" --key-id "$relay_notary_id" --issuer "$relay_notary_issuer" --wait --timeout 45m --output-format json > "$report"
  elif [ -n "${OPX_NOTARY_PROFILE:-}" ]; then
    xcrun notarytool submit "$target" --keychain-profile "$OPX_NOTARY_PROFILE" --wait --timeout 45m --output-format json > "$report"
  else
    return 0
  fi
  python3 -c 'import json,sys; assert json.load(open(sys.argv[1]))["status"] == "Accepted", "notarization failed"' "$report"
}
