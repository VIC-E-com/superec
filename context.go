package superec

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"unicode/utf8"
)

// ContextFormat identifies a deterministic LLM context-pack projection.
type ContextFormat string

const (
	// ContextFormatMarkdown emits a quoted, bannered Markdown pack.
	ContextFormatMarkdown ContextFormat = "markdown"
	// ContextFormatJSON emits a structured superec-context-pack/0 object.
	ContextFormatJSON ContextFormat = "json"
)

// ContextSection identifies optional context-pack detail. Resources are always
// included; sections only gate workspace, relationship, and finding detail.
type ContextSection string

const (
	ContextSectionWorkspace     ContextSection = "workspace"
	ContextSectionRelationships ContextSection = "relationships"
	ContextSectionFindings      ContextSection = "findings"
)

const (
	// ContextPackFormat is the stable format token embedded in every pack.
	ContextPackFormat = "superec-context-pack/0"
	// ContextReportFormat is the stable machine-report token.
	ContextReportFormat = "superec-context-report/0"

	// DefaultContextBudgetBytes bounds a pack when no budget is requested.
	DefaultContextBudgetBytes = 64 << 10
	// MinContextBudgetBytes guarantees the trust banner and header always fit.
	MinContextBudgetBytes = 2048
	// MaxContextBudgetBytes bounds any single context pack.
	MaxContextBudgetBytes = 1 << 20

	// ContextAllDepth traverses the complete reachable neighborhood of every
	// focus resource. Positive depths bound relationship hops from focus.
	ContextAllDepth = 0

	contextLabelRunes = 160
	contextIDRunes    = 512
)

// ContextOptions controls a context-pack projection without changing its
// source document. Zero-value options select Markdown, the default byte
// budget, the whole graph, and every section.
type ContextOptions struct {
	// Format selects Markdown or JSON output; empty selects Markdown.
	Format ContextFormat
	// BudgetBytes bounds the produced pack; zero selects the default budget.
	BudgetBytes int
	// Focus centers the pack on resource IDs; empty includes the whole graph.
	Focus []string
	// Depth bounds relationship hops from focus resources; ContextAllDepth
	// traverses the complete reachable neighborhood.
	Depth int
	// Sections gates optional detail; nil includes every section, and an
	// empty non-nil slice includes only resources.
	Sections []ContextSection
}

// ContextReport is stable machine-readable context-pack metadata for humans,
// automation, and AI agents. It states exactly what was requested, what was
// produced, and what was elided to fit the byte budget.
type ContextReport struct {
	ReportFormat        string           `json:"reportFormat"`
	Format              ContextFormat    `json:"format"`
	RequestedBudget     int              `json:"requestedBudgetBytes"`
	ProducedBytes       int              `json:"producedBytes"`
	Focus               []string         `json:"focus,omitempty"`
	Depth               int              `json:"depth"`
	Sections            []ContextSection `json:"sections"`
	Resources           int              `json:"resources"`
	Relationships       int              `json:"relationships"`
	Findings            int              `json:"findings"`
	ElidedResources     map[string]int   `json:"elidedResources,omitempty"`
	ElidedRelationships int              `json:"elidedRelationships,omitempty"`
	ElidedFindings      int              `json:"elidedFindings,omitempty"`
	ElidedWorkspace     int              `json:"elidedWorkspaceEntries,omitempty"`
	AllFactsAccounted   bool             `json:"allFactsAccounted"`
	SourceDigest        string           `json:"sourceDigest"`
}

// ContextResult contains rendered pack bytes and their machine report.
type ContextResult struct {
	Data   []byte
	Report ContextReport
}

// RenderContext validates document and renders a deterministic, size-bounded
// context pack for LLM context windows. Every document-provided string is
// sanitized and quoted as untrusted data; the pack never grants authority.
func RenderContext(document *Document, options ContextOptions) ([]byte, error) {
	result, err := RenderContextResult(document, options)
	if err != nil {
		return nil, err
	}
	return result.Data, nil
}

// RenderContextResult renders a context pack and returns an explicit
// projection report without requiring callers to parse pack content.
func RenderContextResult(document *Document, options ContextOptions) (*ContextResult, error) {
	if err := Validate(document); err != nil {
		return nil, err
	}
	format := options.Format
	if format == "" {
		format = ContextFormatMarkdown
	}
	if format != ContextFormatMarkdown && format != ContextFormatJSON {
		return nil, validationError(
			CodeEnvelope,
			"context.format",
			fmt.Sprintf("unsupported context format %q", format),
			nil,
		)
	}
	if options.Depth < 0 {
		return nil, validationError(CodeEnvelope, "context.depth", "must be zero or positive", nil)
	}
	budget := options.BudgetBytes
	if budget == 0 {
		budget = DefaultContextBudgetBytes
	}
	if budget < MinContextBudgetBytes || budget > MaxContextBudgetBytes {
		return nil, validationError(
			CodeSize,
			"context.budgetBytes",
			fmt.Sprintf("must be between %d and %d bytes", MinContextBudgetBytes, MaxContextBudgetBytes),
			nil,
		)
	}
	plan, err := buildContextPlan(document, options)
	if err != nil {
		return nil, err
	}
	var data []byte
	var elisions *contextElisions
	if format == ContextFormatJSON {
		data, elisions, err = renderJSONContext(plan, budget)
	} else {
		data, elisions, err = renderMarkdownContext(plan, budget)
	}
	if err != nil {
		return nil, err
	}
	return &ContextResult{Data: data, Report: newContextReport(plan, options, format, budget, data, elisions)}, nil
}

