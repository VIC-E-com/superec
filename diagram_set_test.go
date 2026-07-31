package superec

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
)

func TestRenderDiagramSetIsDeterministicBoundedAndComplete(t *testing.T) {
	document := testDocument(t)
	document.Resources = make([]Resource, 401)
	for index := range document.Resources {
		document.Resources[index] = Resource{
			ID: fmt.Sprintf("resource:%05d", index), Kind: "build-unit",
			Name: fmt.Sprintf("Project %05d", index), Identifiers: []Identifier{},
			Attributes: map[string]string{},
		}
	}
	document.Resources[0].Kind = "future-runtime"
	document.Relationships = make([]Relationship, 400)
	for index := range document.Relationships {
		document.Relationships[index] = Relationship{
			From: document.Resources[index].ID, To: document.Resources[index+1].ID,
			Type: "depends-on", Attributes: map[string]string{}, Evidence: []Evidence{},
		}
	}
	document.Findings = nil
	document = roundTripDiagramDocument(t, document)

	first, err := RenderDiagramSet(document, DiagramSetOptions{})
	if err != nil {
		t.Fatal(err)
	}
	second, err := RenderDiagramSet(document, DiagramSetOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if !first.Manifest.AllFactsAccounted || first.Manifest.Totals.Resources != 401 || first.Manifest.Totals.Relationships != 400 {
		t.Fatalf("incorrect atlas accounting: %+v", first.Manifest)
	}
	if len(first.Manifest.Pages) < 6 || len(first.Files) != len(first.Manifest.Pages)+1 {
		t.Fatalf("large graph was not partitioned: %d pages, %d files", len(first.Manifest.Pages), len(first.Files))
	}
	firstManifest, _ := json.Marshal(first.Manifest)
	secondManifest, _ := json.Marshal(second.Manifest)
	if !bytes.Equal(firstManifest, secondManifest) {
		t.Fatal("diagram set manifest is not deterministic")
	}
	files := make(map[string][]byte)
	for _, file := range first.Files {
		files[file.Path] = file.Data
	}
	for _, page := range first.Manifest.Pages {
		data := files[page.File]
		if len(data) == 0 || len(data) > first.Manifest.MaxPageBytes {
			t.Fatalf("page %s bytes=%d", page.ID, len(data))
		}
		if page.Nodes > first.Manifest.MaxPageNodes || page.Edges > first.Manifest.MaxPageEdges {
			t.Fatalf("page %s exceeds published budget: nodes=%d edges=%d", page.ID, page.Nodes, page.Edges)
		}
		if page.Digest != diagramSetDigest(data) {
			t.Fatalf("page %s digest mismatch", page.ID)
		}
	}
	if !bytes.Contains(files["index.mmd"], []byte("SUPEREC projection: overview")) {
		t.Fatal("atlas does not begin with a high-level landscape")
	}
	if first.Manifest.Pages[0].Nodes == 0 {
		t.Fatal("landscape page did not publish its actual visual complexity")
	}
	unknownVisible := false
	for _, file := range first.Files {
		if strings.Contains(string(file.Data), "future-runtime") && strings.Contains(string(file.Data), "superecBlackBox") {
			unknownVisible = true
		}
	}
	if !unknownVisible {
		t.Fatal("future resource was not preserved as a black box")
	}
}

func TestRenderDiagramSetOptionsAndErrors(t *testing.T) {
	document := testDocument(t)
	result, err := RenderDiagramSet(document, DiagramSetOptions{ExcludeFindings: true})
	if err != nil {
		t.Fatal(err)
	}
	if result.Manifest.Totals.Findings != 0 || !result.Report.AllFactsAccounted {
		t.Fatalf("exclude-findings accounting changed: %+v", result.Report)
	}
	if _, err := RenderDiagramSet(nil, DiagramSetOptions{}); err == nil {
		t.Fatal("nil document accepted")
	}
}

func TestDiagramSetBudgetFallbackIsExplicit(t *testing.T) {
	draft := diagramSetDraft{kind: "relationships", nodes: MaxDiagramSetPageNodes + 1,
		facts: DiagramSetFactCounts{Relationships: 12}, data: []byte("flowchart LR\n")}
	data, reason, blackBoxes := enforceDiagramSetBudget(draft)
	if reason == "" || blackBoxes != 1 || !strings.Contains(string(data), "Black box") || !validDiagramSetProjection(data) {
		t.Fatalf("unsafe page did not self-heal: reason=%q blackBoxes=%d data=%s", reason, blackBoxes, data)
	}
}

func TestDiagramSetProjectionAcceptsBothSafeOrientations(t *testing.T) {
	if !validDiagramSetProjection([]byte("flowchart LR\n")) || !validDiagramSetProjection([]byte("flowchart TB\n")) {
		t.Fatal("a supported Mermaid orientation was rejected")
	}
	if validDiagramSetProjection([]byte("graph LR\n")) || validDiagramSetProjection([]byte{0xff}) {
		t.Fatal("an invalid atlas projection was accepted")
	}
}

func TestDiagramSetFindingsAreSortedShardedAndBounded(t *testing.T) {
	document := testDocument(t)
	if len(document.Findings) != 1 {
		t.Fatalf("test fixture findings = %d, want 1", len(document.Findings))
	}
	second := document.Findings[0]
	document.Findings[0].ID = "finding:z-sort"
	document.Findings[0].Title = "Zulu finding"
	second.ID = "finding:a-sort"
	second.Title = "Alpha finding"
	document.Findings = append(document.Findings, second)
	document = roundTripDiagramDocument(t, document)

	result, err := RenderDiagramSet(document, DiagramSetOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if result.Manifest.Totals.Findings != 2 || !result.Manifest.AllFactsAccounted {
		t.Fatalf("finding facts were not accounted for: %+v", result.Manifest.Totals)
	}
	files := make(map[string][]byte, len(result.Files))
	for _, file := range result.Files {
		files[file.Path] = file.Data
	}
	findingPages := 0
	for _, page := range result.Manifest.Pages {
		if page.Kind != "findings" {
			continue
		}
		findingPages++
		data := files[page.File]
		alpha := bytes.Index(data, []byte("Alpha finding"))
		zulu := bytes.Index(data, []byte("Zulu finding"))
		if alpha < 0 || zulu < 0 || alpha >= zulu {
			t.Fatalf("findings are not rendered in stable ID order: %s", data)
		}
		if page.Facts.Findings != 2 || page.Edges != 2 || len(page.ResourceIDs) != 1 {
			t.Fatalf("unexpected finding page accounting: %+v", page)
		}
	}
	if findingPages != 1 {
		t.Fatalf("finding pages = %d, want 1", findingPages)
	}
}

func TestDiagramSetFindingOverflowUsesBlackBoxBoundary(t *testing.T) {
	subjects := make([]string, MaxDiagramSetPageNodes+4)
	resources := make(map[string]Resource, len(subjects))
	for index := range subjects {
		id := fmt.Sprintf("resource:%03d", index)
		subjects[index] = id
		resources[id] = Resource{ID: id, Kind: "service", Name: id}
	}
	subjects = append(subjects, subjects[0])
	findings := []Finding{{Severity: "high", Title: "Bounded finding", Subjects: subjects}}

	pages := diagramSetFindingPages(findings, resources)
	if len(pages) != 1 {
		t.Fatalf("finding pages = %d, want 1", len(pages))
	}
	page := pages[0]
	if page.facts.Findings != 1 || page.blackBoxes != 1 {
		t.Fatalf("overflow was not represented explicitly: %+v", page)
	}
	if len(page.resourceIDs) != MaxDiagramSetPageNodes-2 {
		t.Fatalf("bounded resources = %d, want %d", len(page.resourceIDs), MaxDiagramSetPageNodes-2)
	}
	if !bytes.Contains(page.data, []byte("more subject links remain")) ||
		!bytes.Contains(page.data, []byte("superecBlackBox")) {
		t.Fatalf("finding overflow black box is missing: %s", page.data)
	}
}

func TestDiagramSetRelationshipOrderingUsesEveryStableKey(t *testing.T) {
	tests := []struct {
		name  string
		left  Relationship
		right Relationship
	}{
		{
			name:  "to",
			left:  Relationship{Type: "depends-on", From: "a", To: "z"},
			right: Relationship{Type: "depends-on", From: "a", To: "b"},
		},
		{
			name:  "scope",
			left:  Relationship{Type: "depends-on", From: "a", To: "b", Scope: "runtime"},
			right: Relationship{Type: "depends-on", From: "a", To: "b", Scope: "build"},
		},
		{
			name:  "state",
			left:  Relationship{Type: "depends-on", From: "a", To: "b", Scope: "runtime", State: "resolved"},
			right: Relationship{Type: "depends-on", From: "a", To: "b", Scope: "runtime", State: "declared"},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := sortedDiagramSetRelationships([]Relationship{test.left, test.right})
			if got[0].To != test.right.To || got[0].Scope != test.right.Scope || got[0].State != test.right.State ||
				got[1].To != test.left.To || got[1].Scope != test.left.Scope || got[1].State != test.left.State {
				t.Fatalf("unstable relationship ordering: %+v", got)
			}
		})
	}
}

func TestFinalizeDiagramSetReportsManifestEncodingFailure(t *testing.T) {
	sentinel := errors.New("manifest encoder failed")
	_, err := finalizeDiagramSet(
		DiagramSetManifest{},
		nil,
		DiagramSetFactCounts{},
		func(any, string, string) ([]byte, error) { return nil, sentinel },
	)
	if !errors.Is(err, sentinel) || !strings.Contains(err.Error(), "encode diagram set manifest") {
		t.Fatalf("manifest encoding error was not preserved: %v", err)
	}
}
