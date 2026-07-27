package npm

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	superec "github.com/VIC-E-com/superec"
)

const manifestFixture = `{
  "name": "@acme/app",
  "version": "2.1.0",
  "engines": {"node": ">=18"},
  "dependencies": {"react": "^18.2.0", "@babel/core": "^7.0.0"},
  "devDependencies": {"jest": "^29.0.0"},
  "peerDependencies": {"typescript": ">=5"},
  "optionalDependencies": {"fsevents": "^2.3.0"}
}`

const lockFixture = `{
  "lockfileVersion": 3,
  "packages": {
    "": {"name": "@acme/app", "version": "2.1.0"},
    "node_modules/react": {"version": "18.2.0", "integrity": "sha512-react"},
    "node_modules/@babel/core": {"version": "7.24.0", "integrity": "sha512-babel"},
    "node_modules/jest": {"version": "29.7.0", "dev": true},
    "node_modules/typescript": {"version": "5.5.0", "peer": true},
    "node_modules/fsevents": {"version": "2.3.3", "optional": true},
    "node_modules/loose-envify": {"version": "1.4.0", "integrity": "sha512-loose"},
    "node_modules/react/node_modules/loose-envify": {"version": "1.3.0"},
    "node_modules/left-pad-dev": {"version": "1.0.0", "dev": true},
    "node_modules/.bin/ignored": {},
    "workspaces/local-lib": {"version": "0.0.1"}
  }
}`

func testOptions() Options {
	return Options{
		CreatedAt: time.Date(2026, 7, 27, 15, 0, 0, 0, time.UTC),
		Generator: superec.Generator{Name: "npm tests", Version: "0.1.0"},
	}
}