func newContextReport(plan *contextPlan, options ContextOptions, format ContextFormat, budget int, data []byte, elisions *contextElisions) ContextReport {
	sections := make([]ContextSection, 0, 3)
	for _, section := range []ContextSection{ContextSectionWorkspace, ContextSectionRelationships, ContextSectionFindings} {
		if plan.sections[section] {
			sections = append(sections, section)
		}
	}
	report := ContextReport{
		ReportFormat:      ContextReportFormat,
		Format:            format,
		RequestedBudget:   budget,
		ProducedBytes:     len(data),
		Depth:             options.Depth,
		Sections:          sections,
		Resources:         len(plan.resources) - elisions.resourceTotal(),
		Relationships:     len(plan.relationships) - elisions.relationships,
		Findings:          len(plan.findings) - elisions.findings,
		AllFactsAccounted: true,
		SourceDigest:      plan.document.Integrity.Digest,
	}
	if len(options.Focus) > 0 {
		report.Focus = SortedCapabilityCopy(options.Focus)
	}
	if len(elisions.resources) > 0 {
		report.ElidedResources = elisions.sortedResourceCopy()
	}
	if elisions.relationships > 0 {
		report.ElidedRelationships = elisions.relationships
	}
	if elisions.findings > 0 {
		report.ElidedFindings = elisions.findings
	}
	if elisions.workspace > 0 {
		report.ElidedWorkspace = elisions.workspace
	}
	return report
}

// contextElisions counts budget-driven omissions per category. Elision is
// always explicit and counted; the renderer never silently drops graph facts.
type contextElisions struct {
	workspace     int
	resources     map[string]int
	relationships int
	findings      int
}

func newContextElisions() *contextElisions {
	return &contextElisions{resources: map[string]int{}}
}

func (elisions *contextElisions) total() int {
	return elisions.workspace + elisions.resourceTotal() + elisions.relationships + elisions.findings
}

func (elisions *contextElisions) resourceTotal() int {
	total := 0
	for _, count := range elisions.resources {
		total += count
	}
	return total
}

func (elisions *contextElisions) sortedResourceCopy() map[string]int {
	copied := make(map[string]int, len(elisions.resources))
	for kind, count := range elisions.resources {
		copied[kind] = count
	}
	return copied
}

func (elisions *contextElisions) toJSON() *contextElidedJSON {
	elided := &contextElidedJSON{
		WorkspaceEntries: elisions.workspace,
		Relationships:    elisions.relationships,
		Findings:         elisions.findings,
	}
	if len(elisions.resources) > 0 {
		elided.Resources = elisions.sortedResourceCopy()
	}
	return elided
}

type contextPlan struct {
	document      *Document
	sections      map[ContextSection]bool
	resources     []Resource
	relationships []Relationship
	findings      []Finding
}

