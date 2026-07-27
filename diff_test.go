package superec

import (
	"encoding/json"
	"errors"
	"testing"
)

func diffBaseGraph() Graph {
	return Graph{
		Resources: []Resource{
			{ID: "superec:service:a", Kind: "service", Name: "Service A", Version: "1.0.0", Ecosystem: "test",
				Identifiers: []Identifier{{Type: "purl", Value: "pkg:test/a@1.0.0"}},
				Attributes:  map[string]string{"team": "payments"},
				Extensions:  Extensions{"com.example.meta/owner": json.RawMessage(`{"team":"payments"}`)}},
			{ID: "superec:service:b", Kind: "service", Name: "Service B"},
			{ID: "superec:service:c", Kind: "service", Name: "Service C"},
			{ID: "superec:database:db", Kind: "database", Name: "DB"},
		},
		Relationships: []Relationship{
			{From: "superec:service:a", To: "superec:service:b", Type: "depends-on", State: "declared", Scope: "runtime",
				Attributes: map[string]string{"constraint": "1.x"},
				Evidence:   []Evidence{{Source: "go.mod", Confidence: "high", Kind: "source-manifest"}}},
			{From: "superec:service:b", To: "superec:database:db", Type: "reads", State: "observed"},
			{From: "superec:service:c", To: "superec:service:a", Type: "calls"},
			{From: "superec:service:a", To: "superec:database:db", Type: "writes", State: "declared"},
			{From: "superec:service:a", To: "superec:database:db", Type: "writes", State: "declared",
				Evidence: []Evidence{{Source: "b.log", Confidence: "low", Kind: "build-log"}}},
			{From: "superec:service:a", To: "superec:database:db", Type: "deploys", State: "observed",
				Attributes: map[string]string{"slot": "blue"}},
		},
		Findings: []Finding{
			{ID: "finding:f1", Category: "missing-lock-coverage", Severity: "medium", Status: "open",
				Confidence: "high", Title: "Unlocked", Subjects: []string{"superec:service:a"},
				Evidence:   []Evidence{{Source: "go.mod", Confidence: "high", Kind: "source-manifest"}},
				Attributes: map[string]string{"note": "old"}, Remediation: "Lock it.",
				Description: "desc", Extensions: Extensions{"com.example.meta/triage": json.RawMessage(`{"rank":1}`)}},
			{ID: "finding:f2", Category: "reproducibility", Severity: "low", Status: "open",
				Confidence: "low", Title: "Unpinned", Subjects: []string{"superec:database:db"}},
		},
	}
}

