package mcpserver

// Tool argument shapes. Strict decoding rejects unknown members.

type inspectArgs struct {
	File string `json:"file"`
}

type validateArgs struct {
	File string `json:"file"`
}

type queryArgs struct {
	File      string   `json:"file"`
	Kind      string   `json:"kind"`
	From      string   `json:"from,omitempty"`
	To        string   `json:"to,omitempty"`
	ID        string   `json:"id,omitempty"`
	EdgeTypes []string `json:"edgeTypes,omitempty"`
	States    []string `json:"states,omitempty"`
	MaxDepth  int      `json:"maxDepth,omitempty"`
}

type contextArgs struct {
	File        string   `json:"file"`
	Format      string   `json:"format,omitempty"`
	BudgetBytes int      `json:"budgetBytes,omitempty"`
	Focus       []string `json:"focus,omitempty"`
	Depth       int      `json:"depth,omitempty"`
	Sections    []string `json:"sections,omitempty"`
}

type diagramArgs struct {
	File            string `json:"file"`
	Detail          string `json:"detail,omitempty"`
	ExcludeFindings bool   `json:"excludeFindings,omitempty"`
}

func (args inspectArgs) filePath() string  { return args.File }
func (args validateArgs) filePath() string { return args.File }
func (args queryArgs) filePath() string    { return args.File }
func (args contextArgs) filePath() string  { return args.File }
func (args diagramArgs) filePath() string  { return args.File }

type toolDefinition struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	InputSchema map[string]any `json:"inputSchema"`
}

func fileProperty(description string) map[string]any {
	return map[string]any{"type": "string", "description": description}
}

func stringArray(description string) map[string]any {
	return map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": description}
}

func toolDefinitions() []toolDefinition {
	file := fileProperty("Path of an allowlisted SUPEREC document")
	return []toolDefinition{
		{
			Name: "superec_inspect",
			Description: "Validate an allowlisted SUPEREC document and return its safe summary: profile, " +
				"capabilities, generator, workspace, graph counts, and integrity digest.",
			InputSchema: map[string]any{
				"type": "object", "properties": map[string]any{"file": file},
				"required": []string{"file"}, "additionalProperties": false,
			},
		},
		{
			Name: "superec_validate",
			Description: "Validate an allowlisted SUPEREC document end to end: size, UTF-8, envelope, " +
				"capabilities, trust semantics, graph referential integrity, paths, extensions, and canonical digest.",
			InputSchema: map[string]any{
				"type": "object", "properties": map[string]any{"file": file},
				"required": []string{"file"}, "additionalProperties": false,
			},
		},
		{
			Name: "superec_query",
			Description: "Run a read-only graph primitive over an allowlisted SUPEREC document. " +
				"blast-radius lists what the origin breaks; governs follows governed-by/owns/constrains; " +
				"owners follows owns/contains to actor/repository endpoints; path finds a shortest directed " +
				"path; node returns one resource with incident edges and citing findings. Every result cites " +
				"evidence sources.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"file": file,
					"kind": map[string]any{
						"type": "string",
						"enum": []string{"blast-radius", "governs", "owners", "path", "node"},
					},
					"from":      map[string]any{"type": "string", "description": "Origin resource ID (blast-radius, path)"},
					"to":        map[string]any{"type": "string", "description": "Target resource ID (path)"},
					"id":        map[string]any{"type": "string", "description": "Subject resource ID (governs, owners, node)"},
					"edgeTypes": stringArray("Restrict traversed relationship types (blast-radius, path)"),
					"states":    stringArray("Restrict traversed relationship states"),
					"maxDepth":  map[string]any{"type": "integer", "minimum": 0, "description": "Maximum traversal hops; 0 is unbounded"},
				},
				"required": []string{"file", "kind"}, "additionalProperties": false,
			},
		},
		{
			Name: "superec_context",
			Description: "Render a deterministic, size-bounded superec-context-pack/0 for an LLM context " +
				"window from an allowlisted SUPEREC document. Markdown packs quote every document string; " +
				"JSON packs place document strings in dedicated untrusted fields. Budget elision is always " +
				"explicit and counted.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"file":   file,
					"format": map[string]any{"type": "string", "enum": []string{"markdown", "json"}},
					"budgetBytes": map[string]any{
						"type": "integer", "minimum": 2048, "maximum": 1048576,
						"description": "Maximum pack size in bytes; 0 selects the 64 KiB default",
					},
					"focus":    stringArray("Resource IDs to center the pack on"),
					"depth":    map[string]any{"type": "integer", "minimum": 0, "description": "Maximum hops from focus; 0 traverses the full neighborhood"},
					"sections": stringArray("Optional sections: workspace, relationships, findings; default includes all"),
				},
				"required": []string{"file"}, "additionalProperties": false,
			},
		},
		{
			Name: "superec_diagram_report",
			Description: "Render an allowlisted SUPEREC document's deterministic Mermaid projection and " +
				"return its superec-diagram-report/0 metadata: requested vs produced detail, counts, " +
				"fallback reason, and source digest.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"file":            file,
					"detail":          map[string]any{"type": "string", "enum": []string{"auto", "overview", "standard", "complete"}},
					"excludeFindings": map[string]any{"type": "boolean", "description": "Omit finding nodes and edges"},
				},
				"required": []string{"file"}, "additionalProperties": false,
			},
		},
	}
}
