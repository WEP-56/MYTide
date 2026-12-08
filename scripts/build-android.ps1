param(
    [ValidateSet('amd64', 'arm64', 'arm')]
    [string]$Architecture = 'amd64',
    [switch]$Install,
    [string]$Device = '127.0.0.1:5555'
)
$ErrorActionPreference = 'Stop'
Push-Location (Join-Path $PSScriptRoot '..')
$previousFlags = $env:GOFLAGS
try {
    # Android and desktop use the same pinned MyGo 1.0 prerelease commit.
    # android.mod additionally enables the local Android native helper module.
    $env:GOFLAGS = '-modfile=' + (Join-Path $PWD 'android.mod')
    $config = Get-Content -Raw -LiteralPath 'mygo.json' | ConvertFrom-Json
    $out = Join-Path $PWD "build/android-$Architecture"
    go tool mygo build -platform "android/$Architecture" -o $out
    if ($LASTEXITCODE -ne 0) { throw 'Android build failed' }
    $generated = Join-Path $out "android/$($config.slug)-$($config.version).apk"
    $apk = Join-Path $out "$($config.name)-$($config.version)-android-$Architecture.apk"
    Copy-Item -LiteralPath $generated -Destination $apk -Force
    Write-Host "Built $apk"
    if ($Install) {
        adb -s $Device install -r $apk
        if ($LASTEXITCODE -ne 0) { throw 'APK install failed' }
        adb -s $Device shell monkey -p app.mytide.music 1
    }
} finally {
    $env:GOFLAGS = $previousFlags
    Pop-Location
}
