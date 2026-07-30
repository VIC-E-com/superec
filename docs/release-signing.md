# SUPEREC release signing

This runbook configures cryptographic signing and provenance for SUPEREC
release binaries. Windows executables are signed through Azure Artifact
Signing (formerly Azure Trusted Signing); macOS binaries use Apple Developer ID
signing and notarization. Every final binary, including Linux, receives
GitHub-hosted keyless build provenance tied to its SHA-256 digest.

## Production Azure account

| Setting | Value |
| --- | --- |
| Azure service endpoint | `https://eus.codesigning.azure.net/` |
| Signing account | `VIC-E` |
| Certificate profile | `VIC-E` |
| Region | `eastus` |
| GitHub environment | `release-signing` |

The validated production certificate profile is also named `VIC-E`. Reusing
the account name as the profile name is intentional and confirmed for this
resource; do not rename, delete, or recreate the profile. Set the GitHub
environment variable `AZURE_SIGNING_CERTIFICATE_PROFILE` to `VIC-E` exactly.

## Security model

The release workflow uses GitHub OpenID Connect (OIDC) and a protected GitHub
environment. Azure issues a short-lived token for one approved workflow run.
The certificate private key remains in Azure-managed signing infrastructure.

No Azure client secret, Azure signing certificate, or long-lived Azure token is
stored in GitHub. Do not create an Azure client secret; GitHub authenticates to
Azure only through OIDC.

Linux provenance also uses GitHub OIDC, but it does not embed a platform
certificate into the ELF binary. GitHub issues an ephemeral identity for the
attestation job and stores signed SLSA build provenance for the exact final
binary digests. There is no Linux signing key to distribute, rotate, or expose
to the runner.

Attestations are created for releases produced by this workflow after the
control was introduced. They are not retroactively attached to older releases.

Apple Developer ID signing requires an encrypted PKCS#12 export containing the
Apple certificate and private key. Its Base64 representation and password are
stored as separate protected `release-signing` environment secrets. Base64 is
transport encoding, not encryption. The workflow validates the PKCS#12 before
import, uses an ephemeral random-password keychain, and deletes both the
decoded file and keychain before the signing step exits.

The release pipeline is intentionally ordered:

```text
verified source
     |
     v
six unsigned deterministic binaries
     |
     +-------------------+
     |                   |
     v                   v
Apple signing        Azure signing
and notarization     and RFC 3161 timestamping
     |                   |
     +---------+---------+
               |
               v
one final six-file checksum manifest
            |
            v
keyless provenance for the six final binary digests
            |
            v
package manifests and GitHub Release publication
```

Nothing is published before mandatory Windows signing succeeds. Windows and
macOS jobs never overwrite release checksums independently; the assembly job
combines both results and rebuilds `SHA256SUMS` once. A separate job verifies
that manifest, attests every listed binary, and must succeed before the
publication job can access GitHub Release write permission. This prevents stale
or lost checksums and keeps provenance credentials separate from publication.

## 1. Confirm the Azure certificate profile

In Azure Portal:

1. Open **Artifact Signing** (older portal labels may say **Trusted Signing** or
   **Code Signing**).
2. Open account `VIC-E` in resource group `VIC-E`.
3. Open **Certificate profiles**.
4. Confirm the intended public-trust profile is active and its identity is the
   approved VIC-E legal publisher identity.
5. Copy the profile name exactly.
6. Record its full Azure resource ID for the least-privilege role assignment.

Do not use the account name as the profile name unless Azure shows that exact
profile. The account and profile are separate resources.

## 2. Create a dedicated Entra application

Create one Microsoft Entra application registration dedicated to SUPEREC
release signing, for example `SUPEREC GitHub Release Signing`.

Record:

- application (client) ID;
- directory (tenant) ID;
- subscription ID for the Azure subscription containing the signing account.

Do not create a client secret. The application authenticates only through a
GitHub federated credential.

## 3. Add the GitHub OIDC federated credential

On the application registration, add a federated identity credential with:

| Field | Required value |
| --- | --- |
| Issuer | `https://token.actions.githubusercontent.com` |
| Audience | `api://AzureADTokenExchange` |
| Subject | `repo:VIC-E-com/superec:environment:release-signing` |
| Name | `superec-release-signing` |

Use the environment subject exactly. Do not use a broad repository, branch,
pull-request, or wildcard subject. The protected GitHub environment becomes an
explicit approval boundary for every signing token.

## 4. Assign minimum Azure permissions

At the certificate-profile resource scope, assign the Entra application the
built-in role:

```text
Artifact Signing Certificate Profile Signer
```

