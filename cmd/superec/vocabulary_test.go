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

func cliOffRegistryFixture(t *testing.T) string {
	t.Helper()
	document, err := superec.NewWorkspaceDocument(superec.WorkspaceInput{
		Name: "Advisory fixture", SuggestedRootName: "advisory",
	}, superec.Graph{
		Resources: []superec.Resource{
			{ID: "superec:widget:1", Kind: "widget", Name: "Widget"},
			{ID: "superec:service:a", Kind: "service", Name: "Service A"},
		},
		Relationships: []superec.Relationship{
			{From: "superec:service:a", To: "superec:widget:1", Type: "frobnicate", State: "observed"},
		},
	}, superec.BuildOptions{
		CreatedAt: time.Date(2026, 7, 26, 12, 0, 0, 0, time.UTC),
		Generator: superec.Generator{Name: "CLI advisory tests", Version: "0.1.0"},
	})
	if err != nil {
		t.Fatal(err)
	}
	data, err := superec.Marshal(document)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "advisory.superec")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestCLIValidateAdvisory(t *testing.T) {
	clean := cliFixture(t)
	offRegistry := cliOffRegistryFixture(t)

	var stdout, stderr bytes.Buffer
	if code := run([]string{"validate", "--advisory", clean}, strings.NewReader(""), &stdout, &stderr); code != 0 {
		t.Fatalf("code=%d stderr=%s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "SUPEREC advisory: every token is in the core vocabularies") {
		t.Fatalf("clean advisory output missing: %s", stdout.String())
	}

	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"validate", "--advisory", offRegistry}, strings.NewReader(""), &stdout, &stderr); code != 0 {
		t.Fatalf("advisories must not change the exit code: code=%d stderr=%s", code, stderr.String())
	}
	for _, expected := range []string{
		"SUPEREC valid",
		`SUPEREC advisory: resources[1].kind: "widget" is outside the core resource-kinds vocabulary`,
		`SUPEREC advisory: relationships[0].type: "frobnicate" is outside the core relationship-predicates vocabulary`,
	} {
		if !strings.Contains(stdout.String(), expected) {
			t.Fatalf("advisory output missing %q:\n%s", expected, stdout.String())
		}
	}

	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"inspect", "--json", "--advisory", offRegistry}, strings.NewReader(""), &stdout, &stderr); code != 0 {
		t.Fatalf("code=%d stderr=%s", code, stderr.String())
	}
	for _, expected := range []string{`"valid": true`, `"advisories":`, `"vocabulary": "resource-kinds"`, `"token": "widget"`} {
		if !strings.Contains(stdout.String(), expected) {
			t.Fatalf("JSON advisory output missing %q:\n%s", expected, stdout.String())
		}
	}

	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"validate", "--advisory", "-"}, strings.NewReader("{}"), &stdout, &stderr); code != 4 {
		t.Fatalf("invalid document code=%d", code)
	}
}
