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
$schema = Join-Path $repositoryRoot "schemas\$Version\super.schema.json"
if (-not (Test-Path -LiteralPath $schema -PathType Leaf)) {
    throw "Versioned schema is missing: $schema"
}
Write-Host "Version surfaces agree: $Version"

