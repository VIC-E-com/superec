#!/usr/bin/env bash
# Verifies the SHA256SUMS update logic used in the release workflow's
# sign-macos job: darwin entries updated, other entries preserved.
set -euo pipefail

TMP=$(mktemp -d)
cd "$TMP"

# Simulate build.sh output: 6 targets + SHA256SUMS.
echo "unsigned-darwin-amd64" > superec-0.1.0-darwin-amd64
echo "unsigned-darwin-arm64" > superec-0.1.0-darwin-arm64
echo "linux-amd64" > superec-0.1.0-linux-amd64
echo "linux-arm64" > superec-0.1.0-linux-arm64
echo "windows-amd64" > superec-0.1.0-windows-amd64.exe
echo "windows-arm64" > superec-0.1.0-windows-arm64.exe
sha256sum superec-* > SHA256SUMS
ORIGINAL_LINES=$(wc -l < SHA256SUMS)

# Simulate signed darwin binaries (different content = different hash).
mkdir signed
echo "signed-darwin-amd64" > signed/superec-0.1.0-darwin-amd64
echo "signed-darwin-arm64" > signed/superec-0.1.0-darwin-arm64

# Same update logic as the workflow (GNU sed here, BSD sed -i '' on macOS).
for binary in signed/superec-*-darwin-*; do
  name=$(basename "$binary")
  hash=$(shasum -a 256 "$binary" | awk '{print $1}')
  sed -i "s|^[0-9a-f]\{64\}  $name\$|$hash  $name|" SHA256SUMS
done

# Verify: all 6 lines preserved, darwin updated, others unchanged.
[ "$(wc -l < SHA256SUMS)" = "$ORIGINAL_LINES" ] || { echo "FAIL: line count changed"; exit 1; }

AMD64_HASH=$(shasum -a 256 signed/superec-0.1.0-darwin-amd64 | awk '{print $1}')
ARM64_HASH=$(shasum -a 256 signed/superec-0.1.0-darwin-arm64 | awk '{print $1}')
LINUX_HASH=$(sha256sum superec-0.1.0-linux-amd64 | awk '{print $1}')
WINDOWS_HASH=$(sha256sum superec-0.1.0-windows-amd64.exe | awk '{print $1}')

grep -q "$AMD64_HASH  superec-0.1.0-darwin-amd64" SHA256SUMS || { echo "FAIL: amd64 hash not updated"; exit 1; }
grep -q "$ARM64_HASH  superec-0.1.0-darwin-arm64" SHA256SUMS || { echo "FAIL: arm64 hash not updated"; exit 1; }
grep -q "$LINUX_HASH  superec-0.1.0-linux-amd64" SHA256SUMS || { echo "FAIL: linux hash corrupted"; exit 1; }
grep -q "$WINDOWS_HASH  superec-0.1.0-windows-amd64.exe" SHA256SUMS || { echo "FAIL: windows hash corrupted"; exit 1; }

echo "SHA256SUMS after update:"
cat SHA256SUMS
echo "CHECKSUM_UPDATE_OK"
rm -rf "$TMP"
