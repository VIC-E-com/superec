package golang

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	superec "github.com/VIC-E-com/superec"
)

func TestParseGoModFullSyntax(t *testing.T) {
	module, err := ParseGoMod(`// Module comment.
module example.com/payments

go 1.25

toolchain go1.25.6

require (
	// Leading comment.
	github.com/fsnotify/fsnotify v1.9.0
	github.com/spf13/cobra v1.10.2 // indirect
	golang.org/x/text v0.31.0 // indirect
)

require github.com/single/dep v1.0.0

replace github.com/fsnotify/fsnotify => ../fsnotify
exclude github.com/bad/dep v1.0.0
retract v1.1.0
godebug default=go1.25
`)
	if err != nil {
		t.Fatal(err)
	}
	if module.Path != "example.com/payments" || module.GoVersion != "1.25" || module.Toolchain != "1.25.6" {
		t.Fatalf("module = %#v", module)
	}
	if !module.HasReplace || !module.HasExclude || !module.HasRetract {
		t.Fatalf("directive flags = %#v", module)
	}
	if len(module.Requires) != 4 {
		t.Fatalf("requires = %#v", module.Requires)
	}
	// Sorted by path; indirect flags preserved.
	want := []Requirement{
		{Path: "github.com/fsnotify/fsnotify", Version: "v1.9.0"},
		{Path: "github.com/single/dep", Version: "v1.0.0"},
		{Path: "github.com/spf13/cobra", Version: "v1.10.2", Indirect: true},
		{Path: "golang.org/x/text", Version: "v0.31.0", Indirect: true},
	}
	for index, requirement := range want {
		if module.Requires[index] != requirement {
			t.Fatalf("requires[%d] = %#v, want %#v", index, module.Requires[index], requirement)
		}
	}
}

func TestParseGoModErrors(t *testing.T) {
	for name, input := range map[string]string{
		"empty":             "",
		"missing module":    "go 1.25\n",
		"missing go":        "module example.com/x\n",
		"module args":       "module a b\ngo 1.25\n",
		"bad module path":   "module bad path\ngo 1.25\n",
		"go args":           "module example.com/x\ngo 1 2\n",
		"bad go version":    "module example.com/x\ngo latest\n",
		"bad toolchain":     "module example.com/x\ngo 1.25\ntoolchain 1.25.6\n",
		"single require":    "module example.com/x\ngo 1.25\nrequire github.com/a/b\n",
		"bad require path":  "module example.com/x\ngo 1.25\nrequire ( bad path v1.0.0 )\n",
		"bad require ver":   "module example.com/x\ngo 1.25\nrequire github.com/a/b 1.0.0\n",
		"block fields":      "module example.com/x\ngo 1.25\nrequire (\ngithub.com/a/b v1.0.0 extra\n)\n",
		"unterminated":      "module example.com/x\ngo 1.25\nrequire (\n",
		"unknown directive": "module example.com/x\ngo 1.25\nfrobnicate x\n",
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := ParseGoMod(input); err == nil {
				t.Fatal("invalid go.mod accepted")
			}
		})
	}
}

func exportOptions() Options {
	return Options{
		CreatedAt: time.Date(2026, 7, 26, 12, 0, 0, 0, time.UTC),
		Generator: superec.Generator{Name: "export tests", Version: "0.1.0"},
	}
}

