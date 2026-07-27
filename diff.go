package superec

import (
	"encoding/json"
	"fmt"
	"sort"
)

// DiffSection identifies one compared document section.
type DiffSection string

const (
	DiffSectionResources     DiffSection = "resources"
	DiffSectionRelationships DiffSection = "relationships"
	DiffSectionFindings      DiffSection = "findings"
)

// DiffReportFormat is the stable machine-report token for graph diffs.
const DiffReportFormat = "superec-diff-report/0"

// Stable diff-event tokens so CI gates and agents match graph events without
// parsing prose.
const (
	DiffEventResourceAdded               = "resource-added"
	DiffEventResourceRemoved             = "resource-removed"
	DiffEventResourceChanged             = "resource-changed"
	DiffEventRelationshipAdded           = "relationship-added"
	DiffEventRelationshipRemoved         = "relationship-removed"
	DiffEventRelationshipChanged         = "relationship-changed"
	DiffEventRelationshipStateTransition = "relationship-state-transition"
	DiffEventFindingAdded                = "finding-added"
	DiffEventFindingRemoved              = "finding-removed"
	DiffEventFindingChanged              = "finding-changed"
)

// DiffOptions selects the compared sections. Zero-value options compare
// resources, relationships, and findings.
type DiffOptions struct {
	// Sections restricts the comparison; nil compares every section, and an
	// empty non-nil slice compares nothing.
	Sections []DiffSection
}

// DiffFieldChange describes one changed field. Old and New are RFC 8785
// canonical JSON renderings of the field values, so comparison and display
// are well-defined for every value shape.
type DiffFieldChange struct {
	Field string `json:"field"`
	Old   string `json:"old"`
	New   string `json:"new"`
}

// DiffResource identifies a resource in a diff section.
type DiffResource struct {
	ID            string `json:"id"`
	Kind          string `json:"kind"`
	UntrustedName string `json:"untrustedName"`
}

// DiffResourceChange describes field-level changes to one resource.
type DiffResourceChange struct {
	DiffResource
	Fields []DiffFieldChange `json:"fields"`
}

// DiffEdge identifies a relationship by the normative edge identity:
// (from, to, type, scope, state). Two implementations diff identically
// because identity never depends on document ordering or attributes.
type DiffEdge struct {
	From  string `json:"from"`
	To    string `json:"to"`
	Type  string `json:"type"`
	Scope string `json:"scope,omitempty"`
	State string `json:"state"`
}

// DiffEdgeChange describes attribute, evidence, or extension changes on one
// edge identity.
type DiffEdgeChange struct {
	DiffEdge
	Fields []DiffFieldChange `json:"fields"`
}

// DiffStateTransition records an edge whose non-state content is unchanged
// while its state moved, for example declared → resolved.
type DiffStateTransition struct {
	From     string `json:"from"`
	To       string `json:"to"`
	Type     string `json:"type"`
	Scope    string `json:"scope,omitempty"`
	OldState string `json:"oldState"`
	NewState string `json:"newState"`
}

// DiffFinding identifies a finding in a diff section.
type DiffFinding struct {
	ID             string `json:"id"`
	Severity       string `json:"severity"`
	Status         string `json:"status"`
	UntrustedTitle string `json:"untrustedTitle"`
}

// DiffFindingChange describes field-level changes to one finding.
type DiffFindingChange struct {
	DiffFinding
	Fields []DiffFieldChange `json:"fields"`
}

// DiffResources is the resource section of a diff report.
type DiffResources struct {
	Added   []DiffResource       `json:"added"`
	Removed []DiffResource       `json:"removed"`
	Changed []DiffResourceChange `json:"changed"`
}

// DiffRelationships is the relationship section of a diff report.
type DiffRelationships struct {
	Added            []DiffEdge            `json:"added"`
	Removed          []DiffEdge            `json:"removed"`
	Changed          []DiffEdgeChange      `json:"changed"`
	StateTransitions []DiffStateTransition `json:"stateTransitions"`
}

