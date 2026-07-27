package superec

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func TestExtensionsRoundTripAtEveryExtensionPoint(t *testing.T) {
	document := testDocument(t)
	extensions := Extensions{
		"com.example.architecture/context": json.RawMessage(
			`{"owner":"platform","labels":["critical","tier-1"],"enabled":true}`,
		),
	}
	document.Extensions = extensions
	document.Metadata.Extensions = extensions
	document.Metadata.Generator.Extensions = extensions
	document.Workspace.Extensions = extensions
	document.Workspace.Root.Extensions = extensions
	document.Workspace.Configuration.Extensions = extensions
	document.Workspace.Configuration.Aliases[0].Extensions = extensions
	document.Workspace.Configuration.NestedCheckouts[0].Extensions = extensions
	document.Workspace.Configuration.OwnershipOverrides[0].Extensions = extensions
	document.Workspace.Configuration.CIConnections[0].Extensions = extensions
	document.Workspace.Configuration.CIConnections[0].Mappings[0].Extensions = extensions
	document.Resources[0].Extensions = extensions
	document.Resources[0].Identifiers = append(document.Resources[0].Identifiers, Identifier{
		Type: "uri", Value: "https://example.test/resource", Extensions: extensions,
	})
	document.Relationships[0].Extensions = extensions
	document.Relationships[0].Evidence[0].Extensions = extensions
	document.Findings[0].Extensions = extensions
	document.Findings[0].Evidence[0].Extensions = extensions

	data, err := Marshal(document)
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	checks := []Extensions{
		parsed.Extensions,
		parsed.Metadata.Extensions,
		parsed.Metadata.Generator.Extensions,
		parsed.Workspace.Extensions,
		parsed.Workspace.Root.Extensions,
		parsed.Workspace.Configuration.Extensions,
		parsed.Workspace.Configuration.Aliases[0].Extensions,
		parsed.Workspace.Configuration.NestedCheckouts[0].Extensions,
		parsed.Workspace.Configuration.OwnershipOverrides[0].Extensions,
		parsed.Workspace.Configuration.CIConnections[0].Extensions,
		parsed.Workspace.Configuration.CIConnections[0].Mappings[0].Extensions,
		parsed.Resources[0].Extensions,
		parsed.Resources[0].Identifiers[0].Extensions,
		parsed.Relationships[0].Extensions,
		parsed.Relationships[0].Evidence[0].Extensions,
		parsed.Findings[0].Extensions,
		parsed.Findings[0].Evidence[0].Extensions,
	}
	for index, actual := range checks {
		raw, ok := actual["com.example.architecture/context"]
		if !ok || !json.Valid(raw) || !strings.Contains(string(raw), `"platform"`) {
			t.Fatalf("extension point %d was not preserved: %s", index, raw)
		}
	}
}

func TestExtensionNamesAndJSONAreStrict(t *testing.T) {
	for _, name := range []string{
		"plain",
		"plain/name",
		"Com.example/name",
		"com..example/name",
		"com.-example/name",
		"com.example-/name",
		"com.example/",
		"com.example/name/more",
		"com.example/Bad",
	} {
		t.Run(name, func(t *testing.T) {
			document := testDocument(t)
			document.Extensions = Extensions{name: json.RawMessage(`true`)}
			err := Validate(document)
			var validation *ValidationError
			if !errors.As(err, &validation) || validation.Code != CodeEnvelope {
				t.Fatalf("extension name %q error = %v", name, err)
			}
		})
	}
	for name, raw := range map[string]string{
		"duplicate-member": `{"value":1,"value":2}`,
		"trailing-value":   `true false`,
		"empty":            ``,
	} {
		t.Run(name, func(t *testing.T) {
			document := testDocument(t)
			document.Extensions = Extensions{
				"com.example.test/value": json.RawMessage(raw),
			}
			err := Validate(document)
			var validation *ValidationError
			if !errors.As(err, &validation) || validation.Code != CodeJSON {
				t.Fatalf("extension JSON error = %v", err)
			}
		})
	}
}
