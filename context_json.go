package superec

import (
	"encoding/json"
	"sort"
)

// JSON context-pack projections. Untrusted document strings are sanitized,
// packed into dedicated untrusted* fields, and never interpolated into
// structural keys or messages. Entries assemble as pre-marshaled raw messages
// so each entry is serialized exactly once.

type contextPackJSON struct {
	PackFormat    string                `json:"packFormat"`
	SourceDigest  string                `json:"sourceDigest"`
	Semantics     Semantics             `json:"semantics"`
	Generator     Generator             `json:"generator"`
	CreatedAt     string                `json:"createdAt"`
	Workspace     *contextWorkspaceJSON `json:"workspace,omitempty"`
	Resources     []json.RawMessage     `json:"resources"`
	Relationships []json.RawMessage     `json:"relationships"`
	Findings      []json.RawMessage     `json:"findings"`
	Elided        *contextElidedJSON    `json:"elided,omitempty"`
}

type contextWorkspaceJSON struct {
	UntrustedName        string   `json:"untrustedName"`
	RootMode             string   `json:"rootMode"`
	SuggestedRootName    string   `json:"suggestedRootName,omitempty"`
	ExcludedRepositories []string `json:"excludedRepositories,omitempty"`
	Aliases              []string `json:"aliases,omitempty"`
	NestedCheckouts      []string `json:"nestedCheckouts,omitempty"`
	OwnershipOverrides   []string `json:"ownershipOverrides,omitempty"`
	CIConnections        []string `json:"ciConnections,omitempty"`
	CIMappings           []string `json:"ciMappings,omitempty"`
}

type contextResourceJSON struct {
	ID            string `json:"id"`
	Kind          string `json:"kind"`
	UntrustedName string `json:"untrustedName"`
	Version       string `json:"version,omitempty"`
	Ecosystem     string `json:"ecosystem,omitempty"`
}

type contextRelationshipJSON struct {
	From       string `json:"from"`
	To         string `json:"to"`
	Type       string `json:"type"`
	State      string `json:"state"`
	Scope      string `json:"scope,omitempty"`
	Confidence string `json:"confidence,omitempty"`
	Evidence   int    `json:"evidence,omitempty"`
}

type contextFindingJSON struct {
	ID             string   `json:"id"`
	Severity       string   `json:"severity"`
	Status         string   `json:"status"`
	Confidence     string   `json:"confidence"`
	UntrustedTitle string   `json:"untrustedTitle"`
	Subjects       []string `json:"subjects"`
}

type contextElidedJSON struct {
	WorkspaceEntries int            `json:"workspaceEntries,omitempty"`
	Resources        map[string]int `json:"resources,omitempty"`
	Relationships    int            `json:"relationships,omitempty"`
	Findings         int            `json:"findings,omitempty"`
}

