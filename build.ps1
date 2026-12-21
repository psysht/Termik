$ErrorActionPreference = "Stop"

$Root = Split-Path -Parent $MyInvocation.MyCommand.Path
$GoExe = "C:\Program Files\Go\bin\go.exe"
if (-not (Test-Path $GoExe)) {
    $GoExe = "go"
}

Write-Host "1/2 Сборка фронтенда..." -ForegroundColor Cyan
Push-Location (Join-Path $Root "frontend")
npm.cmd run build
Pop-Location

Write-Host "2/2 Сборка termik.exe..." -ForegroundColor Cyan
Push-Location $Root
New-Item -ItemType Directory -Force -Path "build\bin" | Out-Null
& $GoExe build -tags "desktop,production" -ldflags "-H windowsgui -s -w" -o "build\bin\termik.exe" .
Pop-Location

$OutFile = Join-Path $Root "build\bin\termik.exe"
$SizeMB = [Math]::Round((Get-Item $OutFile).Length / 1MB, 2)
Write-Host "Готово: $OutFile ($SizeMB МБ)" -ForegroundColor Green
