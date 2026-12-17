# FaturaJá Agent — Linux AMD64

Versão: 0.1.0
Arquitetura: Linux AMD64 (x86_64)

## Requisitos

- Linux com systemd
- CUPS instalado e funcional
- Comando lpstat disponível
- Grupo lp
- Go não é necessário na máquina do cliente

## Instalação

Extrair o pacote e executar:

sudo bash install.sh ./faturaja-agent

O instalador:
- valida os requisitos;
- cria backup quando substitui uma instalação existente;
- instala o serviço systemd;
- ativa e inicia o agente.

A substituição de uma instalação existente exige autorização explícita:

sudo env FJ_ALLOW_REPLACE=1 bash install.sh ./faturaja-agent

## Diagnóstico

systemctl status faturaja-agent --no-pager
journalctl -u faturaja-agent -n 100 --no-pager

## Desinstalação

Preservando credenciais e inventário:

sudo bash uninstall.sh --yes

Removendo também credenciais e inventário:

sudo bash uninstall.sh --yes --remove-config

A remoção de configuração é irreversível.

## Segurança

Não partilhar credenciais, inventários locais ou backups.
O agente comunica com https://app.factura-ja.ao.
