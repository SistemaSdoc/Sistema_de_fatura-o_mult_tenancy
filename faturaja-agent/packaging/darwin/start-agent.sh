#!/bin/bash
set -Eeuo pipefail

if [[ $EUID -ne 0 ]]; then
    echo "Executa com sudo."
    exit 1
fi

CONFIG_DIR="/Library/Application Support/FaturaJa/Agent"
PLIST="/Library/LaunchDaemons/com.facturaja.agent.plist"
LABEL="system/com.facturaja.agent"

if [[ ! -s "$CONFIG_DIR/credential" ]]; then
    echo "Credencial inexistente. Emparelha primeiro:"
    echo "sudo /usr/local/libexec/faturaja-agent pair"
    exit 1
fi

[[ -x /usr/local/libexec/faturaja-agent ]] || {
    echo "Binário do agente não encontrado."
    exit 1
}

[[ -f "$PLIST" ]] || {
    echo "Configuração LaunchDaemon não encontrada."
    exit 1
}

/bin/launchctl enable "$LABEL"

if ! /bin/launchctl print "$LABEL" >/dev/null 2>&1; then
    /bin/launchctl bootstrap system "$PLIST"
fi

/bin/launchctl kickstart -k "$LABEL"
/bin/launchctl print "$LABEL" >/dev/null

echo "Serviço FaturaJá Agent activo."
