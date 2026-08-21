package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	superec "github.com/VIC-E-com/superec"
)

// manifestEntry describes one conformance fixture and its expected outcome.
type manifestEntry struct {
	File         string `json:"file"`
	Expect       string `json:"expect"`
	Code         string `json:"code,omitempty"`
	PathContains string `json:"pathContains,omitempty"`
}

type manifest struct {
	ManifestFormat string          `json:"manifestFormat"`
	SpecVersion    string          `json:"specVersion"`
	Fixtures       []manifestEntry `json:"fixtures"`
}

type invalidVariant struct {
	name         string
	code         string
	pathContains string
	mutate       func(document map[string]any)
}

func main() {
	root, err := os.Getwd()
	must(err)

	// Generate the core valid fixture and its tampered-integrity variant.
	graph, err := superec.NewDependencyGraph("gateway", []superec.Dependency{{
		Ecosystem: "nuget", Name: "Serilog", Version: "4.2.0",
		Constraint: "4.2.0", PURL: "pkg:nuget/Serilog@4.2.0",
		Scope: "runtime", State: "declared", Resolution: "high",
		Source: "Versions.props", EvidenceKind: "central-version",
		Confidence: "high", Direct: true,
	}})
	must(err)
	document, err := superec.NewWorkspaceDocument(superec.WorkspaceInput{
		Name: "Payments architecture", SuggestedRootName: "payments",
		Configuration: superec.Configuration{
			CIConnections: []superec.CIConnection{{
				Provider: "teamcity", Endpoint: "https://teamcity.example.test",
				Mappings: []superec.CIMapping{{Repository: "gateway", Target: "Payments_Gateway"}},
			}},
		},
	}, graph, superec.BuildOptions{
		CreatedAt: time.Date(2026, 7, 25, 12, 0, 0, 0, time.UTC),
		Generator: superec.Generator{Name: "SUPEREC fixture generator", Version: superec.SpecVersion},
	})
	must(err)
	valid, err := superec.Marshal(document)
	must(err)
	write(filepath.Join(root, "examples", "payments.workspace.superec"), valid)
	write(filepath.Join(root, "conformance", "valid", "minimal-workspace.superec"), valid)
	tampered := bytes.Replace(valid, []byte(`"Payments architecture"`), []byte(`"Tampered architecture"`), 1)
	write(filepath.Join(root, "conformance", "invalid", "tampered-integrity.superec"), tampered)

	entries := []manifestEntry{
		{File: "valid/minimal-workspace.superec", Expect: "valid"},
		{File: "invalid/tampered-integrity.superec", Expect: "invalid", Code: "invalid-integrity", PathContains: "integrity.digest"},
	}

	// Rich base document for the normative-rule suite: workspace
	// configuration, identifiers, evidence, and a finding.
	base, err := superec.NewWorkspaceDocument(superec.WorkspaceInput{
		SourceID: "source-fixture", Name: "Fixture base", SuggestedRootName: "fixture-base",
		Configuration: superec.Configuration{
			ExcludedRepositories: []string{"archive"},
			Aliases:              []superec.Alias{{From: "old-gateway", To: "gateway"}},
			NestedCheckouts:      []superec.NestedCheckout{{Repository: "gateway", Paths: []string{"shared/contracts"}}},
			OwnershipOverrides:   []superec.OwnershipOverride{{Package: "company.contracts", Repository: "contracts"}},
			CIConnections: []superec.CIConnection{{
				Provider: "teamcity", Endpoint: "https://teamcity.example.test",
				Mappings: []superec.CIMapping{{Repository: "gateway", Target: "Payments_Gateway"}},
			}},
		},
		CreatedAt: "2026-07-20T10:00:00Z", UpdatedAt: "2026-07-25T14:00:00Z",
	}, fixtureGraph(tampered), superec.BuildOptions{
		CreatedAt: time.Date(2026, 7, 25, 15, 0, 0, 0, time.UTC),
		Generator: superec.Generator{Name: "SUPEREC fixture generator", Version: superec.SpecVersion},
	})
	must(err)
	baseData, err := superec.Marshal(base)
	must(err)
	write(filepath.Join(root, "conformance", "valid", "full-workspace.superec"), baseData)
	entries = append(entries, manifestEntry{File: "valid/full-workspace.superec", Expect: "valid"})

	// Edge-identity fixture: a finding citing an edge in the 0.1.0 interim
	// form (endpoints in subjects, edge ID in attributes).
	edgeGraph := superec.Graph{
		Resources: []superec.Resource{
			{ID: "superec:repository:fixture", Kind: "repository", Name: "fixture-repo"},
			{ID: "superec:package:fixture", Kind: "package", Name: "Serilog", Version: "4.2.0", Ecosystem: "nuget",
				Identifiers: []superec.Identifier{{Type: "purl", Value: "pkg:nuget/Serilog@4.2.0"}}},
		},
		Relationships: []superec.Relationship{{
			From: "superec:repository:fixture", To: "superec:package:fixture", Type: "depends-on",
			State: "resolved", Scope: "runtime",
			Attributes: map[string]string{"constraint": "4.2.0", "resolution": "central", "pinned-version": "4.2.0"},
			Evidence:   []superec.Evidence{{Source: "Directory.Packages.props", Confidence: "high", Kind: "central-version"}},
		}},
	}
	citedEdge := edgeGraph.Relationships[0]
	edgeGraph.Findings = []superec.Finding{{
		ID: "finding:edge:unlocked-fixture", Category: "missing-lock-coverage",
		Severity: "medium", Status: "open", Confidence: "high",
		Title:       "Dependency edge resolves without committed lock evidence",
		Description: "The depends-on edge from fixture-repo to Serilog 4.2.0 is established by central version evidence only.",
		Subjects:    []string{citedEdge.From, citedEdge.To},
		Attributes:  map[string]string{"edge": superec.EdgeID(citedEdge)},
		Evidence:    []superec.Evidence{{Source: "Directory.Packages.props", Confidence: "high", Kind: "central-version"}},
		Remediation: "Generate and commit packages.lock.json.",
	}}
	edgeDocument, err := superec.NewWorkspaceDocument(superec.WorkspaceInput{
		Name: "Edge identity fixture", SuggestedRootName: "edge-identity",
	}, edgeGraph, superec.BuildOptions{
		CreatedAt: time.Date(2026, 7, 26, 12, 0, 0, 0, time.UTC),
		Generator: superec.Generator{Name: "SUPEREC fixture generator", Version: superec.SpecVersion},
	})
	must(err)
	edgeData, err := superec.Marshal(edgeDocument)
	must(err)
	write(filepath.Join(root, "conformance", "valid", "edge-identity.superec"), edgeData)
	entries = append(entries, manifestEntry{File: "valid/edge-identity.superec", Expect: "valid"})

	// AI extensions fixture: superec.ai/provenance at document level,
	// superec.ai/claim and superec.ai/stewardship on resources, proving
	// registered payloads validate.
	aiDocument, err := superec.NewWorkspaceDocument(superec.WorkspaceInput{
		Name: "AI extensions fixture", SuggestedRootName: "ai-extensions",
	}, fixtureGraph(nil), superec.BuildOptions{
		CreatedAt: time.Date(2026, 7, 26, 12, 0, 0, 0, time.UTC),
		Generator: superec.Generator{Name: "SUPEREC fixture generator", Version: superec.SpecVersion},
	})
	must(err)
	aiDocument.Extensions = superec.Extensions{
		"superec.ai/provenance": json.RawMessage(`{
  "schema": "superec.ai/provenance/0",
  "agent": {"name": "superec-ai-writer", "version": "1.4.0"},
  "autonomy": "assisted",
  "inputs": ["go.mod", "go.sum"],
  "review": {"state": "approved", "by": "platform-review@example.com", "at": "2026-07-26T14:00:00Z"},
  "containment": "no network access; repository read-only"
}`),
	}
	packageID := superec.StableID("package", "nuget", "Serilog", "4.2.0")
	for index := range aiDocument.Resources {
		switch aiDocument.Resources[index].ID {
		case packageID:
			aiDocument.Resources[index].Extensions = superec.Extensions{
				"superec.ai/claim": json.RawMessage(`{
  "schema": "superec.ai/claim/0",
  "claims": [{
    "predicate": "extends",
    "statement": "Serilog 4.2.0 is the only logging dependency in this repository.",
    "evidence": ["Versions.props"],
    "reportedBy": "superec-ai-review 1.2.0"
  }]
}`),
			}
		case superec.StableID("repository", "", "gateway", ""):
			aiDocument.Resources[index].Extensions = superec.Extensions{
				"superec.ai/stewardship": json.RawMessage(`{
  "schema": "superec.ai/stewardship/0",
  "sensitivity": "high",
  "cautions": ["dependency-changes-require-review", "release-pipeline-root"]
}`),
			}
		}
	}
	aiDigest, err := superec.Digest(aiDocument)
	must(err)
	aiDocument.Integrity.Digest = aiDigest
	must(superec.Validate(aiDocument))
	aiData, err := superec.Marshal(aiDocument)
	must(err)
	write(filepath.Join(root, "conformance", "valid", "ai-extensions.superec"), aiData)
	entries = append(entries, manifestEntry{File: "valid/ai-extensions.superec", Expect: "valid"})

	for _, variant := range invalidVariants() {
		mutated := mutateJSON(baseData, variant.mutate)
		write(filepath.Join(root, "conformance", "invalid", variant.name+".superec"), mutated)
		entries = append(entries, manifestEntry{
			File: "invalid/" + variant.name + ".superec", Expect: "invalid",
			Code: variant.code, PathContains: variant.pathContains,
		})
	}

	// Byte-level fixtures that cannot be produced by mutation.
	write(filepath.Join(root, "conformance", "invalid", "duplicate-json-member.superec"),
		bytes.Replace(baseData, []byte(`"format": "SUPEREC",`), []byte(`"format": "SUPEREC", "format": "SUPEREC",`), 1))
	entries = append(entries, manifestEntry{File: "invalid/duplicate-json-member.superec", Expect: "invalid", Code: "invalid-json", PathContains: "format"})
	write(filepath.Join(root, "conformance", "invalid", "trailing-json-data.superec"), append(append([]byte(nil), baseData...), []byte(" {}")...))
	entries = append(entries, manifestEntry{File: "invalid/trailing-json-data.superec", Expect: "invalid", Code: "invalid-json"})
	write(filepath.Join(root, "conformance", "invalid", "invalid-utf8.superec"), []byte{0xff, 0xfe, 0x00})
	entries = append(entries, manifestEntry{File: "invalid/invalid-utf8.superec", Expect: "invalid", Code: "invalid-utf8"})
	write(filepath.Join(root, "conformance", "invalid", "empty-document.superec"), []byte{})
	entries = append(entries, manifestEntry{File: "invalid/empty-document.superec", Expect: "invalid", Code: "invalid-json"})

	manifestData, err := json.MarshalIndent(manifest{
		ManifestFormat: "superec-conformance-manifest/0",
		SpecVersion:    superec.SpecVersion,
		Fixtures:       entries,
	}, "", "  ")
	must(err)
	write(filepath.Join(root, "conformance", "manifest.json"), append(manifestData, '\n'))
	fmt.Printf("SUPEREC conformance fixtures generated: %d entries\n", len(entries))
}

