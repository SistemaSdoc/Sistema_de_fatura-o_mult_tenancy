#!/usr/bin/env bash
set -Eeuo pipefail

SERVICE="faturaja-agent"
DIR="/opt/faturaja-agent"
UNIT="/etc/systemd/system/faturaja-agent.service"
TARGET_BIN="$DIR/faturaja-agent"

if [[ $EUID -ne 0 ]]; then
  echo "Executa com sudo."
  exit 1
fi

BIN="${1:-}"

if [[ ! -f "$BIN" || ! -x "$BIN" ]]; then
  echo "Uso: sudo bash install.sh /caminho/do/binario"
  echo "O binário deve existir e ser executável."
  exit 1
fi

BIN="$(readlink -f "$BIN")"

USER_NAME="${SUDO_USER:-}"

if [[ -z "$USER_NAME" || "$USER_NAME" == "root" ]]; then
  echo "Não foi possível identificar SUDO_USER."
  exit 1
fi

id "$USER_NAME" >/dev/null

GROUP_NAME="$(id -gn "$USER_NAME")"
HOME_DIR="$(getent passwd "$USER_NAME" | cut -d: -f6)"

[[ -d "$HOME_DIR" ]] || {
  echo "HOME inválido."
  exit 1
}

command -v systemctl >/dev/null
command -v install >/dev/null
command -v sed >/dev/null
command -v lpstat >/dev/null
getent group lp >/dev/null

TEMPLATE="$(dirname "$(readlink -f "$0")")/faturaja-agent.service"

[[ -f "$TEMPLATE" ]] || {
  echo "Template systemd não encontrado."
  exit 1
}

if systemctl list-unit-files --type=service --no-legend |
   awk '{print $1}' | grep -Fxq "$SERVICE.service"; then

  if [[ "${FJ_ALLOW_REPLACE:-0}" != "1" ]]; then
    echo "Já existe um serviço faturaja-agent."
    echo "A substituição exige autorização explícita."
    echo "Não foi feita qualquer alteração."
    exit 1
  fi
fi

BACKUP_ROOT="/var/backups/faturaja-agent"
install -d -o root -g root -m 0700 "$BACKUP_ROOT"
BACKUP="$(mktemp -d "$BACKUP_ROOT/$(date +%Y%m%d-%H%M%S)-XXXXXX")"
chmod 0700 "$BACKUP"
umask 077
TMP="$(mktemp)"

HAD_UNIT=0
HAD_BINARY=0
WAS_ACTIVE=0
WAS_ENABLED=0
CHANGED=0
COMMITTED=0

[[ -f "$UNIT" ]] && HAD_UNIT=1
[[ -f "$TARGET_BIN" ]] && HAD_BINARY=1

systemctl is-active --quiet "$SERVICE.service" && WAS_ACTIVE=1 || true
systemctl is-enabled --quiet "$SERVICE.service" && WAS_ENABLED=1 || true

if [[ "$HAD_UNIT" == "1" ]]; then
  cp -a "$UNIT" "$BACKUP/previous.service"
  chmod 0600 "$BACKUP/previous.service"
fi

if [[ "$HAD_BINARY" == "1" ]]; then
  cp -a "$TARGET_BIN" "$BACKUP/previous.binary"
  chmod 0600 "$BACKUP/previous.binary"
fi

sed \
  -e "s|@FJ_USER@|$USER_NAME|g" \
  -e "s|@FJ_GROUP@|$GROUP_NAME|g" \
  -e "s|@FJ_HOME@|$HOME_DIR|g" \
  "$TEMPLATE" > "$TMP"

rollback() {
  local status=$?
  local rollback_failed=0

  if [[ "$CHANGED" == "1" && "$COMMITTED" == "0" ]]; then
    echo
    echo "FALHA: a instalação não foi concluída."
    echo "A iniciar rollback..."

    systemctl stop "$SERVICE.service" 2>/dev/null || true

    if [[ "$HAD_BINARY" == "1" ]]; then
      install -o root -g root -m 0755 \
        "$BACKUP/previous.binary" "$TARGET_BIN" || rollback_failed=1
    else
      rm -f "$TARGET_BIN" || rollback_failed=1
    fi

    if [[ "$HAD_UNIT" == "1" ]]; then
      install -o root -g root -m 0644 \
        "$BACKUP/previous.service" "$UNIT" || rollback_failed=1
    else
      rm -f "$UNIT" || rollback_failed=1
    fi

    systemctl daemon-reload || rollback_failed=1

    if [[ "$WAS_ENABLED" == "1" ]]; then
      systemctl enable "$SERVICE.service" || rollback_failed=1
    else
      systemctl disable "$SERVICE.service" 2>/dev/null || true
    fi

    if [[ "$WAS_ACTIVE" == "1" ]]; then
      systemctl restart "$SERVICE.service" || rollback_failed=1
    else
      systemctl stop "$SERVICE.service" 2>/dev/null || true
    fi

    if [[ "$rollback_failed" == "1" ]]; then
      echo "ERRO: rollback incompleto. Verifica o backup: $BACKUP"
    else
      echo "Rollback concluído e restauração confirmada."
    fi
    echo "Backup: $BACKUP"
  fi

  rm -f "$TMP"
  exit "$status"
}

trap rollback ERR
trap 'rm -f "$TMP"' EXIT

install -d -o root -g root -m 0755 "$DIR"

CHANGED=1

install -o root -g root -m 0755 "$BIN" "$TARGET_BIN.new"
mv -f "$TARGET_BIN.new" "$TARGET_BIN"

install -o root -g root -m 0644 "$TMP" "$UNIT"

systemctl daemon-reload
systemctl enable "$SERVICE.service"
systemctl restart "$SERVICE.service"

sleep 3

if ! systemctl is-active --quiet "$SERVICE.service"; then
  echo "O serviço não ficou ativo."
  journalctl -u "$SERVICE" -n 80 --no-pager || true
  false
fi

COMMITTED=1

echo
echo "Instalação concluída."
echo "Utilizador: $USER_NAME"
echo "Grupo: $GROUP_NAME"
echo "Binário: $TARGET_BIN"
echo "Backup: $BACKUP"
echo "Credenciais preservadas: $HOME_DIR/.config/faturaja-agent"
