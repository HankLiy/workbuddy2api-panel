# 构建带「开机自启」托盘开关的 Windows 二进制（fork 自用）
# 用法：powershell -ExecutionPolicy Bypass -File scripts/build-windows.ps1
# 产物：dist/wb2api.exe（-H=windowsgui 无黑窗；只用 -w 不用 -s，避免部分杀软误报）
$ErrorActionPreference = "Stop"

$repoRoot = Split-Path -Parent $PSScriptRoot
Set-Location $repoRoot

$go = (Get-Command go -ErrorAction SilentlyContinue).Source
if (-not $go) {
    foreach ($candidate in @(
        "$env:ProgramFiles\Go\bin\go.exe",
        "${env:ProgramFiles(x86)}\Go\bin\go.exe",
        "$env:LOCALAPPDATA\Programs\Go\bin\go.exe"
    )) {
        if ($candidate -and (Test-Path $candidate)) { $go = $candidate; break }
    }
}
if (-not $go) { throw "未找到 Go，请先安装 Go 或把它加入 PATH" }

Write-Host "使用 Go: $go"
& $go version

$env:CGO_ENABLED = "0"
New-Item -ItemType Directory -Force -Path "dist" | Out-Null
& $go build -ldflags "-w -H=windowsgui" -o "dist/wb2api.exe" ./cmd/server
if ($LASTEXITCODE -ne 0) { throw "go build 失败 (exit $LASTEXITCODE)" }

Write-Host "构建完成: $repoRoot\dist\wb2api.exe"
