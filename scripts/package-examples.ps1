# Rebuild a starter from its sources, using stable entry order and timestamps.
param(
    [ValidateSet('hello-site', 'event-survey', 'live-presence', 'party-quiz', 'survey-studio', 'moon-village')]
    [string[]] $Example = @('hello-site', 'live-presence', 'survey-studio', 'moon-village')
)
$ErrorActionPreference = 'Stop'
Add-Type -AssemblyName System.IO.Compression
Add-Type -AssemblyName System.IO.Compression.FileSystem
$root = Split-Path -Parent $PSScriptRoot
foreach ($name in $Example) {
    $dir = (Resolve-Path -LiteralPath (Join-Path $root "examples\$name")).ProviderPath
    if ($name -eq 'moon-village') {
        foreach ($asset in @('moon.css','art.js','roles.js','moon.js')) {
            Copy-Item -LiteralPath (Join-Path $dir "public\$asset") -Destination (Join-Path $dir "admin\$asset") -Force
        }
    }
    if ($name -eq 'survey-studio') {
        foreach ($asset in @('common.css','shared.js')) {
            Copy-Item -LiteralPath (Join-Path $dir "public\$asset") -Destination (Join-Path $dir "admin\$asset") -Force
        }
    }
    if ($name -eq 'live-presence') {
        # App Admin has a separate origin. Edit the shared assets in public/.
        foreach ($asset in @('style.css','faces.js','game.js','app.js')) {
            Copy-Item -LiteralPath (Join-Path $dir "public\$asset") -Destination (Join-Path $dir "admin\$asset") -Force
        }
    }
    if ($name -eq 'hello-site') {
        # Customer and kitchen are separate origins. Ship the shared UI in each.
        foreach ($asset in @('base.css','cafe.js','menu.jpg')) {
            Copy-Item -LiteralPath (Join-Path $dir "public\$asset") -Destination (Join-Path $dir "admin\$asset") -Force
        }
    }
    $archive = if ($name -eq 'hello-site') { 'hostnow-demo.zip' } else { "$name.zip" }
    $buffer = [IO.MemoryStream]::new()
    try {
        $zip = [IO.Compression.ZipArchive]::new($buffer, [IO.Compression.ZipArchiveMode]::Create, $true)
        try {
            $files = Get-ChildItem -LiteralPath $dir -Recurse -File | Sort-Object FullName
            foreach ($file in $files) {
                $entryName = $file.FullName.Substring($dir.Length + 1).Replace('\', '/')
                if ($entryName -notmatch '^(manifest\.json|public/.*|admin/.*)$') { throw "Unexpected starter file $entryName" }
                $entry = $zip.CreateEntry($entryName)
                $entry.LastWriteTime = [DateTimeOffset]::new(2026, 1, 1, 0, 0, 0, [TimeSpan]::Zero)
                $stream = $entry.Open()
                try {
                    $inputStream = $file.OpenRead()
                    try { $inputStream.CopyTo($stream) } finally { $inputStream.Dispose() }
                } finally { $stream.Dispose() }
            }
        } finally { $zip.Dispose() }
        $bytes = $buffer.ToArray()
        # Optional test examples are never distributed inside the host.
        $folders = @('examples')
        if ($name -in @('hello-site', 'live-presence', 'survey-studio', 'moon-village')) {
            $folders += 'core\internal\starter\assets'
        }
        foreach ($folder in $folders) {
            [IO.File]::WriteAllBytes((Join-Path $root "$folder\$archive"), $bytes)
        }
    } finally { $buffer.Dispose() }
}
