package superec

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"strings"
	"testing"
)

func TestRemainingCanonicalAndMarshalFailures(t *testing.T) {
	var output bytes.Buffer
	invalidUTF8Key := string([]byte{0xff})
	if err := writeCanonicalValue(&output, map[string]any{invalidUTF8Key: nil}); err == nil {
		t.Fatal("invalid UTF-8 object key accepted")
	}

	document := testDocument(t)
	document.Extensions = Extensions{
		"com.example.test/number": json.RawMessage(`1.5`),
	}
	if _, err := Marshal(document); err == nil {
		t.Fatal("noncanonical extension number accepted by Marshal")
	}

	document = testDocument(t)
	encodeError := errors.New("encode failed")
	if _, err := marshalWith(document, func(Document) ([]byte, error) {
		return nil, encodeError
	}); !errors.Is(err, encodeError) {
		t.Fatalf("encode error = %v", err)
	}
}

func TestDiagramExercisesEveryStableOrderingKey(t *testing.T) {
	document := testDocument(t)
	from := document.Resources[0].ID
	to := document.Resources[1].ID
	document.Relationships = append(document.Relationships,
		Relationship{From: from, To: from, Type: "calls", Attributes: map[string]string{}, Evidence: []Evidence{}},
		Relationship{From: from, To: to, Type: "calls", Scope: "a", State: "a", Attributes: map[string]string{}, Evidence: []Evidence{}},
		Relationship{From: from, To: to, Type: "reads", Scope: "a", State: "a", Attributes: map[string]string{}, Evidence: []Evidence{}},
		Relationship{From: from, To: to, Type: "calls", Scope: "b", State: "a", Attributes: map[string]string{}, Evidence: []Evidence{}},
		Relationship{From: from, To: to, Type: "calls", Scope: "a", State: "b", Attributes: map[string]string{}, Evidence: []Evidence{}},
	)
	document.Findings = append(document.Findings, Finding{
		ID: "finding:second", Category: "architecture", Severity: "low",
		Status: "open", Confidence: "high", Title: "Second finding",
		Subjects: []string{to}, Evidence: []Evidence{}, Attributes: map[string]string{},
	})
	data, err := Marshal(document)
	if err != nil {
		t.Fatal(err)
	}
	document, err = Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	diagram, err := RenderDiagram(document, DiagramOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(diagram), "class f0,f1 superecFinding") {
		t.Fatalf("multiple finding style is missing:\n%s", diagram)
	}
}

func TestReadFileOpenFailureAfterSuccessfulInspection(t *testing.T) {
	data, err := Marshal(testDocument(t))
	if err != nil {
		t.Fatal(err)
	}
	path := t.TempDir() + string(os.PathSeparator) + "valid.superec"
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	openError := errors.New("open failed")
	_, err = readFileWith(
		"ignored.superec",
		func(string) (os.FileInfo, error) { return info, nil },
		func(string) (io.ReadCloser, error) { return nil, openError },
	)
	if !errors.Is(err, openError) {
		t.Fatalf("open error = %v", err)
	}
}

func TestParseCanonicalizationFailureAndMigrationDecodeFailure(t *testing.T) {
	document := testDocument(t)
	document.Extensions = Extensions{
		"com.example.test/number": json.RawMessage(`1.5`),
	}
	document.Integrity.Digest = "sha256:" + strings.Repeat("0", 64)
	data, err := json.Marshal(document)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Parse(data); err == nil {
		t.Fatal("noncanonical number reached a successful parse")
	}
	valid, err := Marshal(testDocument(t))
	if err != nil {
		t.Fatal(err)
	}
	digestError := errors.New("digest failed")
	if _, err := parseWithDigest(valid, func(*Document) (string, error) {
		return "", digestError
	}); !errors.Is(err, digestError) {
		t.Fatalf("digest error = %v", err)
	}
	if _, err := ReadSpecVersion([]byte(`{`)); err == nil {
		t.Fatal("malformed migration envelope accepted")
	}
}

