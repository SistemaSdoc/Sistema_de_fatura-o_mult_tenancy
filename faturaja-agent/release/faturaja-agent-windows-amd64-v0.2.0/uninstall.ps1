#Requires -RunAsAdministrator
param(
    [switch]$RemoveConfig,
    [switch]$Yes
)

$ErrorActionPreference = "Stop"

if (-not $Yes) {
    throw "Desinstalação bloqueada. Utiliza -Yes para confirmar."
}

$ServiceName = "FaturaJaAgent"
$InstallDir = Join-Path $env:ProgramFiles "FaturaJa\Agent"
$DataDir = Join-Path $env:ProgramData "FaturaJa\Agent"

$Service = Get-Service -Name $ServiceName -ErrorAction SilentlyContinue

if ($Service) {
    if ($Service.Status -ne "Stopped") {
        Stop-Service -Name $ServiceName -Force
        $Service.WaitForStatus("Stopped", [TimeSpan]::FromSeconds(30))
    }

    & sc.exe delete $ServiceName | Out-Null
    if ($LASTEXITCODE -ne 0) {
        throw "Não foi possível remover o serviço."
    }
}

if (Test-Path -LiteralPath $InstallDir) {
    Remove-Item -LiteralPath $InstallDir -Recurse -Force
}

if ($RemoveConfig -and (Test-Path -LiteralPath $DataDir)) {
    Remove-Item -LiteralPath $DataDir -Recurse -Force
}
else {
    Write-Host "Credenciais, configuração e inventário preservados."
}

Write-Host "Desinstalação concluída."