// DiffFindings is the finding section of a diff report.
type DiffFindings struct {
	Added   []DiffFinding       `json:"added"`
	Removed []DiffFinding       `json:"removed"`
	Changed []DiffFindingChange `json:"changed"`
}

// DiffEvent is one flat, gate-consumable graph event with a stable token.
type DiffEvent struct {
	Event    string   `json:"event"`
	Subject  string   `json:"subject"`
	Fields   []string `json:"fields,omitempty"`
	OldState string   `json:"oldState,omitempty"`
	NewState string   `json:"newState,omitempty"`
}

// DiffSummary counts every diff section so gates read numbers, not prose.
type DiffSummary struct {
	ResourcesAdded               int `json:"resourcesAdded"`
	ResourcesRemoved             int `json:"resourcesRemoved"`
	ResourcesChanged             int `json:"resourcesChanged"`
	RelationshipsAdded           int `json:"relationshipsAdded"`
	RelationshipsRemoved         int `json:"relationshipsRemoved"`
	RelationshipsChanged         int `json:"relationshipsChanged"`
	RelationshipStateTransitions int `json:"relationshipStateTransitions"`
	FindingsAdded                int `json:"findingsAdded"`
	FindingsRemoved              int `json:"findingsRemoved"`
	FindingsChanged              int `json:"findingsChanged"`
	TotalChanges                 int `json:"totalChanges"`
}

// DiffReport is the stable machine-readable semantic graph diff. Document
// strings appear only in dedicated untrusted fields or as canonical JSON
// field values.
type DiffReport struct {
	ReportFormat     string            `json:"reportFormat"`
	OldDigest        string            `json:"oldDigest"`
	NewDigest        string            `json:"newDigest"`
	IdenticalDigests bool              `json:"identicalDigests"`
	ContentTrust     string            `json:"contentTrust"`
	Sections         []DiffSection     `json:"sections"`
	Resources        DiffResources     `json:"resources"`
	Relationships    DiffRelationships `json:"relationships"`
	Findings         DiffFindings      `json:"findings"`
	Events           []DiffEvent       `json:"events"`
	Summary          DiffSummary       `json:"summary"`
}

// Diff validates both documents and computes a deterministic semantic graph
// diff. Comparison runs on RFC 8785 canonicalized values, so it never depends
// on document ordering, formatting, or runtime. Neither document is mutated.
func Diff(oldDocument, newDocument *Document, options DiffOptions) (*DiffReport, error) {
	if err := Validate(oldDocument); err != nil {
		return nil, err
	}
	if err := Validate(newDocument); err != nil {
		return nil, err
	}
	sections, err := resolveDiffSections(options.Sections)
	if err != nil {
		return nil, err
	}
	report := &DiffReport{
		ReportFormat:     DiffReportFormat,
		OldDigest:        oldDocument.Integrity.Digest,
		NewDigest:        newDocument.Integrity.Digest,
		IdenticalDigests: oldDocument.Integrity.Digest == newDocument.Integrity.Digest,
		ContentTrust:     ContentTrustRule,
		Sections:         sections,
		Resources: DiffResources{
			Added: []DiffResource{}, Removed: []DiffResource{}, Changed: []DiffResourceChange{},
		},
		Relationships: DiffRelationships{
			Added: []DiffEdge{}, Removed: []DiffEdge{}, Changed: []DiffEdgeChange{},
			StateTransitions: []DiffStateTransition{},
		},
		Findings: DiffFindings{
			Added: []DiffFinding{}, Removed: []DiffFinding{}, Changed: []DiffFindingChange{},
		},
		Events: []DiffEvent{},
	}
	for _, section := range sections {
		switch section {
		case DiffSectionResources:
			diffResources(oldDocument, newDocument, report)
		case DiffSectionRelationships:
			diffRelationships(oldDocument, newDocument, report)
		case DiffSectionFindings:
			diffFindings(oldDocument, newDocument, report)
		}
	}
	report.Summary = DiffSummary{
		ResourcesAdded:               len(report.Resources.Added),
		ResourcesRemoved:             len(report.Resources.Removed),
		ResourcesChanged:             len(report.Resources.Changed),
		RelationshipsAdded:           len(report.Relationships.Added),
		RelationshipsRemoved:         len(report.Relationships.Removed),
		RelationshipsChanged:         len(report.Relationships.Changed),
		RelationshipStateTransitions: len(report.Relationships.StateTransitions),
		FindingsAdded:                len(report.Findings.Added),
		FindingsRemoved:              len(report.Findings.Removed),
		FindingsChanged:              len(report.Findings.Changed),
		TotalChanges:                 len(report.Events),
	}
	return report, nil
}

