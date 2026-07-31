package superec

import (
	"bytes"
	"encoding/json"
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
