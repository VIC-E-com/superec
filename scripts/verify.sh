#!/usr/bin/env sh
set -eu

repository_root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
minimum_coverage=${MINIMUM_COVERAGE:-100.0}
coverage_directory="$repository_root/coverage"
profile="$coverage_directory/sdk.coverprofile"

cd "$repository_root"
"$repository_root/scripts/check-version.sh" "$(tr -d '\r\n' < VERSION)"
sh "$repository_root/scripts/test-release-checksums.sh"

unformatted=$(gofmt -l .)
[ -z "$unformatted" ] || {
  echo "Go files require gofmt:" >&2
  echo "$unformatted" >&2
  exit 1
}

go vet ./...
rm -rf -- "$coverage_directory"
mkdir -p -- "$coverage_directory"
go test -count=1 -covermode=atomic -coverprofile="$profile" .
go test -count=1 ./cmd/superec ./conformance

coverage=$(go tool cover -func="$profile" | awk '/^total:/ {gsub(/%/, "", $3); print $3}')
awk -v actual="$coverage" -v minimum="$minimum_coverage" \
  'BEGIN { if (actual + 0 < minimum + 0) exit 1 }' || {
  echo "SDK coverage $coverage% is below required $minimum_coverage%." >&2
  exit 1
}
echo "SUPEREC verification passed. SDK coverage: $coverage%"