func diffChangedGraph() Graph {
	graph := diffBaseGraph()
	// Resource changes: every comparable field on svc-a.
	graph.Resources[0].Name = "Service A2"
	graph.Resources[0].Version = "1.1.0"
	graph.Resources[0].Ecosystem = "other"
	graph.Resources[0].Kind = "build-unit"
	graph.Resources[0].Identifiers = []Identifier{}
	graph.Resources[0].Attributes = map[string]string{"team": "platform"}
	graph.Resources[0].Extensions = Extensions{"com.example.meta/owner": json.RawMessage(`{"team":"platform"}`)}
	// Resource removed: svc-c. Resource added: svc-d.
	graph.Resources = append(graph.Resources[:2], graph.Resources[3:]...)
	graph.Resources = append(graph.Resources, Resource{ID: "superec:service:d", Kind: "service", Name: "Service D"})
	// Relationship changes: attributes on a->b; state-only move on b->db;
	// state+body move on a->db writes (stays add+remove); duplicate trimmed;
	// calls edge removed with its subject; new edge added.
	graph.Relationships[0].Attributes = map[string]string{"constraint": "2.x"}
	graph.Relationships[1].State = "resolved"
	graph.Relationships = []Relationship{
		graph.Relationships[0],
		graph.Relationships[1],
		{From: "superec:service:a", To: "superec:database:db", Type: "writes", State: "observed",
			Attributes: map[string]string{"note": "body-changed"}},
		{From: "superec:service:d", To: "superec:service:a", Type: "calls", State: "desired"},
		{From: "superec:service:a", To: "superec:database:db", Type: "deploys", State: "observed",
			Attributes: map[string]string{"slot": "green"}},
	}
	// Finding changes: every comparable field on f1; f2 removed; f3 added.
	graph.Findings[0].Category = "desired-observed-drift"
	graph.Findings[0].Severity = "high"
	graph.Findings[0].Status = "resolved"
	graph.Findings[0].Confidence = "medium"
	graph.Findings[0].Title = "Locked now"
	graph.Findings[0].Description = "desc2"
	graph.Findings[0].Subjects = []string{"superec:service:a", "superec:database:db"}
	graph.Findings[0].Evidence = []Evidence{}
	graph.Findings[0].Attributes = map[string]string{"note": "new"}
	graph.Findings[0].Remediation = "Done."
	graph.Findings[0].Extensions = Extensions{"com.example.meta/triage": json.RawMessage(`{"rank":2}`)}
	graph.Findings = append(graph.Findings[:1], Finding{
		ID: "finding:f3", Category: "graph-cycle", Severity: "info", Status: "open",
		Confidence: "low", Title: "Cycle", Subjects: []string{"superec:service:a"},
	})
	return graph
}

