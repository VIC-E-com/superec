package superec

import "encoding/json"

// Extensions contains optional, losslessly preserved JSON values keyed by a
// reverse-DNS namespace and a semantic name, for example
// "com.example.build/provenance". The "superec.*" namespace is reserved.
type Extensions map[string]json.RawMessage

// Document is the graph-native SUPEREC envelope. Parsing this type never grants
// authority to execute content, retrieve URLs, access secrets, or mutate state.
type Document struct {
	Format        string         `json:"format"`
	SpecVersion   string         `json:"specVersion"`
	Profile       string         `json:"profile"`
	Capabilities  Capabilities   `json:"capabilities"`
	Semantics     Semantics      `json:"semantics"`
	Metadata      Metadata       `json:"metadata"`
	Workspace     *Workspace     `json:"workspace,omitempty"`
	Resources     []Resource     `json:"resources"`
	Relationships []Relationship `json:"relationships"`
	Findings      []Finding      `json:"findings"`
	Extensions    Extensions     `json:"extensions,omitempty"`
	Integrity     Integrity      `json:"integrity,omitempty"`
}

type Capabilities struct {
	Required []string `json:"required"`
	Optional []string `json:"optional"`
}

type Semantics struct {
	Purpose       string `json:"purpose"`
	ContentTrust  string `json:"contentTrust"`
	ExecutionRule string `json:"executionRule"`
}

type Metadata struct {
	CreatedAt  string     `json:"createdAt"`
	Generator  Generator  `json:"generator"`
	Extensions Extensions `json:"extensions,omitempty"`
}

type Generator struct {
	Name       string     `json:"name"`
	Version    string     `json:"version"`
	Extensions Extensions `json:"extensions,omitempty"`
}

type Integrity struct {
	Algorithm        string `json:"algorithm"`
	Canonicalization string `json:"canonicalization"`
	Scope            string `json:"scope"`
	Digest           string `json:"digest"`
}

type Workspace struct {
	SourceID      string        `json:"sourceId,omitempty"`
	Name          string        `json:"name"`
	Root          WorkspaceRoot `json:"root"`
	Configuration Configuration `json:"configuration"`
	CreatedAt     string        `json:"createdAt,omitempty"`
	UpdatedAt     string        `json:"updatedAt,omitempty"`
	Extensions    Extensions    `json:"extensions,omitempty"`
}

type WorkspaceRoot struct {
	Mode          string     `json:"mode"`
	SuggestedName string     `json:"suggestedName,omitempty"`
	Extensions    Extensions `json:"extensions,omitempty"`
}

type Configuration struct {
	ExcludedRepositories []string            `json:"excludedRepositories"`
	Aliases              []Alias             `json:"aliases"`
	NestedCheckouts      []NestedCheckout    `json:"nestedCheckouts"`
	OwnershipOverrides   []OwnershipOverride `json:"ownershipOverrides"`
	CIConnections        []CIConnection      `json:"ciConnections"`
	Extensions           Extensions          `json:"extensions,omitempty"`
}

type Alias struct {
	From       string     `json:"from"`
	To         string     `json:"to"`
	Extensions Extensions `json:"extensions,omitempty"`
}

type NestedCheckout struct {
	Repository string     `json:"repository"`
	Paths      []string   `json:"paths"`
	Extensions Extensions `json:"extensions,omitempty"`
}

type OwnershipOverride struct {
	Package    string     `json:"package"`
	Repository string     `json:"repository"`
	Extensions Extensions `json:"extensions,omitempty"`
}

type CIConnection struct {
	Provider   string      `json:"provider"`
	Endpoint   string      `json:"endpoint,omitempty"`
	Mappings   []CIMapping `json:"mappings"`
	Extensions Extensions  `json:"extensions,omitempty"`
}

type CIMapping struct {
	Repository string     `json:"repository"`
	Target     string     `json:"target"`
	Extensions Extensions `json:"extensions,omitempty"`
}

// Resource is a diagram node. Attributes are explicit string facts to avoid
// cross-runtime numeric coercion. Rich data belongs in namespaced extensions.
type Resource struct {
	ID          string            `json:"id"`
	Kind        string            `json:"kind"`
	Name        string            `json:"name"`
	Version     string            `json:"version,omitempty"`
	Ecosystem   string            `json:"ecosystem,omitempty"`
	Identifiers []Identifier      `json:"identifiers"`
	Attributes  map[string]string `json:"attributes"`
	Extensions  Extensions        `json:"extensions,omitempty"`
}

type Identifier struct {
	Type       string     `json:"type"`
	Value      string     `json:"value"`
	Extensions Extensions `json:"extensions,omitempty"`
}

// Relationship is a directed subject-predicate-object diagram edge.
type Relationship struct {
	From       string            `json:"from"`
	To         string            `json:"to"`
	Type       string            `json:"type"`
	Scope      string            `json:"scope,omitempty"`
	State      string            `json:"state,omitempty"`
	Attributes map[string]string `json:"attributes"`
	Evidence   []Evidence        `json:"evidence"`
	Extensions Extensions        `json:"extensions,omitempty"`
}

type Evidence struct {
	Source     string     `json:"source"`
	Confidence string     `json:"confidence"`
	Kind       string     `json:"kind,omitempty"`
	Extensions Extensions `json:"extensions,omitempty"`
}

// Finding links an issue or gap to graph resources so architects and AI agents
// can inspect both the normalized diagnosis and its underlying evidence.
type Finding struct {
	ID          string            `json:"id"`
	Category    string            `json:"category"`
	Severity    string            `json:"severity"`
	Status      string            `json:"status"`
	Confidence  string            `json:"confidence"`
	Title       string            `json:"title"`
	Description string            `json:"description,omitempty"`
	Subjects    []string          `json:"subjects"`
	Evidence    []Evidence        `json:"evidence"`
	Attributes  map[string]string `json:"attributes"`
	Remediation string            `json:"remediation,omitempty"`
	Extensions  Extensions        `json:"extensions,omitempty"`
}

type Summary struct {
	Valid         bool         `json:"valid"`
	Format        string       `json:"format"`
	SpecVersion   string       `json:"specVersion"`
	Profile       string       `json:"profile"`
	Digest        string       `json:"digest"`
	Capabilities  Capabilities `json:"capabilities"`
	Semantics     Semantics    `json:"semantics"`
	Generator     Generator    `json:"generator"`
	WorkspaceName string       `json:"workspaceName,omitempty"`
	RootMode      string       `json:"rootMode,omitempty"`
	Resources     int          `json:"resources"`
	Relationships int          `json:"relationships"`
	Findings      int          `json:"findings"`
}

func Inspect(document *Document) Summary {
	if document == nil {
		return Summary{}
	}
	summary := Summary{
		Valid: true, Format: document.Format, SpecVersion: document.SpecVersion,
		Profile: document.Profile, Digest: document.Integrity.Digest,
		Capabilities: document.Capabilities, Semantics: document.Semantics,
		Generator: document.Metadata.Generator, Resources: len(document.Resources),
		Relationships: len(document.Relationships), Findings: len(document.Findings),
	}
	if document.Workspace != nil {
		summary.WorkspaceName = document.Workspace.Name
		summary.RootMode = document.Workspace.Root.Mode
	}
	return summary
}
