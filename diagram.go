package super

import (
	"bytes"
	"fmt"
	"sort"
	"strings"
	"unicode/utf8"
)

// DiagramFormat identifies a deterministic textual graph projection.
type DiagramFormat string

const (
	// DiagramFormatMermaid emits a Mermaid flowchart suitable for Markdown.
	DiagramFormatMermaid DiagramFormat = "mermaid"
)

// DiagramDetail identifies the requested visual complexity. Auto is the safe
// default. Overview accounts for the complete graph through bounded groups.
// Standard and Complete self-heal to Overview when a single canvas would be
// unsafe or unusable.
type DiagramDetail string

const (
	DiagramDetailAuto     DiagramDetail = "auto"
	DiagramDetailOverview DiagramDetail = "overview"
	DiagramDetailStandard DiagramDetail = "standard"
	DiagramDetailComplete DiagramDetail = "complete"
)

const (
	standardDiagramResourceLimit     = 160
	standardDiagramRelationshipLimit = 500
	standardDiagramFindingLimit      = 100
	detailedDiagramResourceLimit     = 600
	detailedDiagramRelationshipLimit = 1500
	detailedDiagramFindingLimit      = 250
	diagramNodeLabelRunes            = 180
	diagramEdgeLabelRunes            = 120

	// MaxDiagramBytes bounds a single textual diagram. Larger valid projects
	// are represented by a complete counted Overview projection.
	MaxDiagramBytes = 1 << 20
)

// DiagramOptions controls a system-map projection without changing its source
// document. Zero-value options select Mermaid, Auto detail, and findings.
type DiagramOptions struct {
	Format          DiagramFormat
	Detail          DiagramDetail
	ExcludeFindings bool
}

// DiagramReport is stable machine-readable projection metadata for humans,
// automation, and AI agents. It states exactly what was requested, what was
// produced, and whether a future multi-page set would add useful detail.
type DiagramReport struct {
	ReportFormat        string        `json:"reportFormat"`
	Format              DiagramFormat `json:"format"`
	RequestedDetail     DiagramDetail `json:"requestedDetail"`
	ProducedDetail      DiagramDetail `json:"producedDetail"`
	FallbackReason      string        `json:"fallbackReason,omitempty"`
	Resources           int           `json:"resources"`
	Relationships       int           `json:"relationships"`
	Findings            int           `json:"findings"`
	BlackBoxResources   int           `json:"blackBoxResources"`
	OutputBytes         int           `json:"outputBytes"`
	AllFactsAccounted   bool          `json:"allFactsAccounted"`
	DiagramSetSuggested bool          `json:"diagramSetSuggested"`
	SourceDigest        string        `json:"sourceDigest"`
}

// DiagramResult contains rendered bytes and their machine-readable report.
type DiagramResult struct {
	Data   []byte
	Report DiagramReport
}

// RenderDiagram validates document and renders a deterministic, inert textual
// graph. It never executes document content. Unknown or future resource kinds
// are explicit black boxes, and graphs too complex for one canvas self-heal to
// a bounded Overview that accounts for every resource, relationship, and
// included finding.
func RenderDiagram(document *Document, options DiagramOptions) ([]byte, error) {
	result, err := RenderDiagramResult(document, options)
	if err != nil {
		return nil, err
	}
	return result.Data, nil
}

// RenderDiagramResult renders a diagram and returns an explicit projection
// report without requiring callers to parse Mermaid comments.
func RenderDiagramResult(document *Document, options DiagramOptions) (*DiagramResult, error) {
	return renderDiagramResultWithBudget(document, options, MaxDiagramBytes)
}

func renderDiagramWithBudget(document *Document, options DiagramOptions, outputBudget int) ([]byte, error) {
	result, err := renderDiagramResultWithBudget(document, options, outputBudget)
	if err != nil {
		return nil, err
	}
	return result.Data, nil
}

