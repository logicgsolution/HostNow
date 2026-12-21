param(
    [string]$Version,
    [int]$VersionCode,
    [switch]$BuildAndroid,
    [switch]$PublicRelease,
    [string]$GoExe = "C:\Program Files\Go\bin\go.exe",
    [string]$OutDir
)

$ErrorActionPreference = "Stop"
$RepoRoot = Resolve-Path "$PSScriptRoot\.."
$CoreDir = Join-Path $RepoRoot "core"
$versionInfo = Get-Content -LiteralPath (Join-Path $PSScriptRoot 'version.json') -Raw | ConvertFrom-Json
if (!$Version) { $Version = $versionInfo.version }
if (!$VersionCode) { $VersionCode = $versionInfo.androidVersionCode }
if ($Version -notmatch '^\d+\.\d+\.\d+$' -or $VersionCode -lt 1) { throw 'Invalid release version' }
if ($PublicRelease) {
    . (Join-Path $PSScriptRoot 'sign-release.ps1')
    $signer = Get-HostNowReleaseSigner
    $BuildAndroid = $true
    if (!$OutDir) { $OutDir = Join-Path $RepoRoot "dist\$Version-public" }
    if (Test-Path -LiteralPath $OutDir) { throw "Use a new directory for a public release." }
} else {
    Write-Warning 'Development build. Do not distribute as a signed public release.'
}
if (!$OutDir) { $OutDir = Join-Path $RepoRoot "dist\$Version" }
$OutPath = New-Item -ItemType Directory -Force -Path $OutDir | Select-Object -ExpandProperty FullName

$targets = @(
    @{ GOOS = "windows"; GOARCH = "amd64"; File = "hostnow-$Version-windows-amd64.exe" },
    @{ GOOS = "darwin";  GOARCH = "arm64"; File = "hostnow-$Version-darwin-arm64" },
    @{ GOOS = "darwin";  GOARCH = "amd64"; File = "hostnow-$Version-darwin-amd64" },
    @{ GOOS = "linux";   GOARCH = "amd64"; File = "hostnow-$Version-linux-amd64" }
)

$files = @()
$saved = @{}
foreach ($name in @('GOOS', 'GOARCH', 'CGO_ENABLED')) {
    $saved[$name] = [Environment]::GetEnvironmentVariable($name, 'Process')
}
Push-Location $CoreDir
try {
    foreach ($t in $targets) {
        Write-Host "Building $($t.GOOS)/$($t.GOARCH) -> $($t.File)..."
        $env:CGO_ENABLED = "0"
        $env:GOOS = $t.GOOS
        $env:GOARCH = $t.GOARCH
        & $GoExe build -trimpath -ldflags "-s -w" -o (Join-Path $OutPath $t.File) ./cmd/hostnow
        if ($LASTEXITCODE -ne 0) {
            throw "Build failed for $($t.GOOS)/$($t.GOARCH)"
        }
        if ($PublicRelease -and $t.GOOS -eq 'windows') {
            Set-HostNowReleaseSignature $signer (Join-Path $OutPath $t.File)
        }
        $files += $t.File
    }
} finally {
    foreach ($name in $saved.Keys) {
        [Environment]::SetEnvironmentVariable($name, $saved[$name], 'Process')
    }
    Pop-Location
}

if ($BuildAndroid) {
    $apk = "hostnow-$Version-android.apk"
    $validation = @{}
    if ($PublicRelease) { $validation.ExpectedCertificate = $signer.Android }
    & (Join-Path $RepoRoot 'android\build.ps1') @validation -VersionName $Version -VersionCode $VersionCode -OutputFile (Join-Path $OutPath $apk)
    if ($LASTEXITCODE -ne 0 -or !(Test-Path -LiteralPath (Join-Path $OutPath $apk) -PathType Leaf)) {
        throw "Android APK build failed"
    }
    $files += $apk
}

# Distribute the same starter the release binary embeds, without demo or store data.
$cafeManifest = Get-Content -LiteralPath (Join-Path $RepoRoot 'examples/hello-site/manifest.json') -Raw -Encoding UTF8 | ConvertFrom-Json
if ($cafeManifest.version -notmatch '^\d+\.\d+\.\d+$') { throw 'Invalid cafe package version' }
$cafePackage = "smart-cafe-$($cafeManifest.version).hnapp"
Copy-Item -LiteralPath (Join-Path $RepoRoot 'core/internal/starter/assets/hostnow-demo.zip') -Destination (Join-Path $OutPath $cafePackage) -Force
$files += $cafePackage

$roomManifest = Get-Content -LiteralPath (Join-Path $RepoRoot 'examples/live-presence/manifest.json') -Raw -Encoding UTF8 | ConvertFrom-Json
if ($roomManifest.version -notmatch '^\d+\.\d+\.\d+$') { throw 'Invalid room package version' }
$roomPackage = "live-room-$($roomManifest.version).hnapp"
Copy-Item -LiteralPath (Join-Path $RepoRoot 'core/internal/starter/assets/live-presence.zip') -Destination (Join-Path $OutPath $roomPackage) -Force
$files += $roomPackage

$surveyManifest = Get-Content -LiteralPath (Join-Path $RepoRoot 'examples/survey-studio/manifest.json') -Raw -Encoding UTF8 | ConvertFrom-Json
if ($surveyManifest.version -notmatch '^\d+\.\d+\.\d+$') { throw 'Invalid survey package version' }
$surveyPackage = "survey-studio-$($surveyManifest.version).hnapp"
Copy-Item -LiteralPath (Join-Path $RepoRoot 'core/internal/starter/assets/survey-studio.zip') -Destination (Join-Path $OutPath $surveyPackage) -Force
$files += $surveyPackage

$moonManifest = Get-Content -LiteralPath (Join-Path $RepoRoot 'examples/moon-village/manifest.json') -Raw -Encoding UTF8 | ConvertFrom-Json
if ($moonManifest.version -notmatch '^\d+\.\d+\.\d+$') { throw 'Invalid Moon Village version' }
$moonPackage = "moon-village-$($moonManifest.version).hnapp"
Copy-Item -LiteralPath (Join-Path $RepoRoot 'core/internal/starter/assets/moon-village.zip') -Destination (Join-Path $OutPath $moonPackage) -Force
$files += $moonPackage

# Hash only artifacts actually produced by this invocation.
foreach ($name in @('LICENSE','NOTICE','THIRD_PARTY_NOTICES.md','WINDOWS-QUICK-START.txt','licenses/gorilla-websocket.txt','licenses/OFL-NotoSansThai.txt','licenses/parse.txt')) {
    $dest = Join-Path $OutPath $name
    New-Item -ItemType Directory -Path (Split-Path -Parent $dest) -Force | Out-Null
    Copy-Item -LiteralPath (Join-Path $RepoRoot $name) -Destination $dest -Force
    $files += $name
}
$sums = $files | Sort-Object | ForEach-Object {
    $hash = (Get-FileHash -Algorithm SHA256 -LiteralPath (Join-Path $OutPath $_)).Hash.ToLowerInvariant()
    "$hash  $_"
}
Set-Content -LiteralPath (Join-Path $OutPath 'SHA256SUMS.txt') -Value $sums -Encoding Ascii
Write-Host "Release artifacts ready in $OutPath"
$files
