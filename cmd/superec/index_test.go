package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	superec "github.com/VIC-E-com/superec"
)

func indexCLIFixture(t *testing.T) (string, *superec.Document) {
	t.Helper()
	document, err := superec.NewWorkspaceDocument(superec.WorkspaceInput{
		Name: "Index CLI fixture", SuggestedRootName: "index-cli",
	}, superec.Graph{
		Resources: []superec.Resource{
			{ID: "superec:service:a", Kind: "service", Name: "Service A"},
			{ID: "superec:service:b", Kind: "service", Name: "Service B"},
		},
	}, superec.BuildOptions{
		CreatedAt: time.Date(2026, 7, 27, 13, 0, 0, 0, time.UTC),
		Generator: superec.Generator{Name: "CLI index tests", Version: "0.1.0"},
	})
	if err != nil {
		t.Fatal(err)
	}
	data, err := superec.Marshal(document)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "index.superec")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	return path, document
}

func writeIndexSidecar(t *testing.T, document *superec.Document, mutate func(*superec.IndexManifest)) string {
	t.Helper()
	plan, err := superec.BuildIndexPlan(document)
	if err != nil {
		t.Fatal(err)
	}
	directory := t.TempDir()
	payload := []byte("payload-bytes")
	if err := os.WriteFile(filepath.Join(directory, "embeddings-001.f32"), payload, 0o600); err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256(payload)
	manifest := superec.IndexManifest{
		Index:        superec.IndexManifestFormat,
		SourceDigest: plan.SourceDigest,
		Embedder:     superec.IndexEmbedder{Name: "example-embedder"},
		Files: []superec.IndexFileDigest{{
			Name: "embeddings-001.f32", Digest: "sha256:" + hex.EncodeToString(digest[:]),
		}},
	}
	for _, entry := range plan.Entries {
		manifest.Entries = append(manifest.Entries, superec.IndexManifestEntry{
			ResourceID: entry.ResourceID, ContentHash: entry.ContentHash, File: "embeddings-001.f32",
		})
	}
	if mutate != nil {
		mutate(&manifest)
	}
	data, err := json.Marshal(manifest)
	if err != nil {
		t.Fatal(err)
	}
	manifestPath := filepath.Join(directory, "manifest.json")
	if err := os.WriteFile(manifestPath, data, 0o600); err != nil {
		t.Fatal(err)
	}
	return manifestPath
}

