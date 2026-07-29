#!/usr/bin/env sh
set -eu

repository_root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
version=0.1.0
test_root=$(mktemp -d)
cleanup() { rm -rf -- "$test_root"; }
trap cleanup EXIT HUP INT TERM

for target in darwin-amd64 darwin-arm64 linux-amd64 linux-arm64 windows-amd64.exe windows-arm64.exe; do
  printf 'unsigned-%s\n' "$target" > "$test_root/superec-$version-$target"
done

sh "$repository_root/scripts/rebuild-release-checksums.sh" "$test_root" "$version"
[ "$(wc -l < "$test_root/SHA256SUMS" | tr -d ' ')" = 6 ] || { echo 'FAIL: expected six checksums' >&2; exit 1; }
if grep -q "$test_root" "$test_root/SHA256SUMS"; then
  echo 'FAIL: checksum manifest contains host paths' >&2
  exit 1
fi

old_darwin=$(grep "  superec-$version-darwin-amd64$" "$test_root/SHA256SUMS")
old_windows=$(grep "  superec-$version-windows-amd64.exe$" "$test_root/SHA256SUMS")
printf 'signed-windows-amd64\n' > "$test_root/superec-$version-windows-amd64.exe"
sh "$repository_root/scripts/rebuild-release-checksums.sh" "$test_root" "$version"
new_darwin=$(grep "  superec-$version-darwin-amd64$" "$test_root/SHA256SUMS")
new_windows=$(grep "  superec-$version-windows-amd64.exe$" "$test_root/SHA256SUMS")
[ "$old_darwin" = "$new_darwin" ] || { echo 'FAIL: unchanged Darwin checksum moved' >&2; exit 1; }
[ "$old_windows" != "$new_windows" ] || { echo 'FAIL: signed Windows checksum was not updated' >&2; exit 1; }

rm -f "$test_root/superec-$version-linux-arm64"
if sh "$repository_root/scripts/rebuild-release-checksums.sh" "$test_root" "$version" >/dev/null 2>&1; then
  echo 'FAIL: missing artifact was accepted' >&2
  exit 1
fi
printf 'restored\n' > "$test_root/superec-$version-linux-arm64"
printf 'unexpected\n' > "$test_root/superec-$version-windows-386.exe"
if sh "$repository_root/scripts/rebuild-release-checksums.sh" "$test_root" "$version" >/dev/null 2>&1; then
  echo 'FAIL: unexpected artifact was accepted' >&2
  exit 1
fi

echo 'Release checksum contract tests passed.'