func writeWorkspace(t *testing.T, manifestData, lockData string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte(manifestData), 0o600); err != nil {
		t.Fatal(err)
	}
	if lockData != "" {
		if err := os.WriteFile(filepath.Join(dir, "package-lock.json"), []byte(lockData), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func resourceByName(t *testing.T, document *superec.Document, kind, name string) superec.Resource {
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

func TestExportWithLockResolvesStatesScopesAndPURLs(t *testing.T) {
	dir := writeWorkspace(t, manifestFixture, lockFixture)
	document, err := Export(dir, testOptions())
	if err != nil {
		t.Fatal(err)
	}
	repository := resourceByName(t, document, "repository", "@acme/app")
	if repository.Version != "2.1.0" || repository.Attributes["ecosystem"] != "npm" {
		t.Fatalf("repository = %#v", repository)
	}
	if document.Workspace.Name != "@acme/app" || document.Workspace.Root.SuggestedName != "app" {
		t.Fatalf("workspace = %#v", document.Workspace)
	}

	node := resourceByName(t, document, "toolchain", "node")
	nodeEdge := edgeTo(t, document, node.ID)
	if nodeEdge.State != "declared" || nodeEdge.Scope != "language" || nodeEdge.Attributes["constraint"] != ">=18" {
		t.Fatalf("toolchain edge = %#v", nodeEdge)
	}

	babel := resourceByName(t, document, "package", "@babel/core")
	if babel.Identifiers[0].Value != "pkg:npm/%40babel/core@7.24.0" {
		t.Fatalf("scoped purl = %q", babel.Identifiers[0].Value)
	}
	if babel.Attributes["integrity"] != "sha512-babel" {
		t.Fatalf("integrity attribute = %#v", babel.Attributes)
	}
	babelEdge := edgeTo(t, document, babel.ID)
	if babelEdge.State != "resolved" || babelEdge.Scope != "runtime" ||
		babelEdge.Attributes["constraint"] != "^7.0.0" ||
		babelEdge.Attributes["pinned-version"] != "7.24.0" ||
		babelEdge.Attributes["resolution"] != "lock" {
		t.Fatalf("babel edge = %#v", babelEdge)
	}
	if len(babelEdge.Evidence) != 2 || babelEdge.Evidence[1].Kind != "lockfile" {
		t.Fatalf("babel evidence = %#v", babelEdge.Evidence)
	}

	jest := resourceByName(t, document, "package", "jest")
	if edge := edgeTo(t, document, jest.ID); edge.Scope != "dev" || edge.State != "resolved" {
		t.Fatalf("jest edge = %#v", edge)
	}
	typescript := resourceByName(t, document, "package", "typescript")
	if edge := edgeTo(t, document, typescript.ID); edge.Scope != "peer" || edge.State != "resolved" {
		t.Fatalf("typescript edge = %#v", edge)
	}
	fsevents := resourceByName(t, document, "package", "fsevents")
	if edge := edgeTo(t, document, fsevents.ID); edge.Scope != "optional" || edge.State != "resolved" {
		t.Fatalf("fsevents edge = %#v", edge)
	}

	loose := resourceByName(t, document, "package", "loose-envify")
	if loose.Version != "1.4.0" {
		t.Fatalf("transitive dedup picked %q, want top-level 1.4.0", loose.Version)
	}
	looseEdge := edgeTo(t, document, loose.ID)
	if looseEdge.State != "inherited" || looseEdge.Scope != "runtime" ||
		looseEdge.Attributes["indirect"] != "true" || looseEdge.Attributes["pinned-version"] != "1.4.0" {
		t.Fatalf("transitive edge = %#v", looseEdge)
	}
	devTransitive := resourceByName(t, document, "package", "left-pad-dev")
	if edge := edgeTo(t, document, devTransitive.ID); edge.Scope != "dev" || edge.State != "inherited" {
		t.Fatalf("dev transitive edge = %#v", edge)
	}

	if len(document.Findings) != 0 {
		t.Fatalf("unexpected findings: %#v", document.Findings)
	}

	first, err := superec.Marshal(document)
	if err != nil {
		t.Fatal(err)
	}
	again, err := Export(dir, testOptions())
	if err != nil {
		t.Fatal(err)
	}
	second, err := superec.Marshal(again)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(first, second) {
		t.Fatal("export is not deterministic")
	}
}

func TestExportWithoutLockStaysDeclared(t *testing.T) {
	dir := writeWorkspace(t, manifestFixture, "")
	document, err := Export(dir, testOptions())
	if err != nil {
		t.Fatal(err)
	}
	react := resourceByName(t, document, "package", "react")
	edge := edgeTo(t, document, react.ID)
	if edge.State != "declared" || edge.Attributes["pinned-version"] != "" || len(edge.Evidence) != 1 {
		t.Fatalf("declared edge = %#v", edge)
	}
	if len(document.Findings) != 0 {
		t.Fatalf("unexpected findings: %#v", document.Findings)
	}
}

func TestExportReportsLockDriftInvalidNamesAndFeatures(t *testing.T) {
	manifestData := `{
  "name": "drift",
  "dependencies": {"react": "^18.0.0", "ghost-package": "^1.0.0", "bad name": "1.0.0"},
  "workspaces": ["packages/*"],
  "overrides": {"react": "18.2.0"},
  "resolutions": {"left-pad": "1.0.0"},
  "bundledDependencies": ["react"]
}`
	lockData := `{"lockfileVersion": 1, "dependencies": {"react": {"version": "18.2.0"}}}`
	dir := writeWorkspace(t, manifestData, lockData)
	document, err := Export(dir, testOptions())
	if err != nil {
		t.Fatal(err)
	}
	byID := map[string]superec.Finding{}
	for _, finding := range document.Findings {
		byID[finding.ID] = finding
	}
	drift, found := byID["finding:npm:declared-but-unlocked"]
	if !found || drift.Category != "missing-lock-coverage" || drift.Attributes["count"] != "2" ||
		!strings.Contains(drift.Attributes["packages"], "ghost-package") {
		t.Fatalf("drift finding = %#v", drift)
	}
	features, found := byID["finding:npm:unrepresented-features"]
	if !found || features.Attributes["features"] != "workspaces,overrides,resolutions,bundled-dependencies,lockfile-version-1" {
		t.Fatalf("features finding = %#v", features)
	}
	invalid, found := byID["finding:npm:invalid-package-names"]
	if !found || invalid.Attributes["count"] != "1" {
		t.Fatalf("invalid-names finding = %#v", invalid)
	}
}

func TestExportFallbackNameAndOptionOverrides(t *testing.T) {
	dir := writeWorkspace(t, `{"dependencies": {}}`, "")
	document, err := Export(dir, testOptions())
	if err != nil {
		t.Fatal(err)
	}
	if document.Workspace.Name != "npm-workspace" {
		t.Fatalf("fallback name = %q", document.Workspace.Name)
	}
	options := testOptions()
	options.Name = "Custom"
	options.SuggestedRootName = "custom-root"
	named, err := Export(dir, options)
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
		t.Fatal("missing package.json accepted")
	}
	if _, err := Export(writeWorkspace(t, "{", ""), testOptions()); err == nil {
		t.Fatal("invalid manifest JSON accepted")
	}
	if _, err := Export(writeWorkspace(t, manifestFixture, "{"), testOptions()); err == nil {
		t.Fatal("invalid lock JSON accepted")
	}
	oversizedManifest := strings.Repeat(" ", maxManifestBytes+1)
	if _, err := Export(writeWorkspace(t, oversizedManifest, ""), testOptions()); err == nil {
		t.Fatal("oversized manifest accepted")
	}
	oversizedLock := strings.Repeat(" ", maxLockBytes+1)
	if _, err := Export(writeWorkspace(t, manifestFixture, oversizedLock), testOptions()); err == nil {
		t.Fatal("oversized lock accepted")
	}
}

func TestPackageNameAndLockKeyContracts(t *testing.T) {
	for name, expected := range map[string]bool{
		"react":                  true,
		"@babel/core":            true,
		"Left-Pad":               true,
		"":                       false,
		"bad name":               false,
		"@scope":                 false,
		"@/x":                    false,
		"@scope/@x":              false,
		"quote\"":                false,
		strings.Repeat("a", 215): false,
	} {
		if actual := isPackageName(name); actual != expected {
			t.Fatalf("isPackageName(%q) = %t, want %t", name, actual, expected)
		}
	}
	for key, expected := range map[string]string{
		"node_modules/react":            "react",
		"node_modules/@babel/core":      "@babel/core",
		"node_modules/a/node_modules/b": "b",
		"":                              "",
		"workspaces/local-lib":          "",
		"node_modules/.bin/ignored":     "",
		"node_modules/react/node_modules/loose-envify": "loose-envify",
	} {
		name, ok := lockPackageName(key)
		if expected == "" && ok {
			t.Fatalf("lockPackageName(%q) accepted as %q", key, name)
		}
		if expected != "" && (!ok || name != expected) {
			t.Fatalf("lockPackageName(%q) = %q/%t, want %q", key, name, ok, expected)
		}
	}
}