func TestDiffCoversEverySection(t *testing.T) {
	oldDocument := contextTestDocument(t, diffBaseGraph())
	newDocument := contextTestDocument(t, diffChangedGraph())
	report, err := Diff(oldDocument, newDocument, DiffOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if report.ReportFormat != DiffReportFormat || report.OldDigest != oldDocument.Integrity.Digest ||
		report.NewDigest != newDocument.Integrity.Digest || report.IdenticalDigests ||
		report.ContentTrust != ContentTrustRule || len(report.Sections) != 3 {
		t.Fatalf("report header = %#v", report)
	}

	// Resources: svc-d added; svc-c removed; svc-a changed on every field.
	if len(report.Resources.Added) != 1 || report.Resources.Added[0].ID != "superec:service:d" ||
		report.Resources.Added[0].Kind != "service" || report.Resources.Added[0].UntrustedName != "Service D" {
		t.Fatalf("added = %#v", report.Resources.Added)
	}
	if len(report.Resources.Removed) != 1 || report.Resources.Removed[0].ID != "superec:service:c" {
		t.Fatalf("removed = %#v", report.Resources.Removed)
	}
	if len(report.Resources.Changed) != 1 {
		t.Fatalf("changed = %#v", report.Resources.Changed)
	}
	change := report.Resources.Changed[0]
	if change.ID != "superec:service:a" || change.Kind != "build-unit" || change.UntrustedName != "Service A2" {
		t.Fatalf("change = %#v", change)
	}
	wantFields := []string{"kind", "name", "version", "ecosystem", "identifiers", "attributes", "extensions"}
	if len(change.Fields) != len(wantFields) {
		t.Fatalf("fields = %#v", change.Fields)
	}
	for index, field := range wantFields {
		if change.Fields[index].Field != field {
			t.Fatalf("field %d = %#v, want %s", index, change.Fields, field)
		}
		if change.Fields[index].Old == "" || change.Fields[index].New == "" ||
			change.Fields[index].Old == change.Fields[index].New {
			t.Fatalf("field %s values = %#v", field, change.Fields[index])
		}
	}
	if change.Fields[0].Old != `"service"` || change.Fields[0].New != `"build-unit"` ||
		change.Fields[1].Old != `"Service A"` || change.Fields[1].New != `"Service A2"` {
		t.Fatalf("scalar field rendering = %#v", change.Fields[:2])
	}

	// Relationships: b->db transitioned; writes stayed add+remove (body
	// changed); d->a added; duplicate writes removed; a->b changed.
	if len(report.Relationships.StateTransitions) != 1 {
		t.Fatalf("transitions = %#v", report.Relationships.StateTransitions)
	}
	transition := report.Relationships.StateTransitions[0]
	if transition.From != "superec:service:b" || transition.To != "superec:database:db" ||
		transition.Type != "reads" || transition.OldState != "observed" || transition.NewState != "resolved" {
		t.Fatalf("transition = %#v", transition)
	}
	if len(report.Relationships.Added) != 2 || len(report.Relationships.Removed) != 3 {
		t.Fatalf("added/removed = %#v / %#v", report.Relationships.Added, report.Relationships.Removed)
	}
	if len(report.Relationships.Changed) != 2 {
		t.Fatalf("changed = %#v", report.Relationships.Changed)
	}
	if report.Relationships.Changed[0].Type != "deploys" || report.Relationships.Changed[1].Type != "depends-on" {
		t.Fatalf("changed edges not identity-sorted: %#v", report.Relationships.Changed)
	}
	if len(report.Relationships.Changed[1].Fields) != 1 ||
		report.Relationships.Changed[1].Fields[0].Field != "attributes" {
		t.Fatalf("changed = %#v", report.Relationships.Changed[1])
	}
	if report.Relationships.Changed[1].Fields[0].Old != `{"constraint":"1.x"}` ||
		report.Relationships.Changed[1].Fields[0].New != `{"constraint":"2.x"}` {
		t.Fatalf("attribute values = %#v", report.Relationships.Changed[1].Fields[0])
	}

	// Findings: f3 added; f2 removed; f1 changed on every field.
	if len(report.Findings.Added) != 1 || report.Findings.Added[0].ID != "finding:f3" ||
		report.Findings.Added[0].Severity != "info" || report.Findings.Added[0].Status != "open" ||
		report.Findings.Added[0].UntrustedTitle != "Cycle" {
		t.Fatalf("added = %#v", report.Findings.Added)
	}
	if len(report.Findings.Removed) != 1 || report.Findings.Removed[0].ID != "finding:f2" {
		t.Fatalf("removed = %#v", report.Findings.Removed)
	}
	if len(report.Findings.Changed) != 1 {
		t.Fatalf("changed = %#v", report.Findings.Changed)
	}
	wantFindingFields := []string{
		"category", "severity", "status", "confidence", "title", "description",
		"subjects", "evidence", "attributes", "remediation", "extensions",
	}
	findingChange := report.Findings.Changed[0]
	if len(findingChange.Fields) != len(wantFindingFields) {
		t.Fatalf("finding fields = %#v", findingChange.Fields)
	}
	for index, field := range wantFindingFields {
		if findingChange.Fields[index].Field != field {
			t.Fatalf("finding field %d = %#v, want %s", index, findingChange.Fields, field)
		}
	}
	statusChange := findingChange.Fields[2]
	if statusChange.Field != "status" || statusChange.Old != `"open"` || statusChange.New != `"resolved"` {
		t.Fatalf("status change = %#v", statusChange)
	}

	// Events mirror every section entry with stable tokens.
	if len(report.Events) != report.Summary.TotalChanges {
		t.Fatalf("events = %#v, summary = %#v", report.Events, report.Summary)
	}
	eventTokens := map[string]int{}
	for _, event := range report.Events {
		eventTokens[event.Event]++
		if event.Subject == "" {
			t.Fatalf("event without subject: %#v", event)
		}
	}
	if eventTokens[DiffEventResourceAdded] != 1 || eventTokens[DiffEventResourceRemoved] != 1 ||
		eventTokens[DiffEventResourceChanged] != 1 || eventTokens[DiffEventRelationshipAdded] != 2 ||
		eventTokens[DiffEventRelationshipRemoved] != 3 || eventTokens[DiffEventRelationshipChanged] != 2 ||
		eventTokens[DiffEventRelationshipStateTransition] != 1 || eventTokens[DiffEventFindingAdded] != 1 ||
		eventTokens[DiffEventFindingRemoved] != 1 || eventTokens[DiffEventFindingChanged] != 1 {
		t.Fatalf("event tokens = %#v", eventTokens)
	}
	var transitionEvent *DiffEvent
	for index := range report.Events {
		if report.Events[index].Event == DiffEventRelationshipStateTransition {
			transitionEvent = &report.Events[index]
		}
	}
	if transitionEvent == nil || transitionEvent.OldState != "observed" || transitionEvent.NewState != "resolved" {
		t.Fatalf("transition event missing: %#v", report.Events)
	}
	summary := report.Summary
	if summary.ResourcesAdded != 1 || summary.ResourcesRemoved != 1 || summary.ResourcesChanged != 1 ||
		summary.RelationshipsAdded != 2 || summary.RelationshipsRemoved != 3 ||
		summary.RelationshipsChanged != 2 || summary.RelationshipStateTransitions != 1 ||
		summary.FindingsAdded != 1 || summary.FindingsRemoved != 1 || summary.FindingsChanged != 1 ||
		summary.TotalChanges != 14 {
		t.Fatalf("summary = %#v", summary)
	}
}

func TestDiffIdenticalAndSectionFilter(t *testing.T) {
	document := contextTestDocument(t, diffBaseGraph())
	report, err := Diff(document, document, DiffOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if !report.IdenticalDigests || report.Summary.TotalChanges != 0 || len(report.Events) != 0 {
		t.Fatalf("self diff = %#v", report)
	}
	filtered, err := Diff(document, contextTestDocument(t, diffChangedGraph()), DiffOptions{
		Sections: []DiffSection{DiffSectionFindings, DiffSectionFindings},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(filtered.Sections) != 1 || filtered.Sections[0] != DiffSectionFindings {
		t.Fatalf("sections = %#v", filtered.Sections)
	}
	if filtered.Summary.ResourcesAdded != 0 || filtered.Summary.RelationshipStateTransitions != 0 ||
		filtered.Summary.FindingsAdded != 1 || filtered.Summary.TotalChanges != 3 {
		t.Fatalf("filtered summary = %#v", filtered.Summary)
	}
	none, err := Diff(document, contextTestDocument(t, diffChangedGraph()), DiffOptions{Sections: []DiffSection{}})
	if err != nil {
		t.Fatal(err)
	}
	if none.Summary.TotalChanges != 0 || len(none.Sections) != 0 {
		t.Fatalf("empty-section diff = %#v", none)
	}
}

func TestDiffErrors(t *testing.T) {
	document := contextTestDocument(t, diffBaseGraph())
	if _, err := Diff(nil, document, DiffOptions{}); err == nil {
		t.Fatal("nil old document accepted")
	}
	if _, err := Diff(document, nil, DiffOptions{}); err == nil {
		t.Fatal("nil new document accepted")
	}
	if _, err := Diff(document, document, DiffOptions{Sections: []DiffSection{"workspace"}}); err == nil {
		t.Fatal("unknown section accepted")
	} else {
		var validation *ValidationError
		if !errors.As(err, &validation) || validation.Code != CodeEnvelope {
			t.Fatalf("error = %v", err)
		}
	}
}

func TestDiffDuplicateEdgePairing(t *testing.T) {
	oldGraph := Graph{
		Resources: []Resource{{ID: "superec:service:a", Kind: "service", Name: "A"}, {ID: "superec:service:b", Kind: "service", Name: "B"}},
		Relationships: []Relationship{
			{From: "superec:service:a", To: "superec:service:b", Type: "reads",
				Evidence: []Evidence{{Source: "a.log", Confidence: "high", Kind: "build-log"}}},
			{From: "superec:service:a", To: "superec:service:b", Type: "reads",
				Evidence: []Evidence{{Source: "b.log", Confidence: "high", Kind: "build-log"}}},
		},
	}
	newGraph := Graph{
		Resources: oldGraph.Resources,
		Relationships: []Relationship{
			{From: "superec:service:a", To: "superec:service:b", Type: "reads",
				Evidence: []Evidence{{Source: "a.log", Confidence: "high", Kind: "build-log"}}},
		},
	}
	report, err := Diff(contextTestDocument(t, oldGraph), contextTestDocument(t, newGraph), DiffOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Relationships.Removed) != 1 || len(report.Relationships.Changed) != 0 ||
		len(report.Relationships.Added) != 0 {
		t.Fatalf("duplicate pairing = %#v", report.Relationships)
	}
}

func TestDiffStateTransitionSortAndMismatch(t *testing.T) {
	resources := []Resource{
		{ID: "superec:service:a", Kind: "service", Name: "A"},
		{ID: "superec:service:b", Kind: "service", Name: "B"},
		{ID: "superec:service:c", Kind: "service", Name: "C"},
	}
	oldGraph := Graph{Resources: resources, Relationships: []Relationship{
		{From: "superec:service:b", To: "superec:service:c", Type: "reads", State: "declared"},
		{From: "superec:service:a", To: "superec:service:c", Type: "reads", State: "declared"},
		{From: "superec:service:a", To: "superec:service:b", Type: "reads", State: "declared"},
		{From: "superec:service:a", To: "superec:service:b", Type: "calls", State: "declared"},
		{From: "superec:service:a", To: "superec:service:b", Type: "calls", State: "desired", Scope: "runtime"},
		{From: "superec:service:a", To: "superec:service:b", Type: "calls", State: "desired", Scope: "runtime"},
		{From: "superec:service:a", To: "superec:service:b", Type: "calls", State: "observed", Scope: "runtime"},
		{From: "superec:service:a", To: "superec:service:b", Type: "writes", State: "declared", Attributes: map[string]string{"x": "1"}},
		{From: "superec:service:b", To: "superec:service:c", Type: "pings", State: "up", Attributes: map[string]string{"k": "1"}},
		{From: "superec:service:a", To: "superec:service:c", Type: "pings", State: "up", Attributes: map[string]string{"k": "1"}},
		{From: "superec:service:a", To: "superec:service:b", Type: "zips", State: "up", Attributes: map[string]string{"k": "1"}},
		{From: "superec:service:a", To: "superec:service:b", Type: "yanks", State: "up", Attributes: map[string]string{"k": "1"}},
		{From: "superec:service:a", To: "superec:service:b", Type: "yanks", State: "down", Attributes: map[string]string{"k": "1"}},
		{From: "superec:service:a", To: "superec:service:b", Type: "yanks", State: "even", Scope: "s", Attributes: map[string]string{"k": "1"}},
	}}
	newGraph := Graph{Resources: resources, Relationships: []Relationship{
		{From: "superec:service:b", To: "superec:service:c", Type: "reads", State: "resolved"},
		{From: "superec:service:a", To: "superec:service:c", Type: "reads", State: "resolved"},
		{From: "superec:service:a", To: "superec:service:b", Type: "reads", State: "resolved"},
		{From: "superec:service:a", To: "superec:service:b", Type: "calls", State: "resolved"},
		{From: "superec:service:a", To: "superec:service:b", Type: "calls", State: "inferred", Scope: "runtime"},
		{From: "superec:service:a", To: "superec:service:b", Type: "calls", State: "resolved", Scope: "runtime"},
		{From: "superec:service:a", To: "superec:service:b", Type: "calls", State: "superseded", Scope: "runtime"},
		{From: "superec:service:a", To: "superec:service:b", Type: "writes", State: "resolved", Attributes: map[string]string{"x": "2"}},
		{From: "superec:service:b", To: "superec:service:c", Type: "pings", State: "up", Attributes: map[string]string{"k": "2"}},
		{From: "superec:service:a", To: "superec:service:c", Type: "pings", State: "up", Attributes: map[string]string{"k": "2"}},
		{From: "superec:service:a", To: "superec:service:b", Type: "zips", State: "up", Attributes: map[string]string{"k": "2"}},
		{From: "superec:service:a", To: "superec:service:b", Type: "yanks", State: "up", Attributes: map[string]string{"k": "2"}},
		{From: "superec:service:a", To: "superec:service:b", Type: "yanks", State: "down", Attributes: map[string]string{"k": "2"}},
		{From: "superec:service:a", To: "superec:service:b", Type: "yanks", State: "even", Scope: "s", Attributes: map[string]string{"k": "2"}},
	}}
	report, err := Diff(contextTestDocument(t, oldGraph), contextTestDocument(t, newGraph), DiffOptions{})
	if err != nil {
		t.Fatal(err)
	}
	transitions := report.Relationships.StateTransitions
	if len(transitions) != 7 {
		t.Fatalf("transitions = %#v", transitions)
	}
	for index := 1; index < len(transitions); index++ {
		left, right := transitions[index-1], transitions[index]
		if left.From > right.From || (left.From == right.From && left.To > right.To) ||
			(left.From == right.From && left.To == right.To && left.Type > right.Type) {
			t.Fatalf("transitions not sorted: %#v", transitions)
		}
	}
	oldStates := map[string]int{}
	for _, transition := range transitions {
		oldStates[transition.OldState]++
	}
	if oldStates["desired"] != 2 {
		t.Fatalf("same-old-state tie pair missing: %#v", transitions)
	}
	changed := report.Relationships.Changed
	if len(changed) != 6 {
		t.Fatalf("changed = %#v", changed)
	}
	wantOrder := []string{"yanks:down:", "yanks:up:", "yanks:even:s", "zips:up:", "pings:up:", "pings:up:"}
	for index, want := range wantOrder {
		if changed[index].Type+":"+changed[index].State+":"+changed[index].Scope != want {
			t.Fatalf("changed order = %#v", changed)
		}
	}
	// The writes edge changed state and attributes: never a transition.
	if len(report.Relationships.Added) != 1 || report.Relationships.Added[0].Type != "writes" ||
		len(report.Relationships.Removed) != 1 || report.Relationships.Removed[0].Type != "writes" {
		t.Fatalf("body-mismatched state move must stay add+remove: %#v", report.Relationships)
	}
}

func TestDiffFastEqualHelpers(t *testing.T) {
	if !stringSlicesEqual([]string{"a"}, []string{"a"}) ||
		stringSlicesEqual([]string{"a"}, []string{"a", "b"}) ||
		stringSlicesEqual([]string{"a"}, []string{"b"}) {
		t.Fatal("stringSlicesEqual changed")
	}
	if !stringMapsEqual(map[string]string{"a": "1"}, map[string]string{"a": "1"}) ||
		stringMapsEqual(map[string]string{"a": "1"}, map[string]string{"a": "1", "b": "2"}) ||
		stringMapsEqual(map[string]string{"a": "1"}, map[string]string{"a": "2"}) ||
		stringMapsEqual(map[string]string{"a": "1"}, map[string]string{"b": "1"}) {
		t.Fatal("stringMapsEqual changed")
	}
	extension := Extensions{"com.example.meta/rank": json.RawMessage(`{"rank":1}`)}
	if !extensionsFastEqual(extension, extension) ||
		!extensionsFastEqual(nil, Extensions{}) ||
		extensionsFastEqual(extension, Extensions{}) ||
		extensionsFastEqual(extension, Extensions{"com.example.meta/other": json.RawMessage(`{"rank":1}`)}) ||
		extensionsFastEqual(extension, Extensions{"com.example.meta/rank": json.RawMessage(`{"rank":2}`)}) {
		t.Fatal("extensionsFastEqual changed")
	}
	identifier := []Identifier{{Type: "purl", Value: "pkg:test/a@1.0.0", Extensions: extension}}
	if !identifiersFastEqual(identifier, identifier) ||
		identifiersFastEqual(identifier, []Identifier{}) ||
		identifiersFastEqual(identifier, []Identifier{{Type: "oci", Value: "pkg:test/a@1.0.0", Extensions: extension}}) ||
		identifiersFastEqual(identifier, []Identifier{{Type: "purl", Value: "pkg:test/a@2.0.0", Extensions: extension}}) ||
		identifiersFastEqual(identifier, []Identifier{{Type: "purl", Value: "pkg:test/a@1.0.0"}}) {
		t.Fatal("identifiersFastEqual changed")
	}
	evidence := []Evidence{{Source: "go.mod", Confidence: "high", Kind: "source-manifest", Extensions: extension}}
	if !evidenceFastEqual(evidence, evidence) ||
		evidenceFastEqual(evidence, []Evidence{}) ||
		evidenceFastEqual(evidence, []Evidence{{Source: "go.sum", Confidence: "high", Kind: "source-manifest", Extensions: extension}}) ||
		evidenceFastEqual(evidence, []Evidence{{Source: "go.mod", Confidence: "low", Kind: "source-manifest", Extensions: extension}}) ||
		evidenceFastEqual(evidence, []Evidence{{Source: "go.mod", Confidence: "high", Kind: "lockfile", Extensions: extension}}) ||
		evidenceFastEqual(evidence, []Evidence{{Source: "go.mod", Confidence: "high", Kind: "source-manifest"}}) {
		t.Fatal("evidenceFastEqual changed")
	}
	// Byte-different but canonically equal values produce no field change:
	// canonical comparison, not raw bytes, decides equality.
	changes := diffFieldChanges([]DiffFieldChange{}, "extensions",
		Extensions{"com.example.meta/rank": json.RawMessage(`{"rank":1}`)},
		Extensions{"com.example.meta/rank": json.RawMessage(`{ "rank": 1 }`)},
		func() bool { return false })
	if len(changes) != 0 {
		t.Fatalf("canonically equal values reported as changed: %#v", changes)
	}
}

func TestDiffSortHelpers(t *testing.T) {
	edges := []DiffEdge{
		{From: "b", To: "a", Type: "reads", State: "observed"},
		{From: "a", To: "b", Type: "reads", Scope: "s2", State: "observed"},
		{From: "a", To: "a", Type: "writes", State: "observed"},
		{From: "a", To: "a", Type: "reads", State: "declared"},
		{From: "a", To: "a", Type: "reads", State: "observed", Scope: "s1"},
		{From: "a", To: "a", Type: "reads", State: "observed"},
	}
	sortDiffEdges(edges)
	want := []DiffEdge{
		{From: "a", To: "a", Type: "reads", State: "declared"},
		{From: "a", To: "a", Type: "reads", State: "observed"},
		{From: "a", To: "a", Type: "reads", State: "observed", Scope: "s1"},
		{From: "a", To: "a", Type: "writes", State: "observed"},
		{From: "a", To: "b", Type: "reads", Scope: "s2", State: "observed"},
		{From: "b", To: "a", Type: "reads", State: "observed"},
	}
	for index := range want {
		if edges[index] != want[index] {
			t.Fatalf("sorted = %#v, want %#v", edges, want)
		}
	}
	if edgeSubject(DiffEdge{From: "a", To: "b", Type: "reads", State: "observed"}) !=
		`a -[reads]-> b (scope "", state "observed")` {
		t.Fatal("edge subject changed")
	}
	if newDiffEdge(Relationship{From: "a", To: "b", Type: "reads"}).State != "unspecified" {
		t.Fatal("edge state default changed")
	}
	if newDiffEdge(Relationship{From: "a", To: "b", Type: "reads", Scope: "runtime"}).Scope != "runtime" {
		t.Fatal("edge scope changed")
	}
}
