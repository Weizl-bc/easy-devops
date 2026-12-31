param(
    [string]$HostAddr = $(if ($env:EASY_DEVOPS_HOST) { $env:EASY_DEVOPS_HOST } else { "0.0.0.0" }),
    [int]$Port = $(if ($env:EASY_DEVOPS_PORT) { [int]$env:EASY_DEVOPS_PORT } else { 8080 }),
    [string]$DataDir = $(if ($env:EASY_DEVOPS_DATA_DIR) { $env:EASY_DEVOPS_DATA_DIR } else { "" }),
    [string]$InternalUrl = $(if ($env:EASY_DEVOPS_INTERNAL_URL) { $env:EASY_DEVOPS_INTERNAL_URL } else { "" }),
    [string]$ExternalUrl = $(if ($env:EASY_DEVOPS_EXTERNAL_URL) { $env:EASY_DEVOPS_EXTERNAL_URL } else { "" }),
    [string]$DbDriver = $(if ($env:EASY_DEVOPS_DB_DRIVER) { $env:EASY_DEVOPS_DB_DRIVER } else { "" }),
    [string]$DbDsn = $(if ($env:EASY_DEVOPS_DB_DSN) { $env:EASY_DEVOPS_DB_DSN } else { "" }),
    [string]$DbHost = $(if ($env:EASY_DEVOPS_DB_HOST) { $env:EASY_DEVOPS_DB_HOST } else { "" }),
    [int]$DbPort = $(if ($env:EASY_DEVOPS_DB_PORT) { [int]$env:EASY_DEVOPS_DB_PORT } else { 0 }),
    [string]$DbUser = $(if ($env:EASY_DEVOPS_DB_USER) { $env:EASY_DEVOPS_DB_USER } else { "" }),
    [string]$DbPassword = $(if ($env:EASY_DEVOPS_DB_PASSWORD) { $env:EASY_DEVOPS_DB_PASSWORD } else { "" }),
    [string]$DbName = $(if ($env:EASY_DEVOPS_DB_NAME) { $env:EASY_DEVOPS_DB_NAME } else { "" }),
    [switch]$Background,
    [switch]$Stop,
    [switch]$Status,
    [switch]$InstallService,
    [switch]$UninstallService,
    [Parameter(ValueFromRemainingArguments = $true)]
    [string[]]$ExtraArgs
)

$ErrorActionPreference = "Stop"
$ScriptDir = Split-Path -Parent $MyInvocation.MyCommand.Path
$RootDir = Split-Path -Parent $ScriptDir

if (-not $DataDir) {
    $DataDir = Join-Path $RootDir "data"
}
$DataDir = [System.IO.Path]::GetFullPath($DataDir)
$PidFile = Join-Path $DataDir "server.pid"
$LogFile = Join-Path $DataDir "server.log"

function Find-ServerBinary {
    $candidates = @(
        (Join-Path $ScriptDir "easy-devops.exe"),
        (Join-Path $RootDir "easy-devops.exe"),
        (Join-Path $RootDir "bin\easy-devops.exe"),
        (Join-Path $RootDir "bin\easy-devops-windows-amd64.exe")
    )
    foreach ($c in $candidates) {
        if (Test-Path $c) { return $c }
    }
    $cmd = Get-Command "easy-devops.exe" -ErrorAction SilentlyContinue
    if ($cmd) { return $cmd.Source }
    return $null
}

function Get-RunningProcess {
    if (-not (Test-Path $PidFile)) { return $null }
    $pidText = (Get-Content $PidFile -ErrorAction SilentlyContinue | Select-Object -First 1).Trim()
    if (-not $pidText -or -not ($pidText -match '^\d+$')) { return $null }
    $procId = [int]$pidText
    try {
        $p = Get-Process -Id $procId -ErrorAction Stop
        if ($p.HasExited) { return $null }
        return $p
    } catch {
        return $null
    }
}

if ($Status) {
    $p = Get-RunningProcess
    if ($p) {
        Write-Host "[RUNNING] Easy-DevOps Server 正在运行 (PID=$($p.Id))" -ForegroundColor Green
        exit 0
    } else {
        Write-Host "[STOPPED] Easy-DevOps Server 未运行" -ForegroundColor Yellow
        exit 1
    }
}