// renderJSONContext renders the structured superec-context-pack/0 object under
// the same explicit, counted budget rules as the Markdown pack.
func renderJSONContext(plan *contextPlan, budget int) ([]byte, *contextElisions, error) {
	pack := contextPackJSON{
		PackFormat:    ContextPackFormat,
		SourceDigest:  plan.document.Integrity.Digest,
		Semantics:     plan.document.Semantics,
		Generator:     plan.document.Metadata.Generator,
		CreatedAt:     plan.document.Metadata.CreatedAt,
		Resources:     []json.RawMessage{},
		Relationships: []json.RawMessage{},
		Findings:      []json.RawMessage{},
	}
	var workspace *contextWorkspaceJSON
	if plan.sections[ContextSectionWorkspace] {
		projection := jsonWorkspaceProjection(plan.document.Workspace)
		workspace = &projection
	}
	resources := jsonResourceEntries(plan.resources)
	relationships := jsonRelationshipEntries(plan.relationships)
	findings := jsonFindingEntries(plan.findings)

	maximal := newContextElisions()
	if workspace != nil {
		maximal.workspace = workspaceEntryCount(plan.document.Workspace)
	}
	for _, resource := range resources {
		maximal.resources[resource.Kind]++
	}
	maximal.relationships = len(relationships)
	maximal.findings = len(findings)

	base := len(marshalContextJSON(pack))
	reserve := len(`,"elided":`) + len(marshalContextJSON(maximal.toJSON()))
	if base+reserve > budget {
		return nil, nil, validationError(
			CodeSize,
			"context.budgetBytes",
			"context pack envelope exceeds the byte budget",
			nil,
		)
	}
	elisions := newContextElisions()
	current := base
	if workspace != nil {
		cost := len(`,"workspace":`) + len(marshalContextJSON(workspace))
		if current+cost+reserve <= budget {
			pack.Workspace = workspace
			current += cost
		} else {
			elisions.workspace = maximal.workspace
		}
	}
	eliding := false
	current, pack.Resources = includeJSONEntries(current, reserve, budget, &eliding, resources, func(resource contextResourceJSON) {
		elisions.resources[resource.Kind]++
	})
	current, pack.Relationships = includeJSONEntries(current, reserve, budget, &eliding, relationships, func(contextRelationshipJSON) {
		elisions.relationships++
	})
	_, pack.Findings = includeJSONEntries(current, reserve, budget, &eliding, findings, func(contextFindingJSON) {
		elisions.findings++
	})
	if elisions.total() > 0 {
		pack.Elided = elisions.toJSON()
	}
	return marshalContextJSON(pack), elisions, nil
}

// includeJSONEntries greedily packs entries in order, serializing each
// included entry exactly once. Once one entry exceeds the remaining budget,
// it and every later entry are counted as elided without serialization work.
func includeJSONEntries[T any](
	current, reserve, budget int,
	eliding *bool,
	entries []T,
	elide func(T),
) (int, []json.RawMessage) {
	included := make([]json.RawMessage, 0, len(entries))
	for _, entry := range entries {
		if *eliding {
			elide(entry)
			continue
		}
		raw := marshalContextJSON(entry)
		cost := len(raw)
		if len(included) > 0 {
			cost++
		}
		if current+cost+reserve > budget {
			*eliding = true
			elide(entry)
			continue
		}
		current += cost
		included = append(included, raw)
	}
	return current, included
}

