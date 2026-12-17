#Requires -RunAsAdministrator
$ErrorActionPreference = "Stop"

$ServiceName = "FaturaJaAgent"
$InstallDir = Join-Path $env:ProgramFiles "FaturaJa\Agent"
$DataDir = Join-Path $env:ProgramData "FaturaJa\Agent"
$Binary = Join-Path $InstallDir "faturaja-agent.exe"
$Source = Join-Path $PSScriptRoot "faturaja-agent.exe"
$BackupRoot = Join-Path $env:ProgramData "FaturaJa\Backups"

if (-not (Test-Path -LiteralPath $Source -PathType Leaf)) {
    throw "Executável não encontrado: $Source"
}

New-Item -ItemType Directory -Force -Path $InstallDir, $DataDir, $BackupRoot | Out-Null

$Service = Get-Service -Name $ServiceName -ErrorAction SilentlyContinue
$ServiceInfo = Get-CimInstance Win32_Service -Filter "Name='$ServiceName'" -ErrorAction SilentlyContinue

$HadBinary = Test-Path -LiteralPath $Binary
$WasRunning = $false
$PreviousStartMode = $null
$PreviousBinaryPath = $null
$Backup = Join-Path $BackupRoot (Get-Date -Format "yyyyMMdd-HHmmss")
$NewServiceCreated = $false
$BackupBinary = Join-Path $Backup "faturaja-agent.exe"

if ($ServiceInfo) {
    $WasRunning = $ServiceInfo.State -eq "Running"
    $PreviousStartMode = $ServiceInfo.StartMode
    $PreviousBinaryPath = $ServiceInfo.PathName
}

if ($HadBinary) {
    New-Item -ItemType Directory -Force -Path $Backup | Out-Null
    Copy-Item -LiteralPath $Binary -Destination $BackupBinary
}

try {
    # Proteger a configuração e as credenciais.
    & icacls.exe $DataDir /inheritance:r /grant:r `
        "*S-1-5-18:(OI)(CI)F" `
        "*S-1-5-32-544:(OI)(CI)F" /T /C | Out-Null

    if ($LASTEXITCODE -ne 0) {
        throw "Falha ao definir permissões da configuração."
    }

    if ($Service -and $Service.Status -ne "Stopped") {
        Stop-Service -Name $ServiceName -Force
        (Get-Service -Name $ServiceName).WaitForStatus(
            "Stopped",
            [TimeSpan]::FromSeconds(30)
        )
    }

    Copy-Item -LiteralPath $Source -Destination "$Binary.new" -Force
    Move-Item -LiteralPath "$Binary.new" -Destination $Binary -Force

    if (-not $Service) {
        New-Service -Name $ServiceName `
            -BinaryPathName "`"$Binary`"" `
            -DisplayName "FaturaJá Print Agent" `
            -Description "Agente local de impressão do FaturaJá." `
            -StartupType Manual | Out-Null

        $NewServiceCreated = $true
    }
    else {
        & sc.exe config $ServiceName binPath= "`"$Binary`"" start= demand | Out-Null

        if ($LASTEXITCODE -ne 0) {
            throw "Falha ao actualizar a configuração do serviço."
        }
    }

    $Credential = Join-Path $DataDir "credential"
    $HasCredential = $false

    if (Test-Path -LiteralPath $Credential -PathType Leaf) {
        $Token = (Get-Content -LiteralPath $Credential -Raw).Trim()
        $HasCredential = $Token.Length -gt 0
    }

    if ($HasCredential) {
        Set-Service -Name $ServiceName -StartupType Automatic
        Start-Service -Name $ServiceName

        (Get-Service -Name $ServiceName).WaitForStatus(
            "Running",
            [TimeSpan]::FromSeconds(30)
        )

        Write-Host "Instalação concluída. Serviço iniciado."
    }
    else {
        Set-Service -Name $ServiceName -StartupType Manual
        Write-Host "Instalação concluída. Falta emparelhar o agente."
        Write-Host "O serviço permanece parado até ao emparelhamento."
    }
}
catch {
    $OriginalError = $_

    Write-Warning "Falha na instalação. A iniciar recuperação..."

    Stop-Service -Name $ServiceName -Force -ErrorAction SilentlyContinue

    if ($HadBinary -and (Test-Path -LiteralPath $BackupBinary)) {
        Copy-Item -LiteralPath $BackupBinary -Destination $Binary -Force
    }
    elseif (-not $HadBinary) {
        Remove-Item -LiteralPath $Binary -Force -ErrorAction SilentlyContinue
    }

    if ($NewServiceCreated) {
        & sc.exe delete $ServiceName | Out-Null
    }
    elseif ($ServiceInfo) {
        if ($PreviousBinaryPath) {
            & sc.exe config $ServiceName binPath= $PreviousBinaryPath | Out-Null
        }

        switch ($PreviousStartMode) {
            "Auto" {
                Set-Service -Name $ServiceName -StartupType Automatic
            }
            "Disabled" {
                Set-Service -Name $ServiceName -StartupType Disabled
            }
            default {
                Set-Service -Name $ServiceName -StartupType Manual
            }
        }

        if ($WasRunning) {
            Start-Service -Name $ServiceName -ErrorAction Stop
        }
    }

    throw $OriginalError
}

Write-Host ""
Write-Host "Executável: $Binary"
Write-Host "Configuração: $DataDir"
Write-Host "Backup: $Backup"
Write-Host ""
Write-Host "Para emparelhar, executa como Administrador:"
Write-Host "& `"$Binary`" pair"
Write-Host ""
Write-Host "Depois inicia com:"
Write-Host ".\start-agent.ps1"
