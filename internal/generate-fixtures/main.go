package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"time"

	super "vic-e.com/super"
)

func main() {
	root, err := os.Getwd()
	must(err)
	graph, err := super.NewDependencyGraph("gateway", []super.Dependency{{
		Ecosystem: "nuget", Name: "Serilog", Version: "4.2.0",
		Constraint: "4.2.0", PURL: "pkg:nuget/Serilog@4.2.0",
		Scope: "runtime", State: "declared", Resolution: "high",
		Source: "Versions.props", EvidenceKind: "central-version",
		Confidence: "high", Direct: true,
	}})
	must(err)
	document, err := super.NewWorkspaceDocument(super.WorkspaceInput{
		Name: "Payments architecture", SuggestedRootName: "payments",
		Configuration: super.Configuration{
			CIConnections: []super.CIConnection{{
				Provider: "teamcity", Endpoint: "https://teamcity.example.test",
				Mappings: []super.CIMapping{{Repository: "gateway", Target: "Payments_Gateway"}},
			}},
		},
	}, graph, super.BuildOptions{
		CreatedAt: time.Date(2026, 7, 25, 12, 0, 0, 0, time.UTC),
		Generator: super.Generator{Name: "SUPER fixture generator", Version: super.SpecVersion},
	})
	must(err)
	valid, err := super.Marshal(document)
	must(err)
	write(filepath.Join(root, "examples", "payments.workspace.super"), valid)
	write(filepath.Join(root, "conformance", "valid", "minimal-workspace.super"), valid)
	invalid := bytes.Replace(valid, []byte(`"Payments architecture"`), []byte(`"Tampered architecture"`), 1)
	write(filepath.Join(root, "conformance", "invalid", "tampered-integrity.super"), invalid)
	fmt.Println("SUPER conformance fixtures generated")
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