func jsonWorkspaceProjection(workspace *Workspace) contextWorkspaceJSON {
	projection := contextWorkspaceJSON{
		UntrustedName: sanitizeContextText(workspace.Name, contextLabelRunes),
		RootMode:      workspace.Root.Mode,
	}
	if workspace.Root.SuggestedName != "" {
		projection.SuggestedRootName = sanitizeContextText(workspace.Root.SuggestedName, contextLabelRunes)
	}
	configuration := workspace.Configuration
	for _, repository := range SortedCapabilityCopy(configuration.ExcludedRepositories) {
		projection.ExcludedRepositories = append(projection.ExcludedRepositories, sanitizeContextText(repository, contextLabelRunes))
	}
	aliases := append([]Alias(nil), configuration.Aliases...)
	sort.Slice(aliases, func(i, j int) bool {
		if aliases[i].From != aliases[j].From {
			return aliases[i].From < aliases[j].From
		}
		return aliases[i].To < aliases[j].To
	})
	for _, alias := range aliases {
		projection.Aliases = append(projection.Aliases,
			sanitizeContextText(alias.From, contextLabelRunes)+" -> "+sanitizeContextText(alias.To, contextLabelRunes))
	}
	checkouts := append([]NestedCheckout(nil), configuration.NestedCheckouts...)
	sort.Slice(checkouts, func(i, j int) bool { return checkouts[i].Repository < checkouts[j].Repository })
	for _, checkout := range checkouts {
		for _, path := range SortedCapabilityCopy(checkout.Paths) {
			projection.NestedCheckouts = append(projection.NestedCheckouts,
				sanitizeContextText(checkout.Repository, contextLabelRunes)+" at "+sanitizeContextText(path, contextLabelRunes))
		}
	}
	overrides := append([]OwnershipOverride(nil), configuration.OwnershipOverrides...)
	sort.Slice(overrides, func(i, j int) bool {
		if overrides[i].Package != overrides[j].Package {
			return overrides[i].Package < overrides[j].Package
		}
		return overrides[i].Repository < overrides[j].Repository
	})
	for _, override := range overrides {
		projection.OwnershipOverrides = append(projection.OwnershipOverrides,
			sanitizeContextText(override.Package, contextLabelRunes)+" -> "+sanitizeContextText(override.Repository, contextLabelRunes))
	}
	connections := append([]CIConnection(nil), configuration.CIConnections...)
	sort.Slice(connections, func(i, j int) bool {
		if connections[i].Provider != connections[j].Provider {
			return connections[i].Provider < connections[j].Provider
		}
		return connections[i].Endpoint < connections[j].Endpoint
	})
	for _, connection := range connections {
		text := sanitizeContextText(connection.Provider, contextLabelRunes)
		if connection.Endpoint != "" {
			text += " " + sanitizeContextText(connection.Endpoint, contextLabelRunes)
		}
		projection.CIConnections = append(projection.CIConnections, text)
		mappings := append([]CIMapping(nil), connection.Mappings...)
		sort.Slice(mappings, func(i, j int) bool {
			if mappings[i].Repository != mappings[j].Repository {
				return mappings[i].Repository < mappings[j].Repository
			}
			return mappings[i].Target < mappings[j].Target
		})
		for _, mapping := range mappings {
			projection.CIMappings = append(projection.CIMappings,
				sanitizeContextText(connection.Provider, contextLabelRunes)+" maps "+
					sanitizeContextText(mapping.Repository, contextLabelRunes)+" -> "+
					sanitizeContextText(mapping.Target, contextLabelRunes))
		}
	}
	return projection
}

func jsonResourceEntries(resources []Resource) []contextResourceJSON {
	entries := make([]contextResourceJSON, 0, len(resources))
	for _, resource := range resources {
		entry := contextResourceJSON{
			ID:            resource.ID,
			Kind:          resource.Kind,
			UntrustedName: sanitizeContextText(resource.Name, contextLabelRunes),
		}
		if resource.Version != "" {
			entry.Version = sanitizeContextText(resource.Version, contextLabelRunes)
		}
		if resource.Ecosystem != "" {
			entry.Ecosystem = sanitizeContextText(resource.Ecosystem, contextLabelRunes)
		}
		entries = append(entries, entry)
	}
	return entries
}

func jsonRelationshipEntries(relationships []Relationship) []contextRelationshipJSON {
	entries := make([]contextRelationshipJSON, 0, len(relationships))
	for _, relationship := range relationships {
		entry := contextRelationshipJSON{
			From:  relationship.From,
			To:    relationship.To,
			Type:  relationship.Type,
			State: relationshipState(relationship),
		}
		if relationship.Scope != "" {
			entry.Scope = sanitizeContextText(relationship.Scope, contextLabelRunes)
		}
		if confidence := relationshipConfidence(relationship); confidence != "" {
			entry.Confidence = confidence
		}
		if len(relationship.Evidence) > 0 {
			entry.Evidence = len(relationship.Evidence)
		}
		entries = append(entries, entry)
	}
	return entries
}

func jsonFindingEntries(findings []Finding) []contextFindingJSON {
	entries := make([]contextFindingJSON, 0, len(findings))
	for _, finding := range findings {
		subjects := SortedCapabilityCopy(finding.Subjects)
		if subjects == nil {
			subjects = []string{}
		}
		entries = append(entries, contextFindingJSON{
			ID:             finding.ID,
			Severity:       finding.Severity,
			Status:         finding.Status,
			Confidence:     finding.Confidence,
			UntrustedTitle: sanitizeContextText(finding.Title, contextLabelRunes),
			Subjects:       subjects,
		})
	}
	return entries
}
