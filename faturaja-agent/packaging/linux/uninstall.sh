#!/usr/bin/env bash
set -Eeuo pipefail

SERVICE="faturaja-agent"
DIR="/opt/faturaja-agent"
UNIT="/etc/systemd/system/faturaja-agent.service"

if [[ $EUID -ne 0 ]]; then
  echo "Executa com sudo."
  exit 1
fi

REMOVE_CONFIG=0
CONFIRM=0

for ARG in "$@"; do
  case "$ARG" in
    --remove-config) REMOVE_CONFIG=1 ;;
    --yes) CONFIRM=1 ;;
    *)
      echo "Uso: uninstall.sh [--yes] [--remove-config]"
      exit 1
      ;;
  esac
done

if [[ "$CONFIRM" != "1" ]]; then
  echo "Desinstalação bloqueada."
  echo "Para confirmar explicitamente, utiliza --yes."
  exit 1
fi

USER_NAME=""

if [[ -f "$UNIT" ]]; then
  USER_NAME="$(sed -n 's/^User=//p' "$UNIT" | head -n1)"
fi

if [[ -d "$DIR" && "$DIR" != "/opt/faturaja-agent" ]]; then
  echo "Diretório inesperado. Operação cancelada."
  exit 1
fi

if [[ "$REMOVE_CONFIG" == "1" ]]; then
  if [[ -z "$USER_NAME" ]] || ! id "$USER_NAME" >/dev/null 2>&1; then
    echo "Não foi possível validar o utilizador da configuração."
    exit 1
  fi

  HOME_DIR="$(getent passwd "$USER_NAME" | cut -d: -f6)"
  CONFIG_DIR="$HOME_DIR/.config/faturaja-agent"

  if [[ -z "$HOME_DIR" || "$CONFIG_DIR" != "$HOME_DIR/.config/faturaja-agent" ]]; then
    echo "Caminho de configuração inválido."
    exit 1
  fi
fi

echo "A remover serviço e binário FaturaJá Agent."

systemctl disable --now "$SERVICE.service" 2>/dev/null || true

rm -f -- "$UNIT"
systemctl daemon-reload
systemctl reset-failed "$SERVICE.service" 2>/dev/null || true

if [[ -d "$DIR" ]]; then
  rm -rf -- "$DIR"
fi

if [[ "$REMOVE_CONFIG" == "1" && -d "$CONFIG_DIR" ]]; then
  rm -rf -- "$CONFIG_DIR"
else
  echo "Credenciais e inventário preservados."
fi

echo "Desinstalação concluída."