func renderDiagramResultWithBudget(document *Document, options DiagramOptions, outputBudget int) (*DiagramResult, error) {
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
	detail := options.Detail
	if detail == "" {
		detail = DiagramDetailAuto
	}
	if !validDiagramDetail(detail) {
		return nil, validationError(
			CodeEnvelope,
			"diagram.detail",
			fmt.Sprintf("unsupported diagram detail %q", detail),
			nil,
		)
	}

	includeFindings := !options.ExcludeFindings
	produced, reason := chooseDiagramDetail(document, detail, includeFindings)
	if produced == DiagramDetailOverview {
		data := renderMermaidOverview(document, detail, reason, includeFindings)
		return newDiagramResult(document, format, detail, produced, reason, includeFindings, data), nil
	}

	diagram := renderMermaidDetailed(document, detail, produced, includeFindings)
	if len(diagram) <= outputBudget && validMermaidProjection(diagram) {
		return newDiagramResult(document, format, detail, produced, "", includeFindings, diagram), nil
	}
	reason = "single-canvas output budget exceeded"
	data := renderMermaidOverview(document, detail, reason, includeFindings)
	return newDiagramResult(document, format, detail, DiagramDetailOverview, reason, includeFindings, data), nil
}

func newDiagramResult(document *Document, format DiagramFormat, requested, produced DiagramDetail, reason string, includeFindings bool, data []byte) *DiagramResult {
	blackBoxes := 0
	for _, resource := range document.Resources {
		if !isCoreResourceKind(resource.Kind) {
			blackBoxes++
		}
	}
	return &DiagramResult{
		Data: data,
		Report: DiagramReport{
			ReportFormat:        "super-diagram-report/0",
			Format:              format,
			RequestedDetail:     requested,
			ProducedDetail:      produced,
			FallbackReason:      reason,
			Resources:           len(document.Resources),
			Relationships:       len(document.Relationships),
			Findings:            includedFindingCount(document, includeFindings),
			BlackBoxResources:   blackBoxes,
			OutputBytes:         len(data),
			AllFactsAccounted:   true,
			DiagramSetSuggested: produced == DiagramDetailOverview && requested != DiagramDetailOverview,
			SourceDigest:        document.Integrity.Digest,
		},
	}
}

func validDiagramDetail(detail DiagramDetail) bool {
	switch detail {
	case DiagramDetailAuto, DiagramDetailOverview, DiagramDetailStandard, DiagramDetailComplete:
		return true
	default:
		return false
	}
}

func chooseDiagramDetail(document *Document, requested DiagramDetail, includeFindings bool) (DiagramDetail, string) {
	findingCount := 0
	if includeFindings {
		findingCount = len(document.Findings)
	}
	if requested == DiagramDetailOverview {
		return DiagramDetailOverview, "requested overview"
	}
	if requested == DiagramDetailComplete {
		if len(document.Resources) <= detailedDiagramResourceLimit &&
			len(document.Relationships) <= detailedDiagramRelationshipLimit &&
			findingCount <= detailedDiagramFindingLimit {
			return DiagramDetailComplete, ""
		}
		return DiagramDetailOverview, "complete detail exceeds safe single-canvas complexity"
	}
	if len(document.Resources) <= standardDiagramResourceLimit &&
		len(document.Relationships) <= standardDiagramRelationshipLimit &&
		findingCount <= standardDiagramFindingLimit {
		return DiagramDetailStandard, ""
	}
	return DiagramDetailOverview, "standard detail exceeds safe single-canvas complexity"
}

