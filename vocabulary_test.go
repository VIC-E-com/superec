package superec

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

func TestCoreVocabularyLookup(t *testing.T) {
	if !IsCoreVocabularyToken(VocabularyResourceKinds, "service") ||
		IsCoreVocabularyToken(VocabularyResourceKinds, "services") ||
		IsCoreVocabularyToken(VocabularyName("unknown-vocabulary"), "service") {
		t.Fatal("core vocabulary membership changed")
	}
	tokens := CoreVocabularyTokens(VocabularyRelationshipPredicates)
	if len(tokens) == 0 || !sort.StringsAreSorted(tokens) {
		t.Fatalf("predicates not sorted: %#v", tokens)
	}
	if CoreVocabularyTokens(VocabularyName("unknown-vocabulary")) != nil {
		t.Fatal("unknown vocabulary returned tokens")
	}
	tokens[0] = "mutated"
	if IsCoreVocabularyToken(VocabularyRelationshipPredicates, "mutated") {
		t.Fatal("core vocabulary is not copy-protected")
	}
	for name, values := range coreVocabularies {
		if !sort.StringsAreSorted(values) {
			t.Fatalf("%s is not sorted", name)
		}
		seen := map[string]bool{}
		for _, token := range values {
			if seen[token] {
				t.Fatalf("%s contains duplicate %q", name, token)
			}
			seen[token] = true
			if err := validateTokenValue(token); err != nil {
				t.Fatalf("%s contains invalid token %q: %v", name, token, err)
			}
		}
	}
}

// TestCoreVocabulariesMatchPublishedFiles pins the Go registry to the
// published machine-readable lists so the two can never drift apart.
func TestCoreVocabulariesMatchPublishedFiles(t *testing.T) {
	directory := filepath.Join("schemas", SpecVersion, "vocabulary")
	entries, err := os.ReadDir(directory)
	if err != nil {
		t.Fatal(err)
	}
	published := map[string]bool{}
	for _, entry := range entries {
		if entry.Name() == "README.md" {
			continue
		}
		name := strings.TrimSuffix(entry.Name(), ".json")
		published[name] = true
		data, err := os.ReadFile(filepath.Join(directory, entry.Name()))
		if err != nil {
			t.Fatal(err)
		}
		var file struct {
			Vocabulary string   `json:"vocabulary"`
			Spec       string   `json:"specVersion"`
			Status     string   `json:"status"`
			Tokens     []string `json:"tokens"`
		}
		if err := json.Unmarshal(data, &file); err != nil {
			t.Fatalf("%s: %v", entry.Name(), err)
		}
		if file.Vocabulary != name || file.Spec != SpecVersion || file.Status != "core" {
			t.Fatalf("%s: header = %#v", entry.Name(), file)
		}
		want := CoreVocabularyTokens(VocabularyName(name))
		if want == nil {
			t.Fatalf("%s: no Go vocabulary registered", entry.Name())
		}
		if len(file.Tokens) != len(want) {
			t.Fatalf("%s: %d published tokens vs %d Go tokens", entry.Name(), len(file.Tokens), len(want))
		}
		for index := range want {
			if file.Tokens[index] != want[index] {
				t.Fatalf("%s: token %d = %q, want %q", entry.Name(), index, file.Tokens[index], want[index])
			}
		}
	}
	for name := range coreVocabularies {
		if !published[string(name)] {
			t.Fatalf("Go vocabulary %s has no published file", name)
		}
	}
}

func TestVocabularyAdvisoriesCoverEveryField(t *testing.T) {
	document := contextTestDocument(t, Graph{
		Resources: []Resource{{
			ID: "superec:widget:1", Kind: "widget", Name: "Widget",
			Identifiers: []Identifier{{Type: "arn", Value: "arn:aws:example"}},
		}},
		Relationships: []Relationship{},
		Findings:      []Finding{},
	})
	document.Relationships = []Relationship{
		{
			From: "superec:widget:1", To: "superec:widget:1", Type: "frobnicate", State: "guessed",
			Evidence: []Evidence{{Source: "README.md", Confidence: "exact", Kind: "tea-leaves"}},
		},
		{From: "superec:widget:1", To: "superec:widget:1", Type: "contains"},
	}
	document.Findings = []Finding{{
		ID: "finding:widget", Category: "vibes", Severity: "catastrophic", Status: "shrug",
		Confidence: "exact", Title: "Widget vibes",
		Subjects: []string{"superec:widget:1"},
		Evidence: []Evidence{{Source: "README.md", Confidence: "exact"}},
	}}
	data, err := Marshal(document)
	if err != nil {
		t.Fatal(err)
	}
	document, err = Parse(data)
	if err != nil {
		t.Fatal(err)
	}

	advisories, err := VocabularyAdvisories(document)
	if err != nil {
		t.Fatal(err)
	}
	paths := make([]string, 0, len(advisories))
	for _, advisory := range advisories {
		if advisory.Vocabulary == "" || advisory.Token == "" || advisory.Message == "" {
			t.Fatalf("incomplete advisory: %#v", advisory)
		}
		if !strings.Contains(advisory.Message, `"`+advisory.Token+`"`) ||
			!strings.Contains(advisory.Message, advisory.Vocabulary) {
			t.Fatalf("advisory message does not cite token and vocabulary: %#v", advisory)
		}
		paths = append(paths, advisory.Path+"="+advisory.Token)
	}
	want := []string{
		"resources[0].kind=widget",
		"resources[0].identifiers[0].type=arn",
		"relationships[0].type=frobnicate",
		"relationships[0].state=guessed",
		"relationships[0].evidence[0].confidence=exact",
		"relationships[0].evidence[0].kind=tea-leaves",
		"findings[0].category=vibes",
		"findings[0].severity=catastrophic",
		"findings[0].status=shrug",
		"findings[0].confidence=exact",
		"findings[0].evidence[0].confidence=exact",
	}
	if len(paths) != len(want) {
		t.Fatalf("advisories = %#v, want %#v", paths, want)
	}
	for index := range want {
		if paths[index] != want[index] {
			t.Fatalf("advisories = %#v, want %#v", paths, want)
		}
	}
}

func TestVocabularyAdvisoriesCleanDocumentsAndErrors(t *testing.T) {
	for name, document := range map[string]*Document{
		"test document": testDocument(t),
		"context":       contextTestDocument(t, chainContextGraph()),
	} {
		advisories, err := VocabularyAdvisories(document)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if len(advisories) != 0 {
			t.Fatalf("%s produced advisories: %#v", name, advisories)
		}
	}
	if _, err := VocabularyAdvisories(nil); err == nil {
		t.Fatal("nil document accepted")
	} else {
		var validation *ValidationError
		if !errors.As(err, &validation) {
			t.Fatalf("error = %T %v", err, err)
		}
	}
	// The shipped real-project example must stay on-registry.
	example, err := ReadFile(filepath.Join("examples", "real-projects", "hermes-agent", "hermes-agent.superec"))
	if err != nil {
		t.Fatal(err)
	}
	advisories, err := VocabularyAdvisories(example)
	if err != nil {
		t.Fatal(err)
	}
	if len(advisories) != 0 {
		t.Fatalf("hermes example is off-registry: %#v", advisories)
	}
}
