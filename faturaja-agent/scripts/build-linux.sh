#!/usr/bin/env bash
set -Eeuo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

ARCH="${GOARCH:-amd64}"
OUT="$ROOT/dist/faturaja-agent-linux-$ARCH"

command -v go >/dev/null || {
  echo "Go não encontrado."
  exit 1
}

mkdir -p "$ROOT/dist"

CGO_ENABLED=0 GOOS=linux GOARCH="$ARCH" go build \
  -trimpath -ldflags="-s -w" \
  -o "$OUT" ./cmd/agent

chmod 0755 "$OUT"
file "$OUT"
echo "Build: $OUT"
