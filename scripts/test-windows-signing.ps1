[CmdletBinding()]
param()

$ErrorActionPreference = 'Stop'
Set-StrictMode -Version Latest

$repositoryRoot = [IO.Path]::GetFullPath((Join-Path $PSScriptRoot '..'))
$version = (Get-Content -LiteralPath (Join-Path $repositoryRoot 'VERSION') -Raw).Trim()
$testRoot = Join-Path $repositoryRoot ("coverage\windows-signing-contract-" + [Guid]::NewGuid().ToString('N'))
$resolvedCoverage = [IO.Path]::GetFullPath((Join-Path $repositoryRoot 'coverage'))
$resolvedTestRoot = [IO.Path]::GetFullPath($testRoot)
if (-not $resolvedTestRoot.StartsWith($resolvedCoverage + [IO.Path]::DirectorySeparatorChar, [StringComparison]::OrdinalIgnoreCase)) {
    throw "Refusing unsafe signing-test directory: $resolvedTestRoot"
}

function New-FakeCertificate {
    param([string]$Subject)
    [pscustomobject]@{
        Subject = $Subject
        Issuer = 'CN=Test Issuer'
        Thumbprint = ('A' * 40)
        EnhancedKeyUsageList = @(
            [pscustomobject]@{ ObjectId = [pscustomobject]@{ Value = '1.3.6.1.5.5.7.3.3' } }
        )
    }
}

function Assert-Fails {
    param(
        [Parameter(Mandatory)][scriptblock]$Action,
        [Parameter(Mandatory)][string]$MessagePattern
    )
    try {
        & $Action
        throw "Expected failure matching '$MessagePattern', but the operation succeeded."
    }
    catch {
        if ($_.Exception.Message -notmatch $MessagePattern) {
            throw "Failure '$($_.Exception.Message)' did not match '$MessagePattern'."
        }
    }
}

New-Item -ItemType Directory -Path $resolvedTestRoot -Force | Out-Null
try {
    $amd64 = Join-Path $resolvedTestRoot "superec-$version-windows-amd64.exe"
    $arm64 = Join-Path $resolvedTestRoot "superec-$version-windows-arm64.exe"
    [IO.File]::WriteAllBytes($amd64, [byte[]](0x4d, 0x5a, 0x01))
    [IO.File]::WriteAllBytes($arm64, [byte[]](0x4d, 0x5a, 0x02))

    $signer = New-FakeCertificate -Subject 'CN=VIC-E.com Test Signer'
    $timestamp = New-FakeCertificate -Subject 'CN=Test RFC3161 Timestamp'
    $validProvider = {
        param([string]$Path)
        [pscustomobject]@{
            Status = 'Valid'
            StatusMessage = 'Signature verified for test contract.'
            SignerCertificate = $signer
            TimeStamperCertificate = $timestamp
        }
    }.GetNewClosure()

    $verified = @(
        & (Join-Path $PSScriptRoot 'verify-windows-signatures.ps1') `
            -Version $version `
            -BinaryDirectory $resolvedTestRoot `
            -SignatureProvider $validProvider `
            -PassThru
    )
    if ($verified.Count -ne 2) {
        throw "Expected two verified Windows binaries, got $($verified.Count)."
    }
    if (@($verified | Where-Object { $_.SHA256 -notmatch '^[0-9a-f]{64}$' }).Count -ne 0) {
        throw 'Verifier did not return normalized SHA-256 evidence.'
    }

    $notSignedProvider = {
        param([string]$Path)
        [pscustomobject]@{
            Status = 'NotSigned'
            StatusMessage = 'No signature.'
            SignerCertificate = $null
            TimeStamperCertificate = $null
        }
    }
    Assert-Fails -MessagePattern 'is not valid' -Action {
        & (Join-Path $PSScriptRoot 'verify-windows-signatures.ps1') -Version $version -BinaryDirectory $resolvedTestRoot -SignatureProvider $notSignedProvider
    }

    $untimestampedProvider = {
        param([string]$Path)
        [pscustomobject]@{
            Status = 'Valid'
            StatusMessage = 'Signature verified.'
            SignerCertificate = $signer
            TimeStamperCertificate = $null
        }
    }.GetNewClosure()
    Assert-Fails -MessagePattern 'no RFC 3161 timestamp certificate' -Action {
        & (Join-Path $PSScriptRoot 'verify-windows-signatures.ps1') -Version $version -BinaryDirectory $resolvedTestRoot -SignatureProvider $untimestampedProvider
    }

    $unexpected = Join-Path $resolvedTestRoot "superec-$version-windows-386.exe"
    [IO.File]::WriteAllBytes($unexpected, [byte[]](0x4d, 0x5a, 0x03))
    Assert-Fails -MessagePattern 'must contain exactly' -Action {
        & (Join-Path $PSScriptRoot 'verify-windows-signatures.ps1') -Version $version -BinaryDirectory $resolvedTestRoot -SignatureProvider $validProvider
    }
}
finally {
    if (Test-Path -LiteralPath $resolvedTestRoot) {
        Remove-Item -LiteralPath $resolvedTestRoot -Recurse -Force
    }
}

Write-Host 'Windows signing contract tests passed.'
