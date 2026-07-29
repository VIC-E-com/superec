[CmdletBinding()]
param([decimal]$MinimumCoverage = 100.0)

$ErrorActionPreference = 'Stop'
Set-StrictMode -Version Latest
$repositoryRoot = [IO.Path]::GetFullPath((Join-Path $PSScriptRoot '..'))
$coverageDirectory = Join-Path $repositoryRoot 'coverage'

Push-Location $repositoryRoot
try {
    & (Join-Path $PSScriptRoot 'check-version.ps1') -Version ((Get-Content VERSION -Raw).Trim())
    & (Join-Path $PSScriptRoot 'test-windows-signing.ps1')

    $unformatted = @(gofmt -l .)
    if ($LASTEXITCODE -ne 0) { throw 'gofmt inspection failed.' }
    if ($unformatted.Count -gt 0) {
        throw "Go files require gofmt: $($unformatted -join ', ')"
    }

    go vet ./...
    if ($LASTEXITCODE -ne 0) { throw 'go vet failed.' }

    if (Test-Path -LiteralPath $coverageDirectory) {
        Remove-Item -LiteralPath $coverageDirectory -Recurse -Force
    }
    New-Item -ItemType Directory -Path $coverageDirectory -Force | Out-Null
    $profile = Join-Path $coverageDirectory 'sdk.coverprofile'
    go test -count=1 -covermode=atomic "-coverprofile=$profile" .
    if ($LASTEXITCODE -ne 0) { throw 'SDK tests failed.' }
    go test -count=1 ./cmd/superec ./conformance
    if ($LASTEXITCODE -ne 0) { throw 'CLI or conformance tests failed.' }

    $coverageLine = go tool cover "-func=$profile" | Select-Object -Last 1
    if ($coverageLine -notmatch 'total:\s+\(statements\)\s+([0-9.]+)%') {
        throw "Could not parse coverage result: $coverageLine"
    }
    $coverage = [decimal]$Matches[1]
    if ($coverage -lt $MinimumCoverage) {
        throw "SDK coverage $coverage% is below required $MinimumCoverage%."
    }
    Write-Host "SUPEREC verification passed. SDK coverage: $coverage%"
}
finally {
    Pop-Location
}
