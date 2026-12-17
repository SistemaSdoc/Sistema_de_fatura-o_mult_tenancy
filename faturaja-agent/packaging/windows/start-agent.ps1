#Requires -RunAsAdministrator
$ErrorActionPreference = "Stop"

$ServiceName = "FaturaJaAgent"
$DataDir = Join-Path $env:ProgramData "FaturaJa\Agent"
$Credential = Join-Path $DataDir "credential"

if (-not (Test-Path -LiteralPath $Credential -PathType Leaf)) {
    throw "Agente não emparelhado. Executa primeiro o comando pair."
}

$Token = (Get-Content -LiteralPath $Credential -Raw).Trim()
if ($Token.Length -eq 0) {
    throw "A credencial local está vazia. Emparelha novamente o agente."
}

$Service = Get-Service -Name $ServiceName -ErrorAction Stop

Set-Service -Name $ServiceName -StartupType Automatic

if ($Service.Status -ne "Running") {
    Start-Service -Name $ServiceName
}

(Get-Service -Name $ServiceName).WaitForStatus(
    "Running",
    [TimeSpan]::FromSeconds(30)
)

Write-Host "FaturaJá Agent está activo e configurado para iniciar com o Windows."
