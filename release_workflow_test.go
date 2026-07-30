package superec

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestReleaseWorkflowSignsWindowsBeforePublishing(t *testing.T) {
	workflow := readReleaseContractFile(t, ".github/workflows/release.yml")
	required := []string{
		"sign-windows:",
		"runs-on: windows-2025",
		"environment: release-signing",
		"id-token: write",
		"AZURE_CLIENT_ID: ${{ vars.AZURE_CLIENT_ID }}",
		"AZURE_TENANT_ID: ${{ vars.AZURE_TENANT_ID }}",
		"AZURE_SUBSCRIPTION_ID: ${{ vars.AZURE_SUBSCRIPTION_ID }}",
		"Azure/login@532459ea530d8321f2fb9bb10d1e0bcf23869a43",
		"Azure/artifact-signing-action@c7ab2a863ab5f9a846ddb8265964877ef296ee82",
		"endpoint: https://eus.codesigning.azure.net/",
		"signing-account-name: VIC-E",
		"certificate-profile-name: ${{ vars.AZURE_SIGNING_CERTIFICATE_PROFILE }}",
		"timestamp-rfc3161: http://timestamp.acs.microsoft.com",
		"./scripts/verify-windows-signatures.ps1",
		"./scripts/rebuild-release-checksums.sh",
		"publish:",
	}
	for _, value := range required {
		if !strings.Contains(workflow, value) {
			t.Errorf("release workflow missing %q", value)
		}
	}

	signingIndex := strings.Index(workflow, "  sign-windows:")
	publishIndex := strings.Index(workflow, "  publish:")
	if signingIndex < 0 || publishIndex < 0 || signingIndex > publishIndex {
		t.Fatal("Windows signing must be defined before the publish job")
	}
	if strings.Contains(workflow[:publishIndex], "gh release create") || strings.Contains(workflow[:publishIndex], "gh release upload") {
		t.Fatal("release assets must not be published before platform signing completes")
	}
	if strings.Count(workflow, "id-token: write") != 1 {
		t.Fatal("OIDC token permission must exist only in the Windows signing job")
	}
	if strings.Count(workflow, "environment: release-signing") != 2 {
		t.Fatal("both platform signing jobs must use the protected release-signing environment")
	}
	for _, secretReference := range []string{
		"secrets.AZURE_CLIENT_ID",
		"secrets.AZURE_TENANT_ID",
		"secrets.AZURE_SUBSCRIPTION_ID",
	} {
		if strings.Contains(workflow, secretReference) {
			t.Errorf("non-secret Azure identifier must use an environment variable, found %q", secretReference)
		}
	}
	if strings.Count(workflow, "contents: write") != 1 {
		t.Fatal("release content write permission must exist only in the publish job")
	}
	if match := regexp.MustCompile(`uses:\s+[^\s]+@v[0-9]`).FindString(workflow); match != "" {
		t.Fatalf("privileged release workflow contains mutable action reference %q", match)
	}
	publish := workflow[publishIndex:]
	for _, dependency := range []string{"build", "sign-macos", "sign-windows"} {
		if !strings.Contains(publish, "      - "+dependency) {
			t.Errorf("publish job does not depend on %s", dependency)
		}
	}
}

