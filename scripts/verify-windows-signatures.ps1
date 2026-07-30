[CmdletBinding()]
param(
    [Parameter(Mandatory)][string]$Version,
    [Parameter(Mandatory)][string]$BinaryDirectory,
    [Parameter(DontShow)][scriptblock]$SignatureProvider,
    [switch]$PassThru
)

$ErrorActionPreference = 'Stop'
Set-StrictMode -Version Latest

function Get-CertificateEnhancedKeyUsageOids {
    [CmdletBinding()]
    param([Parameter(Mandatory)][object]$Certificate)

    $oids = [Collections.Generic.HashSet[string]]::new(
        [StringComparer]::Ordinal
    )
    $usageListProperty = $Certificate.PSObject.Properties[
        'EnhancedKeyUsageList'
    ]
    if ($null -ne $usageListProperty) {
        foreach ($usage in @($usageListProperty.Value)) {
            if ($null -eq $usage) { continue }

            $candidates = [Collections.Generic.List[object]]::new()
            $candidates.Add($usage)
            $objectIdProperty = $usage.PSObject.Properties['ObjectId']
            if ($null -ne $objectIdProperty -and
                $null -ne $objectIdProperty.Value) {
                $candidates.Add($objectIdProperty.Value)
            }

            foreach ($candidate in $candidates) {
                if ($null -eq $candidate) { continue }
                $value = if ($candidate -is [string]) {
                    [string]$candidate
                } else {
                    $valueProperty = $candidate.PSObject.Properties['Value']
                    if ($null -eq $valueProperty) { continue }
                    [string]$valueProperty.Value
                }
                $value = $value.Trim()
                if ($value -match '^[0-9]+(?:\.[0-9]+)+$') {
                    $null = $oids.Add($value)
                }
            }
        }
    }

    if ($oids.Count -eq 0) {
        $extensionsProperty = $Certificate.PSObject.Properties['Extensions']
        if ($null -ne $extensionsProperty) {
            foreach ($extension in @($extensionsProperty.Value)) {
                if ($null -eq $extension) { continue }
                $oidProperty = $extension.PSObject.Properties['Oid']
                if ($null -eq $oidProperty -or
                    $null -eq $oidProperty.Value -or
                    [string]$oidProperty.Value.Value -cne '2.5.29.37') {
                    continue
                }

                $ekuExtension = if (
                    $extension -is [Security.Cryptography.X509Certificates.X509EnhancedKeyUsageExtension]
                ) {
                    $extension
                } else {
                    [Security.Cryptography.X509Certificates.X509EnhancedKeyUsageExtension]::new(
                        $extension,
                        [bool]$extension.Critical
                    )
                }
                foreach ($oid in $ekuExtension.EnhancedKeyUsages) {
                    if ($null -ne $oid.Value -and
                        $oid.Value -match '^[0-9]+(?:\.[0-9]+)+$') {
                        $null = $oids.Add($oid.Value)
                    }
                }
            }
        }
    }

    @($oids)
}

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
        Get-CertificateEnhancedKeyUsageOids `
            -Certificate $signature.SignerCertificate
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
