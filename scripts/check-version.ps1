[CmdletBinding()]
param([Parameter(Mandatory)][string]$Version)

$ErrorActionPreference = 'Stop'
Set-StrictMode -Version Latest
$repositoryRoot = [IO.Path]::GetFullPath((Join-Path $PSScriptRoot '..'))
$versionFile = (Get-Content -LiteralPath (Join-Path $repositoryRoot 'VERSION') -Raw).Trim()
if ($versionFile -cne $Version) {
    throw "VERSION contains '$versionFile', expected '$Version'."
}
$versionSource = Get-Content -LiteralPath (Join-Path $repositoryRoot 'version.go') -Raw
if ($versionSource -notmatch ('SpecVersion\s*=\s*"' + [Regex]::Escape($Version) + '"')) {
    throw "version.go does not declare SpecVersion $Version."
}
$schema = Join-Path $repositoryRoot "schemas\$Version\superec.schema.json"
if (-not (Test-Path -LiteralPath $schema -PathType Leaf)) {
    throw "Versioned schema is missing: $schema"
}
$specification = Join-Path $repositoryRoot "docs\specification\$Version.md"
if (-not (Test-Path -LiteralPath $specification -PathType Leaf)) {
    throw "Versioned specification is missing: $specification"
}
$specificationHead = Get-Content -LiteralPath $specification -TotalCount 1
if ($specificationHead -cne "# SUPEREC Specification $Version") {
    throw "Specification title '$specificationHead' does not declare SUPEREC Specification $Version."
}
$changelog = Get-Content -LiteralPath (Join-Path $repositoryRoot 'CHANGELOG.md') -Raw
if ($changelog -notmatch [Regex]::Escape($Version)) {
    throw "CHANGELOG.md does not mention $Version."
}
$packageJsonPath = Join-Path $repositoryRoot 'typescript\package.json'
if (Test-Path -LiteralPath $packageJsonPath -PathType Leaf) {
    $package = Get-Content -LiteralPath $packageJsonPath -Raw | ConvertFrom-Json
    if ($package.version -cne $Version) {
        throw "typescript/package.json version '$($package.version)' does not match $Version."
    }
}
Write-Host "Version surfaces agree: $Version"