func resolveDiffSections(sections []DiffSection) ([]DiffSection, error) {
	if sections == nil {
		return []DiffSection{DiffSectionResources, DiffSectionRelationships, DiffSectionFindings}, nil
	}
	resolved := make([]DiffSection, 0, len(sections))
	seen := make(map[DiffSection]bool, len(sections))
	for index, section := range sections {
		switch section {
		case DiffSectionResources, DiffSectionRelationships, DiffSectionFindings:
			if !seen[section] {
				seen[section] = true
				resolved = append(resolved, section)
			}
		default:
			return nil, validationError(
				CodeEnvelope,
				fmt.Sprintf("diff.sections[%d]", index),
				fmt.Sprintf("unsupported diff section %q", section),
				nil,
			)
		}
	}
	return resolved, nil
}

// canonicalField renders a fixed-schema field value as canonical JSON.
// Marshaling and canonicalization cannot fail: every value compared here is
// composed of strings, string maps, and validated extension JSON.
func canonicalField(value any) string {
	data, _ := json.Marshal(value)
	canonical, _ := Canonicalize(data)
	return string(canonical)
}

// diffFieldChanges compares two field values. A cheap exact-equality fast
// path answers the common unchanged case without allocation; only mismatches
// pay for canonical comparison, which remains the authority on equality.
func diffFieldChanges(changes []DiffFieldChange, field string, oldValue, newValue any, fastEqual func() bool) []DiffFieldChange {
	if fastEqual() {
		return changes
	}
	oldCanonical := canonicalField(oldValue)
	newCanonical := canonicalField(newValue)
	if oldCanonical == newCanonical {
		return changes
	}
	return append(changes, DiffFieldChange{Field: field, Old: oldCanonical, New: newCanonical})
}

func stringSlicesEqual(left, right []string) bool {
	if len(left) != len(right) {
		return false
	}
	for index := range left {
		if left[index] != right[index] {
			return false
		}
	}
	return true
}

func stringMapsEqual(left, right map[string]string) bool {
	if len(left) != len(right) {
		return false
	}
	for key, value := range left {
		other, ok := right[key]
		if !ok || other != value {
			return false
		}
	}
	return true
}

// extensionsFastEqual is exact byte equality; a false result only falls back
// to canonical comparison, so formatting differences never cause false
// "changed" reports.
func extensionsFastEqual(left, right Extensions) bool {
	if len(left) != len(right) {
		return false
	}
	for key, raw := range left {
		other, ok := right[key]
		if !ok || string(other) != string(raw) {
			return false
		}
	}
	return true
}

func identifiersFastEqual(left, right []Identifier) bool {
	if len(left) != len(right) {
		return false
	}
	for index := range left {
		if left[index].Type != right[index].Type || left[index].Value != right[index].Value ||
			!extensionsFastEqual(left[index].Extensions, right[index].Extensions) {
			return false
		}
	}
	return true
}

func evidenceFastEqual(left, right []Evidence) bool {
	if len(left) != len(right) {
		return false
	}
	for index := range left {
		if left[index].Source != right[index].Source || left[index].Confidence != right[index].Confidence ||
			left[index].Kind != right[index].Kind ||
			!extensionsFastEqual(left[index].Extensions, right[index].Extensions) {
			return false
		}
	}
	return true
}

func fieldNames(fields []DiffFieldChange) []string {
	names := make([]string, 0, len(fields))
	for _, field := range fields {
		names = append(names, field.Field)
	}
	return names
}

func newDiffResource(resource Resource) DiffResource {
	return DiffResource{
		ID:            resource.ID,
		Kind:          resource.Kind,
		UntrustedName: sanitizeContextText(resource.Name, contextLabelRunes),
	}
}

