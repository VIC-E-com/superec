#!/usr/bin/env sh
set -eu

repository_root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
version=${VERSION:-$(tr -d '\r\n' < "$repository_root/VERSION")}
output_directory=${OUTPUT_DIRECTORY:-"$repository_root/dist/$version"}

case "$version" in
  ''|*[!0-9A-Za-z.-]*) echo "Invalid version: $version" >&2; exit 2 ;;
esac

# Build metadata (SemVer section 10) makes every build unique without
# touching the release version: 0.1.0+ci.42 stays precedence-equal to 0.1.0.
build_version=$version
if [ -n "${BUILD_METADATA:-}" ]; then
  case "$BUILD_METADATA" in
    *[!0-9A-Za-z.-]*) echo "Invalid build metadata: $BUILD_METADATA" >&2; exit 2 ;;
  esac
  build_version="$version+$BUILD_METADATA"
fi
case "$output_directory" in
  "$repository_root"/*) ;;
  *) echo "Output directory must remain inside the repository." >&2; exit 2 ;;
esac

cd "$repository_root"
"$repository_root/scripts/check-version.sh" "$version"
if [ "${SKIP_VERIFY:-0}" != "1" ]; then
  "$repository_root/scripts/verify.sh"
fi

rm -rf -- "$output_directory"
mkdir -p -- "$output_directory"

for target in windows-amd64 windows-arm64 linux-amd64 linux-arm64 darwin-amd64 darwin-arm64; do
  target_os=${target%-*}
  target_arch=${target#*-}
  suffix=
  if [ "$target_os" = windows ]; then suffix=.exe; fi
  filename="superec-$build_version-$target_os-$target_arch$suffix"
  echo "Building $filename"
  CGO_ENABLED=0 GOOS=$target_os GOARCH=$target_arch \
    go build -trimpath -buildvcs=false \
      -ldflags "-s -w -X main.version=$build_version" \
      -o "$output_directory/$filename" ./cmd/superec
done

(
  cd "$output_directory"
  if command -v sha256sum >/dev/null 2>&1; then
    sha256sum superec-* > SHA256SUMS
  else
    shasum -a 256 superec-* > SHA256SUMS
  fi
)
echo "SUPEREC $build_version artifacts: $output_directory"

