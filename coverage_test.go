package superec

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type failingReader struct{}

func (failingReader) Read([]byte) (int, error) {
	return 0, errors.New("read failed")
}

func TestCanonicalPrivateBranches(t *testing.T) {
	inputs := [][]byte{
		[]byte(`null`), []byte(`false`), []byte(`true`), []byte(`[]`),
		[]byte(`[null,false,true,1,"x"]`), []byte(`{"b":2,"a":1}`),
		[]byte(`"quote\" slash\\ solidus/ 😀"`),
		[]byte(`{"n":-0}`),
	}
	for _, input := range inputs {
		if _, err := Canonicalize(input); err != nil {
			t.Fatalf("%s: %v", input, err)
		}
	}
	if _, err := Canonicalize([]byte("{")); err == nil {
		t.Fatal("malformed JSON accepted")
	}
	var output bytes.Buffer
	if err := writeCanonicalValue(&output, make(chan int)); err == nil {
		t.Fatal("unsupported canonical type accepted")
	}
	output.Reset()
	if err := writeCanonicalString(&output, string([]byte{0xff})); err == nil {
		t.Fatal("invalid UTF-8 string accepted")
	}
	for _, testCase := range []struct {
		left, right string
		want        int
	}{
		{"a", "b", -1}, {"b", "a", 1}, {"a", "aa", -1}, {"aa", "a", 1},
		{"same", "same", 0}, {"😀", "\uE000", -1},
	} {
		got := compareUTF16(testCase.left, testCase.right)
		if got != testCase.want {
			t.Fatalf("compare(%q,%q)=%d want=%d", testCase.left, testCase.right, got, testCase.want)
		}
	}
	badDocument := testDocument(t)
	badDocument.Extensions = map[string]json.RawMessage{"example.com/bad": json.RawMessage(`{`)}
	if _, err := Digest(badDocument); err == nil {
		t.Fatal("unserializable document accepted")
	}
}

func TestNormalizationBranches(t *testing.T) {
	configuration := normalizeConfiguration(Configuration{
		ExcludedRepositories: []string{"z", "a"},
		Aliases:              []Alias{{From: "z", To: "a"}, {From: "a", To: "z"}},
		NestedCheckouts: []NestedCheckout{
			{Repository: "z", Paths: []string{"z/path", "a/path"}},
			{Repository: "a", Paths: []string{"only/path"}},
		},
		OwnershipOverrides: []OwnershipOverride{
			{Package: "z", Repository: "a"}, {Package: "a", Repository: "z"},
			{Package: "a", Repository: "a"},
		},
		CIConnections: []CIConnection{
			{Provider: "z", Endpoint: "https://z.example", Mappings: []CIMapping{{Repository: "z", Target: "a"}, {Repository: "a", Target: "z"}}},
			{Provider: "a", Endpoint: "https://a.example", Mappings: []CIMapping{}},
		},
	})
	if configuration.ExcludedRepositories[0] != "a" ||
		configuration.Aliases[0].From != "a" ||
		configuration.NestedCheckouts[0].Repository != "a" ||
		configuration.OwnershipOverrides[0].Repository != "a" ||
		configuration.CIConnections[0].Provider != "a" {
		t.Fatalf("configuration not normalized: %#v", configuration)
	}
	empty := normalizeConfiguration(Configuration{})
	if empty.ExcludedRepositories == nil || empty.Aliases == nil || empty.NestedCheckouts == nil ||
		empty.OwnershipOverrides == nil || empty.CIConnections == nil {
		t.Fatal("nil normalized collections")
	}
	document := &Document{
		Resources: []Resource{
			{ID: "z", Identifiers: nil, Attributes: nil},
			{ID: "a", Identifiers: []Identifier{{Type: "z", Value: "a"}, {Type: "a", Value: "z"}}},
		},
		Relationships: []Relationship{
			{From: "z", To: "a", Type: "z", Attributes: nil, Evidence: nil},
			{From: "a", To: "z", Type: "a", Scope: "z"},
			{From: "a", To: "z", Type: "a", Scope: "a", State: "z"},
			{From: "a", To: "z", Type: "a", Scope: "a", State: "a"},
		},
		Findings: []Finding{
			{ID: "z", Subjects: nil, Evidence: nil, Attributes: nil},
			{ID: "a", Subjects: []string{"z", "a"}},
		},
	}
	normalizeGraph(document)
	if document.Resources[0].ID != "a" || document.Resources[1].Attributes == nil ||
		document.Relationships[0].From != "a" || document.Findings[0].ID != "a" {
		t.Fatalf("graph not normalized: %#v", document)
	}
	if !sliceContains([]string{"a"}, "a") || sliceContains([]string{"a"}, "b") {
		t.Fatal("sliceContains behavior changed")
	}
}

