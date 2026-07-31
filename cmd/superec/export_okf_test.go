package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	superec "github.com/VIC-E-com/superec"
)

func okfTempDir(t *testing.T) string {
	t.Helper()
	directory := t.TempDir()
	t.Cleanup(func() {
		var err error
		for attempt := 1; attempt <= 10; attempt++ {
			if err = os.RemoveAll(directory); err == nil {
				return
			}
			time.Sleep(time.Duration(attempt) * 10 * time.Millisecond)
		}
		t.Errorf("remove OKF temporary directory after retries: %v", err)
	})
	return directory
}

func okfCLIFixture(t *testing.T) (string, []byte) {
	t.Helper()
	document, err := superec.NewWorkspaceDocument(superec.WorkspaceInput{
		Name: "OKF CLI fixture", SuggestedRootName: "okf-cli",
	}, superec.Graph{
		Resources: []superec.Resource{
			{ID: "superec:service:a", Kind: "service", Name: "Service A"},
			{ID: "superec:service:b", Kind: "service", Name: "Service B"},
		},
		Relationships: []superec.Relationship{{
			From: "superec:service:a", To: "superec:service:b", Type: "depends-on", State: "declared",
			Evidence: []superec.Evidence{{Source: "services/a.yaml", Confidence: "high"}},
		}},
		Findings: []superec.Finding{{
			ID: "finding:f1", Category: "drift", Severity: "medium", Status: "open",
			Confidence: "high", Title: "Drift", Subjects: []string{"superec:service:a"},
		}},
	}, superec.BuildOptions{
		CreatedAt: time.Date(2026, 7, 27, 11, 0, 0, 0, time.UTC),
		Generator: superec.Generator{Name: "CLI OKF tests", Version: "0.1.0"},
	})
	if err != nil {
		t.Fatal(err)
	}
	data, err := superec.Marshal(document)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(okfTempDir(t), "okf.superec")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	return path, data
}

func TestCLIExportOKFWritesBundleAndReport(t *testing.T) {
	input, data := okfCLIFixture(t)
	bundle := filepath.Join(okfTempDir(t), "bundle")
	var stdout, stderr bytes.Buffer
	if code := run([]string{"export", "okf", "--output", bundle, input}, strings.NewReader(""), &stdout, &stderr); code != 0 {
		t.Fatalf("code=%d stderr=%s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "OKF bundle written: "+bundle) {
		t.Fatalf("stdout = %s", stdout.String())
	}
	root, err := os.ReadFile(filepath.Join(bundle, "index.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(root, []byte("okf_version: \"0.2\"")) {
		t.Fatalf("root index = %s", root)
	}
	if _, err := os.Stat(filepath.Join(bundle, "resources", "service", "superec-service-a.md")); err != nil {
		t.Fatal(err)
	}

	reportBundle := filepath.Join(okfTempDir(t), "bundle-report")
	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"export", "okf", "--output", reportBundle, "--report-json", "-"},
		bytes.NewReader(data), &stdout, &stderr); code != 0 {
		t.Fatalf("code=%d stderr=%s", code, stderr.String())
	}
	var report struct {
		ReportFormat string `json:"reportFormat"`
		Files        int    `json:"files"`
		Output       string `json:"output"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &report); err != nil {
		t.Fatalf("report JSON: %v: %s", err, stdout.String())
	}
	if report.ReportFormat != superec.OKFReportFormat || report.Files == 0 || report.Output != reportBundle {
		t.Fatalf("report = %#v", report)
	}
}

func TestCLIExportOKFUsageAndFailures(t *testing.T) {
	input, _ := okfCLIFixture(t)
	cases := []struct {
		name string
		args []string
		code int
		want string
	}{
		{"no target", []string{"export"}, 2, "a target is required"},
		{"unknown target", []string{"export", "rust"}, 2, "unsupported target"},
		{"missing file", []string{"export", "okf", "--output", filepath.Join(okfTempDir(t), "b")}, 2, "exactly one FILE"},
		{"extra args", []string{"export", "okf", "--output", filepath.Join(okfTempDir(t), "b"), input, "extra"}, 2, "exactly one FILE"},
		{"missing output", []string{"export", "okf", input}, 2, "--output DIR is required"},
		{"stream output", []string{"export", "okf", "--output", "-", input}, 2, "--output DIR is required"},
		{"bad flag", []string{"export", "okf", "--nope", input}, 2, "flag provided but not defined"},
		{"absent input", []string{"export", "okf", "--output", filepath.Join(okfTempDir(t), "b"), filepath.Join(okfTempDir(t), "absent.superec")}, 1, "superec export okf:"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			if code := run(testCase.args, strings.NewReader(""), &stdout, &stderr); code != testCase.code {
				t.Fatalf("code=%d stderr=%s", code, stderr.String())
			}
			if !strings.Contains(stderr.String(), testCase.want) {
				t.Fatalf("stderr missing %q: %s", testCase.want, stderr.String())
			}
		})
	}

	var stdout, stderr bytes.Buffer
	if code := run([]string{"export", "okf", "--help"}, strings.NewReader(""), &stdout, &stderr); code != 0 {
		t.Fatalf("help code=%d", code)
	}

	invalid := filepath.Join(okfTempDir(t), "invalid.superec")
	if err := os.WriteFile(invalid, []byte(`{"format":"nope"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"export", "okf", "--output", filepath.Join(okfTempDir(t), "b"), invalid},
		strings.NewReader(""), &stdout, &stderr); code != 4 {
		t.Fatalf("invalid document code=%d stderr=%s", code, stderr.String())
	}

	occupied := okfTempDir(t)
	if err := os.WriteFile(filepath.Join(occupied, "existing.txt"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"export", "okf", "--output", occupied, input}, strings.NewReader(""), &stdout, &stderr); code != 1 {
		t.Fatalf("occupied dir code=%d stderr=%s", code, stderr.String())
	}
	if !strings.Contains(stderr.String(), "must be empty") {
		t.Fatalf("stderr = %s", stderr.String())
	}

	file := filepath.Join(okfTempDir(t), "not-a-dir")
	if err := os.WriteFile(file, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"export", "okf", "--output", file, input}, strings.NewReader(""), &stdout, &stderr); code != 1 {
		t.Fatalf("file target code=%d stderr=%s", code, stderr.String())
	}
	if !strings.Contains(stderr.String(), "must be a directory") {
		t.Fatalf("stderr = %s", stderr.String())
	}
}

func TestWriteBundleAndSafeBundlePathContracts(t *testing.T) {
	for _, path := range []string{"", "/abs.md", `a\b.md`, "a/../b.md", "./a.md", "a//b.md", ".."} {
		if err := safeBundlePath(path); err == nil {
			t.Fatalf("safeBundlePath(%q) accepted", path)
		}
	}
	if err := safeBundlePath("resources/service/a.md"); err != nil {
		t.Fatal(err)
	}
	if err := writeBundle("  ", nil); err == nil {
		t.Fatal("blank directory accepted")
	}
	if err := writeBundle(filepath.Join(okfTempDir(t), "b"), []superec.OKFFile{{Path: "../evil.md", Data: []byte("x")}}); err == nil {
		t.Fatal("traversal path accepted")
	}
	if err := writeBundle("bundle\x00dir", nil); err == nil {
		t.Fatal("unstatable directory accepted")
	}
}
