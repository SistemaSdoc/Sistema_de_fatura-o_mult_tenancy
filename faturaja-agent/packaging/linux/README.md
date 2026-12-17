# FaturaJá Agent — Linux

Requisitos:
- Linux com systemd
- CUPS e lpstat
- Grupo lp
- Utilizador normal

## Build

./scripts/build-linux.sh

ARM64:
GOARCH=arm64 ./scripts/build-linux.sh

## Instalação

sudo bash packaging/linux/install.sh "$PWD/dist/faturaja-agent-linux-amd64"

O instalador ativa e reinicia o serviço. Não executar sobre uma instalação existente sem rever o serviço.

## Diagnóstico

systemctl status faturaja-agent --no-pager
journalctl -u faturaja-agent -n 100 --no-pager
journalctl -u faturaja-agent -f

## Desinstalação

Preservando credenciais:
sudo bash packaging/linux/uninstall.sh

Removendo também credenciais:
sudo bash packaging/linux/uninstall.sh --remove-config
