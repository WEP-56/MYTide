param(
    [ValidateSet('amd64', 'arm64')]
    [string]$Architecture = 'amd64'
)

$ErrorActionPreference = 'Stop'
Push-Location (Join-Path $PSScriptRoot '..')
$previousCgo = $env:CGO_ENABLED
try {
    $env:CGO_ENABLED = '0'
    # MyGo embeds the icon, version metadata and DPI manifest in the EXE.
    # A plain go build does not generate those Windows resources.
    go tool mygo build -platform "windows/$Architecture" -skip-installer
    if ($LASTEXITCODE -ne 0) { throw 'Windows build failed' }
    $outputDirectory = Join-Path 'build' "windows-$Architecture"
    Copy-Item LICENSE,THIRD_PARTY_NOTICES.md,README.md,CHANGELOG.md $outputDirectory
    Write-Host "Built $outputDirectory/MYTide.exe"
} finally {
    $env:CGO_ENABLED = $previousCgo
    Pop-Location
}
