package superec

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
)

func TestRenderDiagramIsDeterministicAndSafe(t *testing.T) {
	document := testDocument(t)
	document.Resources[0].Name = `API "edge" <script>`
	data, err := Marshal(document)
	if err != nil {
		t.Fatal(err)
	}
	document, err = Parse(data)
	if err != nil {
		t.Fatal(err)
	}

	first, err := RenderDiagram(document, DiagramOptions{})
	if err != nil {
		t.Fatal(err)
	}
	second, err := RenderDiagram(document, DiagramOptions{Format: DiagramFormatMermaid})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(first, second) {
		t.Fatal("default diagram format is not deterministic")
	}
	output := string(first)
	for _, expected := range []string{
		"flowchart LR",
		"&quot;edge&quot;",
		"&lt;script&gt;",
		"depends-on",
		"finding",
		"classDef superecFinding",
	} {
		if !strings.Contains(output, expected) {
			t.Fatalf("diagram missing %q:\n%s", expected, output)
		}
	}
	if strings.Contains(output, `<script>`) {
		t.Fatal("untrusted diagram label was not escaped")
	}
}

func TestRenderDiagramOptionsAndErrors(t *testing.T) {
	document := testDocument(t)
	withoutFindings, err := RenderDiagram(document, DiagramOptions{ExcludeFindings: true})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(withoutFindings), "classDef superecFinding") {
		t.Fatal("excluded findings were rendered")
	}
	if _, err := RenderDiagram(nil, DiagramOptions{}); err == nil {
		t.Fatal("nil document accepted")
	}
	if _, err := RenderDiagram(document, DiagramOptions{Format: "graphviz"}); err == nil {
		t.Fatal("unsupported diagram format accepted")
	}
	if escaped := escapeMermaidLabel("a&b\r\nc\rd\ne"); escaped != "a&amp;b<br/>c<br/>d<br/>e" {
		t.Fatalf("escaped label = %q", escaped)
	}
}

func TestRenderDiagramUsesBlackBoxesForFutureResourceKinds(t *testing.T) {
	document := testDocument(t)
	document.Resources[0].Kind = "future-agent-runtime"
	document.Resources[0].Name = "Future | [agent] %%{init}"
	document = roundTripDiagramDocument(t, document)

	diagram, err := RenderDiagram(document, DiagramOptions{})
	if err != nil {
		t.Fatal(err)
	}
	output := string(diagram)
	for _, expected := range []string{"classDef superecBlackBox", "superecBlackBox", "future-agent-runtime", "&#124;", "&#91;"} {
		if !strings.Contains(output, expected) {
			t.Fatalf("future resource fallback missing %q:\n%s", expected, output)
		}
	}
	if strings.Contains(output, "%%{init}") {
		t.Fatal("future resource label escaped into active Mermaid syntax")
	}
}

func TestRenderDiagramSelfHealsOversizedGraphsToSummary(t *testing.T) {
	document := testDocument(t)
	document.Resources = make([]Resource, detailedDiagramResourceLimit+1)
	for index := range document.Resources {
		document.Resources[index] = Resource{
			ID: fmt.Sprintf("resource:%05d", index), Kind: "package",
			Name: fmt.Sprintf("Package %05d", index), Identifiers: []Identifier{},
			Attributes: map[string]string{},
		}
	}
	document.Relationships = nil
	document.Findings = nil
	document = roundTripDiagramDocument(t, document)

	first, err := RenderDiagram(document, DiagramOptions{Detail: DiagramDetailComplete})
	if err != nil {
		t.Fatal(err)
	}
	second, err := RenderDiagram(document, DiagramOptions{})
	if err != nil {
		t.Fatal(err)
	}
	for _, diagram := range [][]byte{first, second} {
		output := string(diagram)
		if !strings.Contains(output, "SUPEREC projection: overview") || !strings.Contains(output, fmt.Sprintf("%d resources", len(document.Resources))) {
			t.Fatalf("oversized graph did not self-heal to bounded summary:\n%s", output)
		}
		if len(diagram) > MaxDiagramBytes {
			t.Fatalf("summary exceeds output budget: %d", len(diagram))
		}
	}
}

func TestRenderDiagramDetailValidationAndExplicitOverview(t *testing.T) {
	document := testDocument(t)
	diagram, err := RenderDiagram(document, DiagramOptions{Detail: DiagramDetailOverview})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(diagram), "SUPEREC projection: overview") {
		t.Fatalf("explicit overview detail ignored:\n%s", diagram)
	}
	if _, err := RenderDiagram(document, DiagramOptions{Detail: "future-detail"}); err == nil {
		t.Fatal("unknown diagram detail accepted")
	}
}

