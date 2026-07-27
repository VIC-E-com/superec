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

func cliContextFixture(t *testing.T) string {
	t.Helper()
	document, err := superec.NewWorkspaceDocument(superec.WorkspaceInput{
		Name: "Context CLI fixture", SuggestedRootName: "context-fixture",
	}, superec.Graph{
		Resources: []superec.Resource{
			{ID: "superec:service:a", Kind: "service", Name: "Service A"},
			{ID: "superec:service:b", Kind: "service", Name: "Service B"},
		},
		Relationships: []superec.Relationship{
			{From: "superec:service:a", To: "superec:service:b", Type: "depends-on", State: "observed"},
		},
	}, superec.BuildOptions{
		CreatedAt: time.Date(2026, 7, 26, 12, 0, 0, 0, time.UTC),
		Generator: superec.Generator{Name: "CLI context tests", Version: "0.1.0"},
	})
	if err != nil {
		t.Fatal(err)
	}
	data, err := superec.Marshal(document)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "context-fixture.superec")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestCLIContextMarkdownJSONAndStdin(t *testing.T) {
	path := cliContextFixture(t)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for name, testCase := range map[string]struct {
		args  []string
		stdin []byte
		want  string
	}{
		"markdown file":   {[]string{"context", path}, nil, "<!-- superec-context-pack/0 | source: sha256:"},
		"markdown stdin":  {[]string{"context", "-"}, data, "# SUPEREC context pack: \"Context CLI fixture\" workspace"},
		"json":            {[]string{"context", "--format", "json", path}, nil, `"packFormat":"superec-context-pack/0"`},
		"focus and depth": {[]string{"context", "--focus", "superec:service:a", "--depth", "1", path}, nil, `"Service B"`},
		"include":         {[]string{"context", "--include", "findings", path}, nil, "## Resources"},
		"include dedupe":  {[]string{"context", "--include", "workspace,workspace", path}, nil, "## Workspace"},
		"include blank":   {[]string{"context", "--include", " ", path}, nil, "## Workspace"},
		"budget":          {[]string{"context", "--budget-bytes", "65536", path}, nil, "## Resources"},
	} {
		t.Run(name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			stdin := bytes.NewReader(testCase.stdin)
			if code := run(testCase.args, stdin, &stdout, &stderr); code != 0 {
				t.Fatalf("code=%d stderr=%s", code, stderr.String())
			}
			if !strings.Contains(stdout.String(), testCase.want) {
				t.Fatalf("stdout missing %q:\n%s", testCase.want, stdout.String())
			}
		})
	}
}

func TestCLIContextFileOutputAndReport(t *testing.T) {
	path := cliContextFixture(t)
	output := filepath.Join(t.TempDir(), "pack.md")
	var stdout, stderr bytes.Buffer
	if code := run([]string{"context", "--output", output, path}, strings.NewReader(""), &stdout, &stderr); code != 0 {
		t.Fatalf("code=%d stderr=%s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "SUPEREC context pack written: ") {
		t.Fatalf("stdout=%q", stdout.String())
	}
	data, err := os.ReadFile(output)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "<!-- superec-context-pack/0") {
		t.Fatalf("output file is not a context pack:\n%s", data)
	}

	stdout.Reset()
	stderr.Reset()
	reportOutput := filepath.Join(t.TempDir(), "pack.json")
	code := run([]string{"context", "--format", "json", "--output", reportOutput, "--report-json", path}, strings.NewReader(""), &stdout, &stderr)
	if code != 0 {
		t.Fatalf("code=%d stderr=%s", code, stderr.String())
	}
	for _, expected := range []string{`"reportFormat":"superec-context-report/0"`, `"format":"json"`, `"allFactsAccounted":true`, `"output":"`} {
		if !strings.Contains(stdout.String(), expected) {
			t.Fatalf("report missing %q: %s", expected, stdout.String())
		}
	}
}

func TestCLIContextUsageAndInputErrors(t *testing.T) {
	path := cliContextFixture(t)
	for name, testCase := range map[string]struct {
		args  []string
		stdin string
		code  int
	}{
		"no input":           {[]string{"context"}, "", 2},
		"two inputs":         {[]string{"context", path, path}, "", 2},
		"report on stdout":   {[]string{"context", "--report-json", path}, "", 2},
		"unknown section":    {[]string{"context", "--include", "graph", path}, "", 2},
		"empty focus":        {[]string{"context", "--focus", " ", path}, "", 2},
		"unknown flag":       {[]string{"context", "--nope", path}, "", 2},
		"same input output":  {[]string{"context", "--output", path, path}, "", 1},
		"missing input":      {[]string{"context", path + ".missing"}, "", 1},
		"invalid document":   {[]string{"context", "-"}, "{}", 4},
		"unknown format":     {[]string{"context", "--format", "yaml", path}, "", 4},
		"budget too small":   {[]string{"context", "--budget-bytes", "10", path}, "", 4},
		"negative depth":     {[]string{"context", "--depth", "-2", path}, "", 4},
		"focus unknown node": {[]string{"context", "--focus", "superec:service:missing", path}, "", 4},
	} {
		t.Run(name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			if code := run(testCase.args, strings.NewReader(testCase.stdin), &stdout, &stderr); code != testCase.code {
				t.Fatalf("code=%d want=%d stdout=%s stderr=%s", code, testCase.code, stdout.String(), stderr.String())
			}
		})
	}
}

func TestCLIContextProtectsInputAndDetectsShortWrites(t *testing.T) {
	path := cliContextFixture(t)
	original, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	if code := run([]string{"context", "--output", path, path}, strings.NewReader(""), &stdout, &stderr); code != 1 {
		t.Fatalf("same input/output code=%d stderr=%s", code, stderr.String())
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(original, after) {
		t.Fatal("context command overwrote its SUPEREC input")
	}

	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"context", "--output", "-", path}, strings.NewReader(""), shortWriter{}, &stderr); code != 1 {
		t.Fatalf("short-write code=%d stderr=%s", code, stderr.String())
	}
	if !strings.Contains(stderr.String(), "short write") {
		t.Fatalf("short write diagnostic missing: %s", stderr.String())
	}
}

func TestParseContextSectionsAndFocusFlag(t *testing.T) {
	sections, err := parseContextSections("relationships, findings")
	if err != nil {
		t.Fatal(err)
	}
	if len(sections) != 2 || sections[0] != superec.ContextSectionRelationships || sections[1] != superec.ContextSectionFindings {
		t.Fatalf("sections = %#v", sections)
	}
	if _, err := parseContextSections("workspace,nope"); err == nil {
		t.Fatal("unknown section accepted")
	}
	var focus focusListFlag
	if err := focus.Set("  superec:service:a  "); err != nil {
		t.Fatal(err)
	}
	if err := focus.Set("superec:service:b"); err != nil {
		t.Fatal(err)
	}
	if focus.String() != "superec:service:a,superec:service:b" {
		t.Fatalf("focus = %q", focus.String())
	}
	if err := focus.Set(""); err == nil {
		t.Fatal("empty focus accepted")
	}
}
