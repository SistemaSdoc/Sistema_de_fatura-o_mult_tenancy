# FaturaJá Print Agent — macOS v0.2.0

Distribuição em ZIP por arquitectura:
- Intel: `faturaja-agent-macos-amd64-v0.2.0.zip`
- Apple Silicon: `faturaja-agent-macos-arm64-v0.2.0.zip`

Cada pacote contém o executável adequado à sua arquitectura, o LaunchDaemon,
o instalador, os scripts auxiliares e esta documentação.

## Instalação

1. Extrai o ZIP.
2. Abre o Terminal na pasta extraída.
3. Executa:

    sudo /bin/bash ./install.sh

4. Emparelha o agente:

    sudo /usr/local/libexec/faturaja-agent pair

5. Introduz o código de emparelhamento.
6. Inicia o serviço:

    sudo /bin/bash /usr/local/share/faturaja-agent/start-agent.sh

## Verificar o serviço

    sudo launchctl print system/com.facturaja.agent

## Consultar os logs

    tail -f /var/log/faturaja-agent.log
    tail -f /var/log/faturaja-agent-error.log

## Desinstalar

Preservar credenciais e configuração:

    sudo /bin/bash /usr/local/share/faturaja-agent/uninstall.sh --yes

Remover também credenciais e configuração:

    sudo /bin/bash /usr/local/share/faturaja-agent/uninstall.sh --yes --remove-config

## Localização dos ficheiros

- Binário: `/usr/local/libexec/faturaja-agent`
- Serviço: `/Library/LaunchDaemons/com.facturaja.agent.plist`
- Configuração e credenciais: `/Library/Application Support/FaturaJa/Agent`
- Scripts auxiliares: `/usr/local/share/faturaja-agent`
- Backups: `/var/backups/faturaja-agent`
- Logs: `/var/log/faturaja-agent.log` e `/var/log/faturaja-agent-error.log`

## Actualização e recuperação

A instalação cria backups do binário, LaunchDaemon e scripts auxiliares
anteriores. A configuração e as credenciais são preservadas.

O instalador não executa rollback automático se uma operação falhar.
A recuperação a partir dos backups é manual.

## Estado dos testes

- Compilação Intel e Apple Silicon: validada em Linux.
- Identificação Mach-O das duas arquitecturas: validada em Linux.
- Sintaxe Bash: por validar após esta alteração.
- Instalação e serviço launchd: por testar num Mac.
- Impressão física em macOS: por validar.
- PKG nativo: não gerado; requer ferramentas de construção do macOS.