func TestRenderDiagramBudgetAndOverviewFallbackBranches(t *testing.T) {
	document := testDocument(t)
	document.Resources[0].Kind = "future-resource"
	document.Findings[0].Severity = "future-severity"
	document.Findings[0].Subjects = append(document.Findings[0].Subjects, document.Findings[0].Subjects[0])
	document = roundTripDiagramDocument(t, document)

	forced, err := renderDiagramWithBudget(document, DiagramOptions{Detail: DiagramDetailStandard}, 1)
	if err != nil {
		t.Fatal(err)
	}
	output := string(forced)
	for _, expected := range []string{"SUPEREC projection: overview", "single-canvas output budget exceeded", "future / unsupported kinds", "other · 1 findings"} {
		if !strings.Contains(output, expected) {
			t.Fatalf("forced fallback missing %q:\n%s", expected, output)
		}
	}

	overview, err := RenderDiagram(document, DiagramOptions{Detail: DiagramDetailOverview, ExcludeFindings: true})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(overview), "superecFinding") || !strings.Contains(string(overview), "superecBlackBox") {
		t.Fatalf("overview fallback contract changed:\n%s", overview)
	}
}

func TestDiagramTextSafetyAndInternalPredicates(t *testing.T) {
	if got := joinDiagramParts("", "scope", ""); got != "scope" {
		t.Fatalf("joined parts = %q", got)
	}
	if got := sanitizeDiagramText("\u202E\x01abcdef", 4); got != "� ab…" {
		t.Fatalf("sanitized bounded text = %q", got)
	}
	if got := sanitizeDiagramText("\uE000", 10); got != "�" {
		t.Fatalf("private marker was not neutralized: %q", got)
	}
	if got := sanitizeDiagramText("\x00", 10); got != "unnamed" {
		t.Fatalf("empty sanitized text = %q", got)
	}
	if got := escapeMermaidComment("line\r\n%% directive"); got != "line  % % directive" {
		t.Fatalf("escaped comment = %q", got)
	}
	if validMermaidProjection(nil) || validMermaidProjection([]byte("flowchart TB\n")) {
		t.Fatal("invalid Mermaid projection accepted")
	}
	if !validDiagramDetail(DiagramDetailAuto) || validDiagramDetail("future") {
		t.Fatal("diagram detail predicate changed")
	}
	if _, err := renderDiagramWithBudget(nil, DiagramOptions{}, MaxDiagramBytes); err == nil {
		t.Fatal("budgeted renderer accepted nil document")
	}
}

func TestDiagramCompleteDetailAndOverviewFindingGroups(t *testing.T) {
	document := testDocument(t)
	produced, reason := chooseDiagramDetail(document, DiagramDetailComplete, true)
	if produced != DiagramDetailComplete || reason != "" {
		t.Fatalf("small complete projection selected %q: %s", produced, reason)
	}

	additional := document.Findings[0]
	additional.ID = "finding:additional"
	additional.Severity = "high"
	additional.Title = "Additional grouped finding"
	additional.Subjects = []string{document.Resources[0].ID, document.Resources[1].ID}
	document.Findings = append(document.Findings, additional)
	document = roundTripDiagramDocument(t, document)

	diagram, err := RenderDiagram(document, DiagramOptions{Detail: DiagramDetailOverview})
	if err != nil {
		t.Fatal(err)
	}
	output := string(diagram)
	for _, expected := range []string{"high · 1 findings", "medium · 1 findings", "class sf0,sf1 superecFinding"} {
		if !strings.Contains(output, expected) {
			t.Fatalf("grouped finding projection missing %q:\n%s", expected, output)
		}
	}
}

func TestRenderDiagramResultReportsAgentSafeProjectionFacts(t *testing.T) {
	document := testDocument(t)
	document.Resources[0].Kind = "future-resource"
	document = roundTripDiagramDocument(t, document)

	result, err := RenderDiagramResult(document, DiagramOptions{Detail: DiagramDetailOverview})
	if err != nil {
		t.Fatal(err)
	}
	report := result.Report
	if len(result.Data) == 0 || report.ReportFormat != "superec-diagram-report/0" || report.ProducedDetail != DiagramDetailOverview {
		t.Fatalf("unexpected diagram result: %+v", report)
	}
	if report.Resources != len(document.Resources) || report.Relationships != len(document.Relationships) || report.BlackBoxResources != 1 {
		t.Fatalf("incorrect accounted counts: %+v", report)
	}
	if !report.AllFactsAccounted || report.DiagramSetSuggested || report.OutputBytes != len(result.Data) || report.SourceDigest != document.Integrity.Digest {
		t.Fatalf("incorrect report contract: %+v", report)
	}

	result, err = renderDiagramResultWithBudget(document, DiagramOptions{Detail: DiagramDetailComplete}, 1)
	if err != nil {
		t.Fatal(err)
	}
	if !result.Report.DiagramSetSuggested || result.Report.FallbackReason == "" {
		t.Fatalf("fallback did not suggest a diagram set: %+v", result.Report)
	}
}

func roundTripDiagramDocument(t *testing.T, document *Document) *Document {
	t.Helper()
	data, err := Marshal(document)
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	return parsed
}
