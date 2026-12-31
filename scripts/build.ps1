param(
    [switch]$All,
    [switch]$SkipWeb,
    [string]$Version = "0.1.0"
)

$ErrorActionPreference = "Stop"
$ScriptDir = Split-Path -Parent $MyInvocation.MyCommand.Path
$RootDir = Split-Path -Parent $ScriptDir
Set-Location $RootDir

if (-not $SkipWeb) {
    Write-Host "[1/3] 构建前端 (Vue 3 + Naive UI)..." -ForegroundColor Cyan
    Push-Location (Join-Path $RootDir "web")
    try {
        if (-not (Test-Path "node_modules")) {
            pnpm install
        }
        pnpm run build
        if (-not (Test-Path "dist\.gitkeep")) {
            New-Item -ItemType File -Path "dist\.gitkeep" -Force | Out-Null
        }
    } finally {
        Pop-Location
    }
}

$BinDir = Join-Path $RootDir "bin"
if (-not (Test-Path $BinDir)) {
    New-Item -ItemType Directory -Path $BinDir -Force | Out-Null
}

$Commit = "dev"
try {
    $gitOut = git rev-parse --short HEAD 2>$null
    if ($gitOut) { $Commit = $gitOut.Trim() }
} catch {}
$BuildTime = (Get-Date).ToUniversalTime().ToString("yyyy-MM-ddTHH:mm:ssZ")
$LdFlags = "-s -w -X github.com/Weizl-bc/easy-devops/internal/version.Version=$Version -X github.com/Weizl-bc/easy-devops/internal/version.Commit=$Commit -X github.com/Weizl-bc/easy-devops/internal/version.BuildTime=$BuildTime"

$env:CGO_ENABLED = "0"

Write-Host "[2/3] 编译当前 Windows 平台二进制..." -ForegroundColor Cyan
go build -trimpath -ldflags $LdFlags -o (Join-Path $BinDir "easy-devops.exe") ./cmd/easy-devops
go build -trimpath -ldflags $LdFlags -o (Join-Path $BinDir "easy-devops-agent.exe") ./cmd/easy-devops-agent

if ($All) {
    Write-Host "[3/3] 交叉编译全平台二进制..." -ForegroundColor Cyan
    $platforms = @(
        @{ OS = "linux"; Arch = "amd64"; Ext = "" },
        @{ OS = "linux"; Arch = "arm64"; Ext = "" },
        @{ OS = "darwin"; Arch = "amd64"; Ext = "" },
        @{ OS = "darwin"; Arch = "arm64"; Ext = "" },
        @{ OS = "windows"; Arch = "amd64"; Ext = ".exe" }
    )
    foreach ($p in $platforms) {
        Write-Host "  -> $($p.OS)/$($p.Arch)"
        $env:GOOS = $p.OS
        $env:GOARCH = $p.Arch
        go build -trimpath -ldflags $LdFlags -o (Join-Path $BinDir "easy-devops-$($p.OS)-$($p.Arch)$($p.Ext)") ./cmd/easy-devops
        go build -trimpath -ldflags $LdFlags -o (Join-Path $BinDir "easy-devops-agent-$($p.OS)-$($p.Arch)$($p.Ext)") ./cmd/easy-devops-agent
    }
    Remove-Item Env:GOOS -ErrorAction SilentlyContinue
    Remove-Item Env:GOARCH -ErrorAction SilentlyContinue
} else {
    Write-Host "[3/3] 跳过全平台交叉编译（如需全平台请加 -All 参数）" -ForegroundColor DarkGray
}

Write-Host "[OK] 构建完成，产物位于: $BinDir" -ForegroundColor Green
Get-ChildItem $BinDir | Format-Table Name, @{Label="Size(MB)";Expression={[math]::Round($_.Length/1MB,2)}} -AutoSize