func TestCLIIndexPlanOutputs(t *testing.T) {
	input, document := indexCLIFixture(t)
	var stdout, stderr bytes.Buffer
	if code := run([]string{"index", "plan", input}, strings.NewReader(""), &stdout, &stderr); code != 0 {
		t.Fatalf("code=%d stderr=%s", code, stderr.String())
	}
	var plan superec.IndexPlan
	if err := json.Unmarshal(stdout.Bytes(), &plan); err != nil {
		t.Fatalf("plan JSON: %v", err)
	}
	if plan.PlanFormat != superec.IndexPlanFormat || plan.SourceDigest != document.Integrity.Digest ||
		len(plan.Entries) != len(document.Resources) {
		t.Fatalf("plan = %#v", plan)
	}
	stdout.Reset()
	stderr.Reset()
	output := filepath.Join(t.TempDir(), "plan.json")
	if code := run([]string{"index", "plan", "--output", output, input}, strings.NewReader(""), &stdout, &stderr); code != 0 {
		t.Fatalf("code=%d stderr=%s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "SUPEREC index plan written: "+output) {
		t.Fatalf("stdout = %s", stdout.String())
	}
	if _, err := os.Stat(output); err != nil {
		t.Fatal(err)
	}
}

func TestCLIIndexVerifyFreshStaleAndFileChecks(t *testing.T) {
	input, document := indexCLIFixture(t)
	fresh := writeIndexSidecar(t, document, nil)
	var stdout, stderr bytes.Buffer
	if code := run([]string{"index", "verify", "--manifest", fresh, input}, strings.NewReader(""), &stdout, &stderr); code != 0 {
		t.Fatalf("code=%d stderr=%s stdout=%s", code, stderr.String(), stdout.String())
	}
	if !strings.Contains(stdout.String(), "index is FRESH") {
		t.Fatalf("stdout = %s", stdout.String())
	}

	stale := writeIndexSidecar(t, document, func(manifest *superec.IndexManifest) {
		manifest.Entries[0].ContentHash = "sha256:" + strings.Repeat("0", 64)
	})
	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"index", "verify", "--manifest", stale, input}, strings.NewReader(""), &stdout, &stderr); code != 1 {
		t.Fatalf("stale code=%d stdout=%s", code, stdout.String())
	}
	if !strings.Contains(stdout.String(), "index is STALE") {
		t.Fatalf("stdout = %s", stdout.String())
	}

	badFiles := writeIndexSidecar(t, document, func(manifest *superec.IndexManifest) {
		manifest.Files = append(manifest.Files,
			superec.IndexFileDigest{Name: "../escape.f32", Digest: "sha256:" + strings.Repeat("0", 64)},
			superec.IndexFileDigest{Name: "missing.f32", Digest: "sha256:" + strings.Repeat("0", 64)},
			superec.IndexFileDigest{Name: "embeddings-001.f32", Digest: "sha256:" + strings.Repeat("0", 64)},
			superec.IndexFileDigest{Name: "embeddings-001.f32", Digest: "md5:00"},
		)
	})
	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"index", "verify", "--json", "--manifest", badFiles, input}, strings.NewReader(""), &stdout, &stderr); code != 1 {
		t.Fatalf("bad files code=%d stdout=%s", code, stdout.String())
	}
	var report struct {
		Fresh      bool `json:"fresh"`
		Valid      bool `json:"valid"`
		FileChecks []struct {
			Name   string `json:"name"`
			OK     bool   `json:"ok"`
			Detail string `json:"detail"`
		} `json:"fileChecks"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &report); err != nil {
		t.Fatalf("report JSON: %v: %s", err, stdout.String())
	}
	if report.Fresh || !report.Valid || len(report.FileChecks) != 5 {
		t.Fatalf("report = %#v", report)
	}
	details := map[string]string{}
	okCount := 0
	for _, check := range report.FileChecks {
		if check.OK {
			okCount++
			continue
		}
		details[check.Detail] = check.Name
	}
	if okCount != 1 {
		t.Fatalf("expected exactly one passing file check: %#v", report.FileChecks)
	}
	for _, expected := range []string{"unsafe file name", "unsupported digest; want sha256:<hex>"} {
		if _, found := details[expected]; !found {
			t.Fatalf("missing file-check detail %q: %#v", details, report.FileChecks)
		}
	}
	mismatches, notFound := 0, 0
	for detail := range details {
		if strings.Contains(detail, "digest mismatch") {
			mismatches++
		}
		if strings.Contains(detail, "missing.f32") {
			notFound++
		}
	}
	if mismatches != 1 || notFound != 1 {
		t.Fatalf("file check details = %#v", details)
	}
}

func TestCLIIndexUsageAndFailures(t *testing.T) {
	input, document := indexCLIFixture(t)
	manifest := writeIndexSidecar(t, document, nil)
	cases := []struct {
		name string
		args []string
		code int
		want string
	}{
		{"no subcommand", []string{"index"}, 2, "a subcommand is required"},
		{"unknown subcommand", []string{"index", "rebuild"}, 2, "unsupported subcommand"},
		{"plan missing file", []string{"index", "plan"}, 2, "exactly one FILE"},
		{"plan bad flag", []string{"index", "plan", "--nope", input}, 2, "flag provided but not defined"},
		{"plan absent input", []string{"index", "plan", filepath.Join(t.TempDir(), "absent.superec")}, 1, "superec index plan:"},
		{"verify missing file", []string{"index", "verify", "--manifest", manifest}, 2, "exactly one FILE"},
		{"verify missing manifest flag", []string{"index", "verify", input}, 2, "--manifest FILE is required"},
		{"verify bad flag", []string{"index", "verify", "--nope", input}, 2, "flag provided but not defined"},
		{"verify absent manifest", []string{"index", "verify", "--manifest", filepath.Join(t.TempDir(), "absent.json"), input}, 1, "superec index verify:"},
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
	if code := run([]string{"index", "plan", "--help"}, strings.NewReader(""), &stdout, &stderr); code != 0 {
		t.Fatalf("plan help code=%d", code)
	}
	if code := run([]string{"index", "verify", "--help"}, strings.NewReader(""), &stdout, &stderr); code != 0 {
		t.Fatalf("verify help code=%d", code)
	}

	invalid := filepath.Join(t.TempDir(), "invalid.superec")
	if err := os.WriteFile(invalid, []byte(`{"format":"nope"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"index", "plan", invalid}, strings.NewReader(""), &stdout, &stderr); code != 4 {
		t.Fatalf("invalid document code=%d stderr=%s", code, stderr.String())
	}
	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"index", "verify", "--manifest", manifest, invalid}, strings.NewReader(""), &stdout, &stderr); code != 4 {
		t.Fatalf("verify invalid document code=%d stderr=%s", code, stderr.String())
	}

	malformed := filepath.Join(t.TempDir(), "manifest.json")
	if err := os.WriteFile(malformed, []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"index", "verify", "--manifest", malformed, input}, strings.NewReader(""), &stdout, &stderr); code != 4 {
		t.Fatalf("malformed manifest code=%d stderr=%s", code, stderr.String())
	}
}
