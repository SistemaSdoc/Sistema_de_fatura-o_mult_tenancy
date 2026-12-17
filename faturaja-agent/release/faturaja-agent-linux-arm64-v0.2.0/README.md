# FaturaJá Agent v0.2.0 — Linux arm64

Agente de impressão do FaturaJá.

## Requisitos

- Linux arm64
- systemd
- CUPS e lpstat
- Grupo lp
- Utilizador normal com sudo

## Instalação

Extrair o pacote e executar:

```bash
sudo bash install.sh "$PWD/faturaja-agent"
```

O instalador:
- Cria o serviço faturaja-agent.
- Configura o utilizador e o grupo.
- Activa o arranque automático.
- Inicia o serviço.
- Cria backup antes de substituir uma instalação existente.
- Preserva as credenciais e o inventário local.

Não executar sobre uma instalação existente sem autorização explícita.

## Diagnóstico

```bash
systemctl status faturaja-agent --no-pager
journalctl -u faturaja-agent -n 100 --no-pager
journalctl -u faturaja-agent -f
```

## Desinstalação

Preservando credenciais:

```bash
sudo bash uninstall.sh --yes
```

Removendo também as credenciais e o inventário:

```bash
sudo bash uninstall.sh --yes --remove-config
```

## Verificação

```bash
sha256sum -c SHA256SUMS
```
