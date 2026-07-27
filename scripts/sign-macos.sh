#!/usr/bin/env bash
# Sign and notarize SUPEREC macOS binaries with a Developer ID Application
# certificate. Requires macOS (codesign, notarytool, stapler).
#
# Usage: ./scripts/sign-macos.sh <version> [binary-directory]
#
# Environment (all required):
#   APPLE_DEVELOPER_ID            Developer ID Application identity, e.g.
#                                 "Developer ID Application: VIC-E (ABC123DEF4)"
#   APPLE_ID                      Apple ID email for notarization
#   APPLE_APP_SPECIFIC_PASSWORD   App-specific password for notarization
#   APPLE_TEAM_ID                 10-character Apple Developer Team ID
#
# In CI the certificate is already in the default keychain (imported by the
# workflow). For local use, import your Developer ID certificate first:
#   security import /path/to/developer-id.p12 -P "password" -T /usr/bin/codesign

set -euo pipefail

if [ "$(uname -s)" != "Darwin" ]; then
  echo "macOS signing requires macOS (codesign, notarytool, stapler)." >&2
  exit 1
fi

version=${1:?usage: sign-macos.sh <version> [binary-directory]}
binary_dir=${2:-dist/$version}

if [ ! -d "$binary_dir" ]; then
  echo "Binary directory not found: $binary_dir" >&2
  exit 1
fi

: "${APPLE_DEVELOPER_ID:?APPLE_DEVELOPER_ID is required (full identity string from 'security find-identity -v -p codesigning', e.g. 'Developer ID Application: Name (TEAMID)')}"
: "${APPLE_ID:?APPLE_ID is required (Apple ID email)}"
: "${APPLE_APP_SPECIFIC_PASSWORD:?APPLE_APP_SPECIFIC_PASSWORD is required}"
: "${APPLE_TEAM_ID:?APPLE_TEAM_ID is required (10-character Team ID)}"

found=0
for binary in "$binary_dir"/superec-*-darwin-*; do
  [ -f "$binary" ] || continue
  found=1
  echo "Signing $(basename "$binary")"
  codesign --force --options runtime --timestamp \
    --sign "$APPLE_DEVELOPER_ID" \
    "$binary"
  codesign --verify --verbose=1 "$binary" 2>&1 | tail -1
done
if [ "$found" -eq 0 ]; then
  echo "No darwin binaries found in $binary_dir" >&2
  exit 1
fi

zip_path="$binary_dir/../superec-macos-notarize.zip"
rm -f "$zip_path"
ditto -c -k --keepParent "$binary_dir" "$zip_path"

echo "Submitting to Apple Notary Service..."
xcrun notarytool submit "$zip_path" \
  --apple-id "$APPLE_ID" \
  --password "$APPLE_APP_SPECIFIC_PASSWORD" \
  --team-id "$APPLE_TEAM_ID" \
  --wait

for binary in "$binary_dir"/superec-*-darwin-*; do
  [ -f "$binary" ] || continue
  echo "Stapling $(basename "$binary")"
  xcrun stapler staple "$binary" || {
    echo "::warning::stapler not supported for raw Mach-O binary; notarization is verified by Gatekeeper online"
  }
done

rm -f "$zip_path"
echo "macOS signing and notarization complete for SUPEREC $version."
