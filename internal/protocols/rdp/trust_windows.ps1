$ErrorActionPreference = 'Stop'
$thumbprint = $env:TERMIK_RDP_CERT
$policyPath = 'Software\Policies\Microsoft\Windows NT\Terminal Services'
$name = 'TrustedCertThumbprints'
$personal = [Security.Cryptography.X509Certificates.X509Store]::new('My', 'CurrentUser')
$personal.Open([Security.Cryptography.X509Certificates.OpenFlags]::ReadOnly)
try {
    $cert = $personal.Certificates | Where-Object {
        $_.Thumbprint -eq $thumbprint -and $_.Subject -eq 'CN=Termik RDP Local' -and $_.Issuer -eq $_.Subject -and
        $_.HasPrivateKey -and $_.NotBefore -le (Get-Date) -and $_.NotAfter -gt (Get-Date) -and
        @($_.Extensions | Where-Object { $_.Oid.Value -eq '2.5.29.37' -and @($_.EnhancedKeyUsages | Where-Object { $_.Value -eq '1.3.6.1.5.5.7.3.3' }).Count -gt 0 }).Count -gt 0
    } | Select-Object -First 1
} finally { $personal.Close() }
if ($null -eq $cert) { exit 10 }

$machine = [Microsoft.Win32.Registry]::LocalMachine.OpenSubKey($policyPath)
try {
    if ($null -ne $machine -and $machine.GetValueNames() -contains $name) { exit 11 }
} finally { if ($null -ne $machine) { $machine.Close() } }

try { $key = [Microsoft.Win32.Registry]::CurrentUser.CreateSubKey($policyPath) }
catch { exit 17 }
if ($null -eq $key) { exit 14 }
$root = [Security.Cryptography.X509Certificates.X509Store]::new('Root', 'CurrentUser')
$added = $false
$policyAdded = $false
$updated = $null
$failureCode = 14
try {
    $exists = $key.GetValueNames() -contains $name
    if ($exists -and $key.GetValueKind($name) -ne [Microsoft.Win32.RegistryValueKind]::String) { exit 12 }
    $existing = if ($exists) { [string]$key.GetValue($name) } else { '' }
    $sha = [Security.Cryptography.SHA256]::Create()
    try { $pin = 'sha256:' + ([BitConverter]::ToString($sha.ComputeHash($cert.RawData))).Replace('-', '') } finally { $sha.Dispose() }
    $failureCode = 15
    $root.Open([Security.Cryptography.X509Certificates.OpenFlags]::ReadWrite)
    if ($root.Certificates.Find([Security.Cryptography.X509Certificates.X509FindType]::FindByThumbprint, $cert.Thumbprint, $false).Count -eq 0) {
        $failureCode = 16
        $added = $true
        $root.Add([Security.Cryptography.X509Certificates.X509Certificate2]::new($cert.RawData))
        if ($root.Certificates.Find([Security.Cryptography.X509Certificates.X509FindType]::FindByThumbprint, $cert.Thumbprint, $false).Count -eq 0) { throw 'Root certificate was not added' }
    }
    $failureCode = 17
    if (@($existing -split ',' | ForEach-Object { $_.Trim() }) -notcontains $pin) {
        $updated = if ([string]::IsNullOrWhiteSpace($existing)) { $pin } else { "$existing,$pin" }
        $policyAdded = $true
        $key.SetValue($name, $updated, [Microsoft.Win32.RegistryValueKind]::String)
    }
    $current = [string]$key.GetValue($name)
    if (@($current -split ',' | ForEach-Object { $_.Trim() }) -notcontains $pin) { throw 'Publisher policy was not written' }
} catch {
    if ($policyAdded) {
        try {
            if ([string]$key.GetValue($name) -eq $updated) {
                if ($exists) { $key.SetValue($name, $existing, [Microsoft.Win32.RegistryValueKind]::String) }
                else { $key.DeleteValue($name, $false) }
            }
        } catch { exit 13 }
    }
    if ($added) {
        try { $root.Remove([Security.Cryptography.X509Certificates.X509Certificate2]::new($cert.RawData)) }
        catch { exit 13 }
    }
    exit $failureCode
} finally {
    $root.Close()
    $key.Close()
}
exit 0