func diffResources(oldDocument, newDocument *Document, report *DiffReport) {
	oldByID := make(map[string]Resource, len(oldDocument.Resources))
	for _, resource := range oldDocument.Resources {
		oldByID[resource.ID] = resource
	}
	newByID := make(map[string]Resource, len(newDocument.Resources))
	for _, resource := range newDocument.Resources {
		newByID[resource.ID] = resource
	}
	for _, id := range sortedKeys(oldByID) {
		if _, kept := newByID[id]; !kept {
			report.Resources.Removed = append(report.Resources.Removed, newDiffResource(oldByID[id]))
		}
	}
	for _, id := range sortedKeys(newByID) {
		oldResource, existed := oldByID[id]
		newResource := newByID[id]
		if !existed {
			report.Resources.Added = append(report.Resources.Added, newDiffResource(newResource))
			continue
		}
		fields := resourceFieldChanges(oldResource, newResource)
		if len(fields) > 0 {
			report.Resources.Changed = append(report.Resources.Changed, DiffResourceChange{
				DiffResource: newDiffResource(newResource),
				Fields:       fields,
			})
		}
	}
	for _, resource := range report.Resources.Added {
		report.Events = append(report.Events, DiffEvent{Event: DiffEventResourceAdded, Subject: resource.ID})
	}
	for _, resource := range report.Resources.Removed {
		report.Events = append(report.Events, DiffEvent{Event: DiffEventResourceRemoved, Subject: resource.ID})
	}
	for _, change := range report.Resources.Changed {
		report.Events = append(report.Events, DiffEvent{
			Event: DiffEventResourceChanged, Subject: change.ID, Fields: fieldNames(change.Fields),
		})
	}
}

func resourceFieldChanges(oldResource, newResource Resource) []DiffFieldChange {
	changes := []DiffFieldChange{}
	changes = diffFieldChanges(changes, "kind", oldResource.Kind, newResource.Kind, func() bool { return oldResource.Kind == newResource.Kind })
	changes = diffFieldChanges(changes, "name", oldResource.Name, newResource.Name, func() bool { return oldResource.Name == newResource.Name })
	changes = diffFieldChanges(changes, "version", oldResource.Version, newResource.Version, func() bool { return oldResource.Version == newResource.Version })
	changes = diffFieldChanges(changes, "ecosystem", oldResource.Ecosystem, newResource.Ecosystem, func() bool { return oldResource.Ecosystem == newResource.Ecosystem })
	changes = diffFieldChanges(changes, "identifiers", oldResource.Identifiers, newResource.Identifiers, func() bool {
		return identifiersFastEqual(oldResource.Identifiers, newResource.Identifiers)
	})
	changes = diffFieldChanges(changes, "attributes", oldResource.Attributes, newResource.Attributes, func() bool {
		return stringMapsEqual(oldResource.Attributes, newResource.Attributes)
	})
	changes = diffFieldChanges(changes, "extensions", oldResource.Extensions, newResource.Extensions, func() bool {
		return extensionsFastEqual(oldResource.Extensions, newResource.Extensions)
	})
	return changes
}

// edgeIdentity is the normative edge identity key: (from, to, type, scope,
// state). Document order, attributes, evidence, and extensions never affect
// identity.
func edgeIdentity(relationship Relationship) string {
	return relationship.From + "\x00" + relationship.To + "\x00" + relationship.Type +
		"\x00" + relationship.Scope + "\x00" + relationship.State
}

func edgeGroupIdentity(relationship Relationship) string {
	return relationship.From + "\x00" + relationship.To + "\x00" + relationship.Type +
		"\x00" + relationship.Scope
}

// edgeBodyCanonical canonicalizes everything except the state, so state-only
// moves pair up as explicit transitions.
func edgeBodyCanonical(relationship Relationship) string {
	return canonicalField(struct {
		Attributes map[string]string `json:"attributes"`
		Evidence   []Evidence        `json:"evidence"`
		Extensions Extensions        `json:"extensions,omitempty"`
	}{relationship.Attributes, relationship.Evidence, relationship.Extensions})
}

