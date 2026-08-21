package superec

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func testDocument(t *testing.T) *Document {
	t.Helper()
	repository := "payments-api"
	graph, err := NewDependencyGraph(repository, []Dependency{{
		Ecosystem: "nuget", Name: "Serilog", Version: "4.2.0",
		Constraint: "4.2.0", PURL: "pkg:nuget/Serilog@4.2.0",
		Scope: "runtime", State: "declared", Resolution: "high",
		Source: "Versions.props", EvidenceKind: "central-version",
		Confidence: "high", Direct: true, Resolved: false,
	}})
	if err != nil {
		t.Fatal(err)
	}
	packageID := StableID("package", "nuget", "Serilog", "4.2.0")
	graph.Findings = append(graph.Findings, Finding{
		ID: "finding:unlocked-serilog", Category: "missing-lock-coverage",
		Severity: "medium", Status: "open", Confidence: "high",
		Title:       "Serilog is declared but not lockfile-resolved",
		Subjects:    []string{packageID},
		Evidence:    []Evidence{{Source: "Versions.props", Confidence: "high", Kind: "central-version"}},
		Attributes:  map[string]string{"declared-version": "4.2.0"},
		Remediation: "Generate and commit packages.lock.json.",
	})
	document, err := NewWorkspaceDocument(WorkspaceInput{
		SourceID: "source-workspace-1", Name: "Payments",
		SuggestedRootName: "payments",
		Configuration: Configuration{
			ExcludedRepositories: []string{"archive"},
			Aliases:              []Alias{{From: "payments-old", To: "payments-api"}},
			NestedCheckouts:      []NestedCheckout{{Repository: repository, Paths: []string{"shared/contracts"}}},
			OwnershipOverrides:   []OwnershipOverride{{Package: "company.contracts", Repository: "contracts"}},
			CIConnections: []CIConnection{{
				Provider: "teamcity", Endpoint: "https://teamcity.example.test",
				Mappings: []CIMapping{{Repository: repository, Target: "Payments_Api"}},
			}},
		},
		CreatedAt: "2026-07-20T10:00:00Z", UpdatedAt: "2026-07-25T14:00:00Z",
	}, graph, BuildOptions{
		CreatedAt: time.Date(2026, 7, 25, 15, 0, 0, 0, time.UTC),
		Generator: Generator{Name: "SUPEREC tests", Version: "0.1.0"},
	})
	if err != nil {
		t.Fatal(err)
	}
	return document
}