func renderMermaidDetailed(document *Document, requested, produced DiagramDetail, includeFindings bool) []byte {
	resources := append([]Resource(nil), document.Resources...)
	sort.Slice(resources, func(i, j int) bool { return resources[i].ID < resources[j].ID })

	nodeIDs := make(map[string]string, len(resources))
	blackBoxes := make([]string, 0)
	var output bytes.Buffer
	writeDiagramHeader(&output, requested, produced, "", document, includeFindings)
	output.WriteString("flowchart LR\n")
	for index, resource := range resources {
		nodeID := fmt.Sprintf("r%d", index)
		nodeIDs[resource.ID] = nodeID
		_, _ = fmt.Fprintf(
			&output,
			"  %s[\"%s\"]\n",
			nodeID,
			escapeMermaidLabel(resource.Name+" · "+resource.Kind, diagramNodeLabelRunes),
		)
		if !isCoreResourceKind(resource.Kind) {
			blackBoxes = append(blackBoxes, nodeID)
		}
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
		label := joinDiagramParts(relationship.Type, relationship.Scope, relationship.State)
		_, _ = fmt.Fprintf(
			&output,
			"  %s -->|\"%s\"| %s\n",
			nodeIDs[relationship.From],
			escapeMermaidLabel(label, diagramEdgeLabelRunes),
			nodeIDs[relationship.To],
		)
	}

	if includeFindings {
		renderDetailedFindings(&output, document.Findings, nodeIDs)
	}
	if len(blackBoxes) > 0 {
		writeBlackBoxClass(&output, blackBoxes)
	}
	return output.Bytes()
}

func renderDetailedFindings(output *bytes.Buffer, source []Finding, nodeIDs map[string]string) {
	findings := append([]Finding(nil), source...)
	sort.Slice(findings, func(i, j int) bool { return findings[i].ID < findings[j].ID })
	for index, finding := range findings {
		findingNodeID := fmt.Sprintf("f%d", index)
		_, _ = fmt.Fprintf(
			output,
			"  %s{{\"%s\"}}\n",
			findingNodeID,
			escapeMermaidLabel(finding.Severity+" · "+finding.Title, diagramNodeLabelRunes),
		)
		subjects := append([]string(nil), finding.Subjects...)
		sort.Strings(subjects)
		for _, subject := range subjects {
			_, _ = fmt.Fprintf(output, "  %s -. \"finding\" .-> %s\n", findingNodeID, nodeIDs[subject])
		}
	}
	if len(findings) > 0 {
		output.WriteString("  classDef superFinding fill:#fff4e5,stroke:#b45309,color:#451a03\n")
		output.WriteString("  class ")
		for index := range findings {
			if index > 0 {
				output.WriteByte(',')
			}
			_, _ = fmt.Fprintf(output, "f%d", index)
		}
		output.WriteString(" superFinding\n")
	}
}

type diagramGroup struct {
	key      string
	label    string
	count    int
	blackBox bool
}

type groupEdge struct {
	from string
	to   string
}

func renderMermaidOverview(document *Document, requested DiagramDetail, reason string, includeFindings bool) []byte {
	groupsByKey := make(map[string]*diagramGroup)
	resourceGroup := make(map[string]string, len(document.Resources))
	for _, resource := range document.Resources {
		key := resource.Kind
		blackBox := !isCoreResourceKind(resource.Kind)
		if blackBox {
			key = "__future__"
		}
		group := groupsByKey[key]
		if group == nil {
			label := resource.Kind
			if blackBox {
				label = "future / unsupported kinds"
			}
			group = &diagramGroup{key: key, label: label, blackBox: blackBox}
			groupsByKey[key] = group
		}
		group.count++
		resourceGroup[resource.ID] = key
	}

	groups := make([]*diagramGroup, 0, len(groupsByKey))
	for _, group := range groupsByKey {
		groups = append(groups, group)
	}
	sort.Slice(groups, func(i, j int) bool { return groups[i].key < groups[j].key })
	groupIDs := make(map[string]string, len(groups))
	blackBoxes := make([]string, 0)

	var output bytes.Buffer
	writeDiagramHeader(&output, requested, DiagramDetailOverview, reason, document, includeFindings)
	output.WriteString("flowchart LR\n")
	for index, group := range groups {
		nodeID := fmt.Sprintf("g%d", index)
		groupIDs[group.key] = nodeID
		label := fmt.Sprintf("%s · %d resources", group.label, group.count)
		_, _ = fmt.Fprintf(&output, "  %s[\"%s\"]\n", nodeID, escapeMermaidLabel(label, diagramNodeLabelRunes))
		if group.blackBox {
			blackBoxes = append(blackBoxes, nodeID)
		}
	}

	edgeCounts := make(map[groupEdge]int)
	for _, relationship := range document.Relationships {
		edgeCounts[groupEdge{from: resourceGroup[relationship.From], to: resourceGroup[relationship.To]}]++
	}
	edges := make([]groupEdge, 0, len(edgeCounts))
	for edge := range edgeCounts {
		edges = append(edges, edge)
	}
	sort.Slice(edges, func(i, j int) bool {
		if edges[i].from != edges[j].from {
			return edges[i].from < edges[j].from
		}
		return edges[i].to < edges[j].to
	})
	for _, edge := range edges {
		label := fmt.Sprintf("%d relationships", edgeCounts[edge])
		_, _ = fmt.Fprintf(&output, "  %s -->|\"%s\"| %s\n", groupIDs[edge.from], label, groupIDs[edge.to])
	}

	if includeFindings {
		renderOverviewFindings(&output, document.Findings, resourceGroup, groupIDs)
	}
	if reason != "" && reason != "requested overview" {
		output.WriteString("  superContinuation[[\"Black box · complete detail remains in canonical SUPER record\"]]\n")
		blackBoxes = append(blackBoxes, "superContinuation")
	}
	if len(blackBoxes) > 0 {
		writeBlackBoxClass(&output, blackBoxes)
	}
	return output.Bytes()
}

