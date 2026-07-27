package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	superec "github.com/VIC-E-com/superec"
)

func cliFixture(t *testing.T) string {
	t.Helper()
	document, err := superec.NewWorkspaceDocument(superec.WorkspaceInput{
		Name: "CLI fixture", SuggestedRootName: "fixture",
	}, superec.Graph{}, superec.BuildOptions{
		CreatedAt: time.Date(2026, 7, 25, 12, 0, 0, 0, time.UTC),
		Generator: superec.Generator{Name: "CLI tests", Version: "0.1.0"},
	})
	if err != nil {
		t.Fatal(err)
	}
	data, err := superec.Marshal(document)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "fixture.superec")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestCLIHelpVersionValidateInspectCanonicalize(t *testing.T) {
	path := cliFixture(t)
	for name, testCase := range map[string]struct {
		args []string
		want string
	}{
		"help":      {[]string{"help"}, "SUPEREC reference CLI"},
		"version":   {[]string{"version", "--json"}, `"specVersion":"0.1.0"`},
		"validate":  {[]string{"validate", path}, "SUPEREC valid"},
		"inspect":   {[]string{"inspect", "--json", path}, `"workspaceName": "CLI fixture"`},
		"diagram":   {[]string{"diagram", path}, "flowchart LR"},
		"canonical": {[]string{"canonicalize", path}, `{"capabilities":`},
	} {
		t.Run(name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			if code := run(testCase.args, strings.NewReader(""), &stdout, &stderr); code != 0 {
				t.Fatalf("code=%d stderr=%s", code, stderr.String())
			}
			if !strings.Contains(stdout.String(), testCase.want) {
				t.Fatalf("stdout=%q want %q", stdout.String(), testCase.want)
			}
		})
	}
}

func TestCLIPipelineFileOutputAndErrors(t *testing.T) {
	path := cliFixture(t)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	output := filepath.Join(t.TempDir(), "canonical.json")
	var stdout, stderr bytes.Buffer
	if code := run([]string{"canonicalize", "--output", output, "-"}, bytes.NewReader(data), &stdout, &stderr); code != 0 {
		t.Fatalf("code=%d stderr=%s", code, stderr.String())
	}
	if _, err := os.Stat(output); err != nil {
		t.Fatal(err)
	}
	for name, testCase := range map[string]struct {
		args []string
		code int
	}{
		"unknown":              {[]string{"unknown"}, 2},
		"validate usage":       {[]string{"validate"}, 2},
		"invalid":              {[]string{"validate", "-"}, 4},
		"inspect invalid json": {[]string{"inspect", "--json", "-"}, 4},
		"canonical usage":      {[]string{"canonicalize"}, 2},
		"diagram usage":        {[]string{"diagram"}, 2},
		"diagram format":       {[]string{"diagram", "--format", "graphviz", path}, 4},
		"version usage":        {[]string{"version", "extra"}, 2},
	} {
		t.Run(name, func(t *testing.T) {
			stdout.Reset()
			stderr.Reset()
			if code := run(testCase.args, strings.NewReader("{}"), &stdout, &stderr); code != testCase.code {
				t.Fatalf("code=%d want=%d stdout=%s stderr=%s", code, testCase.code, stdout.String(), stderr.String())
			}
		})
	}
}

func TestWriteAtomicSafetyAndFallback(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "out.txt")
	if err := writeAtomic(path, []byte("one")); err != nil {
		t.Fatal(err)
	}
	if err := writeAtomic(path, []byte("two")); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != "two" {
		t.Fatalf("data=%q err=%v", data, err)
	}
	if fallback("", "fallback") != "fallback" || fallback("value", "fallback") != "value" {
		t.Fatal("fallback behavior changed")
	}
	if err := writeAtomic("", nil); err == nil {
		t.Fatal("empty output accepted")
	}
}

func TestCLIDiagramProtectsInputAndDetectsShortWrites(t *testing.T) {
	path := cliFixture(t)
	original, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	var stdout, stderr bytes.Buffer
	if code := run([]string{"diagram", "--output", path, path}, strings.NewReader(""), &stdout, &stderr); code != 1 {
		t.Fatalf("same input/output code=%d stderr=%s", code, stderr.String())
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(original, after) {
		t.Fatal("diagram command overwrote its SUPEREC input")
	}

	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"diagram", "--output", "-", path}, strings.NewReader(""), shortWriter{}, &stderr); code != 1 {
		t.Fatalf("short-write code=%d stderr=%s", code, stderr.String())
	}
	if !strings.Contains(stderr.String(), "short write") {
		t.Fatalf("short write diagnostic missing: %s", stderr.String())
	}
}

func TestCLIDiagramMachineReport(t *testing.T) {
	path := cliFixture(t)
	output := filepath.Join(t.TempDir(), "architecture.mmd")
	var stdout, stderr bytes.Buffer
	code := run([]string{"diagram", "--detail", "overview", "--output", output, "--report-json", path}, strings.NewReader(""), &stdout, &stderr)
	if code != 0 {
		t.Fatalf("report code=%d stderr=%s", code, stderr.String())
	}
	for _, expected := range []string{`"reportFormat":"superec-diagram-report/0"`, `"producedDetail":"overview"`, `"allFactsAccounted":true`, `"output":"`} {
		if !strings.Contains(stdout.String(), expected) {
			t.Fatalf("machine report missing %q: %s", expected, stdout.String())
		}
	}
	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"diagram", "--report-json", path}, strings.NewReader(""), &stdout, &stderr); code != 2 {
		t.Fatalf("ambiguous report code=%d stderr=%s", code, stderr.String())
	}
}

type shortWriter struct{}

func (shortWriter) Write(_ []byte) (int, error) { return 0, nil }
