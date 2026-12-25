$ErrorActionPreference = 'Stop'
$store = [Security.Cryptography.X509Certificates.X509Store]::new('My', 'CurrentUser')
$store.Open([Security.Cryptography.X509Certificates.OpenFlags]::ReadOnly)
try {
    $cert = $store.Certificates | Where-Object {
        $_.Thumbprint -eq $env:TERMIK_RDP_CERT -and $_.Subject -eq 'CN=Termik RDP Local' -and $_.Issuer -eq $_.Subject -and
        $_.HasPrivateKey -and $_.NotBefore -le (Get-Date) -and $_.NotAfter -gt (Get-Date) -and
        @($_.Extensions | Where-Object { $_.Oid.Value -eq '2.5.29.37' -and @($_.EnhancedKeyUsages | Where-Object { $_.Value -eq '1.3.6.1.5.5.7.3.3' }).Count -gt 0 }).Count -gt 0
    } | Select-Object -First 1
} finally { $store.Close() }
if ($null -eq $cert) { exit 10 }
$helper = [Text.Encoding]::Unicode.GetString([Convert]::FromBase64String('__TERMIK_HELPER__'))
$helper = $helper.Replace('__TERMIK_PUBLIC_CERT__', [Convert]::ToBase64String($cert.RawData))
$encoded = [Convert]::ToBase64String([Text.Encoding]::Unicode.GetBytes($helper))
$folder = if ([Environment]::Is64BitOperatingSystem -and -not [Environment]::Is64BitProcess) { 'Sysnative' } else { 'System32' }
$powershell = Join-Path ([Environment]::GetFolderPath('Windows')) "$folder\WindowsPowerShell\v1.0\powershell.exe"
try {
    $process = Start-Process -FilePath $powershell -Verb RunAs -WindowStyle Hidden -PassThru -Wait -ArgumentList @('-NoProfile', '-NonInteractive', '-EncodedCommand', $encoded)
    exit $process.ExitCode
} catch {
    $failure = $_.Exception
    while ($null -ne $failure) {
        if ($failure -is [ComponentModel.Win32Exception] -and $failure.NativeErrorCode -eq 1223) { exit 18 }
        $failure = $failure.InnerException
    }
    exit 19
}
