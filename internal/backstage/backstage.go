// Package backstage exports a Backstage Software Catalog entities dump into a
// SUPEREC system-map document. It is deliberately static and offline: the
// exporter reads one JSON file (the response of the catalog's entities API or
// a hand-assembled array), never contacts a Backstage instance, maps catalog
// claims onto declared-state graph edges, and records a coverage finding for
// everything it does not represent. The normative mapping profile is
// docs/backstage-mapping.md.
package backstage

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sort"
	"strings"
	"time"

	superec "github.com/VIC-E-com/superec"
)

// maxEntitiesBytes bounds the entities input like documents are bounded.
const maxEntitiesBytes = superec.MaxDocumentBytes

// maxListedRefs bounds ref lists inside the coverage finding.
const maxListedRefs = 32

// Options controls the exported document's workspace envelope.
type Options struct {
	// Name is the workspace name; empty uses "backstage-catalog".
	Name string
	// SuggestedRootName is the suggested checkout directory name.
	SuggestedRootName string
	// CreatedAt is the document creation time; required for determinism.
	CreatedAt time.Time
	// Generator identifies the exporter in document metadata.
	Generator superec.Generator
}

// entity is the tolerated subset of a Backstage entity. Spec stays untyped
// because Backstage kinds carry arbitrary spec shapes and the catalog's own
// rule is to tolerate unknown content.
type entity struct {
	Kind     string `json:"kind"`
	Metadata struct {
		Name        string            `json:"name"`
		Namespace   string            `json:"namespace"`
		Title       string            `json:"title"`
		Description string            `json:"description"`
		Annotations map[string]string `json:"annotations"`
	} `json:"metadata"`
	Spec      map[string]any `json:"spec"`
	Relations []struct {
		Type      string `json:"type"`
		TargetRef string `json:"targetRef"`
	} `json:"relations"`
}

// forwardRelations maps Backstage relation types to SUPEREC predicates.
// reversed edges run target→entity (the owner owns, the parent contains).
// Inverse relation types are dropped silently-but-deliberately: their forward
// counterparts produce the same edge, so counting them would double-report.
var forwardRelations = map[string]struct {
	predicate string
	reversed  bool
}{
	"ownedby":     {"owns", true},
	"partof":      {"contains", true},
	"childof":     {"contains", true},
	"memberof":    {"contains", true},
	"dependson":   {"depends-on", false},
	"providesapi": {"implements", false},
	"consumesapi": {"calls", false},
}

var inverseRelations = map[string]bool{
	"ownerof": true, "haspart": true, "parentof": true, "hasmember": true,
	"dependencyof": true, "apiprovidedby": true, "apiconsumedby": true,
}

// specRelationSources derives relations from spec fields when an entity dump
// carries no materialized relations (for example hand-written catalog-info
// content). Each source names the spec field, the Backstage relation it
// implies, and the default target kind for bare references.
var specRelationSources = []struct {
	field       string
	relation    string
	defaultKind string
}{
	{"owner", "ownedby", "group"},
	{"system", "partof", "system"},
	{"domain", "partof", "domain"},
	{"subcomponentOf", "partof", "component"},
	{"memberOf", "memberof", "group"},
	{"dependsOn", "dependson", "component"},
	{"providesApis", "providesapi", "api"},
	{"consumesApis", "consumesapi", "api"},
}

// ExportFile reads an entities JSON file and builds a validated document.
func ExportFile(path string, options Options) (*superec.Document, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, fmt.Errorf("backstage export: %w", err)
	}
	if info.Size() > maxEntitiesBytes {
		return nil, fmt.Errorf("backstage export: entities file exceeds %d-byte limit", maxEntitiesBytes)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("backstage export: %w", err)
	}
	return Export(data, options)
}