func renderOverviewFindings(output *bytes.Buffer, findings []Finding, resourceGroup, groupIDs map[string]string) {
	severityCounts := make(map[string]int)
	affectedCounts := make(map[groupEdge]int)
	for _, finding := range findings {
		severity := normalizedFindingSeverity(finding.Severity)
		severityCounts[severity]++
		seenGroups := make(map[string]bool)
		for _, subject := range finding.Subjects {
			group := resourceGroup[subject]
			if seenGroups[group] {
				continue
			}
			seenGroups[group] = true
			affectedCounts[groupEdge{from: severity, to: group}]++
		}
	}
	severities := make([]string, 0, len(severityCounts))
	for severity := range severityCounts {
		severities = append(severities, severity)
	}
	sort.Strings(severities)
	findingIDs := make(map[string]string, len(severities))
	for index, severity := range severities {
		nodeID := fmt.Sprintf("sf%d", index)
		findingIDs[severity] = nodeID
		label := fmt.Sprintf("%s · %d findings", severity, severityCounts[severity])
		_, _ = fmt.Fprintf(output, "  %s{{\"%s\"}}\n", nodeID, escapeMermaidLabel(label, diagramNodeLabelRunes))
	}
	affected := make([]groupEdge, 0, len(affectedCounts))
	for edge := range affectedCounts {
		affected = append(affected, edge)
	}
	sort.Slice(affected, func(i, j int) bool {
		if affected[i].from != affected[j].from {
			return affected[i].from < affected[j].from
		}
		return affected[i].to < affected[j].to
	})
	for _, edge := range affected {
		_, _ = fmt.Fprintf(output, "  %s -. \"affects · %d\" .-> %s\n", findingIDs[edge.from], affectedCounts[edge], groupIDs[edge.to])
	}
	if len(severities) > 0 {
		output.WriteString("  classDef superFinding fill:#fff4e5,stroke:#b45309,color:#451a03\n")
		output.WriteString("  class ")
		for index, severity := range severities {
			if index > 0 {
				output.WriteByte(',')
			}
			output.WriteString(findingIDs[severity])
		}
		output.WriteString(" superFinding\n")
	}
}

func writeDiagramHeader(output *bytes.Buffer, requested, produced DiagramDetail, reason string, document *Document, includeFindings bool) {
	_, _ = fmt.Fprintf(output, "%%%% SUPER projection: %s\n", produced)
	_, _ = fmt.Fprintf(output, "%%%% requested detail: %s; produced detail: %s\n", requested, produced)
	_, _ = fmt.Fprintf(output, "%%%% accounted: %d resources; %d relationships; %d findings\n", len(document.Resources), len(document.Relationships), includedFindingCount(document, includeFindings))
	if reason != "" {
		_, _ = fmt.Fprintf(output, "%%%% fallback: %s\n", escapeMermaidComment(reason))
	}
}

