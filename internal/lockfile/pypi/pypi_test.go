package pypi

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	superec "github.com/VIC-E-com/superec"
)

const manifestFixture = `# direct requirements
requests>=2.31
Flask[async]~=3.0
Django_Utils.Extra==1.0.0
missing-pin>=1.0
typing-extensions>=4 ; python_version < "3.11"
-r shared.in
`

const compiledFixture = `#
# compiled by pip-compile
#
requests==2.32.3 \
    --hash=sha256:aaaa \
    --hash=sha256:bbbb
flask==3.0.3
django-utils-extra==1.0.0
typing-extensions==4.12.2 ; python_version < "3.11"
certifi==2024.7.4 --hash=sha256:cccc
click==8.1.7   # via flask
click==8.1.7
-e ./local-package
--index-url https://pypi.example.test/simple
https://files.example.test/wheels/raw-wheel.whl
package @ https://example.test/direct.whl
bad name ==1.0
`

func testOptions() Options {
	return Options{
		CreatedAt: time.Date(2026, 7, 27, 18, 0, 0, 0, time.UTC),
		Generator: superec.Generator{Name: "pypi tests", Version: "0.1.0"},
	}
}

func writeWorkspace(t *testing.T, manifest, compiled string) string {
	t.Helper()
	dir := t.TempDir()
	if compiled != "" {
		if err := os.WriteFile(filepath.Join(dir, "requirements.txt"), []byte(compiled), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if manifest != "" {
		if err := os.WriteFile(filepath.Join(dir, "requirements.in"), []byte(manifest), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func resourceNamed(t *testing.T, document *superec.Document, kind, name string) superec.Resource {
	t.Helper()
	for _, resource := range document.Resources {
		if resource.Kind == kind && resource.Name == name {
			return resource
		}
	}
	t.Fatalf("no %s resource named %q", kind, name)
	return superec.Resource{}
}

func edgeTo(t *testing.T, document *superec.Document, target string) superec.Relationship {
	t.Helper()
	for _, relationship := range document.Relationships {
		if relationship.To == target {
			return relationship
		}
	}
	t.Fatalf("no relationship to %q", target)
	return superec.Relationship{}
}

func TestExportCompiledPairResolvesAndAccounts(t *testing.T) {
	dir := writeWorkspace(t, manifestFixture, compiledFixture)
	document, err := Export(dir, testOptions())
	if err != nil {
		t.Fatal(err)
	}

	requests := resourceNamed(t, document, "package", "requests")
	requestsEdge := edgeTo(t, document, requests.ID)
	if requestsEdge.State != "resolved" || requestsEdge.Attributes["constraint"] != ">=2.31" ||
		requestsEdge.Attributes["pinned-version"] != "2.32.3" ||
		requests.Identifiers[0].Value != "pkg:pypi/requests@2.32.3" {
		t.Fatalf("requests = %#v / %#v", requestsEdge, requests)
	}
	kinds := map[string]bool{}
	for _, entry := range requestsEdge.Evidence {
		kinds[entry.Kind] = true
	}
	if !kinds["source-manifest"] || !kinds["lockfile"] {
		t.Fatalf("requests evidence = %#v", requestsEdge.Evidence)
	}

	flask := resourceNamed(t, document, "package", "Flask")
	if edge := edgeTo(t, document, flask.ID); edge.State != "resolved" || edge.Attributes["pinned-version"] != "3.0.3" {
		t.Fatalf("extras name must normalize for matching: %#v", edge)
	}
	django := resourceNamed(t, document, "package", "Django_Utils.Extra")
	if django.Identifiers[0].Value != "pkg:pypi/django-utils-extra@1.0.0" {
		t.Fatalf("PEP 503 purl = %q", django.Identifiers[0].Value)
	}

	missing := resourceNamed(t, document, "package", "missing-pin")
	if edge := edgeTo(t, document, missing.ID); edge.State != "declared" {
		t.Fatalf("uncompiled requirement = %#v", edge)
	}
	typing := resourceNamed(t, document, "package", "typing-extensions")
	typingEdge := edgeTo(t, document, typing.ID)
	if typingEdge.Attributes["conditional"] != "true" || typingEdge.State != "resolved" {
		t.Fatalf("marker requirement = %#v", typingEdge)
	}

	certifi := resourceNamed(t, document, "package", "certifi")
	certifiEdge := edgeTo(t, document, certifi.ID)
	if certifiEdge.State != "inherited" || certifiEdge.Attributes["indirect"] != "true" ||
		certifiEdge.Attributes["pinned-version"] != "2024.7.4" ||
		certifiEdge.Attributes["hashes"] != "1" {
		t.Fatalf("transitive pin = %#v", certifiEdge)
	}

	direct := resourceNamed(t, document, "package", "package")
	directEdge := edgeTo(t, document, direct.ID)
	if directEdge.Attributes["direct-reference"] != "true" {
		t.Fatalf("direct reference = %#v", directEdge.Attributes)
	}

	var drift, features superec.Finding
	for _, finding := range document.Findings {
		switch finding.ID {
		case "finding:pypi:declared-but-uncompiled":
			drift = finding
		case "finding:pypi:unrepresented-features":
			features = finding
		}
	}
	if drift.Attributes["count"] != "1" || !strings.Contains(drift.Attributes["packages"], "missing-pin") {
		t.Fatalf("drift finding = %#v", drift.Attributes)
	}
	for _, expected := range []string{
		"includes:1", "editable-installs:1", "url-requirements:1", "pip-options:1", "invalid-lines:1",
	} {
		if !strings.Contains(features.Attributes["features"], expected) {
			t.Fatalf("features missing %q: %s", expected, features.Attributes["features"])
		}
	}

	hashCarrier := edgeTo(t, document, requests.ID)
	if hashCarrier.Attributes["hashes"] != "2" {
		t.Fatalf("hash accounting = %#v", hashCarrier.Attributes)
	}
}

func TestExportPlainRequirementsStaysDeclared(t *testing.T) {
	dir := writeWorkspace(t, "", "requests==2.32.3\nleft-pad>=1\n")
	if err := os.WriteFile(filepath.Join(dir, "pyproject.toml"), []byte("[project]"), 0o600); err != nil {
		t.Fatal(err)
	}
	document, err := Export(dir, testOptions())
	if err != nil {
		t.Fatal(err)
	}
	requests := resourceNamed(t, document, "package", "requests")
	edge := edgeTo(t, document, requests.ID)
	if edge.State != "declared" || edge.Attributes["pinned-version"] != "" ||
		edge.Evidence[0].Kind != "source-manifest" {
		t.Fatalf("plain requirements edge = %#v", edge)
	}
	if requests.Version != "2.32.3" {
		t.Fatalf("exact pin should still version the package: %#v", requests)
	}
	features := document.Findings[len(document.Findings)-1]
	if !strings.Contains(features.Attributes["features"], "pyproject-toml") {
		t.Fatalf("pyproject.toml not accounted: %#v", features.Attributes)
	}
}

func TestExportIsDeterministicAndHonorsOptions(t *testing.T) {
	dir := writeWorkspace(t, manifestFixture, compiledFixture)
	first, err := Export(dir, testOptions())
	if err != nil {
		t.Fatal(err)
	}
	firstData, err := superec.Marshal(first)
	if err != nil {
		t.Fatal(err)
	}
	second, err := Export(dir, testOptions())
	if err != nil {
		t.Fatal(err)
	}
	secondData, err := superec.Marshal(second)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(firstData, secondData) {
		t.Fatal("export is not deterministic")
	}
	named, err := Export(dir, Options{
		Name: "Custom", SuggestedRootName: "custom-root",
		CreatedAt: testOptions().CreatedAt, Generator: testOptions().Generator,
	})
	if err != nil {
		t.Fatal(err)
	}
	if named.Workspace.Name != "Custom" || named.Workspace.Root.SuggestedName != "custom-root" {
		t.Fatalf("workspace = %#v", named.Workspace)
	}
}

func TestExportFailsClosed(t *testing.T) {
	valid := writeWorkspace(t, "", "requests==2.32.3\n")
	zeroTime := testOptions()
	zeroTime.CreatedAt = time.Time{}
	if _, err := Export(valid, zeroTime); err == nil {
		t.Fatal("zero creation time accepted")
	}
	anonymous := testOptions()
	anonymous.Generator = superec.Generator{}
	if _, err := Export(valid, anonymous); err == nil {
		t.Fatal("anonymous generator accepted")
	}
	if _, err := Export(filepath.Join(t.TempDir(), "absent"), testOptions()); err == nil {
		t.Fatal("absent directory accepted")
	}
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Export(file, testOptions()); err == nil {
		t.Fatal("non-directory accepted")
	}
	if _, err := Export(t.TempDir(), testOptions()); err == nil {
		t.Fatal("missing requirements.txt accepted")
	}
	oversized := writeWorkspace(t, "", strings.Repeat(" ", maxFileBytes+1))
	if _, err := Export(oversized, testOptions()); err == nil {
		t.Fatal("oversized requirements accepted")
	}
	oversizedManifest := writeWorkspace(t, strings.Repeat(" ", maxFileBytes+1), "requests==2.32.3\n")
	if _, err := Export(oversizedManifest, testOptions()); err == nil {
		t.Fatal("oversized manifest accepted")
	}
	readDirectory := t.TempDir()
	if err := os.MkdirAll(filepath.Join(readDirectory, "requirements.txt"), 0o750); err != nil {
		t.Fatal(err)
	}
	if _, err := Export(readDirectory, testOptions()); err == nil {
		t.Fatal("unreadable requirements accepted")
	}
}

func TestParsingContracts(t *testing.T) {
	for line, expected := range map[string]struct {
		name  string
		spec  string
		exact string
		ok    bool
	}{
		"requests==2.32.3":  {"requests", "==2.32.3", "2.32.3", true},
		"Flask[async]~=3.0": {"Flask", "~=3.0", "", true},
		"pkg===1.0":         {"pkg", "===1.0", "", true},
		"pkg==1.*":          {"pkg", "==1.*", "", true},
		"pkg==1.0,<2":       {"pkg", "==1.0,<2", "", true},
		"pkg[broken":        {"", "", "", false},
		"-not-a-name==1":    {"", "", "", false},
		".leading==1":       {"", "", "", false},
		"trailing.==1":      {"", "", "", false},
		"":                  {"", "", "", false},
	} {
		entry, ok := parseRequirementLine(line)
		if ok != expected.ok {
			t.Fatalf("parseRequirementLine(%q) ok=%t", line, ok)
		}
		if ok && (entry.name != expected.name || entry.spec != expected.spec || entry.exact != expected.exact) {
			t.Fatalf("parseRequirementLine(%q) = %#v", line, entry)
		}
	}
	if normalizeName("Django_Utils.Extra") != "django-utils-extra" ||
		normalizeName("A--B") != "a-b" {
		t.Fatal("PEP 503 normalization broken")
	}
	if isProjectName(strings.Repeat("a", 201)) {
		t.Fatal("oversized project name accepted")
	}
	list := appendBounded([]string{"a"}, "b", 1)
	if len(list) != 1 {
		t.Fatalf("appendBounded overflowed: %v", list)
	}
}
