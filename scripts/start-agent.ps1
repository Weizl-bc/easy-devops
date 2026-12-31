param(
    [string]$Server = $env:EASY_DEVOPS_SERVER,
    [string]$Token = $env:EASY_DEVOPS_TOKEN,
    [string]$NodeName = $env:EASY_DEVOPS_NODE_NAME,
    [string]$WorkDir = $env:EASY_DEVOPS_WORK_DIR,
    [switch]$Background,
    [switch]$Stop,
    [switch]$Status,
    [switch]$InstallService,
    [switch]$UninstallService
)

$ErrorActionPreference = "Stop"
$ScriptDir = Split-Path -Parent $MyInvocation.MyCommand.Path
$RootDir = Split-Path -Parent $ScriptDir
$StateDir = Join-Path $ScriptDir ".agent-state"
$PidFile = Join-Path $StateDir "agent.pid"
$LogFile = Join-Path $StateDir "agent.log"
$ErrLogFile = Join-Path $StateDir "agent.err.log"

function Find-AgentBinary {
    $agentCandidates = @(
        (Join-Path $ScriptDir "easy-devops-agent.exe"),
        (Join-Path $RootDir "easy-devops-agent.exe"),
        (Join-Path $RootDir "bin\easy-devops-agent.exe"),
        (Join-Path $RootDir "bin\easy-devops-agent-windows-amd64.exe")
    )
    foreach ($c in $agentCandidates) {
        if (Test-Path $c) { return @{ Path = $c; IsMain = $false } }
    }
    $mainCandidates = @(
        (Join-Path $ScriptDir "easy-devops.exe"),
        (Join-Path $RootDir "easy-devops.exe"),
        (Join-Path $RootDir "bin\easy-devops.exe"),
        (Join-Path $RootDir "bin\easy-devops-windows-amd64.exe")
    )
    foreach ($c in $mainCandidates) {
        if (Test-Path $c) { return @{ Path = $c; IsMain = $true } }
    }
    return $null
}

function Get-RunningProcess {
    if (-not (Test-Path $PidFile)) { return $null }
    $pidText = (Get-Content $PidFile -ErrorAction SilentlyContinue | Select-Object -First 1).Trim()
    if (-not $pidText -or -not ($pidText -match '^\d+$')) { return $null }
    try {
        $p = Get-Process -Id ([int]$pidText) -ErrorAction Stop
        if ($p.HasExited) { return $null }
        return $p
    } catch {
        return $null
    }
}

if ($Status) {
    $p = Get-RunningProcess
    if ($p) {
        Write-Host "[RUNNING] Easy-DevOps Agent 正在运行 (PID=$($p.Id))" -ForegroundColor Green
        exit 0
    } else {
        Write-Host "[STOPPED] Easy-DevOps Agent 未运行" -ForegroundColor Yellow
        exit 1
    }
}

if ($Stop) {
    $p = Get-RunningProcess
    if ($p) {
        Stop-Process -Id $p.Id -Force
        Remove-Item $PidFile -Force -ErrorAction SilentlyContinue
        Write-Host "[OK] 已停止 Easy-DevOps Agent (PID=$($p.Id))" -ForegroundColor Green
    } else {
        Remove-Item $PidFile -Force -ErrorAction SilentlyContinue
        Write-Host "[INFO] 未检测到运行中的 Easy-DevOps Agent" -ForegroundColor Yellow
    }
    exit 0
}

$BinInfo = Find-AgentBinary
if (-not $BinInfo) {
    Write-Host "[ERROR] 未找到 easy-devops-agent.exe 或 easy-devops.exe。" -ForegroundColor Red
    exit 1
}

if ($UninstallService) {
    if ($BinInfo.IsMain) {
        & $BinInfo.Path service uninstall agent
    } else {
        & $BinInfo.Path service uninstall
    }
    exit $LASTEXITCODE
}

if (-not $Server -or -not $Token) {
    Write-Host "用法: .\start-agent.ps1 -Server http://10.0.0.10:8080 -Token agt_xxxxxx [-Background] [-InstallService]" -ForegroundColor Yellow
    Write-Host "可选参数: -NodeName <主机名> -WorkDir <默认工作目录> -Stop -Status -UninstallService"
    exit 1
}

$agentArgs = @("--server", $Server, "--token", $Token)
if ($NodeName) { $agentArgs += @("--name", $NodeName) }
if ($WorkDir) { $agentArgs += @("--work-dir", $WorkDir) }

if ($InstallService) {
    if ($BinInfo.IsMain) {
        & $BinInfo.Path service install agent @agentArgs
    } else {
        & $BinInfo.Path service install @agentArgs
    }
    exit $LASTEXITCODE
}

$runArgs = if ($BinInfo.IsMain) { @("agent") + $agentArgs } else { $agentArgs }

if ($Background) {
    if (-not (Test-Path $StateDir)) {
        New-Item -ItemType Directory -Path $StateDir -Force | Out-Null
    }
    $existing = Get-RunningProcess
    if ($existing) {
        Write-Host "[INFO] Easy-DevOps Agent 已在运行中 (PID=$($existing.Id))" -ForegroundColor Yellow
        exit 0
    }
    $proc = Start-Process -FilePath $BinInfo.Path -ArgumentList $runArgs -WindowStyle Hidden `
        -RedirectStandardOutput $LogFile -RedirectStandardError $ErrLogFile -PassThru
    Set-Content -Path $PidFile -Value $proc.Id -Encoding ASCII
    Start-Sleep -Milliseconds 600
    if ($proc.HasExited) {
        Write-Host "[ERROR] 启动失败，请查看日志: $ErrLogFile" -ForegroundColor Red
        Remove-Item $PidFile -Force -ErrorAction SilentlyContinue
        exit 1
    }
    Write-Host "[OK] Easy-DevOps Agent 已在后台启动 (PID=$($proc.Id))" -ForegroundColor Green
    Write-Host "  中控地址: $Server"
    Write-Host "  输出日志: $LogFile"
    exit 0
}

Write-Host "========================================================"
Write-Host "  Easy-DevOps Agent 启动"
Write-Host "  程序: $($BinInfo.Path)"
Write-Host "  中控: $Server"
Write-Host "========================================================"
& $BinInfo.Path @runArgs
exit $LASTEXITCODE