// fixtureGraph returns the rich graph shared by the normative-rule suite.
func fixtureGraph(_ []byte) superec.Graph {
	graph, err := superec.NewDependencyGraph("gateway", []superec.Dependency{{
		Ecosystem: "nuget", Name: "Serilog", Version: "4.2.0",
		Constraint: "4.2.0", PURL: "pkg:nuget/Serilog@4.2.0",
		Scope: "runtime", State: "declared", Resolution: "high",
		Source: "Versions.props", EvidenceKind: "central-version",
		Confidence: "high", Direct: true,
	}})
	must(err)
	packageID := superec.StableID("package", "nuget", "Serilog", "4.2.0")
	graph.Findings = append(graph.Findings, superec.Finding{
		ID: "finding:unlocked-serilog", Category: "missing-lock-coverage",
		Severity: "medium", Status: "open", Confidence: "high",
		Title:       "Serilog is declared but not lockfile-resolved",
		Subjects:    []string{packageID},
		Evidence:    []superec.Evidence{{Source: "Versions.props", Confidence: "high", Kind: "central-version"}},
		Attributes:  map[string]string{"declared-version": "4.2.0"},
		Remediation: "Generate and commit packages.lock.json.",
	})
	return graph
}

func mutateJSON(data []byte, mutate func(document map[string]any)) []byte {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	var document map[string]any
	must(decoder.Decode(&document))
	mutate(document)
	out, err := json.MarshalIndent(document, "", "  ")
	must(err)
	return append(out, '\n')
}