Some older Azure screens label it `Trusted Signing Certificate Profile Signer`.
Use the Artifact Signing role shown by the current Azure portal/documentation.
Do not grant `Owner`, `Contributor`, account-management roles, or subscription-
wide signing permission.

Allow time for Azure RBAC propagation before the first workflow run. Confirm the
role scope is the selected certificate profile, not the subscription.

## 5. Configure the protected GitHub environment

In `VIC-E-com/superec` repository settings, create environment
`release-signing`.

Recommended protection:

1. Require a release-maintainer reviewer.
2. Restrict deployment branches/tags to protected `v*` release tags and the
   explicitly approved manual release path.
3. Prevent self-review where the GitHub plan supports it.
4. Keep environment administrator bypass disabled for normal releases.
5. Protect the `v*` tag pattern against deletion and unauthorized creation.

Add these environment variables:

| Variable | Value |
| --- | --- |
| `AZURE_CLIENT_ID` | Entra application client ID |
| `AZURE_TENANT_ID` | Entra directory tenant ID |
| `AZURE_SUBSCRIPTION_ID` | Azure subscription containing the signing account |
| `AZURE_SIGNING_CERTIFICATE_PROFILE` | `VIC-E` |
| `APPLE_SIGNING_ENABLED` | `true` |
| `APPLE_DEVELOPER_ID` | Full identity from `security find-identity -v -p codesigning` |
| `APPLE_TEAM_ID` | 10-character Apple Developer Team ID |

Add these environment secrets:

| Secret | Value |
| --- | --- |
| `APPLE_DEVELOPER_ID_P12_BASE64` | Single-line Base64 of the encrypted Developer ID PKCS#12 file |
| `APPLE_DEVELOPER_ID_PASSWORD` | Password used when exporting the PKCS#12 file |
| `APPLE_ID` | Apple ID used for notarization |
| `APPLE_APP_SPECIFIC_PASSWORD` | Apple app-specific password for notarization |

The endpoint and signing-account name are fixed in the reviewed workflow. The
workflow validates every GUID and the profile-name syntax before requesting an
Azure token. Non-secret Azure identifiers belong under **Variables**, not
**Secrets**. Apple credentials and the PKCS#12 payload belong under
**Environment secrets**, never under Variables.

Both `sign-macos` and `sign-windows` declare `environment: release-signing`.
Values configured only as repository variables remain distinct from secrets:
`${{ vars.NAME }}` cannot satisfy `${{ secrets.NAME }}`. Copy each value to the
exact location above, verify one release, and then remove obsolete duplicates.

## 6. Validate the Apple PKCS#12 before uploading

On the trusted Mac where the certificate was exported:

```bash
test -s developer-id.p12
openssl pkcs12 -in developer-id.p12 -passin pass:"$P12_PASSWORD" -noout
base64 < developer-id.p12 | tr -d '\r\n' > developer-id.p12.base64
```

Copy only the contents of `developer-id.p12.base64` into the
`APPLE_DEVELOPER_ID_P12_BASE64` environment secret. Do not include quotes,
shell prompts, labels, Markdown fences, or the filename. Store
`P12_PASSWORD` separately as `APPLE_DEVELOPER_ID_PASSWORD`, then securely
remove the temporary Base64 file.

The release workflow repeats structural and password validation before
keychain import. An empty secret now fails with an explicit configuration
message. Malformed Base64 fails during decoding. A wrong password or invalid
PKCS#12 fails at `openssl pkcs12`, before `security import`.

## 7. Review action and permission controls

The privileged release workflow grants:

- `id-token: write` only to the Windows signing and provenance attestation jobs;
- `attestations: write` only to the provenance attestation job;
- `contents: write` only to the final publishing job;
- `packages: write` only to the container publishing job;
- read-only contents access everywhere else.

All actions in `.github/workflows/release.yml` are pinned to immutable commit
SHAs. The Azure actions are pinned to:

- Azure Login v3 commit
  `532459ea530d8321f2fb9bb10d1e0bcf23869a43`;
- Azure Artifact Signing v2.0.0 verified commit
  `c7ab2a863ab5f9a846ddb8265964877ef296ee82`;
- GitHub Attest Build Provenance v4.1.1 commit
  `0f67c3f4856b2e3261c31976d6725780e5e4c373`.

Review and update those pins through a normal pull request. Never replace them
with a mutable branch.

## 8. Release and sign

The normal trigger is a protected tag whose version matches `VERSION`:

```powershell
git tag -s v0.1.0 -m 'SUPEREC 0.1.0'
git tag --verify v0.1.0
git push origin v0.1.0
```

A manual `workflow_dispatch` release is also supported, but it is a real
publication path, not a dry run. The supplied version must match every version
surface checked by `scripts/check-version.*`.

