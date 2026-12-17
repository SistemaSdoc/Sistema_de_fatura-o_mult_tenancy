#!/usr/bin/env bash
set -Eeuo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

VERSION="$(sed -n 's/.*agentVersion[[:space:]]*=[[:space:]]*"\([^"]*\)".*/\1/p' cmd/agent/main.go | head -n 1)"

if [[ -z "$VERSION" ]]; then
    echo "ERRO: versão não encontrada em cmd/agent/main.go"
    exit 1
fi

PACKAGE="faturaja-agent-windows-amd64-v${VERSION}"
ZIP_PATH="release/${PACKAGE}.zip"

FILES=(
    packaging/windows/install.ps1
    packaging/windows/start-agent.ps1
    packaging/windows/uninstall.ps1
    packaging/windows/README.md
)

for file in "${FILES[@]}"; do
    if [[ ! -s "$file" ]]; then
        echo "ERRO: ficheiro em falta ou vazio: $file"
        exit 1
    fi
done

if [[ -e "$ZIP_PATH" || -e "${ZIP_PATH}.sha256" ]]; then
    echo "ERRO: pacote já existe. Não será sobrescrito: $ZIP_PATH"
    exit 1
fi

mkdir -p release
STAGE="$(mktemp -d)"
trap 'rm -rf "$STAGE"' EXIT

echo "========== COMPILAR WINDOWS AMD64 =========="
echo "Versão: $VERSION"

GOOS=windows GOARCH=amd64 CGO_ENABLED=0 \
    go build -trimpath -ldflags="-s -w" \
    -o "$STAGE/faturaja-agent.exe" ./cmd/agent

if [[ ! -s "$STAGE/faturaja-agent.exe" ]]; then
    echo "ERRO: executável não gerado."
    exit 1
fi

for file in "${FILES[@]}"; do
    cp "$file" "$STAGE/"
done

echo
echo "========== VALIDAR EXECUTÁVEL =========="
file "$STAGE/faturaja-agent.exe"
stat -c 'Tamanho: %s bytes' "$STAGE/faturaja-agent.exe"

echo
echo "========== CRIAR ZIP =========="
(
    cd "$STAGE"
    zip -9 -q -r "$ROOT/$ZIP_PATH" .
)

sha256sum "$ZIP_PATH" > "${ZIP_PATH}.sha256"

echo
echo "========== RESULTADO =========="
ls -lh "$ZIP_PATH" "${ZIP_PATH}.sha256"
echo
cat "${ZIP_PATH}.sha256"
