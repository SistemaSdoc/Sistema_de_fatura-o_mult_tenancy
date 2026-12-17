#!/bin/bash
set -Eeuo pipefail

if [[ $EUID -ne 0 ]]; then
    echo "Executa com sudo."
    exit 1
fi

SOURCE_DIR="$(cd "$(dirname "$0")" && pwd)"
BIN="$SOURCE_DIR/faturaja-agent"
PLIST="$SOURCE_DIR/com.facturaja.agent.plist"
SHARE_DIR="/usr/local/share/faturaja-agent"

[[ -x "$BIN" ]] || { echo "Binário para esta arquitectura não encontrado."; exit 1; }
[[ -f "$PLIST" ]] || { echo "LaunchDaemon não encontrado."; exit 1; }

BACKUP_ROOT="/var/backups/faturaja-agent"
/usr/bin/install -d -o root -g wheel -m 0700 "$BACKUP_ROOT"

if [[ -e /usr/local/libexec/faturaja-agent || -e /Library/LaunchDaemons/com.facturaja.agent.plist || -e "$SHARE_DIR" ]]; then
    BACKUP="$BACKUP_ROOT/$(/bin/date +%Y%m%d-%H%M%S)-$$"
/usr/bin/install -d -o root -g wheel -m 0700 "$BACKUP"
    [[ ! -f /usr/local/libexec/faturaja-agent ]] || /bin/cp -p /usr/local/libexec/faturaja-agent "$BACKUP/faturaja-agent.previous"
    [[ ! -f /Library/LaunchDaemons/com.facturaja.agent.plist ]] || /bin/cp -p /Library/LaunchDaemons/com.facturaja.agent.plist "$BACKUP/com.facturaja.agent.previous.plist"
    if [[ -d "$SHARE_DIR" ]]; then
        /bin/cp -Rp "$SHARE_DIR" "$BACKUP/faturaja-agent-share.previous"
    fi
    echo "Backup: $BACKUP"
fi

/bin/launchctl bootout system/com.facturaja.agent 2>/dev/null || true
/usr/bin/install -d -o root -g wheel -m 0755 /usr/local/libexec
/usr/bin/install -o root -g wheel -m 0755 "$BIN" /usr/local/libexec/faturaja-agent
/usr/bin/install -o root -g wheel -m 0644 "$PLIST" /Library/LaunchDaemons/com.facturaja.agent.plist
/usr/bin/install -d -o root -g wheel -m 0755 "$SHARE_DIR"
/usr/bin/install -o root -g wheel -m 0755 "$SOURCE_DIR/start-agent.sh" "$SHARE_DIR/start-agent.sh"
/usr/bin/install -o root -g wheel -m 0755 "$SOURCE_DIR/uninstall.sh" "$SHARE_DIR/uninstall.sh"
/usr/bin/install -o root -g wheel -m 0644 "$SOURCE_DIR/README.md" "$SHARE_DIR/README.md"
/usr/bin/install -d -o root -g wheel -m 0700 "/Library/Application Support/FaturaJa/Agent"

if [[ -s "/Library/Application Support/FaturaJa/Agent/credential" ]]; then
    /bin/launchctl enable system/com.facturaja.agent
    /bin/launchctl bootstrap system /Library/LaunchDaemons/com.facturaja.agent.plist
    /bin/launchctl kickstart -k system/com.facturaja.agent
    echo "Instalação concluída; serviço iniciado."
else
    echo "Instalação concluída; falta emparelhar."
    echo "Executa: sudo /usr/local/libexec/faturaja-agent pair"
    echo "Depois: sudo ./start-agent.sh"
fi
