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
[ -f "$repository_root/schemas/$version/superec.schema.json" ] || {
  echo "Versioned schema is missing for $version." >&2
  exit 1
}
specification="$repository_root/docs/specification/$version.md"
[ -f "$specification" ] || {
  echo "Versioned specification is missing: $specification" >&2
  exit 1
}
head -n 1 "$specification" | grep -Fx "# SUPEREC Specification $version" >/dev/null || {
  echo "Specification title does not declare SUPEREC Specification $version." >&2
  exit 1
}
grep -qF "$version" "$repository_root/CHANGELOG.md" || {
  echo "CHANGELOG.md does not mention $version." >&2
  exit 1
}
package_json="$repository_root/typescript/package.json"
if [ -f "$package_json" ]; then
  grep -Eq "\"version\"[[:space:]]*:[[:space:]]*\"$version\"" "$package_json" || {
    echo "typescript/package.json version does not match $version." >&2
    exit 1
  }
fi
echo "Version surfaces agree: $version"
