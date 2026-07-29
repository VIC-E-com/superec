[CmdletBinding()]
param(
    [Parameter(Mandatory)][string]$Version,
    [Parameter(Mandatory)][string]$BinaryDirectory,
    [Parameter(DontShow)][scriptblock]$SignatureProvider,
    [switch]$PassThru
)

$ErrorActionPreference = 'Stop'
Set-StrictMode -Version Latest

if ($Version -notmatch '^[0-9]+\.[0-9]+\.[0-9]+(?:-[0-9A-Za-z.-]+)?$') {
    throw "Version '$Version' is not valid release SemVer."
}

$repositoryRoot = [IO.Path]::GetFullPath((Join-Path $PSScriptRoot '..'))
$resolvedDirectory = [IO.Path]::GetFullPath($BinaryDirectory)
$repositoryPrefix = $repositoryRoot + [IO.Path]::DirectorySeparatorChar
if (-not $resolvedDirectory.StartsWith($repositoryPrefix, [StringComparison]::OrdinalIgnoreCase)) {
    throw "Windows signature directory must remain inside the repository: $resolvedDirectory"
}
if (-not (Test-Path -LiteralPath $resolvedDirectory -PathType Container)) {
    throw "Windows signature directory does not exist: $resolvedDirectory"
}

$expectedNames = @(
    "superec-$Version-windows-amd64.exe",
    "superec-$Version-windows-arm64.exe"
)
$actualNames = @(
    Get-ChildItem -LiteralPath $resolvedDirectory -Force |
        Where-Object { $_.Name -like 'superec-*-windows-*.exe' } |
        Sort-Object Name |
        Select-Object -ExpandProperty Name
)
if (($actualNames -join "`n") -cne (($expectedNames | Sort-Object) -join "`n")) {
    throw "Windows signature directory must contain exactly $($expectedNames -join ', '); found $($actualNames -join ', ')."
}

if ($null -eq $SignatureProvider) {
    $SignatureProvider = {
        param([string]$Path)
        Get-AuthenticodeSignature -LiteralPath $Path
    }
}

$codeSigningOID = '1.3.6.1.5.5.7.3.3'
$results = foreach ($name in $expectedNames) {
    $path = Join-Path $resolvedDirectory $name
    $item = Get-Item -LiteralPath $path -Force
    if (($item.Attributes -band [IO.FileAttributes]::ReparsePoint) -ne 0) {
        throw "Refusing to verify a reparse-point Windows binary: $path"
    }
    if ($item.PSIsContainer) {
        throw "Windows binary path is not a regular file: $path"
    }
    if ($item.Length -le 0) {
        throw "Windows binary is empty: $path"
    }

    $signature = & $SignatureProvider $path
    if ($null -eq $signature) {
        throw "No Authenticode result was returned for $name."
    }
    if ([string]$signature.Status -cne 'Valid') {
        throw "Authenticode signature for $name is not valid: $($signature.Status) $($signature.StatusMessage)"
    }
    if ($null -eq $signature.SignerCertificate) {
        throw "Authenticode signature for $name has no signer certificate."
    }
    if ($null -eq $signature.TimeStamperCertificate) {
        throw "Authenticode signature for $name has no RFC 3161 timestamp certificate."
    }

    $enhancedKeyUsages = @(
        $signature.SignerCertificate.EnhancedKeyUsageList |
            ForEach-Object { $_.ObjectId.Value }
    )
    if ($enhancedKeyUsages -cnotcontains $codeSigningOID) {
        throw "Authenticode signer for $name does not permit code signing ($codeSigningOID)."
    }

    $hash = (Get-FileHash -LiteralPath $path -Algorithm SHA256).Hash.ToLowerInvariant()
    Write-Host "Verified Authenticode: $name"
    Write-Host "  SHA-256: $hash"
    Write-Host "  Signer: $($signature.SignerCertificate.Subject)"
    Write-Host "  Timestamp signer: $($signature.TimeStamperCertificate.Subject)"

    [pscustomobject]@{
        Name                 = $name
        Bytes                = $item.Length
        SHA256               = $hash
        SignerSubject        = $signature.SignerCertificate.Subject
        SignerIssuer         = $signature.SignerCertificate.Issuer
        SignerThumbprint     = $signature.SignerCertificate.Thumbprint
        TimestampSubject     = $signature.TimeStamperCertificate.Subject
        TimestampThumbprint  = $signature.TimeStamperCertificate.Thumbprint
    }
}

if ($PassThru) {
    $results
}
