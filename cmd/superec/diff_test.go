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

func cliDiffFixtures(t *testing.T) (string, string) {
	t.Helper()
	build := func(mutate func(*superec.Graph)) string {
		graph := superec.Graph{
			Resources: []superec.Resource{
				{ID: "superec:service:a", Kind: "service", Name: "Service A"},
				{ID: "superec:service:b", Kind: "service", Name: "Service B"},
			},
			Relationships: []superec.Relationship{
				{From: "superec:service:a", To: "superec:service:b", Type: "depends-on", State: "declared"},
			},
			Findings: []superec.Finding{
				{ID: "finding:f1", Category: "missing-lock-coverage", Severity: "medium", Status: "open",
					Confidence: "high", Title: "Unlocked", Subjects: []string{"superec:service:a"}},
			},
		}
		if mutate != nil {
			mutate(&graph)
		}
		document, err := superec.NewWorkspaceDocument(superec.WorkspaceInput{
			Name: "Diff fixture", SuggestedRootName: "diff",
		}, graph, superec.BuildOptions{
			CreatedAt: time.Date(2026, 7, 26, 12, 0, 0, 0, time.UTC),
			Generator: superec.Generator{Name: "CLI diff tests", Version: "0.1.0"},
		})
		if err != nil {
			t.Fatal(err)
		}
		data, err := superec.Marshal(document)
		if err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(t.TempDir(), "diff.superec")
		if err := os.WriteFile(path, data, 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	oldPath := build(nil)
	newPath := build(func(graph *superec.Graph) {
		graph.Resources[0].Name = "Service A2"
		graph.Resources = append(graph.Resources, superec.Resource{ID: "superec:service:c", Kind: "service", Name: "Service C"})
		graph.Relationships[0].State = "resolved"
		graph.Relationships = append(graph.Relationships,
			superec.Relationship{From: "superec:service:c", To: "superec:service:a", Type: "calls", State: "desired"})
		graph.Findings[0].Status = "resolved"
	})
	return oldPath, newPath
}

func TestCLIDiffHumanAndJSON(t *testing.T) {
	oldPath, newPath := cliDiffFixtures(t)
	var stdout, stderr bytes.Buffer
	if code := run([]string{"diff", oldPath, newPath}, strings.NewReader(""), &stdout, &stderr); code != 0 {
		t.Fatalf("code=%d stderr=%s", code, stderr.String())
	}
	for _, expected := range []string{
		"SUPEREC diff · 5 changes · old sha256:",
		"resources: +1 -0 ~1",
		"relationships: +1 -0 ~0 state-transitions 1",
		"findings: +0 -0 ~1",
		`+ resource superec:service:c (service) "Service C"`,
		"~ resource superec:service:a fields name",
		"+ relationship superec:service:c -[calls]-> superec:service:a",
		`state "declared" -> "resolved"`,
		`~ finding finding:f1 fields status`,
	} {
		if !strings.Contains(stdout.String(), expected) {
			t.Fatalf("stdout missing %q:\n%s", expected, stdout.String())
		}
	}

	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"diff", "--json", oldPath, newPath}, strings.NewReader(""), &stdout, &stderr); code != 0 {
		t.Fatalf("code=%d stderr=%s", code, stderr.String())
	}
	for _, expected := range []string{
		`"reportFormat":"superec-diff-report/0"`, `"identicalDigests":false`,
		`"event":"relationship-state-transition"`, `"oldState":"declared"`, `"newState":"resolved"`,
		`"totalChanges":5`, `"untrustedName":"Service C"`,
	} {
		if !strings.Contains(stdout.String(), expected) {
			t.Fatalf("JSON missing %q:\n%s", expected, stdout.String())
		}
	}

	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"diff", oldPath, oldPath}, strings.NewReader(""), &stdout, &stderr); code != 0 {
		t.Fatalf("self diff code=%d", code)
	}
	if !strings.Contains(stdout.String(), "identical digests") || !strings.Contains(stdout.String(), "· 0 changes ·") {
		t.Fatalf("self diff output:\n%s", stdout.String())
	}

	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"diff", "--kinds", "findings,findings", oldPath, newPath}, strings.NewReader(""), &stdout, &stderr); code != 0 {
		t.Fatalf("kinds code=%d stderr=%s", code, stderr.String())
	}
	if strings.Contains(stdout.String(), "~ resource") || !strings.Contains(stdout.String(), "~ finding finding:f1") {
		t.Fatalf("kinds filter output:\n%s", stdout.String())
	}
}

func TestCLIDiffUsageAndInputErrors(t *testing.T) {
	oldPath, newPath := cliDiffFixtures(t)
	for name, testCase := range map[string]struct {
		args  []string
		stdin string
		code  int
	}{
		"one file":        {[]string{"diff", oldPath}, "", 2},
		"three files":     {[]string{"diff", oldPath, newPath, oldPath}, "", 2},
		"both stdin":      {[]string{"diff", "-", "-"}, "", 2},
		"unknown section": {[]string{"diff", "--kinds", "workspace", oldPath, newPath}, "", 2},
		"missing old":     {[]string{"diff", oldPath + ".missing", newPath}, "", 1},
		"missing new":     {[]string{"diff", oldPath, newPath + ".missing"}, "", 1},
		"invalid old":     {[]string{"diff", "-", newPath}, "{}", 4},
		"invalid new":     {[]string{"diff", oldPath, "-"}, "{}", 4},
	} {
		t.Run(name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			if code := run(testCase.args, strings.NewReader(testCase.stdin), &stdout, &stderr); code != testCase.code {
				t.Fatalf("code=%d want=%d stdout=%s stderr=%s", code, testCase.code, stdout.String(), stderr.String())
			}
		})
	}
}