func TestMacOSSigningValidatesCertificateBeforeImport(t *testing.T) {
	workflow := readReleaseContractFile(t, ".github/workflows/release.yml")
	required := []string{
		"APPLE_DEVELOPER_ID_P12_BASE64: ${{ secrets.APPLE_DEVELOPER_ID_P12_BASE64 }}",
		"APPLE_DEVELOPER_ID_PASSWORD: ${{ secrets.APPLE_DEVELOPER_ID_PASSWORD }}",
		"APPLE_DEVELOPER_ID: ${{ vars.APPLE_DEVELOPER_ID }}",
		"APPLE_TEAM_ID: ${{ vars.APPLE_TEAM_ID }}",
		"set -euo pipefail",
		"tr -d '[:space:]'",
		"openssl pkcs12 -in \"$certificate_path\"",
		"-passin env:APPLE_DEVELOPER_ID_PASSWORD -noout",
		"security import \"$certificate_path\"",
		"security find-identity -v -p codesigning",
		"trap cleanup EXIT",
		"security delete-keychain",
		"bash ./scripts/sign-macos.sh",
	}
	for _, value := range required {
		if !strings.Contains(workflow, value) {
			t.Errorf("macOS signing workflow missing %q", value)
		}
	}
	if strings.Contains(workflow, "echo \"$APPLE_DEVELOPER_ID_P12_BASE64\"") {
		t.Fatal("certificate secret must not be decoded through echo")
	}
	if strings.Contains(workflow, "\n          ./scripts/sign-macos.sh") {
		t.Fatal("macOS signing script must be invoked through Bash")
	}
	if strings.Index(workflow, "openssl pkcs12") > strings.Index(workflow, "security import") {
		t.Fatal("PKCS#12 structure and password must be validated before keychain import")
	}
}

func TestWindowsSigningVerifierIsFailClosed(t *testing.T) {
	verifier := readReleaseContractFile(t, "scripts/verify-windows-signatures.ps1")
	for _, value := range []string{
		"superec-$Version-windows-amd64.exe",
		"superec-$Version-windows-arm64.exe",
		"Get-AuthenticodeSignature",
		"Status -cne 'Valid'",
		"SignerCertificate",
		"TimeStamperCertificate",
		"Get-CertificateEnhancedKeyUsageOids",
		"X509EnhancedKeyUsageExtension",
		"1.3.6.1.5.5.7.3.3",
		"Get-FileHash",
		"ReparsePoint",
	} {
		if !strings.Contains(verifier, value) {
			t.Errorf("Windows signature verifier missing %q", value)
		}
	}

	if strings.Contains(verifier, ".ObjectId.Value") {
		t.Fatal("Windows verifier must not assume one PowerShell EKU object shape")
	}
	windowsVerify := readReleaseContractFile(t, "scripts/verify.ps1")
	if !strings.Contains(windowsVerify, "test-windows-signing.ps1") {
		t.Fatal("Windows verification does not execute signing regression tests")
	}
}

func TestReleaseSigningRunbookDocumentsOIDCAndAzureAccount(t *testing.T) {
	runbook := readReleaseContractFile(t, "docs/release-signing.md")
	for _, value := range []string{
		"https://eus.codesigning.azure.net/",
		"VIC-E",
		"AZURE_SIGNING_CERTIFICATE_PROFILE",
		"AZURE_CLIENT_ID",
		"AZURE_TENANT_ID",
		"AZURE_SUBSCRIPTION_ID",
		"Artifact Signing Certificate Profile Signer",
		"repo:VIC-E-com/superec:environment:release-signing",
		"api://AzureADTokenExchange",
		"No Azure client secret",
		"| Certificate profile | `VIC-E` |",
		"`AZURE_SIGNING_CERTIFICATE_PROFILE` to `VIC-E` exactly",
		"APPLE_DEVELOPER_ID_P12_BASE64",
		"Base64 is",
		"transport encoding, not encryption",
	} {
		if !strings.Contains(runbook, value) {
			t.Errorf("release signing runbook missing %q", value)
		}
	}
	for _, privateInfrastructureDetail := range []string{
		"285ce438-734a-4120-a708-687711c65921",
		"/subscriptions/",
		"resourceGroups/",
	} {
		if strings.Contains(runbook, privateInfrastructureDetail) {
			t.Errorf(
				"public release runbook exposes private infrastructure detail %q",
				privateInfrastructureDetail,
			)
		}
	}
}

func readReleaseContractFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return strings.ReplaceAll(string(data), "\r\n", "\n")
}
