package superec

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"unicode/utf8"
)

const (
	DiagramSetManifestFormat  = "superec-diagram-set/0"
	DiagramSetRenderer        = "superec-mermaid-atlas/0"
	MaxDiagramSetPageNodes    = 160
	MaxDiagramSetPageEdges    = 240
	maxDiagramSetPageBytes    = 256 << 10
	maxDiagramSetPageFindings = 48
)

type DiagramSetOptions struct {
	ExcludeFindings bool
}

type DiagramSetFile struct {
	Path string
	Data []byte
}

type DiagramSetFactCounts struct {
	Resources     int `json:"resources"`
	Relationships int `json:"relationships"`
	Findings      int `json:"findings"`
}

type DiagramSetPage struct {
	ID                 string               `json:"id"`
	Title              string               `json:"title"`
	Kind               string               `json:"kind"`
	Level              int                  `json:"level"`
	ParentPageID       string               `json:"parentPageId,omitempty"`
	File               string               `json:"file"`
	Digest             string               `json:"digest"`
	Bytes              int                  `json:"bytes"`
	Nodes              int                  `json:"nodes"`
	Edges              int                  `json:"edges"`
	Facts              DiagramSetFactCounts `json:"facts"`
	ResourceIDs        []string             `json:"resourceIds,omitempty"`
	BlackBoxBoundaries int                  `json:"blackBoxBoundaries"`
	FallbackReason     string               `json:"fallbackReason,omitempty"`
}

type DiagramSetManifest struct {
	ManifestFormat      string               `json:"manifestFormat"`
	Renderer            string               `json:"renderer"`
	ProjectionProfile   string               `json:"projectionProfile"`
	SourceDigest        string               `json:"sourceDigest"`
	SpecVersion         string               `json:"specVersion"`
	EntryPageID         string               `json:"entryPageId"`
	EntryFile           string               `json:"entryFile"`
	Totals              DiagramSetFactCounts `json:"totals"`
	MaxPageNodes        int                  `json:"maxPageNodes"`
	MaxPageEdges        int                  `json:"maxPageEdges"`
	MaxPageBytes        int                  `json:"maxPageBytes"`
	Pages               []DiagramSetPage     `json:"pages"`
	AllFactsAccounted   bool                 `json:"allFactsAccounted"`
	UnknownKindsVisible bool                 `json:"unknownKindsVisible"`
}

type DiagramSetReport struct {
	ReportFormat      string               `json:"reportFormat"`
	SourceDigest      string               `json:"sourceDigest"`
	Files             int                  `json:"files"`
	Pages             int                  `json:"pages"`
	Totals            DiagramSetFactCounts `json:"totals"`
	AllFactsAccounted bool                 `json:"allFactsAccounted"`
}

type DiagramSetResult struct {
	Manifest DiagramSetManifest
	Files    []DiagramSetFile
	Report   DiagramSetReport
}

type diagramSetDraft struct {
	id, title, kind, parent, file string
	level                         int
	data                          []byte
	nodes, edges                  int
	facts                         DiagramSetFactCounts
	resourceIDs                   []string
	blackBoxes                    int
}

