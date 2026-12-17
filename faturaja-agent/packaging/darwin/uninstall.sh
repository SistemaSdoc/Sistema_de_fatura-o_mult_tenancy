#!/bin/bash
set -Eeuo pipefail

REMOVE_CONFIG=0
CONFIRM=0

for arg in "$@"; do
    case "$arg" in
        --yes) CONFIRM=1 ;;
        --remove-config) REMOVE_CONFIG=1 ;;
        *)
            echo "Argumento desconhecido: $arg"
            echo "Uso: sudo ./uninstall.sh --yes [--remove-config]"
            exit 1
            ;;
    esac
done

if [[ $EUID -ne 0 ]]; then
    echo "Executa com sudo."
    exit 1
fi

if [[ "$CONFIRM" != "1" ]]; then
    echo "Confirmação obrigatória: sudo ./uninstall.sh --yes [--remove-config]"
    exit 1
fi

LABEL="system/com.facturaja.agent"
CONFIG_DIR="/Library/Application Support/FaturaJa/Agent"

/bin/launchctl bootout "$LABEL" 2>/dev/null || true
/bin/launchctl disable "$LABEL" 2>/dev/null || true

/bin/rm -f /Library/LaunchDaemons/com.facturaja.agent.plist
/bin/rm -f /usr/local/libexec/faturaja-agent

if [[ "$REMOVE_CONFIG" == "1" ]]; then
    EXPECTED_CONFIG_DIR="/Library/Application Support/FaturaJa/Agent"

    if [[ "$CONFIG_DIR" != "$EXPECTED_CONFIG_DIR" || "$CONFIG_DIR" == "/" ]]; then
        echo "ERRO: caminho de configuração inesperado. Operação cancelada."
        exit 1
    fi

    if [[ -L "$CONFIG_DIR" ]]; then
        echo "ERRO: o diretório de configuração é um link simbólico. Operação cancelada."
        exit 1
    fi

    if [[ -e "$CONFIG_DIR" && ! -d "$CONFIG_DIR" ]]; then
        echo "ERRO: o caminho de configuração não é um diretório."
        exit 1
    fi

    /bin/rm -rf "$CONFIG_DIR"
    echo "Configuração e credenciais removidas."
else
    echo "Configuração e credenciais preservadas em: $CONFIG_DIR"
fi

echo "FaturaJá Agent desinstalado."
