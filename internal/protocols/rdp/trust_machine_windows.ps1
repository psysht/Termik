$ErrorActionPreference = 'Stop'
try { $cert = [Security.Cryptography.X509Certificates.X509Certificate2]::new([Convert]::FromBase64String('__TERMIK_PUBLIC_CERT__')) }
catch { exit 10 }
if ($cert.Subject -ne 'CN=Termik RDP Local' -or $cert.Issuer -ne $cert.Subject -or $cert.NotBefore -gt (Get-Date) -or $cert.NotAfter -le (Get-Date)) { exit 10 }
$policyPath = 'Software\Policies\Microsoft\Windows NT\Terminal Services'
$name = 'TrustedCertThumbprints'
try { $key = [Microsoft.Win32.Registry]::LocalMachine.CreateSubKey($policyPath) }
catch { exit 17 }
if ($null -eq $key) { exit 17 }
$root = [Security.Cryptography.X509Certificates.X509Store]::new('Root', 'LocalMachine')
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
    if (@(([string]$key.GetValue($name)) -split ',' | ForEach-Object { $_.Trim() }) -notcontains $pin) { throw 'Publisher policy was not written' }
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