The Windows job signs exactly:

```text
superec-<version>-windows-amd64.exe
superec-<version>-windows-arm64.exe
```

It uses SHA-256 Authenticode digests and the Microsoft-recommended RFC 3161
timestamp service `http://timestamp.acs.microsoft.com` with SHA-256 timestamp
digests. The local verifier rejects missing binaries, unexpected Windows
architectures, reparse points, invalid Authenticode trust, absent code-signing
EKU, and missing timestamp certificates.

## 9. Verify downloaded Windows binaries independently

Download both Windows binaries and `SHA256SUMS` from the completed GitHub
release. Verify checksums first:

```powershell
$version = '0.1.0'
$expected = Get-Content -LiteralPath '.\SHA256SUMS'
foreach ($arch in 'amd64', 'arm64') {
    $name = "superec-$version-windows-$arch.exe"
    $line = $expected | Where-Object { $_ -match "  $([Regex]::Escape($name))$" }
    if ($line.Count -ne 1) { throw "Missing unique checksum for $name" }
    $actual = (Get-FileHash -LiteralPath ".\$name" -Algorithm SHA256).Hash.ToLowerInvariant()
    if ($actual -cne ($line -split '\s+')[0]) { throw "Checksum mismatch for $name" }
}
```

Verify Authenticode and timestamp evidence:

```powershell
foreach ($arch in 'amd64', 'arm64') {
    $name = "superec-$version-windows-$arch.exe"
    $signature = Get-AuthenticodeSignature -LiteralPath ".\$name"
    if ($signature.Status -cne 'Valid') { throw "$name: $($signature.StatusMessage)" }
    if ($null -eq $signature.TimeStamperCertificate) { throw "$name has no timestamp" }
    $signature | Format-List Status,StatusMessage,SignerCertificate,TimeStamperCertificate
}
```

When Windows SDK `signtool.exe` is available, perform the independent native
policy check as well:

```powershell
signtool verify /pa /all /v .\superec-0.1.0-windows-amd64.exe
signtool verify /pa /all /v .\superec-0.1.0-windows-arm64.exe
```

Do not approve a release when either architecture is unsigned, untrusted,
untimestamped, absent from `SHA256SUMS`, or has a mismatched checksum.

## 10. Verify downloaded Linux binaries independently

Linux binaries intentionally use keyless provenance instead of an embedded
Authenticode or Apple signature. Download the Linux binary and `SHA256SUMS`,
then verify both the published digest and GitHub-hosted attestation:

```sh
version=0.1.0
binary="superec-$version-linux-amd64"
curl -fsSLO "https://github.com/VIC-E-com/superec/releases/download/v$version/$binary"
curl -fsSLO "https://github.com/VIC-E-com/superec/releases/download/v$version/SHA256SUMS"
sha256sum --check --ignore-missing SHA256SUMS
gh attestation verify "$binary" --repo VIC-E-com/superec
```

Repeat with `arm64` when that is the target architecture. The attestation check
binds the downloaded bytes to provenance issued for this repository through
GitHub Actions. It does not replace vulnerability scanning or establish that
arbitrary content is safe. Do not install a binary when either verification
command fails or when the expected filename is absent from `SHA256SUMS`.

## 11. Audit and incident response

For each release, retain or link:

- protected-tag approval and signed tag verification;
- GitHub environment approval;
- Azure sign-in and Artifact Signing transaction logs;
- workflow run ID and exact action commit pins;
- final `SHA256SUMS`;
- GitHub provenance attestation verification for both Linux architectures;
- both Windows Authenticode verification outputs;
- Apple notarization result for macOS assets.

If an OIDC or RBAC configuration is wrong, fix the external configuration and
rerun the failed workflow. Do not weaken verification, publish unsigned Windows
assets, add a client secret, or bypass the protected environment.

If a signing identity may be compromised:

1. disable the federated credential or role assignment immediately;
2. disable/revoke the affected certificate profile according to Azure guidance;
3. stop release publication;
4. audit Azure and GitHub logs;
5. follow `SECURITY.md` and publish an incident statement when users may be
   affected;
6. issue a newly versioned release after trust is restored—never silently
   replace a published version as the primary remediation.

## Local verification

The repository tests do not call Azure or require signing authority:

```powershell
.\scripts\test-windows-signing.ps1
.\scripts\verify.ps1
```

On POSIX:

```sh
sh ./scripts/test-release-checksums.sh
./scripts/verify.sh
```

A successful local test proves the fail-closed verifier and checksum assembly
contract. Only a protected release workflow can produce the production Azure
signature and GitHub-hosted provenance attestations.
