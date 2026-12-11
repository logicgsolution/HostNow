param(
    [string] $SdkRoot = 'D:\Android\Sdk',
    [string] $JdkRoot = 'D:\Android\Studio\jbr',
    [string] $VersionName = '0.6.2',
    [int] $VersionCode = 7,
    [ValidateSet('x86_64', 'arm64-v8a')]
    [string[]] $Abis = @('x86_64', 'arm64-v8a')
)

$ErrorActionPreference = 'Stop'
$cloudflaredVersion = '2026.11.2'
$cloudflaredCommit = 'dc57315806d5faa8715f728fd37b5302c81c467b'
$cloudflaredSHA256 = 'E9122343A3708E9A691239B5901916819E4933F8751A0364B3800FC5BC6A7CA4'
$repository = Split-Path -Parent $PSScriptRoot
$androidJar = Join-Path $SdkRoot 'platforms\android-35\android.jar'
$buildTools = Join-Path $SdkRoot 'build-tools\35.0.0'
$clang = Join-Path $SdkRoot 'ndk\28.2.13676358\toolchains\llvm\prebuilt\windows-x86_64\bin\clang.exe'
$javac = Join-Path $JdkRoot 'bin\javac.exe'
$keytool = Join-Path $JdkRoot 'bin\keytool.exe'
foreach ($required in @($androidJar, $clang, $javac, $keytool, (Join-Path $buildTools 'aapt2.exe'))) {
    if (!(Test-Path -LiteralPath $required -PathType Leaf)) {
        throw "Missing Android build tool: $required"
    }
}

function Invoke-Tool {
    param([string] $Executable, [string[]] $Arguments)
    & $Executable @Arguments
    if ($LASTEXITCODE -ne 0) {
        throw "$Executable failed with exit code $LASTEXITCODE"
    }
}

$abisToBuild = $Abis | Select-Object -Unique
$targets = @{
    'x86_64' = @{ GoArch = 'amd64'; Triple = 'x86_64-linux-android26' }
    'arm64-v8a' = @{ GoArch = 'arm64'; Triple = 'aarch64-linux-android26' }
}
$buildRoot = (New-Item -ItemType Directory -Path (Join-Path $PSScriptRoot '.build') -Force).FullName
$stage = Join-Path $buildRoot ('build-' + [Guid]::NewGuid().ToString('N'))
$savedEnv = @{}
foreach ($name in @('GOOS', 'GOARCH', 'CGO_ENABLED', 'CC', 'JAVA_HOME')) {
    $savedEnv[$name] = [Environment]::GetEnvironmentVariable($name, 'Process')
}

