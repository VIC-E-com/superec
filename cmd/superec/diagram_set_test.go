package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	superec "github.com/VIC-E-com/superec"
)

func TestCLIDiagramSetWritesNavigableAtomicAtlas(t *testing.T) {
	input := cliFixture(t)
	output := filepath.Join(t.TempDir(), "architecture.superec-diagrams")
	var stdout, stderr bytes.Buffer
	code := run([]string{"diagram-set", "--output", output, "--report-json", input}, strings.NewReader(""), &stdout, &stderr)
	if code != 0 {
		t.Fatalf("code=%d stderr=%s", code, stderr.String())
	}
	var report struct {
		ReportFormat      string `json:"reportFormat"`
		Pages             int    `json:"pages"`
		AllFactsAccounted bool   `json:"allFactsAccounted"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &report); err != nil {
		t.Fatal(err)
	}
	if report.ReportFormat != superec.DiagramSetManifestFormat || report.Pages < 1 || !report.AllFactsAccounted {
		t.Fatalf("unexpected report: %+v", report)
	}
	for _, name := range []string{"manifest.json", "index.mmd"} {
		if info, err := os.Stat(filepath.Join(output, name)); err != nil || !info.Mode().IsRegular() {
			t.Fatalf("missing atlas file %s: %v", name, err)
		}
	}
}

func TestCLIDiagramSetRejectsUnsafeAndStaleOutputs(t *testing.T) {
	input := cliFixture(t)
	var stdout, stderr bytes.Buffer
	if code := run([]string{"diagram-set", input}, strings.NewReader(""), &stdout, &stderr); code != 2 {
		t.Fatalf("missing output code=%d stderr=%s", code, stderr.String())
	}
	output := filepath.Join(t.TempDir(), "atlas")
	if err := os.Mkdir(output, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(output, "stale.mmd"), []byte("stale"), 0o600); err != nil {
		t.Fatal(err)
	}
	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"diagram-set", "--output", output, input}, strings.NewReader(""), &stdout, &stderr); code != 1 {
		t.Fatalf("stale output code=%d stderr=%s", code, stderr.String())
	}
	if !strings.Contains(stderr.String(), "must be empty") {
		t.Fatalf("missing stale-output diagnostic: %s", stderr.String())
	}
}