func newDiffEdge(relationship Relationship) DiffEdge {
	edge := DiffEdge{
		From:  relationship.From,
		To:    relationship.To,
		Type:  relationship.Type,
		State: relationshipState(relationship),
	}
	if relationship.Scope != "" {
		edge.Scope = sanitizeContextText(relationship.Scope, contextLabelRunes)
	}
	return edge
}

func edgeSubject(edge DiffEdge) string {
	return fmt.Sprintf("%s -[%s]-> %s (scope %q, state %q)", edge.From, edge.Type, edge.To, edge.Scope, edge.State)
}

func sortDiffEdges(edges []DiffEdge) {
	sort.Slice(edges, func(i, j int) bool {
		if edges[i].From != edges[j].From {
			return edges[i].From < edges[j].From
		}
		if edges[i].To != edges[j].To {
			return edges[i].To < edges[j].To
		}
		if edges[i].Type != edges[j].Type {
			return edges[i].Type < edges[j].Type
		}
		if edges[i].Scope != edges[j].Scope {
			return edges[i].Scope < edges[j].Scope
		}
		return edges[i].State < edges[j].State
	})
}

func diffRelationships(oldDocument, newDocument *Document, report *DiffReport) {
	oldGroups := groupEdgesByIdentity(oldDocument.Relationships)
	newGroups := groupEdgesByIdentity(newDocument.Relationships)
	removed := []Relationship{}
	added := []Relationship{}
	for _, key := range sortedKeys(oldGroups) {
		if _, kept := newGroups[key]; !kept {
			removed = append(removed, oldGroups[key]...)
		}
	}
	for _, key := range sortedKeys(newGroups) {
		oldGroup, existed := oldGroups[key]
		newGroup := newGroups[key]
		if !existed {
			added = append(added, newGroup...)
			continue
		}
		paired := min(len(oldGroup), len(newGroup))
		for index := 0; index < paired; index++ {
			fields := relationshipFieldChanges(oldGroup[index], newGroup[index])
			if len(fields) > 0 {
				report.Relationships.Changed = append(report.Relationships.Changed, DiffEdgeChange{
					DiffEdge: newDiffEdge(newGroup[index]),
					Fields:   fields,
				})
			}
		}
		removed = append(removed, oldGroup[paired:]...)
		added = append(added, newGroup[paired:]...)
	}
	transitions, removed, added := pairStateTransitions(removed, added)
	report.Relationships.StateTransitions = transitions
	for _, relationship := range removed {
		report.Relationships.Removed = append(report.Relationships.Removed, newDiffEdge(relationship))
	}
	for _, relationship := range added {
		report.Relationships.Added = append(report.Relationships.Added, newDiffEdge(relationship))
	}
	sortDiffEdges(report.Relationships.Added)
	sortDiffEdges(report.Relationships.Removed)
	sort.Slice(report.Relationships.Changed, func(i, j int) bool {
		return edgeIdentityLess(report.Relationships.Changed[i].DiffEdge, report.Relationships.Changed[j].DiffEdge)
	})
	emitRelationshipEvents(report)
}

// groupEdgesByIdentity buckets relationships by edge identity. Within one
// bucket entries sort by full canonical content, so duplicate-edge pairing is
// deterministic.
func groupEdgesByIdentity(relationships []Relationship) map[string][]Relationship {
	groups := make(map[string][]Relationship)
	for _, relationship := range relationships {
		key := edgeIdentity(relationship)
		groups[key] = append(groups[key], relationship)
	}
	for key := range groups {
		if group := groups[key]; len(group) > 1 {
			sort.Slice(group, func(i, j int) bool {
				return canonicalField(group[i]) < canonicalField(group[j])
			})
		}
	}
	return groups
}