func TestBuilderAndIOFailureBranches(t *testing.T) {
	if _, err := NewWorkspaceDocument(WorkspaceInput{}, Graph{}, BuildOptions{
		CreatedAt: time.Now(), Generator: Generator{},
	}); err == nil {
		t.Fatal("missing generator accepted")
	}
	if _, err := Read(failingReader{}); err == nil {
		t.Fatal("reader error hidden")
	}
	if _, err := Read(bytes.NewReader(bytes.Repeat([]byte("x"), MaxDocumentBytes+1))); err == nil {
		t.Fatal("oversize reader accepted")
	}
	dir := t.TempDir()
	oversize := filepath.Join(dir, "oversize.superec")
	file, err := os.Create(oversize)
	if err != nil {
		t.Fatal(err)
	}
	if err := file.Truncate(MaxDocumentBytes + 1); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadFile(oversize); err == nil {
		t.Fatal("oversize file accepted")
	}
}

func TestValidatorLimitAndFieldBranches(t *testing.T) {
	base := testDocument(t)
	mutations := map[string]func(*Document){
		"resource limit":       func(document *Document) { document.Resources = make([]Resource, MaxResources+1) },
		"relationship limit":   func(document *Document) { document.Relationships = make([]Relationship, MaxRelationships+1) },
		"finding limit":        func(document *Document) { document.Findings = make([]Finding, MaxFindings+1) },
		"configuration limit":  func(document *Document) { document.Workspace.Configuration.Aliases = make([]Alias, 4097) },
		"alias from":           func(document *Document) { document.Workspace.Configuration.Aliases[0].From = "" },
		"alias to":             func(document *Document) { document.Workspace.Configuration.Aliases[0].To = "" },
		"checkout repository":  func(document *Document) { document.Workspace.Configuration.NestedCheckouts[0].Repository = "" },
		"ownership package":    func(document *Document) { document.Workspace.Configuration.OwnershipOverrides[0].Package = "" },
		"ownership repository": func(document *Document) { document.Workspace.Configuration.OwnershipOverrides[0].Repository = "" },
		"provider":             func(document *Document) { document.Workspace.Configuration.CIConnections[0].Provider = "Bad" },
		"mapping repository": func(document *Document) {
			document.Workspace.Configuration.CIConnections[0].Mappings[0].Repository = ""
		},
		"mapping target": func(document *Document) { document.Workspace.Configuration.CIConnections[0].Mappings[0].Target = "" },
		"updated time":   func(document *Document) { document.Workspace.UpdatedAt = "bad" },
		"resource id":    func(document *Document) { document.Resources[0].ID = "" },
		"resource name":  func(document *Document) { document.Resources[0].Name = "" },
		"identifier type": func(document *Document) {
			document.Resources[0].Identifiers = []Identifier{{Type: "Bad", Value: "x"}}
		},
		"identifier value": func(document *Document) {
			document.Resources[0].Identifiers = []Identifier{{Type: "purl", Value: ""}}
		},
		"attribute limit": func(document *Document) {
			document.Resources[0].Attributes = make(map[string]string, 4097)
			for index := 0; index < 4097; index++ {
				document.Resources[0].Attributes[StableID("key", "", string(rune(index+100)), "")] = "x"
			}
		},
		"attribute key":       func(document *Document) { document.Resources[0].Attributes = map[string]string{"Bad": "x"} },
		"attribute control":   func(document *Document) { document.Resources[0].Attributes = map[string]string{"key": "bad\n"} },
		"relationship state":  func(document *Document) { document.Relationships[0].State = "Bad" },
		"evidence confidence": func(document *Document) { document.Relationships[0].Evidence[0].Confidence = "Bad" },
		"evidence kind":       func(document *Document) { document.Relationships[0].Evidence[0].Kind = "Bad" },
		"finding id":          func(document *Document) { document.Findings[0].ID = "" },
		"finding title":       func(document *Document) { document.Findings[0].Title = "" },
		"finding evidence":    func(document *Document) { document.Findings[0].Evidence[0].Confidence = "Bad" },
		"extension too large": func(document *Document) {
			document.Extensions = map[string]json.RawMessage{"example.com/data": json.RawMessage(`"` + strings.Repeat("x", MaxStringBytes) + `"`)}
		},
	}
	for name, mutate := range mutations {
		t.Run(name, func(t *testing.T) {
			document := cloneTestDocument(t, base)
			mutate(document)
			if err := Validate(document); err == nil {
				t.Fatal("invalid mutation accepted")
			}
		})
	}
}

