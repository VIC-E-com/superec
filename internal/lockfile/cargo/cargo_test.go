package cargo

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	superec "github.com/VIC-E-com/superec"
)

const manifestFixture = `# crate manifest
[package]
name = "payments"
version = "0.3.0"
edition = "2021"
rust-version = "1.77"
keywords = [
  "payments",
  "billing"
]

[dependencies]
serde = { version = "1.0", optional = true }
tokio = "1.38"
inner = { package = "renamed-inner", version = "0.2" }
local-helper = { path = "../helper" }
git-dep = { git = "https://example.test/repo.git" }
3?! = "1.0"
alsobad = { package = "also bad", version = "1" }

[dependencies.hyper]
version = "1.4"

[dependencies.badrename]
package = "bad name"

[dev-dependencies]
criterion = "0.5"

[build-dependencies]
cc = "1.0"

[target.'cfg(windows)'.dependencies]
winapi = "0.3"

[workspace]
members = ["helper"]
`

const lockFixture = `# auto-generated
version = 3

[[package]]
name = "payments"
version = "0.3.0"

[[package]]
name = "serde"
version = "1.0.203"
source = "registry+https://github.com/rust-lang/crates.io-index"
checksum = "abc-serde"

[[package]]
name = "tokio"
version = "1.38.0"
checksum = "abc-tokio"

[[package]]
name = "renamed-inner"
version = "0.2.9"
checksum = "abc-inner"

[[package]]
name = "hyper"
version = "0.14.29"
checksum = "abc-hyper-old"

[[package]]
name = "hyper"
version = "1.4.1"
checksum = "abc-hyper-new"

[[package]]
name = "mio"
version = "0.8.11"
checksum = "abc-mio"
dependencies = [
  "tokio",
]

[[package]]
name = "bad name!"
version = "1.0.0"

[[package]]
name = "no-version"
version = ""
`

func testOptions() Options {
	return Options{
		CreatedAt: time.Date(2026, 7, 27, 19, 0, 0, 0, time.UTC),
		Generator: superec.Generator{Name: "cargo tests", Version: "0.1.0"},
	}
}