func relationshipFieldChanges(oldRelationship, newRelationship Relationship) []DiffFieldChange {
	changes := []DiffFieldChange{}
	changes = diffFieldChanges(changes, "attributes", oldRelationship.Attributes, newRelationship.Attributes, func() bool {
		return stringMapsEqual(oldRelationship.Attributes, newRelationship.Attributes)
	})
	changes = diffFieldChanges(changes, "evidence", oldRelationship.Evidence, newRelationship.Evidence, func() bool {
		return evidenceFastEqual(oldRelationship.Evidence, newRelationship.Evidence)
	})
	changes = diffFieldChanges(changes, "extensions", oldRelationship.Extensions, newRelationship.Extensions, func() bool {
		return extensionsFastEqual(oldRelationship.Extensions, newRelationship.Extensions)
	})
	return changes
}

func edgeIdentityLess(left, right DiffEdge) bool {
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
}

// pairStateTransitions pairs removed and added edges that share
// (from, to, type, scope) and identical non-state content into explicit
// state transitions instead of remove+add pairs.
func pairStateTransitions(removed, added []Relationship) ([]DiffStateTransition, []Relationship, []Relationship) {
	removedByGroup := make(map[string][]int)
	for index, relationship := range removed {
		removedByGroup[edgeGroupIdentity(relationship)] = append(removedByGroup[edgeGroupIdentity(relationship)], index)
	}
	transitions := []DiffStateTransition{}
	pairedRemoved := make(map[int]bool)
	pairedAdded := make(map[int]bool)
	for addedIndex, addedRelationship := range added {
		for _, removedIndex := range removedByGroup[edgeGroupIdentity(addedRelationship)] {
			if pairedRemoved[removedIndex] {
				continue
			}
			removedRelationship := removed[removedIndex]
			if edgeBodyCanonical(removedRelationship) != edgeBodyCanonical(addedRelationship) {
				continue
			}
			pairedRemoved[removedIndex] = true
			pairedAdded[addedIndex] = true
			transition := DiffStateTransition{
				From:     addedRelationship.From,
				To:       addedRelationship.To,
				Type:     addedRelationship.Type,
				OldState: relationshipState(removedRelationship),
				NewState: relationshipState(addedRelationship),
			}
			if addedRelationship.Scope != "" {
				transition.Scope = sanitizeContextText(addedRelationship.Scope, contextLabelRunes)
			}
			transitions = append(transitions, transition)
			break
		}
	}
	if len(pairedRemoved) > 0 {
		keptRemoved := make([]Relationship, 0, len(removed)-len(pairedRemoved))
		for index, relationship := range removed {
			if !pairedRemoved[index] {
				keptRemoved = append(keptRemoved, relationship)
			}
		}
		removed = keptRemoved
		keptAdded := make([]Relationship, 0, len(added)-len(pairedAdded))
		for index, relationship := range added {
			if !pairedAdded[index] {
				keptAdded = append(keptAdded, relationship)
			}
		}
		added = keptAdded
	}
	sort.Slice(transitions, func(i, j int) bool {
		left, right := transitions[i], transitions[j]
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
		if left.OldState != right.OldState {
			return left.OldState < right.OldState
		}
		return left.NewState < right.NewState
	})
	return transitions, removed, added
}

func emitRelationshipEvents(report *DiffReport) {
	for _, edge := range report.Relationships.Added {
		report.Events = append(report.Events, DiffEvent{Event: DiffEventRelationshipAdded, Subject: edgeSubject(edge)})
	}
	for _, edge := range report.Relationships.Removed {
		report.Events = append(report.Events, DiffEvent{Event: DiffEventRelationshipRemoved, Subject: edgeSubject(edge)})
	}
	for _, change := range report.Relationships.Changed {
		report.Events = append(report.Events, DiffEvent{
			Event: DiffEventRelationshipChanged, Subject: edgeSubject(change.DiffEdge), Fields: fieldNames(change.Fields),
		})
	}
	for _, transition := range report.Relationships.StateTransitions {
		report.Events = append(report.Events, DiffEvent{
			Event: DiffEventRelationshipStateTransition,
			Subject: fmt.Sprintf("%s -[%s]-> %s (scope %q)",
				transition.From, transition.Type, transition.To, transition.Scope),
			OldState: transition.OldState,
			NewState: transition.NewState,
		})
	}
}