// Export builds a validated SUPEREC document from entities JSON: either a bare
// array of entities or an object with an "items" array (the shape returned by
// the catalog's by-query endpoint).
func Export(data []byte, options Options) (*superec.Document, error) {
	if options.CreatedAt.IsZero() {
		return nil, errors.New("backstage export: creation time is required")
	}
	if options.Generator.Name == "" || options.Generator.Version == "" {
		return nil, errors.New("backstage export: generator name and version are required")
	}
	if len(data) > maxEntitiesBytes {
		return nil, fmt.Errorf("backstage export: entities input exceeds %d-byte limit", maxEntitiesBytes)
	}
	entities, err := parseEntities(data)
	if err != nil {
		return nil, err
	}
	importer := newImporter()
	for _, item := range entities {
		importer.addEntity(item)
	}
	for _, item := range entities {
		importer.addRelations(item)
	}
	graph := importer.graph()
	name := options.Name
	if name == "" {
		name = "backstage-catalog"
	}
	rootName := options.SuggestedRootName
	if rootName == "" {
		rootName = "backstage-catalog"
	}
	return superec.NewWorkspaceDocument(superec.WorkspaceInput{
		Name: name, SuggestedRootName: rootName,
	}, graph, superec.BuildOptions{
		CreatedAt: options.CreatedAt,
		Generator: options.Generator,
	})
}

func parseEntities(data []byte) ([]entity, error) {
	trimmed := strings.TrimSpace(string(data))
	if trimmed == "" {
		return nil, errors.New("backstage export: entities input is empty")
	}
	var raw json.RawMessage
	if trimmed[0] == '{' {
		var wrapper struct {
			Items json.RawMessage `json:"items"`
		}
		if err := json.Unmarshal(data, &wrapper); err != nil {
			return nil, fmt.Errorf("backstage export: entities input is invalid JSON: %w", err)
		}
		if wrapper.Items == nil {
			return nil, errors.New(`backstage export: object input requires an "items" array`)
		}
		raw = wrapper.Items
	} else {
		raw = json.RawMessage(data)
	}
	var entities []entity
	if err := json.Unmarshal(raw, &entities); err != nil {
		return nil, fmt.Errorf("backstage export: entities input is invalid JSON: %w", err)
	}
	if len(entities) > superec.MaxResources {
		return nil, fmt.Errorf("backstage export: entity count exceeds %d", superec.MaxResources)
	}
	return entities, nil
}

// importer accumulates mapped resources, edges, and coverage accounting.
type importer struct {
	resources map[string]superec.Resource // canonical ref -> resource
	edges     map[string]superec.Relationship
	entityRef map[string]bool // refs that came from real entities, not stubs
	skipped   map[string]int  // backstage kind -> count
	unknown   map[string]int  // relation type -> count
	invalid   []string        // malformed refs, bounded when reported
	stubs     int
	duplicate int
}

func newImporter() *importer {
	return &importer{
		resources: map[string]superec.Resource{},
		edges:     map[string]superec.Relationship{},
		entityRef: map[string]bool{},
		skipped:   map[string]int{},
		unknown:   map[string]int{},
	}
}

func (state *importer) addEntity(item entity) {
	kind := strings.ToLower(strings.TrimSpace(item.Kind))
	name := strings.ToLower(strings.TrimSpace(item.Metadata.Name))
	if kind == "" || name == "" || strings.ContainsAny(name, " \t/:") {
		state.skipped["malformed"]++
		return
	}
	mapped := mapKind(kind, specString(item.Spec, "type"))
	if mapped == "" {
		state.skipped[kind]++
		return
	}
	ref := canonicalRef(kind, item.Metadata.Namespace, name)
	if state.entityRef[ref] {
		state.duplicate++
		return
	}
	displayName := item.Metadata.Title
	if strings.TrimSpace(displayName) == "" {
		displayName = name
	}
	attributes := map[string]string{
		"backstage.io:kind":      kind,
		"backstage.io:namespace": refNamespace(item.Metadata.Namespace),
	}
	if specType := specString(item.Spec, "type"); specType != "" {
		attributes["backstage.io:type"] = specType
	}
	if lifecycle := specString(item.Spec, "lifecycle"); lifecycle != "" {
		attributes["backstage.io:lifecycle"] = lifecycle
	}
	if location := item.Metadata.Annotations["backstage.io/managed-by-location"]; location != "" {
		attributes["backstage.io:managed-by-location"] = location
	}
	if description := strings.TrimSpace(item.Metadata.Description); description != "" {
		attributes["description"] = description
	}
	state.entityRef[ref] = true
	state.resources[ref] = superec.Resource{
		ID: superec.StableID(mapped, "backstage", ref, ""), Kind: mapped, Name: displayName,
		Identifiers: []superec.Identifier{{Type: "backstage", Value: ref}},
		Attributes:  attributes,
	}
}

