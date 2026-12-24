param(
    [string]$Version = "",
    [switch]$SkipBuild,
    [switch]$RequireInstaller
)

$ErrorActionPreference = "Stop"
$ProgressPreference = "SilentlyContinue"

$Root = Split-Path -Parent (Split-Path -Parent $MyInvocation.MyCommand.Path)

if ([string]::IsNullOrWhiteSpace($Version)) {
    $AppGo = Get-Content (Join-Path $Root "internal\app\app.go") -Raw -Encoding UTF8
    if ($AppGo -match 'AppVersion\s*=\s*"([^"]+)"') {
        $Version = $Matches[1]
    } else {
        throw "Не удалось определить AppVersion из internal\app\app.go"
    }
}

$CleanVersion = $Version.TrimStart('v')
$TagVersion = "v$CleanVersion"

if (-not $SkipBuild) {
    & (Join-Path $Root "build.ps1") -Version $CleanVersion
}

$ExePath = Join-Path $Root "build\bin\termik.exe"
if (-not (Test-Path $ExePath)) {
    throw "Бинарник не найден: $ExePath"
}

$DistDir = Join-Path $Root "dist"
if (Test-Path $DistDir) {
    Remove-Item -Recurse -Force $DistDir
}
New-Item -ItemType Directory -Force -Path $DistDir | Out-Null

# 1. Portable ZIP (без маркера .installed -> хранит БД в ./data рядом с termik.exe)
$PortableStage = Join-Path $DistDir "_portable_stage"
New-Item -ItemType Directory -Force -Path $PortableStage | Out-Null
Copy-Item -Path $ExePath -Destination (Join-Path $PortableStage "termik.exe")
Copy-Item -Path (Join-Path $Root "README.md") -Destination (Join-Path $PortableStage "README.md")
Copy-Item -Path (Join-Path $Root "LICENSE.txt") -Destination (Join-Path $PortableStage "LICENSE.txt")

$PortableZipName = "Termik-$TagVersion-windows-amd64-portable.zip"
$PortableZipPath = Join-Path $DistDir $PortableZipName
Write-Host "Упаковка Portable-архива: $PortableZipName..." -ForegroundColor Cyan
Add-Type -AssemblyName System.IO.Compression.FileSystem
[System.IO.Compression.ZipFile]::CreateFromDirectory(
    $PortableStage,
    $PortableZipPath,
    [System.IO.Compression.CompressionLevel]::Optimal,
    $false
)
Remove-Item -Recurse -Force $PortableStage

# 2. Windows Installer (Inno Setup 6)
$IsccCandidates = @(
    "C:\Program Files (x86)\Inno Setup 6\ISCC.exe",
    "C:\Program Files\Inno Setup 6\ISCC.exe",
    "$env:LOCALAPPDATA\Programs\Inno Setup 6\ISCC.exe"
)
$IsccExe = $null
$CmdIscc = Get-Command iscc -ErrorAction SilentlyContinue
if ($CmdIscc) {
    $IsccExe = $CmdIscc.Source
} else {
    foreach ($candidate in $IsccCandidates) {
        if (Test-Path $candidate) {
            $IsccExe = $candidate
            break
        }
    }
}

$SetupName = "Termik-$TagVersion-windows-amd64-setup"
$IssPath = Join-Path $Root "installer\termik.iss"

if ($IsccExe) {
    Write-Host "Сборка инсталлятора ($IsccExe): $SetupName.exe..." -ForegroundColor Cyan
    & $IsccExe "/DMyAppVersion=$CleanVersion" "/DMyAppOutputDir=$DistDir" "/DMyAppOutputBaseFilename=$SetupName" $IssPath
    if ($LASTEXITCODE -ne 0) {
        throw "ISCC завершился с ошибкой (exit code $LASTEXITCODE)"
    }
} elseif ($RequireInstaller) {
    throw "Inno Setup 6 (ISCC.exe) не найден, а указан флаг -RequireInstaller."
} else {
    Write-Warning "Inno Setup 6 (ISCC.exe) не найден — сборка setup.exe пропущена (собран только portable.zip)."
}

# 3. Контрольные суммы SHA-256
$SumsPath = Join-Path $DistDir "SHA256SUMS.txt"
$Artifacts = Get-ChildItem -Path $DistDir -File | Where-Object { $_.Name -ne "SHA256SUMS.txt" } | Sort-Object Name
$SumLines = foreach ($file in $Artifacts) {
    $hash = (Get-FileHash -Path $file.FullName -Algorithm SHA256).Hash.ToLowerInvariant()
    "$hash  $($file.Name)"
}
[System.IO.File]::WriteAllLines($SumsPath, $SumLines, (New-Object System.Text.UTF8Encoding($false)))

Write-Host "`nРелизные артефакты готовы в ${DistDir}:" -ForegroundColor Green
Get-ChildItem -Path $DistDir -File | Select-Object Name, @{Name="SizeMB";Expression={[Math]::Round($_.Length / 1MB, 2)}} | Format-Table -AutoSize
Write-Host "SHA256SUMS.txt:" -ForegroundColor Cyan
Get-Content $SumsPath