func includedFindingCount(document *Document, include bool) int {
	if !include {
		return 0
	}
	return len(document.Findings)
}

func writeBlackBoxClass(output *bytes.Buffer, nodeIDs []string) {
	output.WriteString("  classDef superBlackBox fill:#111827,stroke:#94a3b8,color:#f8fafc,stroke-width:2px\n")
	output.WriteString("  class ")
	output.WriteString(strings.Join(nodeIDs, ","))
	output.WriteString(" superBlackBox\n")
}

func isCoreResourceKind(kind string) bool {
	switch kind {
	case "portfolio", "system", "service", "repository", "build-unit", "toolchain",
		"evidence-file", "package", "artifact", "container-image", "database", "queue",
		"api", "environment", "deployment", "policy", "decision", "actor", "finding":
		return true
	default:
		return false
	}
}

func normalizedFindingSeverity(severity string) string {
	switch severity {
	case "critical", "high", "medium", "low", "info":
		return severity
	default:
		return "other"
	}
}

func joinDiagramParts(parts ...string) string {
	nonEmpty := make([]string, 0, len(parts))
	for _, part := range parts {
		if part != "" {
			nonEmpty = append(nonEmpty, part)
		}
	}
	return strings.Join(nonEmpty, " · ")
}

func escapeMermaidLabel(value string, limits ...int) string {
	maxRunes := diagramNodeLabelRunes
	if len(limits) > 0 {
		maxRunes = limits[0]
	}
	value = sanitizeDiagramText(value, maxRunes)
	replacer := strings.NewReplacer(
		"\uE000", "<br/>",
		"&", "&amp;",
		`"`, "&quot;",
		"<", "&lt;",
		">", "&gt;",
		"|", "&#124;",
		"[", "&#91;",
		"]", "&#93;",
		"{", "&#123;",
		"}", "&#125;",
		"`", "&#96;",
	)
	return replacer.Replace(value)
}

func sanitizeDiagramText(value string, maxRunes int) string {
	value = strings.ReplaceAll(value, "\r\n", "\n")
	value = strings.ReplaceAll(value, "\r", "\n")
	var output strings.Builder
	output.Grow(len(value))
	runeCount := 0
	spacePending := false
	for _, character := range value {
		if runeCount >= maxRunes {
			break
		}
		if isUnsafeDirectionalControl(character) || character == utf8.RuneError || character == '\uE000' {
			character = '\uFFFD'
		}
		if character == '\n' {
			output.WriteRune('\uE000')
			runeCount++
			spacePending = false
			continue
		}
		if character < 0x20 || character == 0x7f {
			spacePending = true
			continue
		}
		if spacePending && output.Len() > 0 {
			output.WriteByte(' ')
			runeCount++
		}
		spacePending = false
		output.WriteRune(character)
		runeCount++
	}
	result := strings.TrimSpace(output.String())
	if utf8.RuneCountInString(value) > maxRunes {
		result = strings.TrimSpace(result) + "…"
	}
	if result == "" {
		return "unnamed"
	}
	return result
}

func isUnsafeDirectionalControl(character rune) bool {
	return (character >= '\u202A' && character <= '\u202E') ||
		(character >= '\u2066' && character <= '\u2069')
}

func escapeMermaidComment(value string) string {
	value = strings.ReplaceAll(value, "\r", " ")
	value = strings.ReplaceAll(value, "\n", " ")
	return strings.ReplaceAll(value, "%%", "% %")
}

func validMermaidProjection(diagram []byte) bool {
	return len(diagram) > 0 && len(diagram) <= MaxDiagramBytes &&
		bytes.Contains(diagram, []byte("flowchart LR\n")) && utf8.Valid(diagram)
}
