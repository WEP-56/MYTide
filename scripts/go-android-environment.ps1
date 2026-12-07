# Build-local Go runtime overlay. Never modifies GOROOT or the helper project.
param(
    [Parameter(Mandatory=$true)][string]$GoRoot,
    [Parameter(Mandatory=$true)][string]$OutputDirectory
)
$ErrorActionPreference = 'Stop'
$version = (Get-Content -LiteralPath (Join-Path $GoRoot 'VERSION') -TotalCount 1).Trim()
if ($version -ne 'go1.27.3') { throw "Android helper environment bootstrap is validated for go1.27.3; found $version. Validate the runtime overlay before adding another toolchain." }
New-Item -ItemType Directory -Force $OutputDirectory | Out-Null
$replacements = @{}
function Add-Overlay([string]$Relative, [string]$Content) {
    $original = [IO.Path]::GetFullPath((Join-Path $GoRoot $Relative))
    $target = [IO.Path]::GetFullPath((Join-Path $OutputDirectory ([IO.Path]::GetFileName($Relative))))
    [IO.File]::WriteAllText($target, $Content, [Text.UTF8Encoding]::new($false))
    $replacements[$original] = $target
}
$source = (Get-Content -Raw -LiteralPath (Join-Path $GoRoot 'src/runtime/os_linux.go')).Replace("`r`n","`n")
$original = "func goenvs() {`n`tgoenvs_unix()`n}"
if (($source.Split($original).Count - 1) -ne 1) { throw 'Unrecognized Go runtime goenvs implementation' }
$replacement = @'
// mytideCEnviron is initialized by runtime/cgo's static linker data, before
// package init. Android's c-shared entry supplies an empty synthetic envv.
//go:linkname mytideCEnviron
var mytideCEnviron unsafe.Pointer

func goenvs() {
    if GOOS == "android" && islibrary {
        if mytideCEnviron == nil { throw("MYTide Android C environment bridge missing") }
        var cenv **byte
        asmcgocall(mytideCEnviron, unsafe.Pointer(&cenv))
        n := int32(0)
        if cenv != nil { for argv_index(cenv, n) != nil { n++ } }
        envs = make([]string, n)
        for i := int32(0); i < n; i++ { envs[i] = gostring(argv_index(cenv, i)) }
        return
    }
    goenvs_unix()
}
'@
Add-Overlay 'src/runtime/os_linux.go' ($source.Replace($original,$replacement))
$source = Get-Content -Raw -LiteralPath (Join-Path $GoRoot 'src/runtime/cgo/setenv.go')
if (!$source.Contains('var _cgo_setenv = &x_cgo_setenv')) { throw 'Unrecognized Go cgo environment declarations' }
Add-Overlay 'src/runtime/cgo/setenv.go' ($source + @'

//go:cgo_import_static x_cgo_mytide_environ
//go:linkname x_cgo_mytide_environ x_cgo_mytide_environ
//go:linkname mytideCEnviron runtime.mytideCEnviron
var x_cgo_mytide_environ byte
var mytideCEnviron = &x_cgo_mytide_environ
'@)
$source = Get-Content -Raw -LiteralPath (Join-Path $GoRoot 'src/runtime/cgo/gcc_setenv.c')
Add-Overlay 'src/runtime/cgo/gcc_setenv.c' ($source + @'

// Called during runtime bootstrap, before Go package initialization. The runner
// establishes the process environment before loading the library and leaves it
// unchanged until its entry runs. No allocation, callbacks or environment logging.
extern char **environ;
void x_cgo_mytide_environ(char ***out) { *out = environ; }
'@)
$overlay = Join-Path $OutputDirectory 'overlay.json'
[IO.File]::WriteAllText($overlay, (@{Replace=$replacements}|ConvertTo-Json -Depth 5), [Text.UTF8Encoding]::new($false))
Write-Output $overlay