func (state *importer) addRelations(item entity) {
	kind := strings.ToLower(strings.TrimSpace(item.Kind))
	name := strings.ToLower(strings.TrimSpace(item.Metadata.Name))
	if kind == "" || name == "" {
		return
	}
	ref := canonicalRef(kind, item.Metadata.Namespace, name)
	if !state.entityRef[ref] {
		return
	}
	if len(item.Relations) > 0 {
		for _, relation := range item.Relations {
			relationType := strings.ToLower(strings.TrimSpace(relation.Type))
			target, ok := parseRef(relation.TargetRef, "")
			if relationType == "" || !ok {
				state.invalid = append(state.invalid, relation.TargetRef)
				continue
			}
			state.addEdge(ref, relationType, target)
		}
		return
	}
	for _, source := range specRelationSources {
		for _, value := range specStrings(item.Spec, source.field) {
			target, ok := parseRef(value, source.defaultKind)
			if !ok {
				state.invalid = append(state.invalid, value)
				continue
			}
			state.addEdge(ref, source.relation, target)
		}
	}
}

func (state *importer) addEdge(ref, relationType, target string) {
	if inverseRelations[relationType] {
		return
	}
	mapping, known := forwardRelations[relationType]
	if !known {
		state.unknown[relationType]++
		return
	}
	state.ensureStub(target)
	from, to := ref, target
	if mapping.reversed {
		from, to = target, ref
	}
	key := from + "\x00" + mapping.predicate + "\x00" + to
	if _, exists := state.edges[key]; exists {
		return
	}
	state.edges[key] = superec.Relationship{
		From: state.resources[from].ID, To: state.resources[to].ID,
		Type: mapping.predicate, State: "declared",
		Attributes: map[string]string{"backstage.io:relation": relationType},
		Evidence:   []superec.Evidence{},
	}
}

// ensureStub materializes a placeholder for a reference whose entity is not
// in the input. The catalog asserted the target exists; the stub records that
// assertion honestly and is marked unresolved rather than dropped.
func (state *importer) ensureStub(ref string) {
	if _, exists := state.resources[ref]; exists {
		return
	}
	kind := strings.SplitN(ref, ":", 2)[0]
	mapped := mapKind(kind, "")
	if mapped == "" {
		mapped = "resource"
	}
	name := ref[strings.LastIndex(ref, "/")+1:]
	state.stubs++
	state.resources[ref] = superec.Resource{
		ID: superec.StableID(mapped, "backstage", ref, ""), Kind: mapped, Name: name,
		Identifiers: []superec.Identifier{{Type: "backstage", Value: ref}},
		Attributes: map[string]string{
			"backstage.io:kind":       kind,
			"backstage.io:unresolved": "true",
		},
	}
}

