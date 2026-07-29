#!/usr/bin/env sh
set -eu

release_directory=${1:?usage: rebuild-release-checksums.sh DIRECTORY VERSION}
version=${2:?usage: rebuild-release-checksums.sh DIRECTORY VERSION}

printf '%s\n' "$version" | grep -Eq '^[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.-]+)?$' || {
  echo "Invalid release version: $version" >&2
  exit 2
}
[ -d "$release_directory" ] || { echo "Release directory not found: $release_directory" >&2; exit 1; }

expected="superec-$version-darwin-amd64
superec-$version-darwin-arm64
superec-$version-linux-amd64
superec-$version-linux-arm64
superec-$version-windows-amd64.exe
superec-$version-windows-arm64.exe"

for name in $expected; do
  path="$release_directory/$name"
  [ -f "$path" ] || { echo "Missing release artifact: $path" >&2; exit 1; }
  [ ! -L "$path" ] || { echo "Refusing symlink release artifact: $path" >&2; exit 1; }
done

actual=$(find "$release_directory" -maxdepth 1 -mindepth 1 -name 'superec-*' -exec basename {} \; | LC_ALL=C sort)
expected_sorted=$(printf '%s\n' "$expected" | LC_ALL=C sort)
[ "$actual" = "$expected_sorted" ] || {
  echo "Release directory must contain exactly the six expected SUPEREC binaries." >&2
  echo "Found:" >&2
  printf '%s\n' "$actual" >&2
  exit 1
}

temporary=$(mktemp "$release_directory/.SHA256SUMS.XXXXXX")
cleanup() { rm -f -- "$temporary"; }
trap cleanup EXIT HUP INT TERM

for name in $expected; do
  if command -v sha256sum >/dev/null 2>&1; then
    hash=$(sha256sum "$release_directory/$name" | awk '{print $1}')
  else
    hash=$(shasum -a 256 "$release_directory/$name" | awk '{print $1}')
  fi
  case "$hash" in
    ????????????????????????????????????????????????????????????????) ;;
    *) echo "Invalid SHA-256 for $name" >&2; exit 1 ;;
  esac
  printf '%s  %s\n' "$hash" "$name" >> "$temporary"
done

mv -f -- "$temporary" "$release_directory/SHA256SUMS"
trap - EXIT HUP INT TERM
[ "$(wc -l < "$release_directory/SHA256SUMS" | tr -d ' ')" = 6 ] || {
  echo 'Checksum manifest does not contain exactly six entries.' >&2
  exit 1
}
echo "Rebuilt signed release checksums: $release_directory/SHA256SUMS"
