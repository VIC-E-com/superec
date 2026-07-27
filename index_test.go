package superec

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func indexFixture(t *testing.T) *Document {
	t.Helper()
	document, err := NewWorkspaceDocument(WorkspaceInput{
		Name: "Index fixture", SuggestedRootName: "index",
	}, Graph{
		Resources: []Resource{
			{ID: "superec:service:a", Kind: "service", Name: "Service A"},
			{ID: "superec:service:b", Kind: "service", Name: "Service B"},
		},
		Relationships: []Relationship{{
			From: "superec:service:a", To: "superec:service:b", Type: "depends-on", State: "declared",
		}},
	}, BuildOptions{
		CreatedAt: time.Date(2026, 7, 27, 12, 0, 0, 0, time.UTC),
		Generator: Generator{Name: "Index tests", Version: "0.1.0"},
	})
	if err != nil {
		t.Fatal(err)
	}
	return document
}

func manifestFor(t *testing.T, plan *IndexPlan, mutate func(*IndexManifest)) []byte {
	t.Helper()
	manifest := IndexManifest{
		Index:        IndexManifestFormat,
		SourceDigest: plan.SourceDigest,
		Embedder:     IndexEmbedder{Name: "example-embedder", Version: "3.1", Dimensions: 4},
	}
	for _, entry := range plan.Entries {
		manifest.Entries = append(manifest.Entries, IndexManifestEntry{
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
	return data
}

func TestBuildIndexPlanIsDeterministicAndSorted(t *testing.T) {
	document := indexFixture(t)
	first, err := BuildIndexPlan(document)
	if err != nil {
		t.Fatal(err)
	}
	second, err := BuildIndexPlan(document)
	if err != nil {
		t.Fatal(err)
	}
	if first.PlanFormat != IndexPlanFormat || first.SourceDigest != document.Integrity.Digest {
		t.Fatalf("plan identity = %#v", first)
	}
	if len(first.Entries) != len(document.Resources) {
		t.Fatalf("plan covers %d of %d resources", len(first.Entries), len(document.Resources))
	}
	for index, entry := range first.Entries {
		if entry.ContentHash != second.Entries[index].ContentHash || entry.ResourceID != second.Entries[index].ResourceID {
			t.Fatalf("plan is not deterministic at %d", index)
		}
		if index > 0 && first.Entries[index-1].ResourceID >= entry.ResourceID {
			t.Fatalf("plan entries are not sorted at %d", index)
		}
		if !strings.HasPrefix(entry.ContentHash, "sha256:") || len(entry.ContentHash) != len("sha256:")+64 {
			t.Fatalf("content hash shape = %q", entry.ContentHash)
		}
	}
	if _, err := BuildIndexPlan(nil); err == nil {
		t.Fatal("nil document accepted")
	}
}

func TestResourceContentHashContract(t *testing.T) {
	resource := Resource{ID: "superec:service:a", Kind: "service", Name: "Service A"}
	first, err := ResourceContentHash(resource)
	if err != nil {
		t.Fatal(err)
	}
	renamed := resource
	renamed.Name = "Service A2"
	changed, err := ResourceContentHash(renamed)
	if err != nil {
		t.Fatal(err)
	}
	if first == changed {
		t.Fatal("content hash ignores resource content")
	}
	if _, err := ResourceContentHash(Resource{
		ID: "x", Kind: "service", Name: "x",
		Extensions: Extensions{"a.b/c": json.RawMessage("{")},
	}); err == nil {
		t.Fatal("unserializable resource accepted")
	}
	if _, err := ResourceContentHash(Resource{
		ID: "x", Kind: "service", Name: "x",
		Extensions: Extensions{"a.b/c": json.RawMessage("1.5")},
	}); err == nil {
		t.Fatal("non-canonicalizable resource accepted")
	}
}

func TestParseIndexManifestFailsClosed(t *testing.T) {
	document := indexFixture(t)
	plan, err := BuildIndexPlan(document)
	if err != nil {
		t.Fatal(err)
	}
	valid := manifestFor(t, plan, nil)
	if _, err := ParseIndexManifest(valid); err != nil {
		t.Fatal(err)
	}
	tolerant := []byte(`{"index":"superec-index/0","sourceDigest":"sha256:ab","future":true,"entries":[]}`)
	if _, err := ParseIndexManifest(tolerant); err != nil {
		t.Fatalf("additive manifest member rejected: %v", err)
	}
	cases := map[string][]byte{
		"empty":            {},
		"oversized":        make([]byte, MaxIndexManifestBytes+1),
		"invalid json":     []byte("{"),
		"wrong format":     []byte(`{"index":"other/0","sourceDigest":"sha256:ab"}`),
		"missing digest":   []byte(`{"index":"superec-index/0"}`),
		"entry incomplete": []byte(`{"index":"superec-index/0","sourceDigest":"sha256:ab","entries":[{"resourceId":"x"}]}`),
	}
	for name, data := range cases {
		if _, err := ParseIndexManifest(data); err == nil {
			t.Fatalf("%s manifest accepted", name)
		}
	}
	var entries strings.Builder
	entries.WriteString(`{"index":"superec-index/0","sourceDigest":"sha256:ab","entries":[`)
	for index := 0; index <= MaxResources; index++ {
		if index > 0 {
			entries.WriteByte(',')
		}
		entries.WriteString(`{"resourceId":"r","contentHash":"h"}`)
	}
	entries.WriteString(`]}`)
	if _, err := ParseIndexManifest([]byte(entries.String())); err == nil {
		t.Fatal("oversized entry collection accepted")
	}
	var files strings.Builder
	files.WriteString(`{"index":"superec-index/0","sourceDigest":"sha256:ab","files":[`)
	for index := 0; index <= MaxIndexFiles; index++ {
		if index > 0 {
			files.WriteByte(',')
		}
		files.WriteString(`{"name":"f","digest":"d"}`)
	}
	files.WriteString(`]}`)
	if _, err := ParseIndexManifest([]byte(files.String())); err == nil {
		t.Fatal("oversized file collection accepted")
	}
}

func TestVerifyIndexManifestFreshStaleUnknownAndPartial(t *testing.T) {
	document := indexFixture(t)
	plan, err := BuildIndexPlan(document)
	if err != nil {
		t.Fatal(err)
	}
	fresh, err := VerifyIndexManifest(document, manifestFor(t, plan, nil))
	if err != nil {
		t.Fatal(err)
	}
	if !fresh.Valid || !fresh.SourceDigestMatches || fresh.FreshEntries != len(plan.Entries) ||
		fresh.UncoveredResources != 0 || fresh.ReportFormat != IndexVerifyReportFormat {
		t.Fatalf("fresh verification = %#v", fresh)
	}
	stale, err := VerifyIndexManifest(document, manifestFor(t, plan, func(manifest *IndexManifest) {
		manifest.Entries[0].ContentHash = "sha256:" + strings.Repeat("0", 64)
		manifest.Entries = append(manifest.Entries, IndexManifestEntry{
			ResourceID: "superec:service:ghost", ContentHash: "sha256:" + strings.Repeat("1", 64),
		})
	}))
	if err != nil {
		t.Fatal(err)
	}
	if stale.Valid || len(stale.StaleEntries) != 1 || len(stale.UnknownEntries) != 1 ||
		stale.StaleEntries[0] != plan.Entries[0].ResourceID || stale.UnknownEntries[0] != "superec:service:ghost" {
		t.Fatalf("stale verification = %#v", stale)
	}
	moved, err := VerifyIndexManifest(document, manifestFor(t, plan, func(manifest *IndexManifest) {
		manifest.SourceDigest = "sha256:" + strings.Repeat("2", 64)
	}))
	if err != nil {
		t.Fatal(err)
	}
	if moved.Valid || moved.SourceDigestMatches {
		t.Fatalf("digest mismatch accepted: %#v", moved)
	}
	partial, err := VerifyIndexManifest(document, manifestFor(t, plan, func(manifest *IndexManifest) {
		manifest.Entries = manifest.Entries[:1]
	}))
	if err != nil {
		t.Fatal(err)
	}
	if !partial.Valid || partial.UncoveredResources != len(plan.Entries)-1 {
		t.Fatalf("partial verification = %#v", partial)
	}
	if _, err := VerifyIndexManifest(nil, manifestFor(t, plan, nil)); err == nil {
		t.Fatal("nil document accepted")
	}
	if _, err := VerifyIndexManifest(document, []byte("{")); err == nil {
		t.Fatal("malformed manifest accepted")
	}
}
