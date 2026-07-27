package backstage

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	superec "github.com/VIC-E-com/superec"
)

func testOptions() Options {
	return Options{
		CreatedAt: time.Date(2026, 7, 27, 14, 0, 0, 0, time.UTC),
		Generator: superec.Generator{Name: "backstage tests", Version: "0.1.0"},
	}
}

const catalogFixture = `[
  {
    "kind": "Component",
    "metadata": {
      "name": "Payments-API",
      "title": "Payments API",
      "description": "Handles payments.",
      "annotations": {"backstage.io/managed-by-location": "url:https://github.com/acme/payments/blob/main/catalog-info.yaml"}
    },
    "spec": {"type": "service", "lifecycle": "production"},
    "relations": [
      {"type": "ownedBy", "targetRef": "group:default/team-a"},
      {"type": "ownerOf", "targetRef": "component:default/payments-api"},
      {"type": "dependsOn", "targetRef": "resource:default/billing-db"},
      {"type": "providesApi", "targetRef": "api:default/payments-api-contract"},
      {"type": "consumesApi", "targetRef": "api:default/ledger-contract"},
      {"type": "partOf", "targetRef": "system:default/payments"},
      {"type": "mystery", "targetRef": "component:default/other"},
      {"type": "dependsOn", "targetRef": "not a ref::"}
    ]
  },
  {"kind": "Resource", "metadata": {"name": "billing-db"}, "spec": {"type": "database"}},
  {"kind": "API", "metadata": {"name": "payments-api-contract"}},
  {"kind": "System", "metadata": {"name": "payments"}, "spec": {"domain": "commerce"}},
  {"kind": "Domain", "metadata": {"name": "commerce"}},
  {"kind": "Group", "metadata": {"name": "team-a"}},
  {"kind": "User", "metadata": {"name": "jane"}, "spec": {"memberOf": ["team-a"]}},
  {"kind": "Location", "metadata": {"name": "root-location"}},
  {"kind": "Template", "metadata": {"name": "starter"}},
  {"kind": "Component", "metadata": {"name": "payments-api"}},
  {"kind": "Component", "metadata": {"name": "has spaces"}},
  {
    "kind": "Component",
    "metadata": {"name": "spec-derived"},
    "spec": {
      "type": "website",
      "owner": "team-a",
      "system": "payments",
      "dependsOn": ["component:default/payments-api"],
      "providesApis": ["spec-api"],
      "consumesApis": [],
      "subcomponentOf": ""
    }
  }
]`

func exportFixture(t *testing.T) *superec.Document {
	t.Helper()
	document, err := Export([]byte(catalogFixture), testOptions())
	if err != nil {
		t.Fatal(err)
	}
	return document
}

func resourceByRef(t *testing.T, document *superec.Document, ref string) superec.Resource {
	t.Helper()
	for _, resource := range document.Resources {
		for _, identifier := range resource.Identifiers {
			if identifier.Type == "backstage" && identifier.Value == ref {
				return resource
			}
		}
	}
	t.Fatalf("no resource with backstage ref %q", ref)
	return superec.Resource{}
}

func hasEdge(document *superec.Document, from, to, predicate string) bool {
	for _, relationship := range document.Relationships {
		if relationship.From == from && relationship.To == to && relationship.Type == predicate {
			return true
		}
	}
	return false
}