// RenderDiagramSet produces a deterministic semantic-zoom architecture atlas.
// The overview is always bounded; detail pages are partitioned by resource kind
// and relationship type, then sharded by stable IDs. Every canonical fact is
// owned by exactly one detail page.
func RenderDiagramSet(document *Document, options DiagramSetOptions) (*DiagramSetResult, error) {
	if err := Validate(document); err != nil {
		return nil, err
	}
	resources := append([]Resource(nil), document.Resources...)
	sort.Slice(resources, func(i, j int) bool { return resources[i].ID < resources[j].ID })
	relationships := sortedDiagramSetRelationships(document.Relationships)
	findings := append([]Finding(nil), document.Findings...)
	sort.Slice(findings, func(i, j int) bool { return findings[i].ID < findings[j].ID })
	if options.ExcludeFindings {
		findings = nil
	}
	resourceByID := make(map[string]Resource, len(resources))
	for _, resource := range resources {
		resourceByID[resource.ID] = resource
	}

	drafts := []diagramSetDraft{diagramSetOverview(document, len(findings))}
	drafts = append(drafts, diagramSetResourcePages(resources)...)
	drafts = append(drafts, diagramSetRelationshipPages(relationships, resourceByID)...)
	drafts = append(drafts, diagramSetFindingPages(findings, resourceByID)...)

	pages := make([]DiagramSetPage, 0, len(drafts))
	files := make([]DiagramSetFile, 0, len(drafts)+1)
	for _, draft := range drafts {
		data, fallback, extraBlackBoxes := enforceDiagramSetBudget(draft)
		pages = append(pages, DiagramSetPage{
			ID: draft.id, Title: draft.title, Kind: draft.kind, Level: draft.level,
			ParentPageID: draft.parent, File: draft.file, Digest: diagramSetDigest(data),
			Bytes: len(data), Nodes: draft.nodes, Edges: draft.edges, Facts: draft.facts,
			ResourceIDs: draft.resourceIDs, BlackBoxBoundaries: draft.blackBoxes + extraBlackBoxes,
			FallbackReason: fallback,
		})
		files = append(files, DiagramSetFile{Path: draft.file, Data: data})
	}
	totals := DiagramSetFactCounts{Resources: len(resources), Relationships: len(relationships), Findings: len(findings)}
	manifest := DiagramSetManifest{
		ManifestFormat: DiagramSetManifestFormat, Renderer: DiagramSetRenderer,
		ProjectionProfile: "semantic-zoom-architecture-atlas", SourceDigest: document.Integrity.Digest,
		SpecVersion: document.SpecVersion, EntryPageID: "landscape", EntryFile: "index.mmd",
		Totals: totals, MaxPageNodes: MaxDiagramSetPageNodes, MaxPageEdges: MaxDiagramSetPageEdges,
		MaxPageBytes: maxDiagramSetPageBytes, Pages: pages,
		AllFactsAccounted: sumDiagramSetFacts(pages) == totals, UnknownKindsVisible: true,
	}
	return finalizeDiagramSet(manifest, files, totals, json.MarshalIndent)
}

type diagramSetManifestMarshaler func(value any, prefix, indent string) ([]byte, error)

func finalizeDiagramSet(
	manifest DiagramSetManifest,
	files []DiagramSetFile,
	totals DiagramSetFactCounts,
	marshal diagramSetManifestMarshaler,
) (*DiagramSetResult, error) {
	manifestData, err := marshal(manifest, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("encode diagram set manifest: %w", err)
	}
	manifestData = append(manifestData, '\n')
	files = append([]DiagramSetFile{{Path: "manifest.json", Data: manifestData}}, files...)
	return &DiagramSetResult{Manifest: manifest, Files: files, Report: DiagramSetReport{
		ReportFormat: DiagramSetManifestFormat, SourceDigest: manifest.SourceDigest,
		Files: len(files), Pages: len(manifest.Pages), Totals: totals, AllFactsAccounted: manifest.AllFactsAccounted,
	}}, nil
}

func diagramSetOverview(document *Document, includedFindings int) diagramSetDraft {
	clone := *document
	clone.Findings = clone.Findings[:includedFindings]
	data := renderMermaidOverview(&clone, DiagramDetailOverview, "requested overview", true)
	nodes, edges := diagramSetMermaidCounts(data)
	return diagramSetDraft{id: "landscape", title: "System landscape", kind: "landscape", level: 0,
		file: "index.mmd", data: data, nodes: nodes, edges: edges}
}

func diagramSetMermaidCounts(data []byte) (nodes, edges int) {
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if strings.Contains(line, "-->") || strings.Contains(line, ".->") {
			edges++
		}
		if strings.Contains(line, "[\"") || strings.Contains(line, "{{\"") || strings.Contains(line, "[[\"") {
			nodes++
		}
	}
	return nodes, edges
}

