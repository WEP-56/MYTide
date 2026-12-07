param(
    [ValidateSet('amd64','arm64','arm')][string]$Architecture = 'arm64',
    [ValidateSet('C','C++','Go')][string]$Language = 'C',
    [string[]]$Source,
    [string]$ProjectPath,
    [Parameter(Mandatory=$true)][string]$Output,
    [string]$NDK = $env:ANDROID_NDK_HOME,
    [string[]]$CompilerArguments = @()
)
$ErrorActionPreference = 'Stop'
if (!$NDK) { $NDK = Join-Path $env:LOCALAPPDATA 'Android/Sdk/ndk/28.2.13676358' }
$triple = @{arm64='aarch64-linux-android28';amd64='x86_64-linux-android28';arm='armv7a-linux-androideabi28'}[$Architecture]
$bin = Join-Path $NDK 'toolchains/llvm/prebuilt/windows-x86_64/bin'
$outputPath = [IO.Path]::GetFullPath($Output)
New-Item -ItemType Directory -Force (Split-Path $outputPath -Parent) | Out-Null
if ($Language -ne 'Go') {
    if (!$Source) { throw '-Source is required for C/C++' }
    $compiler = Join-Path $bin $(if ($Language -eq 'C++') { 'clang++.exe' } else { 'clang.exe' })
    # SDKs loaded later can resolve the helper's public callback symbols on
    # Android's linker (DF_1_GLOBAL). Scope is one disposable runner process.
    $argsList = @("--target=$triple",'-shared','-fPIC','-Wl,-z,global','-Wl,-z,max-page-size=16384','-Wl,-rpath,$ORIGIN')
    if ($Language -eq 'C') {
        # Preserve a conventional int main(int argc, char **argv) in the source.
        $argsList += '-Dmain=mytide_helper_main_v1'
        & $compiler @argsList @CompilerArguments @Source -o $outputPath
    } else {
        $argsList += '-static-libstdc++'
        # C++ main retains C++ linkage when renamed; a small C ABI wrapper exports it.
        $shim = Join-Path ([IO.Path]::GetTempPath()) ('mytide-helper-' + [Guid]::NewGuid().ToString('N') + '.cpp')
        try {
            @'
#undef main
extern int mytide_cpp_main(int, char **);
extern "C" __attribute__((visibility("default"))) int mytide_helper_main_v1(int argc, char **argv) { return mytide_cpp_main(argc, argv); }
'@ | Set-Content $shim -Encoding utf8
            & $compiler @argsList '-Dmain=mytide_cpp_main' @CompilerArguments @Source $shim -o $outputPath
        } finally { Remove-Item -LiteralPath $shim -ErrorAction SilentlyContinue }
    }
    if ($LASTEXITCODE -ne 0) { throw 'Android helper compilation failed' }
} else {
    if (!$ProjectPath) { throw '-ProjectPath must name a Go package main directory' }
    $project = (Resolve-Path -LiteralPath $ProjectPath).Path
    $shim = Join-Path $project ('zz_mytide_helper_' + [Guid]::NewGuid().ToString('N') + '_android.go')
    $bootstrap = Join-Path ([IO.Path]::GetTempPath()) ('mytide-go-bootstrap-' + [Guid]::NewGuid().ToString('N'))
    $saved = @{}
    foreach ($name in @('GOOS','GOARCH','CGO_ENABLED','CC','CXX','CGO_LDFLAGS','GOFLAGS')) { $saved[$name] = [Environment]::GetEnvironmentVariable($name,'Process') }
    try {
        @'
package main
/* #include <stdlib.h> */
import "C"
import (
    "os"
    "unsafe"
)
//export mytide_helper_main_v1
func mytide_helper_main_v1(argc C.int, argv **C.char) C.int {
    values := unsafe.Slice(argv, int(argc))
    os.Args = make([]string, len(values))
    for i, value := range values { os.Args[i] = C.GoString(value) }
    main()
    return 0
}
'@ | Set-Content -LiteralPath $shim -Encoding utf8
        $env:GOOS='android'; $env:GOARCH=$Architecture; $env:CGO_ENABLED='1'
        $env:CC=Join-Path $bin "$triple-clang.cmd"
        $env:CXX=Join-Path $bin "$triple-clang++.cmd"
        $env:CGO_LDFLAGS='-Wl,-z,global -Wl,-z,max-page-size=16384 -Wl,-rpath,$ORIGIN'
        $env:GOFLAGS=''
        Push-Location $project
        try {
            $goRoot = (& go env GOROOT).Trim()
            if ($LASTEXITCODE -ne 0) { throw 'Cannot resolve helper Go toolchain' }
            $overlay = & (Join-Path $PSScriptRoot 'go-android-environment.ps1') -GoRoot $goRoot -OutputDirectory $bootstrap
            & go build "-overlay=$overlay" -buildmode=c-shared -trimpath -o $outputPath .
            if ($LASTEXITCODE -ne 0) { throw 'Go Android helper build failed' }
        }
        finally { Pop-Location }
    } finally {
        Remove-Item -LiteralPath $shim -ErrorAction SilentlyContinue
        # Only remove the uniquely named temporary directory created above.
        $tempRoot = [IO.Path]::GetFullPath([IO.Path]::GetTempPath())
        $resolvedBootstrap = [IO.Path]::GetFullPath($bootstrap)
        if (!$resolvedBootstrap.StartsWith($tempRoot, [StringComparison]::OrdinalIgnoreCase) -or [IO.Path]::GetFileName($resolvedBootstrap) -notlike 'mytide-go-bootstrap-*') { throw 'Invalid bootstrap cleanup path' }
        if (Test-Path -LiteralPath $resolvedBootstrap) { Remove-Item -LiteralPath $resolvedBootstrap -Recurse -Force }
        foreach ($name in $saved.Keys) { [Environment]::SetEnvironmentVariable($name,$saved[$name],'Process') }
    }
}
Write-Host "Built plugin library $outputPath"