func writeGoMod(t *testing.T, content string, withSum bool) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	if withSum {
		if err := os.WriteFile(filepath.Join(dir, "go.sum"), []byte("github.com/a/b v1.0.0 h1:x=\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestExportBuildsValidDocument(t *testing.T) {
	dir := writeGoMod(t, `module example.com/payments

go 1.25

require (
	github.com/fsnotify/fsnotify v1.9.0
	golang.org/x/text v0.31.0 // indirect
)
`, true)
	document, err := Export(dir, exportOptions())
	if err != nil {
		t.Fatal(err)
	}
	if err := superec.Validate(document); err != nil {
		t.Fatal(err)
	}
	summary := superec.Inspect(document)
	if summary.Resources != 4 || summary.Relationships != 3 || summary.Findings != 0 {
		t.Fatalf("summary = %#v", summary)
	}
	byID := map[string]superec.Resource{}
	for _, resource := range document.Resources {
		byID[resource.ID] = resource
	}
	toolchain := byID[superec.StableID("toolchain", "golang", "go", "1.25")]
	if toolchain.Kind != "toolchain" || toolchain.Version != "1.25" || toolchain.Ecosystem != "golang" {
		t.Fatalf("toolchain = %#v", toolchain)
	}
	indirect := byID[superec.StableID("package", "golang", "golang.org/x/text", "v0.31.0")]
	if indirect.Ecosystem != "golang" || indirect.Identifiers[0].Value != "pkg:golang/golang.org/x/text@v0.31.0" {
		t.Fatalf("indirect package = %#v", indirect)
	}
	edges := map[string]superec.Relationship{}
	for _, relationship := range document.Relationships {
		edges[relationship.To] = relationship
	}
	if edges[superec.StableID("package", "golang", "golang.org/x/text", "v0.31.0")].State != "inherited" {
		t.Fatalf("indirect edge = %#v", edges)
	}
	direct := edges[superec.StableID("package", "golang", "github.com/fsnotify/fsnotify", "v1.9.0")]
	if direct.State != "resolved" || direct.Attributes["indirect"] != "false" ||
		direct.Attributes["pinned-version"] != "v1.9.0" || len(direct.Evidence) != 2 ||
		direct.Evidence[1].Kind != "lockfile" {
		t.Fatalf("direct edge = %#v", direct)
	}
	if document.Workspace.Name != "example.com/payments" || document.Workspace.Root.SuggestedName != "payments" {
		t.Fatalf("workspace = %#v", document.Workspace)
	}

	// Determinism: identical inputs produce identical documents.
	again, err := Export(dir, exportOptions())
	if err != nil {
		t.Fatal(err)
	}
	if again.Integrity.Digest != document.Integrity.Digest {
		t.Fatal("export is not deterministic")
	}
}

func TestExportWithoutGoSumAndWithReplace(t *testing.T) {
	dir := writeGoMod(t, "module example.com/x\n\ngo 1.25\n\nreplace github.com/a/b => ../b\n", false)
	document, err := Export(dir, Options{
		Name:      "Custom",
		CreatedAt: time.Date(2026, 7, 26, 12, 0, 0, 0, time.UTC),
		Generator: superec.Generator{Name: "export tests", Version: "0.1.0"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if document.Workspace.Name != "Custom" {
		t.Fatalf("name = %q", document.Workspace.Name)
	}
	if len(document.Findings) != 1 || document.Findings[0].Category != "unsupported-format" ||
		document.Findings[0].Attributes["directives"] != "replace" {
		t.Fatalf("findings = %#v", document.Findings)
	}
	for _, relationship := range document.Relationships {
		if len(relationship.Evidence) != 1 || relationship.Evidence[0].Source != "go.mod" {
			t.Fatalf("evidence without go.sum = %#v", relationship.Evidence)
		}
	}
	advisories, err := superec.VocabularyAdvisories(document)
	if err != nil {
		t.Fatal(err)
	}
	if len(advisories) != 0 {
		t.Fatalf("export is off-registry: %#v", advisories)
	}
}

func TestExportErrors(t *testing.T) {
	if _, err := Export("missing-dir", exportOptions()); err == nil {
		t.Fatal("missing directory accepted")
	}
	file := writeGoMod(t, "module example.com/x\ngo 1.25\n", false)
	if _, err := Export(filepath.Join(file, "go.mod"), exportOptions()); err == nil {
		t.Fatal("file as root accepted")
	}
	if _, err := Export(t.TempDir(), exportOptions()); err == nil {
		t.Fatal("missing go.mod accepted")
	}
	bad := writeGoMod(t, "module example.com/x\ngo 1.25\nfrobnicate x\n", false)
	if _, err := Export(bad, exportOptions()); err == nil || !strings.Contains(err.Error(), "go.mod:3") {
		t.Fatalf("malformed go.mod error = %v", err)
	}
	if _, err := Export(file, Options{}); err == nil {
		t.Fatal("zero creation time accepted")
	}
	if _, err := Export(file, Options{
		CreatedAt: time.Date(2026, 7, 26, 12, 0, 0, 0, time.UTC),
	}); err == nil {
		t.Fatal("empty generator accepted")
	}
}