func diagramSetResourcePages(resources []Resource) []diagramSetDraft {
	groups := make(map[string][]Resource)
	for _, resource := range resources {
		key := resource.Kind
		if !isCoreResourceKind(key) {
			key = "future-kind"
		}
		groups[key] = append(groups[key], resource)
	}
	keys := sortedStringKeys(groups)
	var pages []diagramSetDraft
	for _, key := range keys {
		group := groups[key]
		for start, number := 0, 1; start < len(group); number++ {
			end := min(start+MaxDiagramSetPageNodes, len(group))
			chunk := group[start:end]
			var output bytes.Buffer
			writeDiagramSetHeader(&output, "resources", len(chunk), 0, 0)
			output.WriteString("flowchart TB\n")
			ids := make([]string, 0, len(chunk))
			var blackBoxNodes []string
			for index, resource := range chunk {
				nodeID := fmt.Sprintf("r%d", index)
				ids = append(ids, resource.ID)
				_, _ = fmt.Fprintf(&output, "  %s[\"%s\"]\n", nodeID,
					escapeMermaidLabel(resource.Name+" · "+resource.Kind, diagramNodeLabelRunes))
				if !isCoreResourceKind(resource.Kind) {
					blackBoxNodes = append(blackBoxNodes, nodeID)
				}
			}
			if len(blackBoxNodes) > 0 {
				writeBlackBoxClass(&output, blackBoxNodes)
			}
			token := diagramSetToken(key)
			pages = append(pages, diagramSetDraft{
				id:    fmt.Sprintf("resources-%s-%03d", token, number),
				title: fmt.Sprintf("%s resources %03d", key, number), kind: "resources", level: 1,
				parent: "landscape", file: fmt.Sprintf("01-resources-%s-%03d.mmd", token, number),
				data: output.Bytes(), nodes: len(chunk), facts: DiagramSetFactCounts{Resources: len(chunk)},
				resourceIDs: ids, blackBoxes: len(blackBoxNodes),
			})
			start = end
		}
	}
	return pages
}

func diagramSetRelationshipPages(relationships []Relationship, resources map[string]Resource) []diagramSetDraft {
	groups := make(map[string][]Relationship)
	for _, relationship := range relationships {
		groups[relationship.Type] = append(groups[relationship.Type], relationship)
	}
	var pages []diagramSetDraft
	for _, relationshipType := range sortedStringKeys(groups) {
		group := groups[relationshipType]
		var chunk []Relationship
		nodes := make(map[string]bool)
		number := 1
		flush := func() {
			data, ids, blackBoxes := renderDiagramSetRelationships(chunk, resources)
			token := diagramSetToken(relationshipType)
			pages = append(pages, diagramSetDraft{
				id:    fmt.Sprintf("relationships-%s-%03d", token, number),
				title: fmt.Sprintf("%s relationships %03d", relationshipType, number),
				kind:  "relationships", level: 2, parent: "landscape",
				file: fmt.Sprintf("02-relationships-%s-%03d.mmd", token, number), data: data,
				nodes: len(ids) + 1, edges: len(chunk), facts: DiagramSetFactCounts{Relationships: len(chunk)},
				resourceIDs: ids, blackBoxes: blackBoxes + 1,
			})
			number++
			chunk = nil
			nodes = make(map[string]bool)
		}
		for _, relationship := range group {
			additional := 0
			if !nodes[relationship.From] {
				additional++
			}
			if relationship.To != relationship.From && !nodes[relationship.To] {
				additional++
			}
			if len(chunk) >= MaxDiagramSetPageEdges || len(nodes)+additional > MaxDiagramSetPageNodes-1 {
				flush()
			}
			chunk = append(chunk, relationship)
			nodes[relationship.From], nodes[relationship.To] = true, true
		}
		flush()
	}
	return pages
}

