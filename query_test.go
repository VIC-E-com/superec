package superec

import (
	"encoding/json"
	"errors"
	"testing"
)

// queryTestDocument builds a graph exercising every expansion rule:
//
//	platform --owns--> svc-a <----depends-on/tests---- svc-c (parallel edges)
//	repo --contains--> svc-a, svc-b
//	actor --owns--> repo
//	svc-a --depends-on--> svc-b --depends-on--> db
//	svc-a --governed-by--> pci
//	lock --constrains--> svc-b
func queryTestDocument(t *testing.T) *Document {
	t.Helper()
	graph := Graph{
		Resources: []Resource{
			{ID: "superec:actor:team", Kind: "actor", Name: "Team Payments"},
			{ID: "superec:repository:repo", Kind: "repository", Name: "payments-api"},
			{ID: "superec:service:a", Kind: "service", Name: "Service A", Version: "1.0.0", Ecosystem: "test"},
			{ID: "superec:service:b", Kind: "service", Name: "Service B"},
			{ID: "superec:service:c", Kind: "service", Name: "Service C"},
			{ID: "superec:database:db", Kind: "database", Name: "billing-primary"},
			{ID: "superec:policy:pci", Kind: "policy", Name: "PCI DSS"},
			{ID: "superec:evidence-file:lock", Kind: "evidence-file", Name: "versions.lock"},
			{ID: "superec:system:platform", Kind: "system", Name: "Platform"},
		},
		Relationships: []Relationship{
			{From: "superec:system:platform", To: "superec:service:a", Type: "owns", State: "observed",
				Evidence: []Evidence{{Source: "CODEOWNERS", Confidence: "high", Kind: "source-manifest"}}},
			{From: "superec:repository:repo", To: "superec:service:a", Type: "contains", State: "observed"},
			{From: "superec:repository:repo", To: "superec:service:b", Type: "contains", State: "observed"},
			{From: "superec:actor:team", To: "superec:repository:repo", Type: "owns", State: "observed"},
			{From: "superec:service:a", To: "superec:service:b", Type: "depends-on", State: "resolved",
				Evidence: []Evidence{{Source: "go.mod", Confidence: "high", Kind: "source-manifest"}}},
			{From: "superec:service:b", To: "superec:database:db", Type: "depends-on", State: "declared", Scope: "runtime",
				Evidence: []Evidence{
					{Source: "go.sum", Confidence: "medium", Kind: "lockfile"},
					{Source: "go.mod", Confidence: "high", Kind: "source-manifest"},
					{Source: "go.mod", Confidence: "high", Kind: "source-manifest"},
				}},
			{From: "superec:service:b", To: "superec:database:db", Type: "reads"},
			{From: "superec:service:a", To: "superec:policy:pci", Type: "governed-by", State: "declared"},
			{From: "superec:evidence-file:lock", To: "superec:service:b", Type: "constrains", State: "observed"},
			{From: "superec:service:c", To: "superec:service:a", Type: "depends-on", State: "desired"},
			{From: "superec:service:c", To: "superec:service:a", Type: "depends-on", State: "resolved", Scope: "runtime"},
			{From: "superec:service:c", To: "superec:service:a", Type: "depends-on", State: "declared", Scope: "runtime"},
			{From: "superec:service:c", To: "superec:service:a", Type: "tests", State: "observed"},
			{From: "superec:service:a", To: "superec:service:c", Type: "calls", State: "observed"},
		},
		Findings: []Finding{
			{ID: "finding:f-b", Category: "vulnerable-component", Severity: "high", Status: "open", Confidence: "high",
				Title: "B vulnerable", Subjects: []string{"superec:service:b", "superec:service:a"}},
			{ID: "finding:f-a", Category: "missing-lock-coverage", Severity: "medium", Status: "open", Confidence: "medium",
				Title: "A unlocked", Subjects: []string{"superec:service:a"}},
			{ID: "finding:f-db", Category: "reproducibility", Severity: "low", Status: "open", Confidence: "low",
				Title: "DB unpinned", Subjects: []string{"superec:database:db"}},
		},
	}
	return contextTestDocument(t, graph)
}

