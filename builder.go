package superec

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"
	"strings"
	"time"
)

type WorkspaceInput struct {
	SourceID          string
	Name              string
	SuggestedRootName string
	Configuration     Configuration
	CreatedAt         string
	UpdatedAt         string
}

type BuildOptions struct {
	CreatedAt    time.Time
	Generator    Generator
	Capabilities Capabilities
}

type Graph struct {
	Resources     []Resource
	Relationships []Relationship
	Findings      []Finding
}

func NewWorkspaceDocument(input WorkspaceInput, graph Graph, options BuildOptions) (*Document, error) {
	if options.CreatedAt.IsZero() {
		return nil, validationError(CodeEnvelope, "metadata.createdAt", "creation time is required", nil)
	}
	if options.Generator.Name == "" || options.Generator.Version == "" {
		return nil, validationError(CodeEnvelope, "metadata.generator", "name and version are required", nil)
	}
	required := options.Capabilities.Required
	if len(required) == 0 {
		required = []string{CoreCapability, WorkspaceCapability, AIAssuranceCapability}
	}
	optional := options.Capabilities.Optional
	if len(graph.Resources) > 0 || len(graph.Relationships) > 0 || len(graph.Findings) > 0 {
		if !sliceContains(required, GraphCapability) && !sliceContains(optional, GraphCapability) {
			optional = append(optional, GraphCapability)
		}
	}
	document := &Document{
		Format: Format, SpecVersion: SpecVersion, Profile: WorkspaceProfile,
		Capabilities: Capabilities{
			Required: SortedCapabilityCopy(required),
			Optional: SortedCapabilityCopy(optional),
		},
		Semantics: Semantics{
			Purpose: DocumentPurpose, ContentTrust: ContentTrustRule,
			ExecutionRule: ExecutionRule,
		},
		Metadata: Metadata{
			CreatedAt: options.CreatedAt.UTC().Format(time.RFC3339),
			Generator: options.Generator,
		},
		Workspace: &Workspace{
			SourceID: input.SourceID, Name: strings.TrimSpace(input.Name),
			Root: WorkspaceRoot{
				Mode: RootModeRebind, SuggestedName: strings.TrimSpace(input.SuggestedRootName),
			},
			Configuration: normalizeConfiguration(input.Configuration),
			CreatedAt:     input.CreatedAt, UpdatedAt: input.UpdatedAt,
		},
		Resources:     append([]Resource(nil), graph.Resources...),
		Relationships: append([]Relationship(nil), graph.Relationships...),
		Findings:      append([]Finding(nil), graph.Findings...),
	}
	normalizeGraph(document)
	digest, err := Digest(document)
	if err != nil {
		return nil, err
	}
	document.Integrity = Integrity{
		Algorithm: "sha256", Canonicalization: Canonicalization,
		Scope: IntegrityScope, Digest: digest,
	}
	if err := Validate(document); err != nil {
		return nil, err
	}
	return document, nil
}

func StableID(kind, ecosystem, name, version string) string {
	sum := sha256.Sum256([]byte(kind + "\x00" + strings.ToLower(ecosystem) + "\x00" + name + "\x00" + version))
	return "superec:" + kind + ":" + hex.EncodeToString(sum[:16])
}

func normalizeConfiguration(configuration Configuration) Configuration {
	configuration.ExcludedRepositories = append([]string(nil), configuration.ExcludedRepositories...)
	sort.Strings(configuration.ExcludedRepositories)
	configuration.Aliases = append([]Alias(nil), configuration.Aliases...)
	sort.Slice(configuration.Aliases, func(i, j int) bool {
		if configuration.Aliases[i].From != configuration.Aliases[j].From {
			return configuration.Aliases[i].From < configuration.Aliases[j].From
		}
		return configuration.Aliases[i].To < configuration.Aliases[j].To
	})
	configuration.NestedCheckouts = append([]NestedCheckout(nil), configuration.NestedCheckouts...)
	for index := range configuration.NestedCheckouts {
		configuration.NestedCheckouts[index].Paths = append([]string(nil), configuration.NestedCheckouts[index].Paths...)
		sort.Strings(configuration.NestedCheckouts[index].Paths)
	}
	sort.Slice(configuration.NestedCheckouts, func(i, j int) bool {
		return configuration.NestedCheckouts[i].Repository < configuration.NestedCheckouts[j].Repository
	})
	configuration.OwnershipOverrides = append([]OwnershipOverride(nil), configuration.OwnershipOverrides...)
	sort.Slice(configuration.OwnershipOverrides, func(i, j int) bool {
		if configuration.OwnershipOverrides[i].Package != configuration.OwnershipOverrides[j].Package {
			return configuration.OwnershipOverrides[i].Package < configuration.OwnershipOverrides[j].Package
		}
		return configuration.OwnershipOverrides[i].Repository < configuration.OwnershipOverrides[j].Repository
	})
	configuration.CIConnections = append([]CIConnection(nil), configuration.CIConnections...)
	for index := range configuration.CIConnections {
		configuration.CIConnections[index].Mappings = append([]CIMapping(nil), configuration.CIConnections[index].Mappings...)
		sort.Slice(configuration.CIConnections[index].Mappings, func(i, j int) bool {
			left := configuration.CIConnections[index].Mappings[i]
			right := configuration.CIConnections[index].Mappings[j]
			if left.Repository != right.Repository {
				return left.Repository < right.Repository
			}
			return left.Target < right.Target
		})
	}
	sort.Slice(configuration.CIConnections, func(i, j int) bool {
		if configuration.CIConnections[i].Provider != configuration.CIConnections[j].Provider {
			return configuration.CIConnections[i].Provider < configuration.CIConnections[j].Provider
		}
		return configuration.CIConnections[i].Endpoint < configuration.CIConnections[j].Endpoint
	})
	if configuration.ExcludedRepositories == nil {
		configuration.ExcludedRepositories = []string{}
	}
	if configuration.Aliases == nil {
		configuration.Aliases = []Alias{}
	}
	if configuration.NestedCheckouts == nil {
		configuration.NestedCheckouts = []NestedCheckout{}
	}
	if configuration.OwnershipOverrides == nil {
		configuration.OwnershipOverrides = []OwnershipOverride{}
	}
	if configuration.CIConnections == nil {
		configuration.CIConnections = []CIConnection{}
	}
	return configuration
}