func renderDiagramSetRelationships(relationships []Relationship, resources map[string]Resource) ([]byte, []string, int) {
	seen := make(map[string]bool)
	var ids []string
	for _, relationship := range relationships {
		for _, id := range []string{relationship.From, relationship.To} {
			if !seen[id] {
				seen[id] = true
				ids = append(ids, id)
			}
		}
	}
	sort.Strings(ids)
	nodeIDs := make(map[string]string, len(ids))
	blackBoxNodes := []string{"boundary"}
	var output bytes.Buffer
	writeDiagramSetHeader(&output, "relationships", 0, len(relationships), 0)
	output.WriteString("flowchart LR\n  boundary[[\"Boundary · use the atlas navigator to continue\"]]\n")
	for index, id := range ids {
		resource := resources[id]
		nodeID := fmt.Sprintf("r%d", index)
		nodeIDs[id] = nodeID
		_, _ = fmt.Fprintf(&output, "  %s[\"%s\"]\n", nodeID,
			escapeMermaidLabel(resource.Name+" · "+resource.Kind, diagramNodeLabelRunes))
		if !isCoreResourceKind(resource.Kind) {
			blackBoxNodes = append(blackBoxNodes, nodeID)
		}
	}
	for _, relationship := range relationships {
		_, _ = fmt.Fprintf(&output, "  %s -->|\"%s\"| %s\n", nodeIDs[relationship.From],
			escapeMermaidLabel(joinDiagramParts(relationship.Type, relationship.Scope, relationship.State), diagramEdgeLabelRunes), nodeIDs[relationship.To])
	}
	writeBlackBoxClass(&output, blackBoxNodes)
	return output.Bytes(), ids, len(blackBoxNodes) - 1
}

func diagramSetFindingPages(findings []Finding, resources map[string]Resource) []diagramSetDraft {
	var pages []diagramSetDraft
	for start, number := 0, 1; start < len(findings); number++ {
		end := min(start+maxDiagramSetPageFindings, len(findings))
		chunk := findings[start:end]
		data, ids, edges, blackBoxes := renderDiagramSetFindings(chunk, resources)
		pages = append(pages, diagramSetDraft{
			id: fmt.Sprintf("findings-%03d", number), title: fmt.Sprintf("Findings %03d", number),
			kind: "findings", level: 1, parent: "landscape", file: fmt.Sprintf("03-findings-%03d.mmd", number),
			data: data, nodes: len(chunk) + len(ids) + blackBoxes, edges: edges,
			facts: DiagramSetFactCounts{Findings: len(chunk)}, resourceIDs: ids, blackBoxes: blackBoxes,
		})
		start = end
	}
	return pages
}

