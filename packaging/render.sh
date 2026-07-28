#!/usr/bin/env bash
# Render Homebrew and WinGet manifests from a release dist directory.
# Every checksum comes from the release's own SHA256SUMS — no hard-coded
# hashes, no drift between artifacts and manifests.
# Usage: ./packaging/render.sh dist/<version>
set -euo pipefail

dist=${1:?usage: render.sh dist/<version>}
sums="$dist/SHA256SUMS"
[ -f "$sums" ] || { echo "render.sh: missing $sums" >&2; exit 1; }
# The checksum file is the source of truth: derive the version from an
# artifact filename, never from the directory name. Tolerate CRLF from
# Windows-built checksum files as well as LF from POSIX builds.
version=$(tr -d '\r' < "$sums" | awk '/superec-.+-darwin-amd64$/ {print $2; exit}' | sed -e 's/^superec-//' -e 's/-darwin-amd64$//')
case "$version" in
  ''|*[!0-9A-Za-z.+:-]*) echo "render.sh: cannot derive a valid version from $sums" >&2; exit 2 ;;
esac

hash_of() {
  local artifact="superec-$version-$1"
  tr -d '\r' < "$sums" | grep "  $artifact\$" | awk '{print $1}'
}

darwin_amd64=$(hash_of darwin-amd64)
darwin_arm64=$(hash_of darwin-arm64)
linux_amd64=$(hash_of linux-amd64)
linux_arm64=$(hash_of linux-arm64)
windows_amd64=$(hash_of windows-amd64.exe)
windows_arm64=$(hash_of windows-arm64.exe)

for value in "$darwin_amd64" "$darwin_arm64" "$linux_amd64" "$linux_arm64" "$windows_amd64" "$windows_arm64"; do
  case "$value" in
    ????????????????????????????????????????????????????????????????) ;;
    *) echo "render.sh: checksum missing or malformed for one artifact" >&2; exit 1 ;;
  esac
done

script_dir=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
out="$dist/packaging"
mkdir -p "$out"

render() {
  sed -e "s|@@VERSION@@|$version|g" \
      -e "s|@@DARWIN_AMD64@@|$darwin_amd64|g" \
      -e "s|@@DARWIN_ARM64@@|$darwin_arm64|g" \
      -e "s|@@LINUX_AMD64@@|$linux_amd64|g" \
      -e "s|@@LINUX_ARM64@@|$linux_arm64|g" \
      -e "s|@@WINDOWS_AMD64@@|$windows_amd64|g" \
      -e "s|@@WINDOWS_ARM64@@|$windows_arm64|g" \
      "$1" > "$2"
}

render "$script_dir/homebrew/superec.rb.tmpl" "$out/superec.rb"
render "$script_dir/winget/VIC-E-com.superec.yaml.tmpl" "$out/VIC-E-com.superec.yaml"
render "$script_dir/winget/VIC-E-com.superec.locale.en-US.yaml.tmpl" "$out/VIC-E-com.superec.locale.en-US.yaml"
render "$script_dir/winget/VIC-E-com.superec.installer.yaml.tmpl" "$out/VIC-E-com.superec.installer.yaml"
cp "$script_dir/mcp/server.json" "$out/server.json"
cp "$script_dir/schemastore/catalog-entry.json" "$out/schemastore-entry.json"

if grep -Rqs '@@[A-Z_0-9]*@@' "$out"; then
  echo "render.sh: unsubstituted placeholder remains" >&2
  exit 1
fi
echo "render.sh: manifests rendered into $out"