func TestEveryNestedExtensionFailureHasItsObjectPath(t *testing.T) {
	base := testDocument(t)
	base.Resources[0].Identifiers = append(base.Resources[0].Identifiers, Identifier{
		Type: "uri", Value: "https://example.test/resource",
	})
	invalid := Extensions{"invalid/key": json.RawMessage(`true`)}
	mutations := map[string]func(*Document){
		"metadata generator": func(document *Document) { document.Metadata.Generator.Extensions = invalid },
		"metadata":           func(document *Document) { document.Metadata.Extensions = invalid },
		"workspace root":     func(document *Document) { document.Workspace.Root.Extensions = invalid },
		"workspace":          func(document *Document) { document.Workspace.Extensions = invalid },
		"alias": func(document *Document) {
			document.Workspace.Configuration.Aliases[0].Extensions = invalid
		},
		"nested checkout": func(document *Document) {
			document.Workspace.Configuration.NestedCheckouts[0].Extensions = invalid
		},
		"ownership override": func(document *Document) {
			document.Workspace.Configuration.OwnershipOverrides[0].Extensions = invalid
		},
		"ci mapping": func(document *Document) {
			document.Workspace.Configuration.CIConnections[0].Mappings[0].Extensions = invalid
		},
		"ci connection": func(document *Document) {
			document.Workspace.Configuration.CIConnections[0].Extensions = invalid
		},
		"configuration": func(document *Document) {
			document.Workspace.Configuration.Extensions = invalid
		},
		"identifier": func(document *Document) { document.Resources[0].Identifiers[0].Extensions = invalid },
		"resource":   func(document *Document) { document.Resources[0].Extensions = invalid },
		"relationship evidence": func(document *Document) {
			document.Relationships[0].Evidence[0].Extensions = invalid
		},
		"relationship": func(document *Document) { document.Relationships[0].Extensions = invalid },
		"finding evidence": func(document *Document) {
			document.Findings[0].Evidence[0].Extensions = invalid
		},
		"finding": func(document *Document) { document.Findings[0].Extensions = invalid },
	}
	for name, mutate := range mutations {
		t.Run(name, func(t *testing.T) {
			document := cloneTestDocument(t, base)
			mutate(document)
			var validation *ValidationError
			if err := Validate(document); !errors.As(err, &validation) ||
				validation.Code != CodeEnvelope ||
				!strings.Contains(validation.Path, "extensions") {
				t.Fatalf("nested extension error = %v", err)
			}
		})
	}
}

func TestRemainingValidatorFailureBranches(t *testing.T) {
	base := testDocument(t)
	mutations := map[string]func(*Document){
		"workspace source id": func(document *Document) {
			document.Workspace.SourceID = "bad\nsource"
		},
		"nested checkout paths": func(document *Document) {
			document.Workspace.Configuration.NestedCheckouts[0].Paths = make([]string, 4097)
		},
		"ci mappings": func(document *Document) {
			document.Workspace.Configuration.CIConnections[0].Mappings = make([]CIMapping, 4097)
		},
		"capability name": func(document *Document) {
			document.Capabilities.Optional = []string{"Invalid/1"}
		},
		"relationship attributes": func(document *Document) {
			document.Relationships[0].Attributes = map[string]string{"Invalid": "value"}
		},
		"resource version": func(document *Document) {
			document.Resources[0].Version = "bad\nversion"
		},
		"resource ecosystem": func(document *Document) {
			document.Resources[0].Ecosystem = "bad\necosystem"
		},
		"resource identifiers": func(document *Document) {
			document.Resources[0].Identifiers = make([]Identifier, 4097)
		},
		"relationship scope": func(document *Document) {
			document.Relationships[0].Scope = "bad\nscope"
		},
		"relationship evidence": func(document *Document) {
			document.Relationships[0].Evidence = make([]Evidence, 4097)
		},
		"finding attributes": func(document *Document) {
			document.Findings[0].Attributes = map[string]string{"Invalid": "value"}
		},
		"finding description": func(document *Document) {
			document.Findings[0].Description = "bad\ndescription"
		},
		"finding remediation": func(document *Document) {
			document.Findings[0].Remediation = "bad\nremediation"
		},
		"finding collections": func(document *Document) {
			document.Findings[0].Subjects = make([]string, 4097)
		},
		"evidence extension": func(document *Document) {
			document.Findings[0].Evidence[0].Extensions = Extensions{
				"invalid/key": json.RawMessage(`true`),
			}
		},
		"oversize extension": func(document *Document) {
			document.Extensions = Extensions{
				"com.example.test/value": json.RawMessage(strings.Repeat("1", MaxStringBytes+1)),
			}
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
	if err := validateExtensionValue([]any{make(chan int)}, 0); err == nil {
		t.Fatal("invalid array child accepted")
	}
	for _, number := range []json.Number{"1.5", "9007199254740992", "-9007199254740992"} {
		if err := validateExtensionValue(number, 0); err == nil {
			t.Fatalf("non-interoperable number %s accepted", number)
		}
	}
	if err := validateExtensionValue(json.Number("9007199254740991"), 0); err != nil {
		t.Fatalf("interoperable number rejected: %v", err)
	}
	if err := rejectDuplicateMembers([]byte(`{}x`)); err == nil {
		t.Fatal("invalid trailing JSON accepted")
	}
	if err := walkJSONValue(json.NewDecoder(strings.NewReader(`null`)), "$", 65); err == nil {
		t.Fatal("overly deep JSON walker call accepted")
	}
	if err := walkJSONValue(json.NewDecoder(strings.NewReader(`{`)), "$", 0); err == nil {
		t.Fatal("unterminated object accepted")
	}
	if err := walkJSONValue(json.NewDecoder(strings.NewReader(`{"`)), "$", 0); err == nil {
		t.Fatal("unterminated object member accepted")
	}
	if err := walkJSONValue(json.NewDecoder(strings.NewReader(`[{"value":`)), "$", 0); err == nil {
		t.Fatal("malformed array child accepted")
	}
}