func writeWorkspace(t *testing.T, manifest, lock string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "Cargo.toml"), []byte(manifest), 0o600); err != nil {
		t.Fatal(err)
	}
	if lock != "" {
		if err := os.WriteFile(filepath.Join(dir, "Cargo.lock"), []byte(lock), 0o600); err != nil {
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

func TestExportLockStatesScopesAndAmbiguity(t *testing.T) {
	document, err := Export(writeWorkspace(t, manifestFixture, lockFixture), testOptions())
	if err != nil {
		t.Fatal(err)
	}
	repository := resourceNamed(t, document, "repository", "payments")
	if repository.Version != "0.3.0" || repository.Attributes["edition"] != "2021" ||
		repository.Attributes["ecosystem"] != "cargo" {
		t.Fatalf("repository = %#v", repository)
	}
	rust := resourceNamed(t, document, "toolchain", "rust")
	if edge := edgeTo(t, document, rust.ID); edge.Attributes["constraint"] != "1.77" || edge.Scope != "language" {
		t.Fatalf("toolchain edge = %#v", edge)
	}

	tokio := resourceNamed(t, document, "package", "tokio")
	tokioEdge := edgeTo(t, document, tokio.ID)
	if tokioEdge.State != "resolved" || tokioEdge.Attributes["constraint"] != "1.38" ||
		tokioEdge.Attributes["pinned-version"] != "1.38.0" ||
		tokio.Attributes["content-hash"] != "abc-tokio" ||
		tokio.Identifiers[0].Value != "pkg:cargo/tokio@1.38.0" {
		t.Fatalf("tokio = %#v / %#v", tokioEdge, tokio)
	}
	serde := resourceNamed(t, document, "package", "serde")
	serdeEdge := edgeTo(t, document, serde.ID)
	if serdeEdge.Attributes["optional"] != "true" || serdeEdge.State != "resolved" {
		t.Fatalf("serde edge = %#v", serdeEdge)
	}
	inner := resourceNamed(t, document, "package", "renamed-inner")
	innerEdge := edgeTo(t, document, inner.ID)
	if innerEdge.Attributes["alias"] != "inner" || innerEdge.Attributes["pinned-version"] != "0.2.9" {
		t.Fatalf("renamed dependency = %#v", innerEdge.Attributes)
	}
	local := resourceNamed(t, document, "package", "local-helper")
	if edge := edgeTo(t, document, local.ID); edge.Attributes["source"] != "path" || edge.State != "declared" {
		t.Fatalf("path dependency = %#v", edge)
	}
	git := resourceNamed(t, document, "package", "git-dep")
	if edge := edgeTo(t, document, git.ID); edge.Attributes["source"] != "git" {
		t.Fatalf("git dependency = %#v", edge)
	}

	hyper := resourceNamed(t, document, "package", "hyper")
	hyperEdge := edgeTo(t, document, hyper.ID)
	if hyperEdge.State != "resolved" && hyperEdge.State != "declared" {
		t.Fatalf("hyper edge state = %q", hyperEdge.State)
	}
	if hyperEdge.State != "declared" || hyperEdge.Attributes["lock-versions"] != "0.14.29,1.4.1" {
		t.Fatalf("ambiguous lock must not pin: %#v", hyperEdge.Attributes)
	}

	criterion := resourceNamed(t, document, "package", "criterion")
	criterionEdge := edgeTo(t, document, criterion.ID)
	if criterionEdge.Scope != "dev" || criterionEdge.State != "declared" {
		t.Fatalf("dev dependency = %#v", criterionEdge)
	}
	cc := resourceNamed(t, document, "package", "cc")
	if edge := edgeTo(t, document, cc.ID); edge.Scope != "build" {
		t.Fatalf("build dependency = %#v", edge)
	}

	mio := resourceNamed(t, document, "package", "mio")
	mioEdge := edgeTo(t, document, mio.ID)
	if mioEdge.State != "inherited" || mioEdge.Attributes["indirect"] != "true" ||
		mio.Attributes["content-hash"] != "abc-mio" {
		t.Fatalf("transitive = %#v", mioEdge)
	}
	for _, resource := range document.Resources {
		if resource.Kind == "package" && resource.Name == "payments" {
			t.Fatal("the crate itself must not become a package dependency")
		}
	}

	var lockCoverage, features superec.Finding
	for _, finding := range document.Findings {
		switch finding.ID {
		case "finding:cargo:missing-lock-coverage":
			lockCoverage = finding
		case "finding:cargo:unrepresented-features":
			features = finding
		}
	}
	if !strings.Contains(lockCoverage.Attributes["ambiguous-lock-matches"], "hyper") ||
		!strings.Contains(lockCoverage.Attributes["declared-but-unlocked"], "criterion") {
		t.Fatalf("lock coverage finding = %#v", lockCoverage.Attributes)
	}
	for _, expected := range []string{
		"workspace", "target-specific-tables:1", "non-registry-sources:2", "unparsed-dependency-specs:3",
	} {
		if !strings.Contains(features.Attributes["features"], expected) {
			t.Fatalf("features missing %q: %s", expected, features.Attributes["features"])
		}
	}
}

func TestExportWithoutLockStaysDeclared(t *testing.T) {
	document, err := Export(writeWorkspace(t, manifestFixture, ""), testOptions())
	if err != nil {
		t.Fatal(err)
	}
	tokio := resourceNamed(t, document, "package", "tokio")
	edge := edgeTo(t, document, tokio.ID)
	if edge.State != "declared" || edge.Attributes["pinned-version"] != "" || len(edge.Evidence) != 1 {
		t.Fatalf("declared edge = %#v", edge)
	}
	for _, finding := range document.Findings {
		if finding.ID == "finding:cargo:missing-lock-coverage" {
			t.Fatal("lock coverage finding without a lock")
		}
	}
}

func TestExportWorkspaceOnlyManifest(t *testing.T) {
	document, err := Export(writeWorkspace(t, "[workspace]\nmembers = [\"a\"]\n", ""), testOptions())
	if err != nil {
		t.Fatal(err)
	}
	if document.Workspace.Name != "cargo-workspace" {
		t.Fatalf("workspace fallback = %q", document.Workspace.Name)
	}
}

func TestExportIsDeterministicAndHonorsOptions(t *testing.T) {
	dir := writeWorkspace(t, manifestFixture, lockFixture)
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
	valid := writeWorkspace(t, manifestFixture, lockFixture)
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
		t.Fatal("missing Cargo.toml accepted")
	}
	if _, err := Export(writeWorkspace(t, "[dependencies]\nserde = \"1\"\n", ""), testOptions()); err == nil {
		t.Fatal("manifest without package name accepted")
	}
	oversizedManifest := strings.Repeat("#", maxManifestBytes+1)
	if _, err := Export(writeWorkspace(t, oversizedManifest, ""), testOptions()); err == nil {
		t.Fatal("oversized manifest accepted")
	}
	lockDirectory := writeWorkspace(t, manifestFixture, "")
	if err := os.MkdirAll(filepath.Join(lockDirectory, "Cargo.lock"), 0o750); err != nil {
		t.Fatal(err)
	}
	if _, err := Export(lockDirectory, testOptions()); err == nil {
		t.Fatal("unreadable lock accepted")
	}
}

func TestParserContracts(t *testing.T) {
	sections := parseTOML("bare = 1\n[a]\nx = \"1\"\nbroken line\n= nokey\n[[b]]\ny = 2\n[[b]]\ny = 3\n['quoted']\nz = \"q\"\n")
	if sections[0].table["bare"] != "1" {
		t.Fatalf("preamble table = %#v", sections[0])
	}
	count := map[string]int{}
	for _, section := range sections {
		count[section.name]++
	}
	if count["a"] != 1 || count["b"] != 2 || count["quoted"] != 1 {
		t.Fatalf("sections = %#v", count)
	}

	table := parseInlineTable(`{ version = "1.0", features = ["a", "b"], nested = { x = "y" }, flag = true, }`)
	if table["version"] != "1.0" || table["flag"] != "true" {
		t.Fatalf("inline table = %#v", table)
	}

	if _, ok := specFromTable("dep", map[string]string{"package": "bad name"}); ok {
		t.Fatal("invalid renamed crate accepted")
	}
	if scope, crate, ok := dottedDependency("dev-dependencies.criterion"); !ok || scope != "dev" || crate != "criterion" {
		t.Fatalf("dottedDependency = %q %q %t", scope, crate, ok)
	}
	if _, _, ok := dottedDependency("dependencies."); ok {
		t.Fatal("empty dotted crate accepted")
	}
	if _, _, ok := dottedDependency("dependencies.a.b"); ok {
		t.Fatal("nested dotted crate accepted")
	}
	if _, _, ok := dottedDependency("profile.release"); ok {
		t.Fatal("non-dependency section accepted")
	}

	for name, expected := range map[string]bool{
		"serde":                 true,
		"left_pad-2":            true,
		"":                      false,
		"bad name":              false,
		strings.Repeat("a", 65): false,
	} {
		if actual := isCrateName(name); actual != expected {
			t.Fatalf("isCrateName(%q) = %t, want %t", name, actual, expected)
		}
	}
	if unquote(`"x"`) != "x" || unquote("plain") != "plain" || unquote(`"`) != `"` {
		t.Fatal("unquote contract broken")
	}
	list := appendBounded([]string{"a"}, "b", 1)
	if len(list) != 1 {
		t.Fatalf("appendBounded overflowed: %v", list)
	}
}