func TestWorkspaceBuildMarshalParseInspectIsDeterministic(t *testing.T) {
	document := testDocument(t)
	first, err := Marshal(document)
	if err != nil {
		t.Fatal(err)
	}
	second, err := Marshal(document)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(first, second) {
		t.Fatal("marshal is not deterministic")
	}
	for _, forbidden := range []string{`C:\`, "/Users/", "credential", "token", "secret"} {
		if strings.Contains(strings.ToLower(string(first)), strings.ToLower(forbidden)) {
			t.Fatalf("portable document contains forbidden value %q", forbidden)
		}
	}
	parsed, err := Parse(first)
	if err != nil {
		t.Fatal(err)
	}
	summary := Inspect(parsed)
	if !summary.Valid || summary.WorkspaceName != "Payments" || summary.Resources != 3 ||
		summary.Relationships != 3 || summary.Findings != 1 || summary.Digest == "" {
		t.Fatalf("summary = %#v", summary)
	}
	if Inspect(nil).Valid {
		t.Fatal("nil inspect result is valid")
	}
}

func TestCanonicalizationAndDigestContracts(t *testing.T) {
	canonical, err := Canonicalize([]byte("{\"z\":0,\"a\":\"\\b\\t\\n\\f\\r\\u0001\",\"😀\":true}"))
	if err != nil {
		t.Fatal(err)
	}
	if string(canonical) != "{\"a\":\"\\b\\t\\n\\f\\r\\u0001\",\"z\":0,\"😀\":true}" {
		t.Fatalf("canonical = %s", canonical)
	}
	for name, input := range map[string]string{
		"fraction": `{"n":1.5}`,
		"large":    `{"n":9007199254740992}`,
		"multiple": `{} {}`,
		"trailing": `{} nope`,
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := Canonicalize([]byte(input)); err == nil {
				t.Fatal("invalid canonical input accepted")
			}
		})
	}
	if _, err := Digest(nil); err == nil {
		t.Fatal("nil digest accepted")
	}
	if _, err := Marshal(nil); err == nil {
		t.Fatal("nil marshal accepted")
	}
}

func TestDigestRemovesIntegrityMemberInsteadOfHashingAnEmptyObject(t *testing.T) {
	document := testDocument(t)
	actual, err := Digest(document)
	if err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(document)
	if err != nil {
		t.Fatal(err)
	}
	var envelope map[string]json.RawMessage
	if err := json.Unmarshal(data, &envelope); err != nil {
		t.Fatal(err)
	}
	delete(envelope, "integrity")
	withoutIntegrity, err := json.Marshal(envelope)
	if err != nil {
		t.Fatal(err)
	}
	canonical, err := Canonicalize(withoutIntegrity)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(canonical)
	expected := "sha256:" + hex.EncodeToString(sum[:])
	if actual != expected {
		t.Fatalf("digest = %s, want document-without-integrity digest %s", actual, expected)
	}

	envelope["integrity"] = json.RawMessage(`{"algorithm":"","canonicalization":"","scope":"","digest":""}`)
	withEmptyIntegrity, err := json.Marshal(envelope)
	if err != nil {
		t.Fatal(err)
	}
	canonical, err = Canonicalize(withEmptyIntegrity)
	if err != nil {
		t.Fatal(err)
	}
	legacySum := sha256.Sum256(canonical)
	legacy := "sha256:" + hex.EncodeToString(legacySum[:])
	if actual == legacy {
		t.Fatal("digest still includes a zero-valued integrity object")
	}
}

func TestParseRejectsCorruptionDuplicateMembersEncodingSizeAndTrailingData(t *testing.T) {
	valid, err := Marshal(testDocument(t))
	if err != nil {
		t.Fatal(err)
	}
	tampered := bytes.Replace(valid, []byte("Payments"), []byte("Changed!"), 1)
	tests := map[string][]byte{
		"empty":     {},
		"utf8":      {0xff},
		"oversize":  bytes.Repeat([]byte("x"), MaxDocumentBytes+1),
		"duplicate": []byte(`{"format":"SUPEREC","format":"SUPEREC"}`),
		"trailing":  append(append([]byte(nil), valid...), []byte(` {}`)...),
		"tampered":  tampered,
		"unknown":   bytes.Replace(valid, []byte(`"format": "SUPEREC"`), []byte(`"format": "SUPEREC", "unknown": true`), 1),
	}
	for name, input := range tests {
		t.Run(name, func(t *testing.T) {
			if _, err := Parse(input); err == nil {
				t.Fatal("invalid document accepted")
			}
		})
	}
}

func TestValidationRejectsEverySecurityBoundary(t *testing.T) {
	base := testDocument(t)
	testCases := map[string]func(*Document){
		"format":                      func(doc *Document) { doc.Format = "OTHER" },
		"version":                     func(doc *Document) { doc.SpecVersion = "9.0.0" },
		"profile":                     func(doc *Document) { doc.Profile = "unknown" },
		"unknown required capability": func(doc *Document) { doc.Capabilities.Required = append(doc.Capabilities.Required, "vendor.unknown/9") },
		"missing required capability": func(doc *Document) { doc.Capabilities.Required = []string{CoreCapability} },
		"duplicate capability":        func(doc *Document) { doc.Capabilities.Optional = []string{CoreCapability} },
		"bad optional capability":     func(doc *Document) { doc.Capabilities.Optional = []string{"BAD"} },
		"trust":                       func(doc *Document) { doc.Semantics.ContentTrust = "trust-everything" },
		"timestamp":                   func(doc *Document) { doc.Metadata.CreatedAt = "yesterday" },
		"generator":                   func(doc *Document) { doc.Metadata.Generator.Name = "" },
		"workspace missing":           func(doc *Document) { doc.Workspace = nil },
		"workspace name":              func(doc *Document) { doc.Workspace.Name = "" },
		"root mode":                   func(doc *Document) { doc.Workspace.Root.Mode = "absolute" },
		"root path":                   func(doc *Document) { doc.Workspace.Root.SuggestedName = `C:\private` },
		"workspace time":              func(doc *Document) { doc.Workspace.CreatedAt = "bad" },
		"duplicate exclusion":         func(doc *Document) { doc.Workspace.Configuration.ExcludedRepositories = []string{"a", "a"} },
		"nested traversal":            func(doc *Document) { doc.Workspace.Configuration.NestedCheckouts[0].Paths = []string{"../secret"} },
		"endpoint credential": func(doc *Document) {
			doc.Workspace.Configuration.CIConnections[0].Endpoint = "https://user:pass@example.test"
		},
		"duplicate resource":  func(doc *Document) { doc.Resources = append(doc.Resources, doc.Resources[0]) },
		"resource token":      func(doc *Document) { doc.Resources[0].Kind = "Bad Kind" },
		"dangling from":       func(doc *Document) { doc.Relationships[0].From = "missing" },
		"dangling to":         func(doc *Document) { doc.Relationships[0].To = "missing" },
		"relationship type":   func(doc *Document) { doc.Relationships[0].Type = "BAD" },
		"evidence traversal":  func(doc *Document) { doc.Relationships[0].Evidence[0].Source = "../outside" },
		"duplicate finding":   func(doc *Document) { doc.Findings = append(doc.Findings, doc.Findings[0]) },
		"finding subject":     func(doc *Document) { doc.Findings[0].Subjects = []string{"missing"} },
		"finding token":       func(doc *Document) { doc.Findings[0].Severity = "VERY HIGH" },
		"extension namespace": func(doc *Document) { doc.Extensions = map[string]json.RawMessage{"plain": json.RawMessage(`{}`)} },
		"extension json": func(doc *Document) {
			doc.Extensions = map[string]json.RawMessage{"example.com/data": json.RawMessage(`{`)}
		},
		"integrity shape": func(doc *Document) { doc.Integrity.Algorithm = "md5" },
		"integrity hex":   func(doc *Document) { doc.Integrity.Digest = "sha256:" + strings.Repeat("z", 64) },
	}
	for name, mutate := range testCases {
		t.Run(name, func(t *testing.T) {
			copyDocument := cloneTestDocument(t, base)
			mutate(copyDocument)
			if err := Validate(copyDocument); err == nil {
				t.Fatal("invalid mutation accepted")
			} else {
				var validation *ValidationError
				if !errors.As(err, &validation) || validation.Code == "" || validation.Error() == "" {
					t.Fatalf("unstructured validation error: %T %v", err, err)
				}
			}
		})
	}
}

func TestPortablePathAndBuilderErrors(t *testing.T) {
	for _, valid := range []string{"Versions.props", "src/app.csproj", "a/b/c.lock"} {
		if err := ValidatePortablePath(valid); err != nil {
			t.Fatalf("%q: %v", valid, err)
		}
	}
	for _, invalid := range []string{"", ".", "..", "../a", "a/../b", "/root", `C:\root`, `a\b`} {
		if err := ValidatePortablePath(invalid); err == nil {
			t.Fatalf("%q accepted", invalid)
		}
	}
	if _, err := NewDependencyGraph("", nil); err == nil {
		t.Fatal("empty repository accepted")
	}
	if _, err := NewDependencyGraph("repo", []Dependency{{Name: "x", Source: "../x"}}); err == nil {
		t.Fatal("unsafe dependency source accepted")
	}
	if _, err := NewWorkspaceDocument(WorkspaceInput{}, Graph{}, BuildOptions{}); err == nil {
		t.Fatal("empty build options accepted")
	}
}

func TestReadAndReadFile(t *testing.T) {
	data, err := Marshal(testDocument(t))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Read(bytes.NewReader(data)); err != nil {
		t.Fatal(err)
	}
	if _, err := Read(nil); err == nil {
		t.Fatal("nil reader accepted")
	}
	path := filepath.Join(t.TempDir(), "system.superec")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadFile(path); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadFile(filepath.Dir(path)); err == nil {
		t.Fatal("directory accepted as file")
	}
	if _, err := ReadFile(path + ".missing"); err == nil {
		t.Fatal("missing file accepted")
	}
}

func cloneTestDocument(t *testing.T, document *Document) *Document {
	t.Helper()
	data, err := json.Marshal(document)
	if err != nil {
		t.Fatal(err)
	}
	var copyDocument Document
	if err := json.Unmarshal(data, &copyDocument); err != nil {
		t.Fatal(err)
	}
	return &copyDocument
}

func TestValidationErrorUnwrapAndNilBehavior(t *testing.T) {
	if (*ValidationError)(nil).Error() != "" || (*ValidationError)(nil).Unwrap() != nil {
		t.Fatal("nil ValidationError behavior changed")
	}
	cause := errors.New("cause")
	err := &ValidationError{Code: CodeJSON, Message: "message", Cause: cause}
	if !errors.Is(err, cause) || !strings.Contains(err.Error(), string(CodeJSON)) {
		t.Fatalf("validation error = %v", err)
	}
}
