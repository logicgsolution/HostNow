# Only used by release.ps1 -PublicRelease. Keys remain in the OS or keystore.
function Get-HostNowReleaseSigner {
    $thumb = ($env:HOSTNOW_WINDOWS_THUMBPRINT -replace '\s','').ToUpperInvariant()
    $apk = ($env:HOSTNOW_ANDROID_CERT_SHA256 -replace '[:\s]','').ToLowerInvariant()
    $missing = @()
    if ($thumb -notmatch '^[0-9A-F]{40}$') { $missing += 'HOSTNOW_WINDOWS_THUMBPRINT' }
    if ($apk -notmatch '^[0-9a-f]{64}$') { $missing += 'HOSTNOW_ANDROID_CERT_SHA256' }
    foreach ($name in @('HOSTNOW_KEYSTORE','HOSTNOW_KEY_ALIAS','HOSTNOW_STORE_PASSWORD','HOSTNOW_KEY_PASSWORD')) {
        if (![Environment]::GetEnvironmentVariable($name)) { $missing += $name }
    }
    if ($missing.Count) { throw ('Public release blocked. Missing or invalid signing settings: ' + ($missing -join ', ')) }
    if (!(Test-Path -LiteralPath $env:HOSTNOW_KEYSTORE -PathType Leaf) -or
         [IO.Path]::GetFileName($env:HOSTNOW_KEYSTORE) -eq 'hostnow-pilot.keystore' -or
         $env:HOSTNOW_KEY_ALIAS -eq 'hostnowandroidpilot') { throw 'Use a dedicated Android release keystore.' }
    $cert = Get-ChildItem -Path Cert:\CurrentUser\My,Cert:\LocalMachine\My -CodeSigningCert |
        Where-Object { $_.Thumbprint -eq $thumb -and $_.HasPrivateKey -and $_.NotAfter -gt (Get-Date) -and $_.NotBefore -le (Get-Date) } |
        Select-Object -First 1
    if (!$cert -or !$cert.Verify()) { throw 'Trusted Windows code signing certificate and private key required.' }
    $tool = Get-ChildItem -Path 'C:\Program Files (x86)\Windows Kits\10\bin\*\x64\signtool.exe' |
        Sort-Object { [version]$_.Directory.Parent.Name } -Descending | Select-Object -First 1
    if (!$tool) { throw 'Install the Windows SDK SignTool.' }
    $timestamp = if ($env:HOSTNOW_TIMESTAMP_URL) { $env:HOSTNOW_TIMESTAMP_URL } else { 'http://timestamp.digicert.com' }
    if ($timestamp -notmatch '^https?://[a-zA-Z0-9.-]+(:\d+)?(/[a-zA-Z0-9._/-]*)?$') { throw 'Invalid timestamp service URL.' }
    return @{ Tool=$tool.FullName; Thumb=$thumb; Machine=($cert.PSParentPath -match 'LocalMachine'); Timestamp=$timestamp; Android=$apk }
}

function Set-HostNowReleaseSignature($Signer, $File) {
    $options = @('sign','/sha1',$Signer.Thumb,'/fd','SHA256','/tr',$Signer.Timestamp,'/td','SHA256')
    if ($Signer.Machine) { $options += '/sm' }
    & $Signer.Tool @options $File
    if ($LASTEXITCODE) { throw 'Windows signing failed.' }
    & $Signer.Tool verify /pa /tw $File
    if ($LASTEXITCODE) { throw 'Authenticode verification failed.' }
    $result = Get-AuthenticodeSignature -LiteralPath $File
    if ($result.Status -ne 'Valid' -or !$result.TimeStamperCertificate -or $result.SignerCertificate.Thumbprint -ne $Signer.Thumb) {
        throw 'Invalid Windows publisher signature or timestamp.'
    }
}
