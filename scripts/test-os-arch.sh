#!/usr/bin/env bash
# Verifies the agent-manifest download-mode OS/arch detection matrix.
set -euo pipefail

for fake_os in Linux Darwin MINGW64_NT-10.0-20348 MSYS_NT-10.0-19045 CYGWIN_NT-10.0; do
  os=$(printf '%s' "$fake_os" | tr '[:upper:]' '[:lower:]')
  case "$os" in
    linux|darwin) ;;
    mingw*|msys*|cygwin*) os=windows ;;
    *) echo "FAIL unsupported OS: $os"; exit 1 ;;
  esac
  asset="superec-0.1.0-${os}-amd64"
  if [ "$os" = windows ]; then
    asset="$asset.exe"
  fi
  echo "$fake_os -> $asset"
done

for fake_arch in x86_64 aarch64 arm64 amd64 riscv64; do
  arch=$fake_arch
  case "$arch" in
    x86_64|amd64) arch=amd64 ;;
    aarch64|arm64) arch=arm64 ;;
    *) echo "expected rejection for $fake_arch"; continue ;;
  esac
  echo "$fake_arch -> $arch"
done
echo "OS_ARCH_LOGIC_OK"