func capabilities(document map[string]any) map[string]any {
	return document["capabilities"].(map[string]any)
}

func workspace(document map[string]any) map[string]any {
	return document["workspace"].(map[string]any)
}

func configuration(document map[string]any) map[string]any {
	return workspace(document)["configuration"].(map[string]any)
}

func resources(document map[string]any) []any {
	return document["resources"].([]any)
}

func relationships(document map[string]any) []any {
	return document["relationships"].([]any)
}

func findings(document map[string]any) []any {
	return document["findings"].([]any)
}

func firstRelationshipEvidence(document map[string]any) map[string]any {
	for _, raw := range relationships(document) {
		relationship := raw.(map[string]any)
		if evidence, ok := relationship["evidence"].([]any); ok && len(evidence) > 0 {
			return evidence[0].(map[string]any)
		}
	}
	return nil
}

func invalidVariants() []invalidVariant {
	return []invalidVariant{
		{"wrong-format", "invalid-envelope", "format", func(d map[string]any) { d["format"] = "OTHER" }},
		{"unsupported-version", "unsupported-version", "specVersion", func(d map[string]any) { d["specVersion"] = "9.9.9" }},
		{"unsupported-profile", "invalid-envelope", "profile", func(d map[string]any) { d["profile"] = "other" }},
		{"missing-workspace", "invalid-workspace", "workspace", func(d map[string]any) { delete(d, "workspace") }},
		{"unknown-required-capability", "unsupported-capability", "capabilities.required", func(d map[string]any) {
			capabilities(d)["required"] = append(capabilities(d)["required"].([]any), "vendor.unknown/9")
		}},
		{"missing-required-capability", "unsupported-capability", "capabilities.required", func(d map[string]any) {
			capabilities(d)["required"] = []any{"superec.core/0"}
		}},
		{"duplicated-capability", "unsupported-capability", "capabilities.optional", func(d map[string]any) {
			capabilities(d)["optional"] = []any{"superec.core/0"}
		}},
		{"malformed-optional-capability", "unsupported-capability", "capabilities.optional", func(d map[string]any) {
			capabilities(d)["optional"] = []any{"BAD"}
		}},
		{"changed-trust-semantics", "invalid-trust-semantics", "semantics", func(d map[string]any) {
			d["semantics"].(map[string]any)["contentTrust"] = "trust-everything"
		}},
		{"bad-created-at", "invalid-envelope", "metadata.createdAt", func(d map[string]any) {
			d["metadata"].(map[string]any)["createdAt"] = "yesterday"
		}},
		{"empty-generator-name", "invalid-envelope", "metadata.generator.name", func(d map[string]any) {
			d["metadata"].(map[string]any)["generator"].(map[string]any)["name"] = ""
		}},
		{"empty-workspace-name", "invalid-envelope", "workspace.name", func(d map[string]any) {
			workspace(d)["name"] = ""
		}},
		{"wrong-root-mode", "invalid-workspace", "workspace.root.mode", func(d map[string]any) {
			workspace(d)["root"].(map[string]any)["mode"] = "absolute"
		}},
		{"root-suggested-path", "unsafe-path", "workspace.root.suggestedName", func(d map[string]any) {
			workspace(d)["root"].(map[string]any)["suggestedName"] = `C:\private`
		}},
		{"bad-workspace-created-at", "invalid-workspace", "workspace.createdAt", func(d map[string]any) {
			workspace(d)["createdAt"] = "bad"
		}},
		{"duplicate-excluded-repository", "invalid-workspace", "excludedRepositories", func(d map[string]any) {
			configuration(d)["excludedRepositories"] = []any{"archive", "archive"}
		}},
		{"nested-checkout-traversal", "unsafe-path", "nestedCheckouts", func(d map[string]any) {
			configuration(d)["nestedCheckouts"].([]any)[0].(map[string]any)["paths"] = []any{"../secret"}
		}},
		{"endpoint-credentials", "invalid-workspace", "endpoint", func(d map[string]any) {
			configuration(d)["ciConnections"].([]any)[0].(map[string]any)["endpoint"] = "https://user:pass@example.test"
		}},
		{"bad-ci-provider-token", "invalid-envelope", "provider", func(d map[string]any) {
			configuration(d)["ciConnections"].([]any)[0].(map[string]any)["provider"] = "Team City"
		}},
		{"duplicate-resource-id", "invalid-graph", "resources", func(d map[string]any) {
			d["resources"] = append(resources(d), resources(d)[0])
		}},
		{"bad-resource-kind-token", "invalid-envelope", "kind", func(d map[string]any) {
			resources(d)[0].(map[string]any)["kind"] = "Bad Kind"
		}},
		{"control-character-name", "invalid-utf8", "name", func(d map[string]any) {
			resources(d)[0].(map[string]any)["name"] = "Bad\aName"
		}},
		{"dangling-relationship-from", "invalid-graph", "relationships", func(d map[string]any) {
			relationships(d)[0].(map[string]any)["from"] = "missing"
		}},
		{"dangling-relationship-to", "invalid-graph", "relationships", func(d map[string]any) {
			relationships(d)[0].(map[string]any)["to"] = "missing"
		}},
		{"bad-relationship-type", "invalid-envelope", "type", func(d map[string]any) {
			relationships(d)[0].(map[string]any)["type"] = "BAD"
		}},
		{"bad-relationship-state", "invalid-envelope", "state", func(d map[string]any) {
			relationships(d)[0].(map[string]any)["state"] = "Maybe"
		}},
		{"evidence-traversal", "unsafe-path", "evidence", func(d map[string]any) {
			firstRelationshipEvidence(d)["source"] = "../outside"
		}},
		{"bad-evidence-confidence-token", "invalid-envelope", "confidence", func(d map[string]any) {
			firstRelationshipEvidence(d)["confidence"] = "VERY HIGH"
		}},
		{"duplicate-finding-id", "invalid-graph", "findings", func(d map[string]any) {
			d["findings"] = append(findings(d), findings(d)[0])
		}},
		{"dangling-finding-subject", "invalid-graph", "subjects", func(d map[string]any) {
			findings(d)[0].(map[string]any)["subjects"] = []any{"missing"}
		}},
		{"bad-finding-severity-token", "invalid-envelope", "severity", func(d map[string]any) {
			findings(d)[0].(map[string]any)["severity"] = "VERY HIGH"
		}},
		{"bad-identifier-type-token", "invalid-envelope", "identifiers", func(d map[string]any) {
			for _, raw := range resources(d) {
				resource := raw.(map[string]any)
				if identifiers, ok := resource["identifiers"].([]any); ok && len(identifiers) > 0 {
					identifiers[0].(map[string]any)["type"] = "PURL"
				}
			}
		}},
		{"bad-attribute-key", "invalid-envelope", "attributes", func(d map[string]any) {
			resources(d)[0].(map[string]any)["attributes"].(map[string]any)["Bad Key"] = "x"
		}},
		{"plain-extension-namespace", "invalid-envelope", "extensions", func(d map[string]any) {
			d["extensions"] = map[string]any{"plain": map[string]any{}}
		}},
		{"extension-fractional-number", "size-limit", "extensions", func(d map[string]any) {
			d["extensions"] = map[string]any{"example.com/data": map[string]any{"n": json.Number("1.5")}}
		}},
		{"extension-deep-nesting", "size-limit", "extensions", func(d map[string]any) {
			nested := map[string]any{"value": "deep"}
			for depth := 0; depth < 40; depth++ {
				nested = map[string]any{"nested": nested}
			}
			d["extensions"] = map[string]any{"example.com/data": nested}
		}},
		{"wrong-integrity-algorithm", "invalid-integrity", "integrity", func(d map[string]any) {
			d["integrity"].(map[string]any)["algorithm"] = "md5"
		}},
		{"bad-digest-hex", "invalid-integrity", "integrity.digest", func(d map[string]any) {
			d["integrity"].(map[string]any)["digest"] = "sha256:" + strings.Repeat("z", 64)
		}},
		{"unknown-top-level-member", "invalid-json", "", func(d map[string]any) { d["unknown"] = true }},
		{"wrong-member-type", "invalid-json", "", func(d map[string]any) { d["resources"] = map[string]any{} }},
	}
}

func write(filename string, data []byte) {
	must(os.MkdirAll(filepath.Dir(filename), 0o755))
	must(os.WriteFile(filename, data, 0o644))
}

func must(err error) {
	if err != nil {
		panic(err)
	}
}
