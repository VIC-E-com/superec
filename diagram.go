package super

import (
	"bytes"
	"fmt"
	"sort"
	"strings"
)

// DiagramFormat identifies a deterministic textual graph projection.
type DiagramFormat string

const (
	// DiagramFormatMermaid emits a Mermaid flowchart suitable for Markdown.
	DiagramFormatMermaid DiagramFormat = "mermaid"
)

// DiagramOptions controls a system-map projection without changing the source
// document. Zero-value options select Mermaid and include findings.
type DiagramOptions struct {
	Format          DiagramFormat
	ExcludeFindings bool
}

// RenderDiagram validates document and renders a deterministic, inert textual
// graph. All document-provided labels are escaped as untrusted display data.
func RenderDiagram(document *Document, options DiagramOptions) ([]byte, error) {
	if err := Validate(document); err != nil {
		return nil, err
	}
	format := options.Format
	if format == "" {
		format = DiagramFormatMermaid
	}
	if format != DiagramFormatMermaid {
		return nil, validationError(
			CodeEnvelope,
			"diagram.format",
			fmt.Sprintf("unsupported diagram format %q", format),
			nil,
		)
	}
	return renderMermaid(document, !options.ExcludeFindings), nil
}

func renderMermaid(document *Document, includeFindings bool) []byte {
	resources := append([]Resource(nil), document.Resources...)
	sort.Slice(resources, func(i, j int) bool { return resources[i].ID < resources[j].ID })

	nodeIDs := make(map[string]string, len(resources))
	var output bytes.Buffer
	output.WriteString("flowchart LR\n")
	for index, resource := range resources {
		nodeID := fmt.Sprintf("r%d", index)
		nodeIDs[resource.ID] = nodeID
		_, _ = fmt.Fprintf(
			&output,
			"  %s[\"%s\"]\n",
			nodeID,
			escapeMermaidLabel(resource.Name+" · "+resource.Kind),
		)
	}

	relationships := append([]Relationship(nil), document.Relationships...)
	sort.Slice(relationships, func(i, j int) bool {
		left, right := relationships[i], relationships[j]
		if left.From != right.From {
			return left.From < right.From
		}
		if left.To != right.To {
			return left.To < right.To
		}
		if left.Type != right.Type {
			return left.Type < right.Type
		}
		if left.Scope != right.Scope {
			return left.Scope < right.Scope
		}
		return left.State < right.State
	})
	for _, relationship := range relationships {
		label := relationship.Type
		if relationship.Scope != "" {
			label += " · " + relationship.Scope
		}
		_, _ = fmt.Fprintf(
			&output,
			"  %s -->|\"%s\"| %s\n",
			nodeIDs[relationship.From],
			escapeMermaidLabel(label),
			nodeIDs[relationship.To],
		)
	}

	if includeFindings {
		findings := append([]Finding(nil), document.Findings...)
		sort.Slice(findings, func(i, j int) bool { return findings[i].ID < findings[j].ID })
		for index, finding := range findings {
			findingNodeID := fmt.Sprintf("f%d", index)
			_, _ = fmt.Fprintf(
				&output,
				"  %s{{\"%s\"}}\n",
				findingNodeID,
				escapeMermaidLabel(finding.Severity+" · "+finding.Title),
			)
			subjects := append([]string(nil), finding.Subjects...)
			sort.Strings(subjects)
			for _, subject := range subjects {
				_, _ = fmt.Fprintf(&output, "  %s -. \"finding\" .-> %s\n", findingNodeID, nodeIDs[subject])
			}
		}
		if len(findings) > 0 {
			output.WriteString("  classDef superFinding fill:#fff4e5,stroke:#b45309,color:#451a03\n")
			output.WriteString("  class ")
			for index := range findings {
				if index > 0 {
					output.WriteByte(',')
				}
				_, _ = fmt.Fprintf(&output, "f%d", index)
			}
			output.WriteString(" superFinding\n")
		}
	}
	return output.Bytes()
}

func escapeMermaidLabel(value string) string {
	replacer := strings.NewReplacer(
		"&", "&amp;",
		`"`, "&quot;",
		"<", "&lt;",
		">", "&gt;",
		"\r\n", "<br/>",
		"\n", "<br/>",
		"\r", "<br/>",
	)
	return replacer.Replace(value)
}
