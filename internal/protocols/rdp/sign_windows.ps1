$ErrorActionPreference = 'Stop'
$path = $env:TERMIK_RDP_FILE
$thumbprint = $env:TERMIK_RDP_CERT
$stage = $path + '.sign.rdp'
try {
    $store = [Security.Cryptography.X509Certificates.X509Store]::new('My', 'CurrentUser')
    $store.Open([Security.Cryptography.X509Certificates.OpenFlags]::ReadOnly)
    try {
        $cert = $store.Certificates | Where-Object {
            $_.Thumbprint -eq $thumbprint -and $_.HasPrivateKey -and $_.NotBefore -le (Get-Date) -and $_.NotAfter -gt (Get-Date) -and
            @($_.Extensions | Where-Object { $_.Oid.Value -eq '2.5.29.37' -and @($_.EnhancedKeyUsages | Where-Object { $_.Value -eq '1.3.6.1.5.5.7.3.3' }).Count -gt 0 }).Count -gt 0
        } | Select-Object -First 1
    } finally { $store.Close() }
    if ($null -eq $cert) { throw 'Signing certificate unavailable' }

    $windows = [Environment]::GetFolderPath('Windows')
    $systemFolder = if ([Environment]::Is64BitOperatingSystem -and -not [Environment]::Is64BitProcess) { 'Sysnative' } else { 'System32' }
    $signer = Join-Path $windows "$systemFolder\rdpsign.exe"
    if (-not (Test-Path -LiteralPath $signer -PathType Leaf)) {
        $architecture = if ($env:PROCESSOR_ARCHITEW6432) { $env:PROCESSOR_ARCHITEW6432 } else { $env:PROCESSOR_ARCHITECTURE }
        $candidates = Get-ChildItem -LiteralPath (Join-Path $windows 'WinSxS') -Filter ($architecture.ToLowerInvariant() + '_microsoft-windows-t*lishing-wmiprovider_*') -Directory -ErrorAction SilentlyContinue |
            ForEach-Object { $candidate = Join-Path $_.FullName 'rdpsign.exe'; if (Test-Path -LiteralPath $candidate -PathType Leaf) { Get-Item -LiteralPath $candidate } } |
            Sort-Object -Property @{ Expression = { [version]('{0}.{1}.{2}.{3}' -f $_.VersionInfo.FileMajorPart, $_.VersionInfo.FileMinorPart, $_.VersionInfo.FileBuildPart, $_.VersionInfo.FilePrivatePart) }; Descending = $true }
        $signer = @($candidates)[0].FullName
    }
    if (-not $signer -or -not (Test-Path -LiteralPath $signer -PathType Leaf)) { throw 'rdpsign unavailable' }

    $lines = @(Get-Content -LiteralPath $path -Encoding UTF8)
    $password = @($lines | Where-Object { $_ -match '^password 51:b:' })
    if ($password.Count -gt 1 -or ($password.Count -eq 1 -and $password[0] -notmatch '^password 51:b:(?:[0-9A-Fa-f]{2})+$')) { throw 'Invalid password field' }
    $lines | Where-Object { $_ -notmatch '^(password 51:b:|signscope:s:|signature:s:)' } | Set-Content -LiteralPath $stage -Encoding Unicode
    & $signer /sha256 $thumbprint /q $stage | Out-Null
    if ($LASTEXITCODE -ne 0) { throw 'rdpsign failed' }
    $signed = @(Get-Content -LiteralPath $stage -Encoding Unicode)
    $scope = @($signed | Where-Object { $_ -match '^signscope:s:' })
    if (@($signed | Where-Object { $_ -match '^signature:s:\s*\S' }).Count -ne 1 -or $scope.Count -ne 1 -or $scope[0] -notmatch '^signscope:s:\s*\S' -or $scope[0] -match 'password') { throw 'Invalid signature scope' }
    @($password) + @($signed | Where-Object { $_ -notmatch '^password 51:b:' }) | Set-Content -LiteralPath $stage -Encoding Unicode
    [IO.File]::Replace($stage, $path, [NullString]::Value)
} finally {
    if (Test-Path -LiteralPath $stage) { Remove-Item -LiteralPath $stage -Force -ErrorAction SilentlyContinue }
}
exit 0