func normalizeGraph(document *Document) {
	for index := range document.Resources {
		if document.Resources[index].Identifiers == nil {
			document.Resources[index].Identifiers = []Identifier{}
		}
		if document.Resources[index].Attributes == nil {
			document.Resources[index].Attributes = map[string]string{}
		}
		sort.Slice(document.Resources[index].Identifiers, func(i, j int) bool {
			left, right := document.Resources[index].Identifiers[i], document.Resources[index].Identifiers[j]
			if left.Type != right.Type {
				return left.Type < right.Type
			}
			return left.Value < right.Value
		})
	}
	for index := range document.Relationships {
		if document.Relationships[index].Attributes == nil {
			document.Relationships[index].Attributes = map[string]string{}
		}
		if document.Relationships[index].Evidence == nil {
			document.Relationships[index].Evidence = []Evidence{}
		}
	}
	for index := range document.Findings {
		if document.Findings[index].Subjects == nil {
			document.Findings[index].Subjects = []string{}
		}
		if document.Findings[index].Evidence == nil {
			document.Findings[index].Evidence = []Evidence{}
		}
		if document.Findings[index].Attributes == nil {
			document.Findings[index].Attributes = map[string]string{}
		}
		sort.Strings(document.Findings[index].Subjects)
	}
	sort.Slice(document.Resources, func(i, j int) bool { return document.Resources[i].ID < document.Resources[j].ID })
	sort.Slice(document.Relationships, func(i, j int) bool {
		left, right := document.Relationships[i], document.Relationships[j]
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
	sort.Slice(document.Findings, func(i, j int) bool { return document.Findings[i].ID < document.Findings[j].ID })
}

func sliceContains(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}

func NewDependencyGraph(repository string, dependencies []Dependency) (Graph, error) {
	if strings.TrimSpace(repository) == "" {
		return Graph{}, validationError(CodeGraph, "repository", "is required", nil)
	}
	repositoryID := StableID("repository", "", repository, "")
	graph := Graph{
		Resources: []Resource{{
			ID: repositoryID, Kind: "repository", Name: repository,
			Identifiers: []Identifier{}, Attributes: map[string]string{},
		}},
		Relationships: []Relationship{}, Findings: []Finding{},
	}
	for _, dependency := range dependencies {
		if err := ValidatePortablePath(dependency.Source); err != nil {
			return Graph{}, validationError(CodePath, "dependency.source", err.Error(), nil)
		}
		packageID := StableID("package", dependency.Ecosystem, dependency.Name, dependency.Version)
		identifiers := []Identifier{}
		if dependency.PURL != "" {
			identifiers = append(identifiers, Identifier{Type: "purl", Value: dependency.PURL})
		}
		graph.Resources = append(graph.Resources, Resource{
			ID: packageID, Kind: "package", Name: dependency.Name,
			Version: dependency.Version, Ecosystem: dependency.Ecosystem,
			Identifiers: identifiers, Attributes: map[string]string{
				"resolution": dependency.Resolution,
			},
		})
		evidenceID := StableID("evidence-file", "", repository+"/"+dependency.Source, "")
		graph.Resources = append(graph.Resources, Resource{
			ID: evidenceID, Kind: "evidence-file", Name: dependency.Source,
			Identifiers: []Identifier{}, Attributes: map[string]string{"repository": repository},
		})
		attributes := map[string]string{
			"direct":   fmt.Sprintf("%t", dependency.Direct),
			"resolved": fmt.Sprintf("%t", dependency.Resolved),
		}
		if dependency.Constraint != "" {
			attributes["constraint"] = dependency.Constraint
		}
		evidence := []Evidence{{
			Source: dependency.Source, Confidence: dependency.Confidence, Kind: dependency.EvidenceKind,
		}}
		graph.Relationships = append(graph.Relationships,
			Relationship{From: repositoryID, To: packageID, Type: "depends-on", Scope: dependency.Scope, State: dependency.State, Attributes: attributes, Evidence: evidence},
			Relationship{From: repositoryID, To: evidenceID, Type: "contains", Attributes: map[string]string{}, Evidence: []Evidence{}},
			Relationship{From: evidenceID, To: packageID, Type: "declares", Scope: dependency.Scope, State: dependency.State, Attributes: attributes, Evidence: evidence},
		)
	}
	return graph, nil
}

type Dependency struct {
	Ecosystem    string
	Name         string
	Version      string
	Constraint   string
	PURL         string
	Scope        string
	State        string
	Resolution   string
	Source       string
	EvidenceKind string
	Confidence   string
	Direct       bool
	Resolved     bool
}
