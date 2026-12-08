param(
    [ValidateSet('amd64', 'arm64')][string]$Architecture = 'amd64',
    [string]$Device = '127.0.0.1:5555'
)
$ErrorActionPreference = 'Stop'
$repo = Split-Path -Parent $PSScriptRoot
$probe = Join-Path $repo 'artifacts/android-protocol-app'
$output = Join-Path $repo 'artifacts/android-protocol-build'
$priorFlags = $env:GOFLAGS
function Invoke-Checked([string]$Executable, [string[]]$Arguments) {
    & $Executable @Arguments
    if ($LASTEXITCODE -ne 0) { throw "$Executable failed ($LASTEXITCODE)" }
}
Push-Location $repo
try {
    $abi = if ($Architecture -eq 'arm64') { 'arm64-v8a' } else { 'x86_64' }
    $deviceABI = (& adb -s $Device shell getprop ro.product.cpu.abi).Trim()
    if ($LASTEXITCODE -ne 0 -or $deviceABI -ne $abi) { throw "Device ABI $deviceABI does not match $abi" }
    New-Item -ItemType Directory -Force $probe | Out-Null
    # Only repository files, including current uncommitted work; no credentials or user data.
    $files = & git -c core.quotepath=false ls-files --cached --others --exclude-standard
    if ($LASTEXITCODE -ne 0) { throw 'Cannot enumerate repository files' }
    foreach ($file in $files) {
        $from = Join-Path $repo $file
        if (!(Test-Path -LiteralPath $from -PathType Leaf)) { continue }
        $to = Join-Path $probe $file
        New-Item -ItemType Directory -Force (Split-Path -Parent $to) | Out-Null
        Copy-Item -LiteralPath $from -Destination $to -Force
    }
    $mod = Join-Path $probe 'android.mod'
    $configPath = Join-Path $probe 'mygo.json'
    $config = Get-Content -Raw $configPath | ConvertFrom-Json
    $config.identifier = 'app.mytide.protocolprobe'
    $config.name = 'MYTide Protocol Probe'
    $config.slug = 'mytide-protocol-probe'
    $config.urlSchemes = @('mytide-probe')
    $config.android.PSObject.Properties.Remove('keystore')
    $config.android.PSObject.Properties.Remove('keyAlias')
    $config | ConvertTo-Json -Depth 20 | Set-Content $configPath -Encoding utf8
    $source = Get-Content -Raw (Join-Path $repo 'scripts/android-protocol-probe/probe.go')
    $source.Replace('//go:build ignore', '//go:build android') | Set-Content (Join-Path $probe 'internal/plugin/probe_android.go') -Encoding utf8
    $ndk = $env:ANDROID_NDK_HOME
    if (!$ndk) { $ndk = Join-Path $env:LOCALAPPDATA 'Android/Sdk/ndk/28.2.13676358' }
    $triple = if ($Architecture -eq 'arm64') { 'aarch64-linux-android' } else { 'x86_64-linux-android' }
    $compiler = Join-Path $ndk "toolchains/llvm/prebuilt/windows-x86_64/bin/${triple}28-clang.cmd"
    $helper = Join-Path $probe 'echo.so'
    & (Join-Path $repo 'scripts/build-android-helper.ps1') -Architecture $Architecture -Source (Join-Path $repo 'examples/android-process-probe/echo.c') -Output $helper -NDK $ndk
    & (Join-Path $repo 'scripts/build-android-helper.ps1') -Architecture $Architecture -Language Go -ProjectPath (Join-Path $repo 'examples/android-process-probe/go') -Output (Join-Path $probe 'goecho.so') -NDK $ndk
    & (Join-Path $repo 'scripts/build-android-helper.ps1') -Architecture $Architecture -Language 'C++' -Source (Join-Path $repo 'examples/android-process-probe/echo.cpp') -Output (Join-Path $probe 'cppecho.so') -NDK $ndk
    Invoke-Checked $compiler @('-shared','-fPIC','-Wl,-z,max-page-size=16384','-Wl,-soname,libprobe_math.so',(Join-Path $repo 'examples/android-process-probe/native-sdk/math.c'),'-o',(Join-Path $probe 'libprobe_math.so'))
    Invoke-Checked $compiler @('-shared','-fPIC','-Wl,-z,max-page-size=16384','-Wl,-rpath,$ORIGIN',('-L'+$probe),(Join-Path $repo 'examples/android-process-probe/native-sdk/backend.c'),'-lprobe_math','-o',(Join-Path $probe 'libprobe_sdk.so'))
    & (Join-Path $repo 'scripts/build-android-helper.ps1') -Architecture $Architecture -Source (Join-Path $repo 'examples/android-process-probe/native-sdk/adapter.c') -Output (Join-Path $probe 'sdk.so') -NDK $ndk
    @{version=1;helpers=@();libraries=@()} | ConvertTo-Json -Depth 10 | Set-Content (Join-Path $probe 'android-helpers.json') -Encoding utf8
    $env:GOFLAGS = '-modfile=' + $mod
    Invoke-Checked 'go' @('tool','mygo','build','-debug','-platform',"android/$Architecture",'-o',$output,$probe)
    $apk = Join-Path $output "android/mytide-protocol-probe-$($config.version).apk"
    Invoke-Checked 'adb' @('-s',$Device,'install','--no-incremental','-r',$apk)
    Invoke-Checked 'adb' @('-s',$Device,'shell','am','force-stop','app.mytide.protocolprobe')
	# A fresh installation has not started its Activity or created files/ yet.
	Invoke-Checked 'adb' @('-s',$Device,'shell','run-as','app.mytide.protocolprobe','mkdir','-p','files')
    Invoke-Checked 'adb' @('-s',$Device,'shell','run-as','app.mytide.protocolprobe','rm','-f','files/protocol-probe.json')
    # Install plugin payloads after the APK, proving they are not host-bundled.
    foreach ($name in @('echo','goecho','cppecho','sdk','libprobe_sdk','libprobe_math')) {
        Invoke-Checked 'adb' @('-s',$Device,'push',(Join-Path $probe "$name.so"),"/data/local/tmp/mytide-$name.so")
        Invoke-Checked 'adb' @('-s',$Device,'shell','run-as','app.mytide.protocolprobe','rm','-f',"files/$name.so")
        Invoke-Checked 'adb' @('-s',$Device,'shell','run-as','app.mytide.protocolprobe','cp',"/data/local/tmp/mytide-$name.so","files/$name.so")
        Invoke-Checked 'adb' @('-s',$Device,'shell','run-as','app.mytide.protocolprobe','chmod','400',"files/$name.so")
    }
    Invoke-Checked 'adb' @('-s',$Device,'shell','monkey','-p','app.mytide.protocolprobe','1')
    $result = $null
    for ($attempt=0; $attempt -lt 45; $attempt++) {
        $raw = & adb -s $Device shell run-as app.mytide.protocolprobe cat files/protocol-probe.json 2>$null
        if ($LASTEXITCODE -eq 0) { $result = ($raw -join "`n") | ConvertFrom-Json; break }
        Start-Sleep -Seconds 1
    }
    Invoke-Checked 'adb' @('-s',$Device,'shell','am','force-stop','app.mytide.protocolprobe')
    if (!$result) { throw 'Probe did not produce a report' }
    $result | ConvertTo-Json -Depth 10 | Set-Content (Join-Path $repo 'artifacts/android-process-result.json') -Encoding utf8
    if ($result.error -or ($result.sdk -join '|') -ne 'sdk-result:41|null|0|0|' -or ($result.sdkChild -join '|') -ne 'sdk-child-ok|null|0|0|' -or
        $result.sdkMissing[2] -ne '71' -or $result.sdkMissing[3] -ne '71' -or !$result.sdkMissing[4].Contains('libprobe_missing.so') -or
        ($result.environment -join '|') -ne 'environment-ok|null|0|0|' -or !$result.ungrantedDenied -or !$result.revokedDenied -or !$result.closeKilledProcess -or
        ($result.go -join '|') -ne 'go:hello|null|0|0|' -or ($result.cpp -join '|') -ne 'cpp:hello|null|0|0|' -or ($result.echo -join '|') -ne 'echo:hello|null|0|0|' -or ($result.fail -join '|') -ne 'null|null|7|7|probe failure') {
        throw 'Android process probe failed; see artifacts/android-process-result.json'
    }
    Write-Host 'Android process protocol passed using the normal signed APK build.'
} finally { $env:GOFLAGS = $priorFlags; Pop-Location }
