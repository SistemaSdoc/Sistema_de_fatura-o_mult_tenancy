#!/bin/bash
set -Eeuo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

VERSION="$(sed -n 's/^[[:space:]]*agentVersion[[:space:]]*=[[:space:]]*"\([^"]*\)".*/\1/p' cmd/agent/main.go | head -n 1)"

if [[ -z "$VERSION" ]]; then
    echo "ERRO: não foi possível determinar a versão."
    exit 1
fi

for tool in go lipo pkgbuild shasum; do
    if ! command -v "$tool" >/dev/null 2>&1; then
        echo "ERRO: ferramenta não encontrada: $tool"
        exit 1
    fi
done

for file in \
    packaging/darwin/com.facturaja.agent.plist \
    packaging/darwin/scripts/preinstall \
    packaging/darwin/scripts/postinstall \
    packaging/darwin/start-agent.sh \
    packaging/darwin/uninstall.sh \
    packaging/darwin/README.md; do
    if [[ ! -s "$file" ]]; then
        echo "ERRO: ficheiro obrigatório em falta: $file"
        exit 1
    fi
done

mkdir -p release

PKG="release/FaturaJa-Agent-${VERSION}-universal.pkg"
CHECKSUM="${PKG}.sha256"

if [[ -e "$PKG" || -e "$CHECKSUM" ]]; then
    echo "ERRO: o pacote ou checksum já existe."
    echo "Não será substituído: $PKG"
    exit 1
fi

STAGE="$(mktemp -d "${TMPDIR:-/tmp}/faturaja-macos.XXXXXX")"
trap 'rm -rf "$STAGE"' EXIT

PAYLOAD="$STAGE/root"
SCRIPTS="$STAGE/scripts"

mkdir -p \
    "$PAYLOAD/usr/local/libexec" \
    "$PAYLOAD/Library/LaunchDaemons" \
    "$PAYLOAD/usr/local/share/faturaja-agent" \
    "$SCRIPTS"

echo "========== COMPILAÇÃO macOS AMD64 =========="
GOOS=darwin GOARCH=amd64 CGO_ENABLED=0 \
    go build -trimpath -ldflags="-s -w" \
    -o "$STAGE/faturaja-agent-amd64" ./cmd/agent || exit 1

echo
echo "========== COMPILAÇÃO macOS ARM64 =========="
GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 \
    go build -trimpath -ldflags="-s -w" \
    -o "$STAGE/faturaja-agent-arm64" ./cmd/agent || exit 1

echo
echo "========== BINÁRIO UNIVERSAL =========="
lipo -create \
    "$STAGE/faturaja-agent-amd64" \
    "$STAGE/faturaja-agent-arm64" \
    -output "$PAYLOAD/usr/local/libexec/faturaja-agent"

lipo -archs "$PAYLOAD/usr/local/libexec/faturaja-agent"
chmod 0755 "$PAYLOAD/usr/local/libexec/faturaja-agent"

install -m 0644 \
    packaging/darwin/com.facturaja.agent.plist \
    "$PAYLOAD/Library/LaunchDaemons/com.facturaja.agent.plist"

install -m 0755 \
    packaging/darwin/start-agent.sh \
    "$PAYLOAD/usr/local/share/faturaja-agent/start-agent.sh"

install -m 0755 \
    packaging/darwin/uninstall.sh \
    "$PAYLOAD/usr/local/share/faturaja-agent/uninstall.sh"

install -m 0644 \
    packaging/darwin/README.md \
    "$PAYLOAD/usr/local/share/faturaja-agent/README.md"

cp packaging/darwin/scripts/preinstall "$SCRIPTS/preinstall"
cp packaging/darwin/scripts/postinstall "$SCRIPTS/postinstall"
chmod 0755 "$SCRIPTS/preinstall" "$SCRIPTS/postinstall"

echo
echo "========== CONSTRUÇÃO PKG =========="
pkgbuild \
    --root "$PAYLOAD" \
    --scripts "$SCRIPTS" \
    --identifier ao.facturaja.agent \
    --version "$VERSION" \
    --install-location / \
    "$PKG"

echo
echo "========== CHECKSUM SHA256 =========="
(
    cd release
    shasum -a 256 "$(basename "$PKG")" > "$(basename "$CHECKSUM")"
)

echo
echo "========== RESULTADO =========="
ls -lh "$PKG" "$CHECKSUM"
cat "$CHECKSUM"
