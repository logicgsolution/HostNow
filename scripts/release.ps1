param(
    [string]$Version = "0.6.2",
    [int]$VersionCode = 7,
    [switch]$BuildAndroid,
    [string]$GoExe = "C:\Program Files\Go\bin\go.exe",
    [string]$OutDir = "$PSScriptRoot\..\dist"
)

$ErrorActionPreference = "Stop"
$RepoRoot = Resolve-Path "$PSScriptRoot\.."
$CoreDir = Join-Path $RepoRoot "core"
$OutPath = New-Item -ItemType Directory -Force -Path $OutDir | Select-Object -ExpandProperty FullName

$targets = @(
    @{ GOOS = "windows"; GOARCH = "amd64"; File = "hostnow-$Version-windows-amd64.exe" },
    @{ GOOS = "darwin";  GOARCH = "arm64"; File = "hostnow-$Version-darwin-arm64" },
    @{ GOOS = "darwin";  GOARCH = "amd64"; File = "hostnow-$Version-darwin-amd64" },
    @{ GOOS = "linux";   GOARCH = "amd64"; File = "hostnow-$Version-linux-amd64" }
)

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
    }
} finally {
    Remove-Item Env:GOOS -ErrorAction SilentlyContinue
    Remove-Item Env:GOARCH -ErrorAction SilentlyContinue
    Remove-Item Env:CGO_ENABLED -ErrorAction SilentlyContinue
    Pop-Location
}

if ($BuildAndroid) {
    & (Join-Path $RepoRoot "android\build.ps1") -VersionName $Version -VersionCode $VersionCode
    if ($LASTEXITCODE -ne 0) {
        throw "Android APK build failed"
    }
}

$apkSrc = Join-Path $RepoRoot "bin\hostnow-android.apk"
if (Test-Path $apkSrc) {
    Copy-Item $apkSrc (Join-Path $OutPath "hostnow-$Version-android.apk") -Force
}

# Generate SHA256SUMS.txt
$sums = Get-ChildItem -Path $OutPath -File | Where-Object { $_.Name -ne "SHA256SUMS.txt" } | Sort-Object Name | ForEach-Object {
    $hash = (Get-FileHash -Algorithm SHA256 $_.FullName).Hash.ToLowerInvariant()
    "$hash  $($_.Name)"
}
Set-Content -Path (Join-Path $OutPath "SHA256SUMS.txt") -Value $sums -Encoding Ascii
Write-Host "Release artifacts ready in $OutPath"
Get-ChildItem -Path $OutPath | Select-Object Name, Length