func buildContextPlan(document *Document, options ContextOptions) (*contextPlan, error) {
	sections, err := resolveContextSections(options.Sections)
	if err != nil {
		return nil, err
	}
	scope, err := contextScope(document, options.Focus, options.Depth)
	if err != nil {
		return nil, err
	}
	plan := &contextPlan{document: document, sections: sections}
	for _, resource := range document.Resources {
		if scope == nil || scope[resource.ID] {
			plan.resources = append(plan.resources, resource)
		}
	}
	sort.Slice(plan.resources, func(i, j int) bool { return plan.resources[i].ID < plan.resources[j].ID })
	if sections[ContextSectionRelationships] {
		for _, relationship := range document.Relationships {
			if scope == nil || (scope[relationship.From] && scope[relationship.To]) {
				plan.relationships = append(plan.relationships, relationship)
			}
		}
	}
	sort.Slice(plan.relationships, func(i, j int) bool {
		left, right := plan.relationships[i], plan.relationships[j]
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
	if sections[ContextSectionFindings] {
		for _, finding := range document.Findings {
			if scope == nil || findingCitesScope(finding, scope) {
				plan.findings = append(plan.findings, finding)
			}
		}
	}
	sort.Slice(plan.findings, func(i, j int) bool { return plan.findings[i].ID < plan.findings[j].ID })
	return plan, nil
}

func resolveContextSections(sections []ContextSection) (map[ContextSection]bool, error) {
	if sections == nil {
		return map[ContextSection]bool{
			ContextSectionWorkspace:     true,
			ContextSectionRelationships: true,
			ContextSectionFindings:      true,
		}, nil
	}
	resolved := make(map[ContextSection]bool, len(sections))
	for index, section := range sections {
		switch section {
		case ContextSectionWorkspace, ContextSectionRelationships, ContextSectionFindings:
			resolved[section] = true
		default:
			return nil, validationError(
				CodeEnvelope,
				fmt.Sprintf("context.sections[%d]", index),
				fmt.Sprintf("unsupported context section %q", section),
				nil,
			)
		}
	}
	return resolved, nil
}

// contextScope computes the undirected neighborhood of the focus resources.
// Direction is preserved in rendered edges; scope only selects the subgraph.
func contextScope(document *Document, focus []string, depth int) (map[string]bool, error) {
	if len(focus) == 0 {
		return nil, nil
	}
	resourceIDs := make(map[string]bool, len(document.Resources))
	for _, resource := range document.Resources {
		resourceIDs[resource.ID] = true
	}
	scope := make(map[string]bool, len(focus))
	frontier := make([]string, 0, len(focus))
	for index, id := range focus {
		if !resourceIDs[id] {
			return nil, validationError(
				CodeGraph,
				fmt.Sprintf("context.focus[%d]", index),
				fmt.Sprintf("%q does not identify a declared resource", id),
				nil,
			)
		}
		if !scope[id] {
			scope[id] = true
			frontier = append(frontier, id)
		}
	}
	adjacency := make(map[string][]string, len(document.Resources))
	for _, relationship := range document.Relationships {
		adjacency[relationship.From] = append(adjacency[relationship.From], relationship.To)
		adjacency[relationship.To] = append(adjacency[relationship.To], relationship.From)
	}
	for id := range adjacency {
		sort.Strings(adjacency[id])
	}
	hops := 0
	for len(frontier) > 0 && (depth == ContextAllDepth || hops < depth) {
		next := make([]string, 0)
		for _, id := range frontier {
			for _, neighbor := range adjacency[id] {
				if !scope[neighbor] {
					scope[neighbor] = true
					next = append(next, neighbor)
				}
			}
		}
		frontier = next
		hops++
	}
	return scope, nil
}

func findingCitesScope(finding Finding, scope map[string]bool) bool {
	for _, subject := range finding.Subjects {
		if scope[subject] {
			return true
		}
	}
	return false
}

// sanitizeContextText converts untrusted document text into a single-line,
// direction-safe, rune-bounded display form in one pass. Truncation is always
// visible, and allocation is bounded by the rune limit rather than the input.
func sanitizeContextText(value string, maxRunes int) string {
	var output strings.Builder
	output.Grow(min(len(value), maxRunes*utf8.UTFMax+len("…")))
	runes := 0
	spacePending := false
	truncated := false
	for _, character := range value {
		if runes >= maxRunes {
			truncated = true
			break
		}
		if isUnsafeDirectionalControl(character) || character == utf8.RuneError {
			character = '�'
		}
		if character < 0x20 || character == 0x7f {
			spacePending = true
			continue
		}
		if spacePending && output.Len() > 0 {
			output.WriteByte(' ')
			runes++
		}
		spacePending = false
		output.WriteRune(character)
		runes++
	}
	result := strings.TrimSpace(output.String())
	if truncated {
		result += "…"
	}
	if result == "" {
		return "unnamed"
	}
	return result
}

// quoteContextString renders untrusted text as one quoted, escaped string so
// pack consumers can never mistake document content for instructions.
func quoteContextString(value string, maxRunes int) string {
	sanitized := sanitizeContextText(value, maxRunes)
	var output strings.Builder
	output.Grow(len(sanitized) + 2)
	output.WriteByte('"')
	for _, character := range sanitized {
		switch character {
		case '"', '\\':
			output.WriteByte('\\')
			output.WriteRune(character)
		default:
			output.WriteRune(character)
		}
	}
	output.WriteByte('"')
	return output.String()
}

func relationshipConfidence(relationship Relationship) string {
	distinct := make(map[string]bool, len(relationship.Evidence))
	for _, evidence := range relationship.Evidence {
		distinct[evidence.Confidence] = true
	}
	if len(distinct) != 1 {
		return ""
	}
	confidence := ""
	for value := range distinct {
		confidence = value
	}
	return confidence
}

func relationshipState(relationship Relationship) string {
	if relationship.State == "" {
		return "unspecified"
	}
	return relationship.State
}

// workspaceEntryCount counts the logical workspace facts a pack carries, so
// JSON elision reports the same accounting the Markdown pack renders.
func workspaceEntryCount(workspace *Workspace) int {
	count := 1
	configuration := workspace.Configuration
	if workspace.Root.SuggestedName != "" {
		count++
	}
	count += len(configuration.ExcludedRepositories)
	count += len(configuration.Aliases)
	for _, checkout := range configuration.NestedCheckouts {
		count += len(checkout.Paths)
	}
	count += len(configuration.OwnershipOverrides)
	count += len(configuration.CIConnections)
	for _, connection := range configuration.CIConnections {
		count += len(connection.Mappings)
	}
	return count
}

// marshalContextJSON serializes fixed-schema pack values. Marshaling cannot
// fail because every field uses a supported static type.
func marshalContextJSON(value any) []byte {
	data, _ := json.Marshal(value)
	return data
}
