#!/usr/bin/env sh
set -eu

repository_root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
version=${1:?version is required}
version_file=$(tr -d '\r\n' < "$repository_root/VERSION")
[ "$version_file" = "$version" ] || {
  echo "VERSION contains '$version_file', expected '$version'." >&2
  exit 1
}
grep -Eq "SpecVersion[[:space:]]*=[[:space:]]*\"$version\"" "$repository_root/version.go" || {
  echo "version.go does not declare SpecVersion $version." >&2
  exit 1
}
[ -f "$repository_root/schemas/$version/super.schema.json" ] || {
  echo "Versioned schema is missing for $version." >&2
  exit 1
}
echo "Version surfaces agree: $version"