func TestExportMapsKindsRelationsAndCoverage(t *testing.T) {
	document := exportFixture(t)
	component := resourceByRef(t, document, "component:default/payments-api")
	if component.Kind != "service" || component.Name != "Payments API" {
		t.Fatalf("component = %#v", component)
	}
	for key, expected := range map[string]string{
		"backstage.io:kind":                "component",
		"backstage.io:namespace":           "default",
		"backstage.io:type":                "service",
		"backstage.io:lifecycle":           "production",
		"description":                      "Handles payments.",
		"backstage.io:managed-by-location": "url:https://github.com/acme/payments/blob/main/catalog-info.yaml",
	} {
		if component.Attributes[key] != expected {
			t.Fatalf("component attribute %q = %q, want %q", key, component.Attributes[key], expected)
		}
	}
	database := resourceByRef(t, document, "resource:default/billing-db")
	if database.Kind != "database" {
		t.Fatalf("database kind = %q", database.Kind)
	}
	if resourceByRef(t, document, "domain:default/commerce").Kind != "portfolio" {
		t.Fatal("domain not mapped to portfolio")
	}
	if resourceByRef(t, document, "group:default/team-a").Kind != "actor" ||
		resourceByRef(t, document, "user:default/jane").Kind != "actor" {
		t.Fatal("group/user not mapped to actor")
	}
	website := resourceByRef(t, document, "component:default/spec-derived")
	if website.Kind != "website" {
		t.Fatalf("spec.type website not honored: %q", website.Kind)
	}

	owner := resourceByRef(t, document, "group:default/team-a")
	system := resourceByRef(t, document, "system:default/payments")
	api := resourceByRef(t, document, "api:default/payments-api-contract")
	ledger := resourceByRef(t, document, "api:default/ledger-contract")
	for _, edge := range []struct{ from, to, predicate string }{
		{owner.ID, component.ID, "owns"},
		{system.ID, component.ID, "contains"},
		{component.ID, database.ID, "depends-on"},
		{component.ID, api.ID, "implements"},
		{component.ID, ledger.ID, "calls"},
		{owner.ID, website.ID, "owns"},
		{system.ID, website.ID, "contains"},
		{website.ID, component.ID, "depends-on"},
		{owner.ID, resourceByRef(t, document, "user:default/jane").ID, "contains"},
	} {
		if !hasEdge(document, edge.from, edge.to, edge.predicate) {
			t.Fatalf("missing edge %s -%s-> %s", edge.from, edge.predicate, edge.to)
		}
	}
	for _, relationship := range document.Relationships {
		if relationship.State != "declared" {
			t.Fatalf("edge state = %q", relationship.State)
		}
		if relationship.Attributes["backstage.io:relation"] == "" {
			t.Fatalf("edge missing relation attribute: %#v", relationship)
		}
	}

	ledgerStub := resourceByRef(t, document, "api:default/ledger-contract")
	if ledgerStub.Attributes["backstage.io:unresolved"] != "true" {
		t.Fatalf("unresolved stub not marked: %#v", ledgerStub)
	}
	specAPI := resourceByRef(t, document, "api:default/spec-api")
	if specAPI.Attributes["backstage.io:unresolved"] != "true" {
		t.Fatalf("bare spec ref stub not marked: %#v", specAPI)
	}

	if len(document.Findings) != 1 {
		t.Fatalf("findings = %#v", document.Findings)
	}
	coverage := document.Findings[0]
	if coverage.Category != "unsupported-format" || coverage.Severity != "info" {
		t.Fatalf("coverage finding = %#v", coverage)
	}
	for key, expected := range map[string]string{
		"skipped-kinds":      "location:1,malformed:1,template:1",
		"unknown-relations":  "mystery:1",
		"duplicate-entities": "1",
		"invalid-refs":       "1",
	} {
		if coverage.Attributes[key] != expected {
			t.Fatalf("coverage %q = %q, want %q", key, coverage.Attributes[key], expected)
		}
	}
	if coverage.Attributes["unresolved-refs"] == "" || coverage.Attributes["invalid-ref-samples"] == "" {
		t.Fatalf("coverage accounting incomplete: %#v", coverage.Attributes)
	}
}

func TestExportIsDeterministicAndAcceptsItemsWrapper(t *testing.T) {
	first, err := superec.Marshal(exportFixture(t))
	if err != nil {
		t.Fatal(err)
	}
	second, err := superec.Marshal(exportFixture(t))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(first, second) {
		t.Fatal("export is not deterministic")
	}
	wrapped, err := Export([]byte(`{"items": `+catalogFixture+`}`), testOptions())
	if err != nil {
		t.Fatal(err)
	}
	if len(wrapped.Resources) != len(exportFixture(t).Resources) {
		t.Fatal("items wrapper changed the mapping")
	}
}

func TestExportFailsClosed(t *testing.T) {
	valid := []byte(catalogFixture)
	zeroTime := testOptions()
	zeroTime.CreatedAt = time.Time{}
	if _, err := Export(valid, zeroTime); err == nil {
		t.Fatal("zero creation time accepted")
	}
	anonymous := testOptions()
	anonymous.Generator = superec.Generator{}
	if _, err := Export(valid, anonymous); err == nil {
		t.Fatal("anonymous generator accepted")
	}
	for name, data := range map[string][]byte{
		"empty":        []byte("   "),
		"invalid json": []byte("["),
		"no items":     []byte(`{"other": []}`),
		"bad wrapper":  []byte(`{`),
		"oversized":    make([]byte, maxEntitiesBytes+1),
	} {
		if _, err := Export(data, testOptions()); err == nil {
			t.Fatalf("%s input accepted", name)
		}
	}
	var flood strings.Builder
	flood.WriteByte('[')
	for index := 0; index <= superec.MaxResources; index++ {
		if index > 0 {
			flood.WriteByte(',')
		}
		fmt.Fprintf(&flood, `{"kind":"component","metadata":{"name":"c%d"}}`, index)
	}
	flood.WriteByte(']')
	if _, err := Export([]byte(flood.String()), testOptions()); err == nil {
		t.Fatal("entity flood accepted")
	}
}

func TestExportFileContract(t *testing.T) {
	path := filepath.Join(t.TempDir(), "entities.json")
	if err := os.WriteFile(path, []byte(catalogFixture), 0o600); err != nil {
		t.Fatal(err)
	}
	document, err := ExportFile(path, testOptions())
	if err != nil {
		t.Fatal(err)
	}
	if document.Workspace.Name != "backstage-catalog" {
		t.Fatalf("workspace name = %q", document.Workspace.Name)
	}
	named, err := ExportFile(path, Options{
		Name: "Acme catalog", SuggestedRootName: "acme",
		CreatedAt: testOptions().CreatedAt, Generator: testOptions().Generator,
	})
	if err != nil {
		t.Fatal(err)
	}
	if named.Workspace.Name != "Acme catalog" {
		t.Fatalf("workspace name = %q", named.Workspace.Name)
	}
	if _, err := ExportFile(filepath.Join(t.TempDir(), "absent.json"), testOptions()); err == nil {
		t.Fatal("absent file accepted")
	}
	big := filepath.Join(t.TempDir(), "big.json")
	if err := os.WriteFile(big, make([]byte, maxEntitiesBytes+1), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := ExportFile(big, testOptions()); err == nil {
		t.Fatal("oversized file accepted")
	}
}