func renderDiagramSetFindings(findings []Finding, resources map[string]Resource) ([]byte, []string, int, int) {
	var output bytes.Buffer
	writeDiagramSetHeader(&output, "findings", 0, 0, len(findings))
	output.WriteString("flowchart LR\n")
	resourceNodes := make(map[string]string)
	var findingNodes []string
	edges, omitted := 0, 0
	available := MaxDiagramSetPageNodes - len(findings) - 1
	for index, finding := range findings {
		findingID := fmt.Sprintf("f%d", index)
		findingNodes = append(findingNodes, findingID)
		_, _ = fmt.Fprintf(&output, "  %s{{\"%s\"}}\n", findingID, escapeMermaidLabel(finding.Severity+" · "+finding.Title, diagramNodeLabelRunes))
		subjects := append([]string(nil), finding.Subjects...)
		sort.Strings(subjects)
		for _, subject := range subjects {
			nodeID, exists := resourceNodes[subject]
			if !exists {
				if len(resourceNodes) >= available {
					omitted++
					continue
				}
				nodeID = fmt.Sprintf("r%d", len(resourceNodes))
				resourceNodes[subject] = nodeID
				resource := resources[subject]
				_, _ = fmt.Fprintf(&output, "  %s[\"%s\"]\n", nodeID, escapeMermaidLabel(resource.Name+" · "+resource.Kind, diagramNodeLabelRunes))
			}
			_, _ = fmt.Fprintf(&output, "  %s -. \"affects\" .-> %s\n", findingID, nodeID)
			edges++
		}
	}
	blackBoxes := 0
	if omitted > 0 {
		_, _ = fmt.Fprintf(&output, "  boundary[[\"Black box · %d more subject links remain in the canonical record\"]]\n", omitted)
		writeBlackBoxClass(&output, []string{"boundary"})
		blackBoxes = 1
	}
	if len(findingNodes) > 0 {
		output.WriteString("  classDef superecFinding fill:#fff4e5,stroke:#b45309,color:#451a03\n  class ")
		output.WriteString(strings.Join(findingNodes, ","))
		output.WriteString(" superecFinding\n")
	}
	ids := make([]string, 0, len(resourceNodes))
	for id := range resourceNodes {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return output.Bytes(), ids, edges, blackBoxes
}

func enforceDiagramSetBudget(draft diagramSetDraft) ([]byte, string, int) {
	if len(draft.data) <= maxDiagramSetPageBytes && draft.nodes <= MaxDiagramSetPageNodes && draft.edges <= MaxDiagramSetPageEdges && validDiagramSetProjection(draft.data) {
		return draft.data, "", 0
	}
	var output bytes.Buffer
	writeDiagramSetHeader(&output, draft.kind, draft.facts.Resources, draft.facts.Relationships, draft.facts.Findings)
	output.WriteString("flowchart LR\n")
	_, _ = fmt.Fprintf(&output, "  boundary[[\"Black box · page exceeded its safety budget · %d resources · %d relationships · %d findings remain in the canonical record\"]]\n", draft.facts.Resources, draft.facts.Relationships, draft.facts.Findings)
	writeBlackBoxClass(&output, []string{"boundary"})
	return output.Bytes(), "page exceeded a renderer safety budget and self-healed to a black box", 1
}

func validDiagramSetProjection(data []byte) bool {
	return len(data) > 0 && len(data) <= maxDiagramSetPageBytes && utf8.Valid(data) &&
		(bytes.Contains(data, []byte("flowchart LR\n")) || bytes.Contains(data, []byte("flowchart TB\n")))
}

func writeDiagramSetHeader(output *bytes.Buffer, kind string, resources, relationships, findings int) {
	_, _ = fmt.Fprintf(output, "%%%% SUPEREC architecture atlas page: %s\n", escapeMermaidComment(kind))
	_, _ = fmt.Fprintf(output, "%%%% owned facts: %d resources; %d relationships; %d findings\n", resources, relationships, findings)
	output.WriteString("%% navigation: manifest.json\n")
}

func sortedDiagramSetRelationships(source []Relationship) []Relationship {
	result := append([]Relationship(nil), source...)
	sort.Slice(result, func(i, j int) bool {
		left, right := result[i], result[j]
		if left.Type != right.Type {
			return left.Type < right.Type
		}
		if left.From != right.From {
			return left.From < right.From
		}
		if left.To != right.To {
			return left.To < right.To
		}
		if left.Scope != right.Scope {
			return left.Scope < right.Scope
		}
		return left.State < right.State
	})
	return result
}

func sortedStringKeys[T any](values map[string]T) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func diagramSetToken(value string) string {
	var result strings.Builder
	for _, character := range strings.ToLower(value) {
		if (character >= 'a' && character <= 'z') || (character >= '0' && character <= '9') {
			result.WriteRune(character)
		} else if result.Len() > 0 && !strings.HasSuffix(result.String(), "-") {
			result.WriteByte('-')
		}
	}
	return strings.Trim(result.String(), "-")
}

func diagramSetDigest(data []byte) string {
	digest := sha256.Sum256(data)
	return "sha256:" + hex.EncodeToString(digest[:])
}

func sumDiagramSetFacts(pages []DiagramSetPage) DiagramSetFactCounts {
	var total DiagramSetFactCounts
	for _, page := range pages {
		total.Resources += page.Facts.Resources
		total.Relationships += page.Facts.Relationships
		total.Findings += page.Facts.Findings
	}
	return total
}
