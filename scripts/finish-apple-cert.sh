#!/usr/bin/env bash
set -euo pipefail
cd ~/apple-signing
P12_PASSWORD=$(openssl rand -base64 24 | tr -d '=+/')
openssl pkcs12 -export -out developer-id.p12 -inkey developer-id-private.key -in cert.pem -password pass:"$P12_PASSWORD"
echo "=== P12 created ==="
ls -la developer-id.p12
echo "=== P12_PASSWORD (save this as APPLE_DEVELOPER_ID_PASSWORD secret) ==="
echo "$P12_PASSWORD"
echo "=== APPLE_DEVELOPER_ID_P12_BASE64 (save this as the secret) ==="
base64 -w 0 developer-id.p12
echo ""
echo "=== DONE ==="
