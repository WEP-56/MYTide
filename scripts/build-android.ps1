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
    if (!(Test-Path 'upstream/mygo/ui/mobile')) { throw 'Place the Android-capable MyGo checkout at upstream/mygo first.' }
    $env:GOFLAGS = '-modfile=' + (Join-Path $PWD 'android.mod')
    go tool mygo build -platform "android/$Architecture"
    if ($LASTEXITCODE -ne 0) { throw 'Android build failed' }
    if ($Install) {
        $apk = Get-ChildItem build -Recurse -Filter '*.apk' | Sort-Object LastWriteTime -Descending | Select-Object -First 1
        if (!$apk) { throw 'APK missing' }
        adb -s $Device install -r $apk.FullName
        if ($LASTEXITCODE -ne 0) { throw 'APK install failed' }
        adb -s $Device shell monkey -p app.mytide.music 1
    }
} finally {
    $env:GOFLAGS = $previousFlags
    Pop-Location
}