func (state *importer) graph() superec.Graph {
	refs := make([]string, 0, len(state.resources))
	for ref := range state.resources {
		refs = append(refs, ref)
	}
	sort.Strings(refs)
	resources := make([]superec.Resource, 0, len(refs))
	for _, ref := range refs {
		resources = append(resources, state.resources[ref])
	}
	keys := make([]string, 0, len(state.edges))
	for key := range state.edges {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	relationships := make([]superec.Relationship, 0, len(keys))
	for _, key := range keys {
		relationships = append(relationships, state.edges[key])
	}
	return superec.Graph{Resources: resources, Relationships: relationships, Findings: state.coverageFindings()}
}

// coverageFindings reports everything the import did not represent, so
// nothing about the catalog disappears silently.
func (state *importer) coverageFindings() []superec.Finding {
	attributes := map[string]string{}
	if len(state.skipped) > 0 {
		attributes["skipped-kinds"] = countList(state.skipped)
	}
	if len(state.unknown) > 0 {
		attributes["unknown-relations"] = countList(state.unknown)
	}
	if state.stubs > 0 {
		attributes["unresolved-refs"] = fmt.Sprintf("%d", state.stubs)
	}
	if state.duplicate > 0 {
		attributes["duplicate-entities"] = fmt.Sprintf("%d", state.duplicate)
	}
	if len(state.invalid) > 0 {
		listed := state.invalid
		if len(listed) > maxListedRefs {
			listed = listed[:maxListedRefs]
		}
		attributes["invalid-refs"] = fmt.Sprintf("%d", len(state.invalid))
		attributes["invalid-ref-samples"] = strings.Join(listed, ",")
	}
	if len(attributes) == 0 {
		return []superec.Finding{}
	}
	return []superec.Finding{{
		ID: "finding:backstage:import-coverage", Category: "unsupported-format",
		Severity: "info", Status: "open", Confidence: "high",
		Title: "Backstage catalog content not fully represented in this export",
		Description: "The exporter maps core catalog kinds and forward relations only; " +
			"skipped kinds, unknown relation types, unresolved references, duplicates, " +
			"and malformed references are counted here instead of disappearing.",
		Subjects:    []string{},
		Evidence:    []superec.Evidence{},
		Attributes:  attributes,
		Remediation: "Review the counted omissions; extend the mapping profile or repair catalog data as needed.",
	}}
}

func countList(counts map[string]int) string {
	keys := make([]string, 0, len(counts))
	for key := range counts {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, key := range keys {
		parts = append(parts, fmt.Sprintf("%s:%d", key, counts[key]))
	}
	return strings.Join(parts, ",")
}

// mapKind maps a Backstage kind (and optional spec.type) onto a SUPEREC
// resource kind token. Empty means the kind is not represented.
func mapKind(kind, specType string) string {
	switch kind {
	case "component", "resource":
		if isToken(specType) {
			return specType
		}
		return kind
	case "api":
		return "api"
	case "system":
		return "system"
	case "domain":
		return "portfolio"
	case "group", "user":
		return "actor"
	default:
		return ""
	}
}

// canonicalRef renders the normalized kind:namespace/name entity reference.
func canonicalRef(kind, namespace, name string) string {
	return kind + ":" + refNamespace(namespace) + "/" + name
}

func refNamespace(namespace string) string {
	namespace = strings.ToLower(strings.TrimSpace(namespace))
	if namespace == "" {
		return "default"
	}
	return namespace
}

// parseRef normalizes a Backstage entity reference of the form
// [kind:][namespace/]name. defaultKind fills bare references from spec
// fields; relation targetRefs must carry their kind explicitly.
func parseRef(value, defaultKind string) (string, bool) {
	value = strings.ToLower(strings.TrimSpace(value))
	kind := defaultKind
	if before, after, found := strings.Cut(value, ":"); found {
		kind, value = before, after
	}
	namespace := ""
	if before, after, found := strings.Cut(value, "/"); found {
		namespace, value = before, after
	}
	if kind == "" || value == "" || strings.ContainsAny(kind+namespace+value, " \t:/") {
		return "", false
	}
	return canonicalRef(kind, namespace, value), true
}

func specString(spec map[string]any, key string) string {
	value, _ := spec[key].(string)
	return strings.ToLower(strings.TrimSpace(value))
}

func specStrings(spec map[string]any, key string) []string {
	switch value := spec[key].(type) {
	case string:
		if strings.TrimSpace(value) == "" {
			return nil
		}
		return []string{value}
	case []any:
		values := make([]string, 0, len(value))
		for _, item := range value {
			if text, ok := item.(string); ok && strings.TrimSpace(text) != "" {
				values = append(values, text)
			}
		}
		return values
	default:
		return nil
	}
}

func isToken(value string) bool {
	if value == "" || len(value) > 128 {
		return false
	}
	for index, current := range value {
		if (current >= 'a' && current <= 'z') || (current >= '0' && current <= '9') ||
			(index > 0 && (current == '-' || current == '.' || current == ':')) {
			continue
		}
		return false
	}
	return true
}