func diffFindings(oldDocument, newDocument *Document, report *DiffReport) {
	oldByID := make(map[string]Finding, len(oldDocument.Findings))
	for _, finding := range oldDocument.Findings {
		oldByID[finding.ID] = finding
	}
	newByID := make(map[string]Finding, len(newDocument.Findings))
	for _, finding := range newDocument.Findings {
		newByID[finding.ID] = finding
	}
	for _, id := range sortedKeys(oldByID) {
		if _, kept := newByID[id]; !kept {
			report.Findings.Removed = append(report.Findings.Removed, newDiffFinding(oldByID[id]))
		}
	}
	for _, id := range sortedKeys(newByID) {
		oldFinding, existed := oldByID[id]
		newFinding := newByID[id]
		if !existed {
			report.Findings.Added = append(report.Findings.Added, newDiffFinding(newFinding))
			continue
		}
		fields := findingFieldChanges(oldFinding, newFinding)
		if len(fields) > 0 {
			report.Findings.Changed = append(report.Findings.Changed, DiffFindingChange{
				DiffFinding: newDiffFinding(newFinding),
				Fields:      fields,
			})
		}
	}
	for _, finding := range report.Findings.Added {
		report.Events = append(report.Events, DiffEvent{Event: DiffEventFindingAdded, Subject: finding.ID})
	}
	for _, finding := range report.Findings.Removed {
		report.Events = append(report.Events, DiffEvent{Event: DiffEventFindingRemoved, Subject: finding.ID})
	}
	for _, change := range report.Findings.Changed {
		report.Events = append(report.Events, DiffEvent{
			Event: DiffEventFindingChanged, Subject: change.ID, Fields: fieldNames(change.Fields),
		})
	}
}

func newDiffFinding(finding Finding) DiffFinding {
	return DiffFinding{
		ID:             finding.ID,
		Severity:       finding.Severity,
		Status:         finding.Status,
		UntrustedTitle: sanitizeContextText(finding.Title, contextLabelRunes),
	}
}

func findingFieldChanges(oldFinding, newFinding Finding) []DiffFieldChange {
	changes := []DiffFieldChange{}
	changes = diffFieldChanges(changes, "category", oldFinding.Category, newFinding.Category, func() bool { return oldFinding.Category == newFinding.Category })
	changes = diffFieldChanges(changes, "severity", oldFinding.Severity, newFinding.Severity, func() bool { return oldFinding.Severity == newFinding.Severity })
	changes = diffFieldChanges(changes, "status", oldFinding.Status, newFinding.Status, func() bool { return oldFinding.Status == newFinding.Status })
	changes = diffFieldChanges(changes, "confidence", oldFinding.Confidence, newFinding.Confidence, func() bool { return oldFinding.Confidence == newFinding.Confidence })
	changes = diffFieldChanges(changes, "title", oldFinding.Title, newFinding.Title, func() bool { return oldFinding.Title == newFinding.Title })
	changes = diffFieldChanges(changes, "description", oldFinding.Description, newFinding.Description, func() bool { return oldFinding.Description == newFinding.Description })
	changes = diffFieldChanges(changes, "subjects", oldFinding.Subjects, newFinding.Subjects, func() bool {
		return stringSlicesEqual(oldFinding.Subjects, newFinding.Subjects)
	})
	changes = diffFieldChanges(changes, "evidence", oldFinding.Evidence, newFinding.Evidence, func() bool {
		return evidenceFastEqual(oldFinding.Evidence, newFinding.Evidence)
	})
	changes = diffFieldChanges(changes, "attributes", oldFinding.Attributes, newFinding.Attributes, func() bool {
		return stringMapsEqual(oldFinding.Attributes, newFinding.Attributes)
	})
	changes = diffFieldChanges(changes, "remediation", oldFinding.Remediation, newFinding.Remediation, func() bool { return oldFinding.Remediation == newFinding.Remediation })
	changes = diffFieldChanges(changes, "extensions", oldFinding.Extensions, newFinding.Extensions, func() bool {
		return extensionsFastEqual(oldFinding.Extensions, newFinding.Extensions)
	})
	return changes
}

func sortedKeys[V any](values map[string]V) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}
