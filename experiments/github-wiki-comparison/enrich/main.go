// Enrich demonstrates the SUPEREC coverage loop: the lockfile exporter maps
// build reality, then a reviewer (human or agent) enriches the record with
// product semantics — each claim citing repository-relative evidence. This
// program reads vegeta.superec, adds the system/build-unit/library resources
// with descriptions citing README.md, re-seals, and writes
// vegeta-enriched.superec.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"

	superec "github.com/VIC-E-com/superec"
)

const (
	recordPath   = "experiments/github-wiki-comparison/vegeta.superec"
	enrichedPath = "experiments/github-wiki-comparison/vegeta-enriched.superec"
	readmeSource = "README.md"
)

func main() {
	data, err := os.ReadFile(recordPath)
	must(err)
	document, err := superec.Parse(data)
	must(err)

	var repositoryID string
	for _, resource := range document.Resources {
		if resource.Kind == "repository" {
			repositoryID = resource.ID
		}
	}
	if repositoryID == "" {
		must(fmt.Errorf("no repository resource in record"))
	}

	readme := []superec.Evidence{{Source: readmeSource, Confidence: "high", Kind: "source-manifest"}}
	systemID := superec.StableID("system", "", "vegeta", "12")
	cliID := superec.StableID("build-unit", "golang", "vegeta-cli", "")
	libID := superec.StableID("build-unit", "golang", "vegeta-lib", "")

	document.Resources = append(document.Resources,
		superec.Resource{
			ID: systemID, Kind: "system", Name: "Vegeta",
			Attributes: map[string]string{
				"purpose": "Versatile HTTP load testing tool built to drill HTTP services with a constant request rate",
				"usage":   "command line tool and Go library",
				"design":  "avoids Coordinated Omission; UNIX pipe composability; distributed load testing; static binary",
			},
			Identifiers: []superec.Identifier{},
		},
		superec.Resource{
			ID: cliID, Kind: "build-unit", Name: "vegeta CLI",
			Attributes: map[string]string{
				"purpose":     "attack, encode, report, and dump subcommands composed over stdin/stdout pipes",
				"entrypoint":  "main.go at repository root",
				"distributed": "static pre-compiled binaries, Homebrew, MacPorts, pacman, pkg, source build",
				"container":   "Dockerfile builds a runnable image",
			},
			Identifiers: []superec.Identifier{},
		},
		superec.Resource{
			ID: libID, Kind: "build-unit", Name: "vegeta library",
			Attributes: map[string]string{
				"purpose":    "Go library package at lib/ (import github.com/tsenart/vegeta/v12/lib) for programmatic load testing",
				"reporting":  "text, JSON, histogram, and plot reporters over computed metrics",
				"concepts":   "Rate (requests per second), Attacker, Targeter, Metrics",
				"guarantees": "constant request rate without Coordinated Omission",
			},
			Identifiers: []superec.Identifier{},
		},
	)

	document.Relationships = append(document.Relationships,
		superec.Relationship{
			From: repositoryID, To: systemID, Type: "contains", State: "observed",
			Evidence: readme, Attributes: map[string]string{},
		},
		superec.Relationship{
			From: repositoryID, To: cliID, Type: "contains", State: "observed",
			Evidence: readme, Attributes: map[string]string{},
		},
		superec.Relationship{
			From: repositoryID, To: libID, Type: "contains", State: "observed",
			Evidence: readme, Attributes: map[string]string{},
		},
		superec.Relationship{
			From: cliID, To: libID, Type: "depends-on", State: "declared", Scope: "module",
			Evidence:   []superec.Evidence{{Source: "main.go", Confidence: "high", Kind: "source-manifest"}},
			Attributes: map[string]string{"comment": "the CLI composes the library"},
			Extensions: nil,
		},
	)

	document.Findings = append(document.Findings, superec.Finding{
		ID: "finding:enrichment:product-semantics", Category: "desired-observed-drift",
		Severity: "info", Status: "resolved", Confidence: "high",
		Title:       "Product semantics enriched from README after exporter coverage finding",
		Description: "The lockfile exporter maps build reality only; purpose, features, CLI and library semantics were added by review with README.md citations.",
		Subjects:    []string{systemID, cliID, libID},
		Evidence:    readme,
		Attributes:  map[string]string{"round": "2"},
		Remediation: "Covered by enrichment round 2.",
	})

	sort.Slice(document.Resources, func(i, j int) bool { return document.Resources[i].ID < document.Resources[j].ID })
	sort.Slice(document.Relationships, func(i, j int) bool {
		left, right := document.Relationships[i], document.Relationships[j]
		if left.From != right.From {
			return left.From < right.From
		}
		if left.To != right.To {
			return left.To < right.To
		}
		return left.Type < right.Type
	})
	sort.Slice(document.Findings, func(i, j int) bool { return document.Findings[i].ID < document.Findings[j].ID })

	digest, err := superec.Digest(document)
	must(err)
	document.Integrity.Digest = digest
	must(superec.Validate(document))
	out, err := superec.Marshal(document)
	must(err)
	must(os.WriteFile(enrichedPath, out, 0o644))

	summary := superec.Inspect(document)
	encoded, err := json.Marshal(map[string]any{
		"enriched": enrichedPath, "digest": digest,
		"resources": summary.Resources, "relationships": summary.Relationships, "findings": summary.Findings,
	})
	must(err)
	fmt.Println(string(encoded))
}

func must(err error) {
	if err != nil {
		panic(err)
	}
}
