# FaturaJá Print Agent — Windows AMD64

## Requisitos

- Windows 10 ou superior.
- Windows AMD64 (64 bits).
- PowerShell com privilégios de Administrador.
- Impressora instalada e funcional no Windows.
- Acesso à API do FaturaJá.

## Conteúdo

- `faturaja-agent.exe` — agente.
- `install.ps1` — instalação e actualização.
- `start-agent.ps1` — arranque após emparelhamento.
- `uninstall.ps1` — desinstalação.

## 1. Instalar

Extrai o ZIP para uma pasta local.

Abre PowerShell como Administrador, entra na pasta extraída e executa:

```powershell
Set-ExecutionPolicy -Scope Process Bypass
.\install.ps1
