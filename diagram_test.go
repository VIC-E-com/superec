package super

import (
	"bytes"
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
		"classDef superFinding",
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
	if strings.Contains(string(withoutFindings), "classDef superFinding") {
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