func TestQueryBlastRadius(t *testing.T) {
	document := queryTestDocument(t)
	report, err := Query(document, QueryOptions{Kind: QueryBlastRadius, From: "superec:database:db"})
	if err != nil {
		t.Fatal(err)
	}
	if report.ReportFormat != QueryReportFormat || report.SourceDigest != document.Integrity.Digest ||
		report.ContentTrust != ContentTrustRule || report.Query.Kind != QueryBlastRadius ||
		report.Query.From != "superec:database:db" || report.PathComplete != nil || report.Node != nil {
		t.Fatalf("report header = %#v", report)
	}
	if len(report.Results) != 7 {
		t.Fatalf("results = %#v", report.Results)
	}
	byID := map[string]QueryResultEntry{}
	for _, result := range report.Results {
		byID[result.ID] = result
	}
	svcB := byID["superec:service:b"]
	if svcB.Depth != 1 || svcB.Via == nil || svcB.Via.Type != "depends-on" || svcB.Via.State != "declared" ||
		svcB.Via.Scope != "runtime" || svcB.Via.Confidence != "" ||
		len(svcB.Via.Evidence) != 2 || svcB.Via.Evidence[0] != "go.mod" || svcB.Via.Evidence[1] != "go.sum" {
		t.Fatalf("svc-b entry = %#v", svcB)
	}
	if byID["superec:service:a"].Depth != 2 || byID["superec:service:c"].Depth != 3 ||
		byID["superec:service:a"].Via.Type != "depends-on" {
		t.Fatalf("depths wrong: %#v", report.Results)
	}
	// Results are sorted by ID, not by depth.
	for index := 1; index < len(report.Results); index++ {
		if report.Results[index-1].ID >= report.Results[index].ID {
			t.Fatalf("results not sorted: %#v", report.Results)
		}
	}
	if report.Results[0].Kind == "" || report.Results[0].UntrustedName == "" {
		t.Fatalf("result missing kind/name: %#v", report.Results[0])
	}

	filtered, err := Query(document, QueryOptions{
		Kind: QueryBlastRadius, From: "superec:database:db", States: []string{"resolved"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(filtered.Results) != 0 {
		t.Fatalf("resolved-only blast radius = %#v", filtered.Results)
	}
	if filtered.Query.States[0] != "resolved" {
		t.Fatalf("echo = %#v", filtered.Query)
	}
	typed, err := Query(document, QueryOptions{
		Kind: QueryBlastRadius, From: "superec:database:db", EdgeTypes: []string{"depends-on"}, MaxDepth: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(typed.Results) != 1 || typed.Results[0].ID != "superec:service:b" {
		t.Fatalf("typed depth-1 blast radius = %#v", typed.Results)
	}
	if typed.Query.EdgeTypes[0] != "depends-on" || typed.Query.MaxDepth != 1 {
		t.Fatalf("echo = %#v", typed.Query)
	}
	unlimited, err := Query(document, QueryOptions{Kind: QueryBlastRadius, From: "superec:service:c"})
	if err != nil {
		t.Fatal(err)
	}
	found := map[string]bool{}
	for _, result := range unlimited.Results {
		found[result.ID] = true
	}
	if len(unlimited.Results) != 4 || !found["superec:service:a"] || !found["superec:repository:repo"] ||
		!found["superec:system:platform"] || !found["superec:actor:team"] ||
		found["superec:service:c"] || found["superec:service:b"] {
		t.Fatalf("blast radius from svc-c = %#v", unlimited.Results)
	}
}

func TestQueryGovernsAndOwners(t *testing.T) {
	document := queryTestDocument(t)
	governs, err := Query(document, QueryOptions{Kind: QueryGoverns, ID: "superec:service:a"})
	if err != nil {
		t.Fatal(err)
	}
	if len(governs.Results) != 2 {
		t.Fatalf("governs = %#v", governs.Results)
	}
	byID := map[string]QueryResultEntry{}
	for _, result := range governs.Results {
		byID[result.ID] = result
	}
	if byID["superec:policy:pci"].Via.Type != "governed-by" || byID["superec:system:platform"].Via.Type != "owns" {
		t.Fatalf("governs = %#v", governs.Results)
	}
	constrained, err := Query(document, QueryOptions{Kind: QueryGoverns, ID: "superec:service:b"})
	if err != nil {
		t.Fatal(err)
	}
	if len(constrained.Results) != 1 || constrained.Results[0].ID != "superec:evidence-file:lock" ||
		constrained.Results[0].Via.Type != "constrains" {
		t.Fatalf("governs svc-b = %#v", constrained.Results)
	}

	owners, err := Query(document, QueryOptions{Kind: QueryOwners, ID: "superec:service:b"})
	if err != nil {
		t.Fatal(err)
	}
	if len(owners.Results) != 2 || owners.Results[0].ID != "superec:actor:team" ||
		owners.Results[1].ID != "superec:repository:repo" {
		t.Fatalf("owners = %#v", owners.Results)
	}
	if owners.Results[1].Via.Type != "contains" || owners.Results[0].Depth != 2 {
		t.Fatalf("owners chain = %#v", owners.Results)
	}
	deepOwners, err := Query(document, QueryOptions{Kind: QueryOwners, ID: "superec:service:a"})
	if err != nil {
		t.Fatal(err)
	}
	if len(deepOwners.Results) != 2 {
		t.Fatalf("owners svc-a = %#v", deepOwners.Results)
	}
	noOwners, err := Query(document, QueryOptions{Kind: QueryOwners, ID: "superec:policy:pci"})
	if err != nil {
		t.Fatal(err)
	}
	if len(noOwners.Results) != 0 {
		t.Fatalf("owners pci = %#v", noOwners.Results)
	}
}

func TestQueryPath(t *testing.T) {
	document := queryTestDocument(t)
	report, err := Query(document, QueryOptions{
		Kind: QueryPath, From: "superec:service:c", To: "superec:database:db",
	})
	if err != nil {
		t.Fatal(err)
	}
	if report.PathComplete == nil || !*report.PathComplete {
		t.Fatalf("path incomplete: %#v", report)
	}
	if len(report.Results) != 4 {
		t.Fatalf("path = %#v", report.Results)
	}
	origin := report.Results[0]
	if origin.ID != "superec:service:c" || origin.Via != nil || origin.Depth != 0 {
		t.Fatalf("path origin = %#v", origin)
	}
	for index := 1; index < len(report.Results); index++ {
		previous := report.Results[index-1]
		current := report.Results[index]
		if current.Via == nil || current.Via.From != previous.ID || current.Via.To != current.ID ||
			current.Depth != index {
			t.Fatalf("path broken at %d: %#v", index, report.Results)
		}
	}

	self, err := Query(document, QueryOptions{Kind: QueryPath, From: "superec:service:a", To: "superec:service:a"})
	if err != nil {
		t.Fatal(err)
	}
	if self.PathComplete == nil || !*self.PathComplete || len(self.Results) != 1 || self.Results[0].Via != nil {
		t.Fatalf("self path = %#v", self)
	}

	blocked, err := Query(document, QueryOptions{
		Kind: QueryPath, From: "superec:service:c", To: "superec:database:db", EdgeTypes: []string{"calls"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if blocked.PathComplete == nil || *blocked.PathComplete || len(blocked.Results) != 0 {
		t.Fatalf("blocked path = %#v", blocked)
	}
	limited, err := Query(document, QueryOptions{
		Kind: QueryPath, From: "superec:service:c", To: "superec:database:db", MaxDepth: 2,
	})
	if err != nil {
		t.Fatal(err)
	}
	if *limited.PathComplete {
		t.Fatalf("depth-limited path = %#v", limited)
	}
	reverse, err := Query(document, QueryOptions{Kind: QueryPath, From: "superec:database:db", To: "superec:service:c"})
	if err != nil {
		t.Fatal(err)
	}
	if *reverse.PathComplete {
		t.Fatal("path traversal must preserve direction")
	}
}

func TestQueryNode(t *testing.T) {
	document := queryTestDocument(t)
	report, err := Query(document, QueryOptions{Kind: QueryNode, ID: "superec:service:a"})
	if err != nil {
		t.Fatal(err)
	}
	node := report.Node
	if node == nil || len(report.Results) != 0 {
		t.Fatalf("node report = %#v", report)
	}
	if node.Kind != "service" || node.UntrustedName != "Service A" ||
		node.Version != "1.0.0" || node.Ecosystem != "test" {
		t.Fatalf("node = %#v", node)
	}
	if len(node.Edges) != 9 {
		t.Fatalf("node edges = %#v", node.Edges)
	}
	incoming, outgoing := 0, 0
	for index, edge := range node.Edges {
		if edge.Direction == "incoming" {
			incoming++
		} else {
			outgoing++
		}
		if index > 0 {
			previous := node.Edges[index-1]
			if previous.Direction == "outgoing" && edge.Direction == "incoming" {
				t.Fatalf("edges not sorted by direction: %#v", node.Edges)
			}
		}
	}
	if incoming != 6 || outgoing != 3 {
		t.Fatalf("edge directions = %d/%d", incoming, outgoing)
	}
	if len(node.Findings) != 2 || node.Findings[0].ID != "finding:f-a" ||
		node.Findings[0].UntrustedTitle != "A unlocked" || node.Findings[1].ID != "finding:f-b" {
		t.Fatalf("node findings = %#v", node.Findings)
	}

	plain, err := Query(document, QueryOptions{Kind: QueryNode, ID: "superec:service:b"})
	if err != nil {
		t.Fatal(err)
	}
	if plain.Node.Version != "" || plain.Node.Ecosystem != "" {
		t.Fatalf("node = %#v", plain.Node)
	}
}

func TestQueryOptionErrors(t *testing.T) {
	document := queryTestDocument(t)
	for name, testCase := range map[string]struct {
		document *Document
		options  QueryOptions
		code     ErrorCode
	}{
		"nil document":         {nil, QueryOptions{Kind: QueryNode, ID: "x"}, CodeEnvelope},
		"unknown kind":         {document, QueryOptions{Kind: "frobnicate"}, CodeEnvelope},
		"empty kind":           {document, QueryOptions{}, CodeEnvelope},
		"negative depth":       {document, QueryOptions{Kind: QueryNode, ID: "superec:service:a", MaxDepth: -1}, CodeEnvelope},
		"bad edge type token":  {document, QueryOptions{Kind: QueryBlastRadius, From: "superec:database:db", EdgeTypes: []string{"BAD"}}, CodeEnvelope},
		"bad state token":      {document, QueryOptions{Kind: QueryBlastRadius, From: "superec:database:db", States: []string{"!!"}}, CodeEnvelope},
		"missing from":         {document, QueryOptions{Kind: QueryBlastRadius}, CodeGraph},
		"missing path from":    {document, QueryOptions{Kind: QueryPath, To: "superec:service:a"}, CodeGraph},
		"missing path to":      {document, QueryOptions{Kind: QueryPath, From: "superec:service:a"}, CodeGraph},
		"missing id":           {document, QueryOptions{Kind: QueryNode}, CodeGraph},
		"missing governs id":   {document, QueryOptions{Kind: QueryGoverns}, CodeGraph},
		"missing owners id":    {document, QueryOptions{Kind: QueryOwners}, CodeGraph},
		"edge types on node":   {document, QueryOptions{Kind: QueryNode, ID: "superec:service:a", EdgeTypes: []string{"reads"}}, CodeEnvelope},
		"edge types on owners": {document, QueryOptions{Kind: QueryOwners, ID: "superec:service:a", EdgeTypes: []string{"owns"}}, CodeEnvelope},
		"depth on node":        {document, QueryOptions{Kind: QueryNode, ID: "superec:service:a", MaxDepth: 2}, CodeEnvelope},
		"states on node":       {document, QueryOptions{Kind: QueryNode, ID: "superec:service:a", States: []string{"observed"}}, CodeEnvelope},
		"unknown from":         {document, QueryOptions{Kind: QueryBlastRadius, From: "superec:missing"}, CodeGraph},
		"unknown path from":    {document, QueryOptions{Kind: QueryPath, From: "superec:missing", To: "superec:service:a"}, CodeGraph},
		"unknown path to":      {document, QueryOptions{Kind: QueryPath, From: "superec:service:a", To: "superec:missing"}, CodeGraph},
		"unknown id":           {document, QueryOptions{Kind: QueryNode, ID: "superec:missing"}, CodeGraph},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := Query(testCase.document, testCase.options)
			if err == nil {
				t.Fatal("invalid query accepted")
			}
			var validation *ValidationError
			if !errors.As(err, &validation) || validation.Code != testCase.code {
				t.Fatalf("error = %v, want code %s", err, testCase.code)
			}
		})
	}
}

func TestQueryIsDeterministicAndPure(t *testing.T) {
	document := queryTestDocument(t)
	before, err := Marshal(document)
	if err != nil {
		t.Fatal(err)
	}
	queries := []QueryOptions{
		{Kind: QueryBlastRadius, From: "superec:database:db"},
		{Kind: QueryBlastRadius, From: "superec:service:c", States: []string{"observed", "resolved"}},
		{Kind: QueryGoverns, ID: "superec:service:a"},
		{Kind: QueryOwners, ID: "superec:service:b"},
		{Kind: QueryPath, From: "superec:service:c", To: "superec:database:db"},
		{Kind: QueryNode, ID: "superec:service:a"},
	}
	for index, options := range queries {
		first, err := Query(document, options)
		if err != nil {
			t.Fatal(err)
		}
		second, err := Query(document, options)
		if err != nil {
			t.Fatal(err)
		}
		firstJSON, err := json.Marshal(first)
		if err != nil {
			t.Fatal(err)
		}
		secondJSON, err := json.Marshal(second)
		if err != nil {
			t.Fatal(err)
		}
		if string(firstJSON) != string(secondJSON) {
			t.Fatalf("query %d is not deterministic", index)
		}
	}
	after, err := Marshal(document)
	if err != nil {
		t.Fatal(err)
	}
	if string(before) != string(after) {
		t.Fatal("query mutated its input document")
	}
}
