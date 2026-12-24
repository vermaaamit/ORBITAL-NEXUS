#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
OUT="$ROOT/certs"
mkdir -p "$OUT"
openssl req -x509 -newkey rsa:2048 -nodes -days 30 \
  -subj "/CN=ORBITAL-NEXUS-DEV-CA" \
  -keyout "$OUT/ca.key" -out "$OUT/ca.crt"
echo "Generated dev CA in $OUT/ (gitignored). Do NOT use in production."
