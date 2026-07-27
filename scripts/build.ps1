[CmdletBinding()]
param(
    [string]$Version,
    [string]$OutputDirectory,
    [string]$BuildMetadata,
    [switch]$SkipVerify
)

$ErrorActionPreference = 'Stop'
Set-StrictMode -Version Latest

$repositoryRoot = [IO.Path]::GetFullPath((Join-Path $PSScriptRoot '..'))
if ([string]::IsNullOrWhiteSpace($Version)) {
    $Version = (Get-Content -LiteralPath (Join-Path $repositoryRoot 'VERSION') -Raw).Trim()
}
if ($Version -notmatch '^[0-9]+\.[0-9]+\.[0-9]+(?:-[0-9A-Za-z.-]+)?$') {
    throw "Version '$Version' is not valid Semantic Versioning."
}
# Build metadata (SemVer §10) makes every build unique without touching the
# release version: 0.1.0+ci.42 is still precedence-equal to 0.1.0.
$BuildVersion = $Version
if (-not [string]::IsNullOrWhiteSpace($BuildMetadata)) {
    if ($BuildMetadata -notmatch '^[0-9A-Za-z-]+(\.[0-9A-Za-z-]+)*$') {
        throw "Build metadata '$BuildMetadata' is not valid SemVer build metadata."
    }
    $BuildVersion = "$Version+$BuildMetadata"
}
if ([string]::IsNullOrWhiteSpace($OutputDirectory)) {
    $OutputDirectory = Join-Path $repositoryRoot "dist\$Version"
}
$resolvedOutput = [IO.Path]::GetFullPath($OutputDirectory)
$resolvedRepository = [IO.Path]::GetFullPath($repositoryRoot)
if (-not $resolvedOutput.StartsWith($resolvedRepository + [IO.Path]::DirectorySeparatorChar, [StringComparison]::OrdinalIgnoreCase)) {
    throw "Output directory must remain inside the repository: $resolvedOutput"
}

Push-Location $repositoryRoot
try {
    & (Join-Path $PSScriptRoot 'check-version.ps1') -Version $Version
    if (-not $SkipVerify) {
        & (Join-Path $PSScriptRoot 'verify.ps1')
    }

    if (Test-Path -LiteralPath $resolvedOutput) {
        Remove-Item -LiteralPath $resolvedOutput -Recurse -Force
    }
    New-Item -ItemType Directory -Path $resolvedOutput -Force | Out-Null

    $targets = @(
        @{ OS = 'windows'; Arch = 'amd64'; Suffix = '.exe' },
        @{ OS = 'windows'; Arch = 'arm64'; Suffix = '.exe' },
        @{ OS = 'linux'; Arch = 'amd64'; Suffix = '' },
        @{ OS = 'linux'; Arch = 'arm64'; Suffix = '' },
        @{ OS = 'darwin'; Arch = 'amd64'; Suffix = '' },
        @{ OS = 'darwin'; Arch = 'arm64'; Suffix = '' }
    )
    $originalGOOS = $env:GOOS
    $originalGOARCH = $env:GOARCH
    $originalCGO = $env:CGO_ENABLED
    try {
        $env:CGO_ENABLED = '0'
        foreach ($target in $targets) {
            $env:GOOS = $target.OS
            $env:GOARCH = $target.Arch
            $filename = "superec-$BuildVersion-$($target.OS)-$($target.Arch)$($target.Suffix)"
            $destination = Join-Path $resolvedOutput $filename
            Write-Host "Building $filename"
            go build -trimpath -buildvcs=false `
                -ldflags "-s -w -X main.version=$BuildVersion" `
                -o $destination ./cmd/superec
            if ($LASTEXITCODE -ne 0) {
                throw "Go build failed for $($target.OS)/$($target.Arch)."
            }
        }
    }
    finally {
        $env:GOOS = $originalGOOS
        $env:GOARCH = $originalGOARCH
        $env:CGO_ENABLED = $originalCGO
    }

    $checksums = Get-ChildItem -LiteralPath $resolvedOutput -File |
        Sort-Object Name |
        ForEach-Object {
            $hash = (Get-FileHash -LiteralPath $_.FullName -Algorithm SHA256).Hash.ToLowerInvariant()
            "$hash  $($_.Name)"
        }
    $checksumPath = Join-Path $resolvedOutput 'SHA256SUMS'
    [IO.File]::WriteAllLines($checksumPath, $checksums, [Text.UTF8Encoding]::new($false))
    Write-Host "SUPEREC $BuildVersion artifacts: $resolvedOutput"
}
finally {
    Pop-Location
}

