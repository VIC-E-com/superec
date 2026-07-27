package superec

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestBuilderErrorAndSortTieBranches(t *testing.T) {
	if _, err := NewWorkspaceDocument(WorkspaceInput{
		Name: "bad", SuggestedRootName: `C:\bad`,
	}, Graph{}, BuildOptions{
		CreatedAt: time.Now(), Generator: Generator{Name: "test", Version: "1"},
	}); err == nil {
		t.Fatal("builder validation error hidden")
	}
	if _, err := NewWorkspaceDocument(WorkspaceInput{Name: "bad extension"}, Graph{
		Resources: []Resource{{
			ID: "resource", Kind: "resource", Name: "resource",
			Identifiers: []Identifier{}, Attributes: map[string]string{},
			Extensions: map[string]json.RawMessage{"example.com/value": json.RawMessage(`1.5`)},
		}},
	}, BuildOptions{
		CreatedAt: time.Now(), Generator: Generator{Name: "test", Version: "1"},
	}); err == nil {
		t.Fatal("builder digest error hidden")
	}
	configuration := normalizeConfiguration(Configuration{
		Aliases: []Alias{{From: "same", To: "z"}, {From: "same", To: "a"}},
		CIConnections: []CIConnection{
			{Provider: "same", Endpoint: "https://z.example", Mappings: []CIMapping{{Repository: "same", Target: "z"}, {Repository: "same", Target: "a"}}},
			{Provider: "same", Endpoint: "https://a.example"},
		},
	})
	if configuration.Aliases[0].To != "a" ||
		configuration.CIConnections[0].Endpoint != "https://a.example" ||
		configuration.CIConnections[1].Mappings[0].Target != "a" {
		t.Fatalf("tie sorting failed: %#v", configuration)
	}
	document := &Document{
		Resources: []Resource{{
			ID: "resource", Identifiers: []Identifier{{Type: "same", Value: "z"}, {Type: "same", Value: "a"}},
		}},
		Relationships: []Relationship{
			{From: "same", To: "same", Type: "z"},
			{From: "same", To: "same", Type: "a"},
		},
	}
	normalizeGraph(document)
	if document.Resources[0].Identifiers[0].Value != "a" || document.Relationships[0].Type != "a" {
		t.Fatal("graph tie sorting failed")
	}
}

func TestCanonicalRecursiveAndMarshalErrorBranches(t *testing.T) {
	var output bytes.Buffer
	if err := writeCanonicalValue(&output, []any{make(chan int)}); err == nil {
		t.Fatal("array child error hidden")
	}
	output.Reset()
	if err := writeCanonicalValue(&output, map[string]any{"child": make(chan int)}); err == nil {
		t.Fatal("object child error hidden")
	}
	document := testDocument(t)
	document.Extensions = map[string]json.RawMessage{"example.com/value": json.RawMessage(`1.5`)}
	if _, err := Digest(document); err == nil {
		t.Fatal("canonical digest error hidden")
	}
	document = testDocument(t)
	document.Format = "bad"
	if _, err := Marshal(document); err == nil {
		t.Fatal("marshal validation error hidden")
	}
}

func TestMigrationLongPathPlanAndSourceErrors(t *testing.T) {
	steps := make([]MigrationStep, 0, 101)
	for index := 0; index < 101; index++ {
		from := fmt.Sprintf("0.%d.0", index)
		to := fmt.Sprintf("0.%d.0", index+1)
		steps = append(steps, MigrationStep{From: from, To: to, Apply: func(data []byte) ([]byte, error) { return data, nil }})
	}
	registry, err := NewMigrationRegistry(steps...)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := registry.Plan("0.0.0", "0.101.0"); err == nil {
		t.Fatal("long migration path accepted")
	}
	if _, _, err := registry.Migrate(nil, SpecVersion); err == nil {
		t.Fatal("source envelope error hidden")
	}
	current, err := Marshal(testDocument(t))
	if err != nil {
		t.Fatal(err)
	}
	tampered := bytes.Replace(current, []byte("Payments"), []byte("Tampered"), 1)
	if _, _, err := DefaultMigrationRegistry().Migrate(tampered, SpecVersion); err == nil {
		t.Fatal("current-version parse error hidden")
	}
	old := bytes.Replace(current, []byte(`"specVersion": "0.1.0"`), []byte(`"specVersion": "0.0.1"`), 1)
	if _, _, err := DefaultMigrationRegistry().Migrate(old, SpecVersion); err == nil {
		t.Fatal("migration plan error hidden")
	}
	for _, malformed := range []string{`[`, `{"format":"SUPEREC","specVersion":"0.1.0"} {}`} {
		if _, err := ReadSpecVersion([]byte(malformed)); err == nil {
			t.Fatalf("malformed envelope accepted: %s", malformed)
		}
	}
}

func TestValidatorRemainingTextCapabilityAndExtensionBranches(t *testing.T) {
	base := testDocument(t)
	mutations := map[string]func(*Document){
		"nil":               func(*Document) {},
		"generator version": func(document *Document) { document.Metadata.Generator.Version = "" },
		"duplicate required": func(document *Document) {
			document.Capabilities.Required = append(document.Capabilities.Required, document.Capabilities.Required[0])
		},
		"optional alpha major": func(document *Document) { document.Capabilities.Optional = []string{"example.capability/x"} },
		"root control":         func(document *Document) { document.Workspace.Root.SuggestedName = "bad\nname" },
		"excluded empty":       func(document *Document) { document.Workspace.Configuration.ExcludedRepositories = []string{""} },
		"empty endpoint":       func(document *Document) { document.Workspace.Configuration.CIConnections[0].Endpoint = "" },
		"bad digest length":    func(document *Document) { document.Integrity.Digest = "sha256:00" },
		"empty token":          func(document *Document) { document.Relationships[0].Type = "" },
		"long token":           func(document *Document) { document.Relationships[0].Type = strings.Repeat("a", 129) },
		"long text":            func(document *Document) { document.Workspace.Name = strings.Repeat("a", 81) },
		"control text":         func(document *Document) { document.Workspace.Name = "bad\nname" },
		"extension child error": func(document *Document) {
			nested := strings.Repeat(`{"x":`, 33) + `null` + strings.Repeat(`}`, 33)
			document.Extensions = map[string]json.RawMessage{"example.com/deep": json.RawMessage(nested)}
		},
	}
	for name, mutate := range mutations {
		t.Run(name, func(t *testing.T) {
			if name == "nil" {
				if err := Validate(nil); err == nil {
					t.Fatal("nil document accepted")
				}
				return
			}
			document := cloneTestDocument(t, base)
			mutate(document)
			if name == "empty endpoint" {
				if err := Validate(document); err != nil {
					t.Fatalf("empty optional endpoint rejected: %v", err)
				}
				return
			}
			if err := Validate(document); err == nil {
				t.Fatal("invalid mutation accepted")
			}
		})
	}
	for _, invalid := range []string{"/bad", "-bad", "Bad"} {
		if err := validateTokenValue(invalid); err == nil {
			t.Fatalf("invalid token accepted: %s", invalid)
		}
	}
}

func TestJSONWalkerMalformedObjectAndArrayBranches(t *testing.T) {
	for _, malformed := range []string{
		`{"a"`,
		`{"a":`,
		`{"a":1`,
		`[1`,
		`{"a":{"b":`,
	} {
		if err := rejectDuplicateMembers([]byte(malformed)); err == nil {
			t.Fatalf("malformed JSON accepted: %s", malformed)
		}
	}
}