func TestExtensionValueBranches(t *testing.T) {
	values := []any{
		nil, true, json.Number("1"), "value",
		[]any{nil, "x"}, map[string]any{"key": []any{true}},
	}
	for _, value := range values {
		if err := validateExtensionValue(value, 0); err != nil {
			t.Fatalf("%T: %v", value, err)
		}
	}
	if err := validateExtensionValue(nil, 33); err == nil {
		t.Fatal("deep extension accepted")
	}
	if err := validateExtensionValue(strings.Repeat("x", MaxStringBytes+1), 0); err == nil {
		t.Fatal("large extension string accepted")
	}
	if err := validateExtensionValue(make([]any, 100001), 0); err == nil {
		t.Fatal("large extension array accepted")
	}
	largeObject := make(map[string]any, 100001)
	for index := 0; index < 100001; index++ {
		largeObject[fmt.Sprint(index)] = nil
	}
	if err := validateExtensionValue(largeObject, 0); err == nil {
		t.Fatal("large extension object accepted")
	}
	if err := validateExtensionValue(map[string]any{strings.Repeat("x", 4097): nil}, 0); err == nil {
		t.Fatal("large extension key accepted")
	}
	if err := validateExtensionValue(make(chan int), 0); err == nil {
		t.Fatal("unsupported extension value accepted")
	}
}

func TestMigrationRemainingBranches(t *testing.T) {
	current, err := Marshal(testDocument(t))
	if err != nil {
		t.Fatal(err)
	}
	registry, err := NewMigrationRegistry(MigrationStep{
		From: "0.0.1", To: "0.0.2", Apply: func([]byte) ([]byte, error) { return current, nil },
	})
	if err != nil {
		t.Fatal(err)
	}
	old := bytes.Replace(current, []byte(`"specVersion": "0.1.0"`), []byte(`"specVersion": "0.0.1"`), 1)
	if _, _, err := registry.Migrate(old, "0.0.2"); err == nil {
		t.Fatal("unvalidated target accepted")
	}
	invalidOutput, err := NewMigrationRegistry(MigrationStep{
		From: "0.0.1", To: SpecVersion, Apply: func([]byte) ([]byte, error) { return []byte(`{}`), nil },
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := invalidOutput.Migrate(old, SpecVersion); err == nil {
		t.Fatal("invalid migrated output accepted")
	}
	if _, err := ReadSpecVersion([]byte(`{`)); err == nil {
		t.Fatal("invalid migration JSON accepted")
	}
}

func TestJSONWalkerArrayAndMalformedBranches(t *testing.T) {
	for _, input := range []string{
		`[]`, `[{"a":[1,2,3]}]`, `{"a":`, `{"a":1`, `[1`,
	} {
		err := rejectDuplicateMembers([]byte(input))
		if strings.Contains(input, `"a":`) && !strings.HasSuffix(input, `]}]`) && err == nil {
			t.Fatalf("malformed JSON accepted: %s", input)
		}
	}
	decoder := json.NewDecoder(strings.NewReader(`]`))
	if err := walkJSONValue(decoder, "$", 0); err == nil {
		t.Fatal("unexpected delimiter accepted")
	}
	if err := walkJSONValue(json.NewDecoder(strings.NewReader(`null`)), "$", 65); err == nil {
		t.Fatal("deep JSON accepted")
	}
}

func TestFailingReaderImplementsContract(t *testing.T) {
	var reader io.Reader = failingReader{}
	buffer := make([]byte, 1)
	if _, err := reader.Read(buffer); err == nil {
		t.Fatal("failing reader did not fail")
	}
}