if ($Stop) {
    $p = Get-RunningProcess
    if ($p) {
        Stop-Process -Id $p.Id -Force
        Remove-Item $PidFile -Force -ErrorAction SilentlyContinue
        Write-Host "[OK] 已停止 Easy-DevOps Server (PID=$($p.Id))" -ForegroundColor Green
    } else {
        Remove-Item $PidFile -Force -ErrorAction SilentlyContinue
        Write-Host "[INFO] 未检测到运行中的 Easy-DevOps Server" -ForegroundColor Yellow
    }
    exit 0
}

$Bin = Find-ServerBinary
if (-not $Bin) {
    Write-Host "[ERROR] 未找到 easy-devops.exe 或 easy-devops-windows-amd64.exe。" -ForegroundColor Red
    Write-Host "请将可执行文件放到脚本目录、项目根目录或 bin\ 目录下，或先运行 .\scripts\build.ps1 构建。"
    exit 1
}

if (-not (Test-Path $DataDir)) {
    New-Item -ItemType Directory -Path $DataDir -Force | Out-Null
}

$serverArgs = @("--host", $HostAddr, "--port", "$Port", "--data-dir", $DataDir)
if ($InternalUrl) { $serverArgs += @("--internal-url", $InternalUrl) }
if ($ExternalUrl) { $serverArgs += @("--external-url", $ExternalUrl) }
if ($DbDriver) { $serverArgs += @("--db-driver", $DbDriver) }
if ($DbDsn) { $serverArgs += @("--db-dsn", $DbDsn) }
if ($DbHost) { $serverArgs += @("--db-host", $DbHost) }
if ($DbPort -gt 0) { $serverArgs += @("--db-port", "$DbPort") }
if ($DbUser) { $serverArgs += @("--db-user", $DbUser) }
if ($DbPassword) { $serverArgs += @("--db-password", $DbPassword) }
if ($DbName) { $serverArgs += @("--db-name", $DbName) }
if ($ExtraArgs) { $serverArgs += $ExtraArgs }

if ($InstallService) {
    & $Bin service install server @serverArgs
    exit $LASTEXITCODE
}

if ($UninstallService) {
    & $Bin service uninstall server
    exit $LASTEXITCODE
}

$allArgs = @("server") + $serverArgs

if ($Background) {
    $existing = Get-RunningProcess
    if ($existing) {
        Write-Host "[INFO] Easy-DevOps Server 已在运行中 (PID=$($existing.Id))" -ForegroundColor Yellow
        exit 0
    }
    $errLog = Join-Path $DataDir "server.err.log"
    $proc = Start-Process -FilePath $Bin -ArgumentList $allArgs -WindowStyle Hidden `
        -RedirectStandardOutput $LogFile -RedirectStandardError $errLog -PassThru
    Set-Content -Path $PidFile -Value $proc.Id -Encoding ASCII
    Start-Sleep -Milliseconds 800
    if ($proc.HasExited) {
        Write-Host "[ERROR] 启动失败，请查看日志: $errLog" -ForegroundColor Red
        Remove-Item $PidFile -Force -ErrorAction SilentlyContinue
        exit 1
    }
    Write-Host "[OK] Easy-DevOps Server 已在后台启动 (PID=$($proc.Id))" -ForegroundColor Green
    Write-Host "  访问地址: http://$HostAddr`:$Port"
    Write-Host "  输出日志: $LogFile"
    Write-Host "  错误日志: $errLog"
    exit 0
}

Write-Host "========================================================"
Write-Host "  Easy-DevOps 中控服务启动"
Write-Host "  程序: $Bin"
Write-Host "  监听: http://$HostAddr`:$Port"
Write-Host "  数据: $DataDir"
if ($DbDriver) { Write-Host "  数据库: $DbDriver" }
if ($InternalUrl) { Write-Host "  内网地址: $InternalUrl" }
if ($ExternalUrl) { Write-Host "  外网地址: $ExternalUrl" }
Write-Host "========================================================"
& $Bin @allArgs
exit $LASTEXITCODE