try {
    $assets = Join-Path $stage 'assets'
    $generated = Join-Path $stage 'generated'
    $classes = Join-Path $stage 'classes'
    $dex = Join-Path $stage 'dex'
    New-Item -ItemType Directory -Path $assets, $generated, $classes, $dex | Out-Null
    Copy-Item -LiteralPath (Join-Path $repository 'examples\hostnow-demo.zip') -Destination $assets

    $cloudArchive = Join-Path $buildRoot "cloudflared-$cloudflaredCommit.tar.gz"
    if (!(Test-Path -LiteralPath $cloudArchive -PathType Leaf)) {
        $download = Join-Path $stage 'cloudflared.tar.gz'
        Invoke-WebRequest -Uri "https://codeload.github.com/cloudflare/cloudflared/tar.gz/$cloudflaredCommit" -OutFile $download -TimeoutSec 60
        if ((Get-FileHash -LiteralPath $download -Algorithm SHA256).Hash -ne $cloudflaredSHA256) {
            throw 'The Cloudflare source archive checksum did not match'
        }
        Move-Item -LiteralPath $download -Destination $cloudArchive
    }
    if ((Get-FileHash -LiteralPath $cloudArchive -Algorithm SHA256).Hash -ne $cloudflaredSHA256) {
        throw "The cached Cloudflare source archive checksum did not match: $cloudArchive"
    }
    Invoke-Tool 'tar.exe' @('-xzf', $cloudArchive, '-C', $stage)
    $cloudSource = Join-Path $stage "cloudflared-$cloudflaredCommit"

    $env:JAVA_HOME = $JdkRoot
    $env:GOOS = 'android'
    $env:CGO_ENABLED = '1'
    $core = Join-Path $repository 'core'
    foreach ($abi in $abisToBuild) {
        Write-Host "Building HostNow core for $abi"
        $target = $targets[$abi]
        $env:GOARCH = $target.GoArch
        $env:CC = '"' + $clang.Replace('\', '/') + '" --target=' + $target.Triple
        $native = Join-Path $stage "lib\$abi"
        New-Item -ItemType Directory -Path $native | Out-Null
        Invoke-Tool 'go' @('-C', $core, 'build', '-trimpath', '-buildmode=c-shared', '-o', (Join-Path $native 'libhostnow.so'), './cmd/hostnowandroid')
        Write-Host "Building cloudflared for $abi"
        Invoke-Tool 'go' @('-C', $cloudSource, 'build', '-mod=readonly', '-trimpath', '-buildmode=pie',
            "-ldflags=-s -w -X main.Version=$cloudflaredVersion", '-o', (Join-Path $native 'libcloudflared.so'), './cmd/cloudflared')
    }

    $aapt = Join-Path $buildTools 'aapt2.exe'
    $resources = Join-Path $stage 'resources.zip'
    $unsigned = Join-Path $stage 'unsigned.apk'
    $aligned = Join-Path $stage 'aligned.apk'
    $signed = Join-Path $stage 'hostnow-android.apk'
    Invoke-Tool $aapt @('compile', '--dir', (Join-Path $PSScriptRoot 'res'), '-o', $resources)
    Invoke-Tool $aapt @('link', '-I', $androidJar, '--manifest', (Join-Path $PSScriptRoot 'AndroidManifest.xml'),
        '-A', $assets, '--java', $generated, '--min-sdk-version', '26', '--target-sdk-version', '35',
        '--version-code', "$VersionCode", '--version-name', $VersionName, '-o', $unsigned, $resources)

    $sources = @(Get-ChildItem -LiteralPath (Join-Path $PSScriptRoot 'src'), $generated -Filter '*.java' -Recurse -File)
    Invoke-Tool $javac (@('-encoding', 'UTF-8', '--release', '8', '-Xlint:-options', '-classpath', $androidJar,
        '-d', $classes) + $sources.FullName)
    $compiled = @(Get-ChildItem -LiteralPath $classes -Filter '*.class' -Recurse -File)
    Invoke-Tool (Join-Path $buildTools 'd8.bat') (@('--lib', $androidJar, '--min-api', '26', '--output', $dex) + $compiled.FullName)

    Add-Type -AssemblyName System.IO.Compression.FileSystem
    $package = [IO.Compression.ZipFile]::Open($unsigned, 'Update')
    try {
        $level = [IO.Compression.CompressionLevel]::Optimal
        [void][IO.Compression.ZipFileExtensions]::CreateEntryFromFile($package, (Join-Path $dex 'classes.dex'), 'classes.dex', $level)
        [void][IO.Compression.ZipFileExtensions]::CreateEntryFromFile($package, (Join-Path $cloudSource 'LICENSE'), 'assets/licenses/cloudflared.txt', $level)
        [void][IO.Compression.ZipFileExtensions]::CreateEntryFromFile($package, (Join-Path $repository 'licenses\gorilla-websocket.txt'), 'assets/licenses/gorilla-websocket.txt', $level)
        foreach ($abi in $abisToBuild) {
            foreach ($library in @('libhostnow.so', 'libcloudflared.so')) {
                $entry = "lib/$abi/$library"
                [void][IO.Compression.ZipFileExtensions]::CreateEntryFromFile($package, (Join-Path $stage $entry), $entry, $level)
            }
        }
    } finally {
        $package.Dispose()
    }

    Invoke-Tool (Join-Path $buildTools 'zipalign.exe') @('-f', '-P', '16', '4', $unsigned, $aligned)
    $keystore = Join-Path $buildRoot 'hostnow-pilot.keystore'
    $alias = 'hostnowandroidpilot'
    if (!(Test-Path -LiteralPath $keystore -PathType Leaf)) {
        Invoke-Tool $keytool @('-genkeypair', '-keystore', $keystore, '-storepass', 'android', '-keypass', 'android',
            '-alias', $alias, '-keyalg', 'RSA', '-keysize', '2048', '-validity', '10000', '-dname', 'CN=HostNow Android Pilot')
    }
    $signer = Join-Path $buildTools 'apksigner.bat'
    Invoke-Tool $signer @('sign', '--ks', $keystore, '--ks-key-alias', $alias, '--ks-pass', 'pass:android',
        '--key-pass', 'pass:android', '--out', $signed, $aligned)
    Invoke-Tool $signer @('verify', '--verbose', $signed)
    $output = Join-Path $repository 'bin\hostnow-android.apk'
    New-Item -ItemType Directory -Path (Split-Path -Parent $output) -Force | Out-Null
    Move-Item -LiteralPath $signed -Destination $output -Force
    Write-Host "APK: $output"
} finally {
    foreach ($name in $savedEnv.Keys) {
        [Environment]::SetEnvironmentVariable($name, $savedEnv[$name], 'Process')
    }
    if (Test-Path -LiteralPath $stage -PathType Container) {
        $resolvedStage = (Resolve-Path -LiteralPath $stage).ProviderPath
        if ([IO.Path]::GetDirectoryName($resolvedStage) -eq $buildRoot -and [IO.Path]::GetFileName($resolvedStage) -match '^build-[0-9a-f]{32}$') {
            Remove-Item -LiteralPath $resolvedStage -Recurse -Force
        }
    }
}
