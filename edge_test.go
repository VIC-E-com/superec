package superec

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"testing"
)

func TestEdgeIDContract(t *testing.T) {
	relationship := Relationship{
		From: "superec:repository:fixture", To: "superec:package:fixture",
		Type: "depends-on", Scope: "runtime", State: "declared",
	}
	sum := sha256.Sum256([]byte("superec:repository:fixture\x00superec:package:fixture\x00depends-on\x00runtime"))
	want := "superec:edge:" + hex.EncodeToString(sum[:])
	if got := EdgeID(relationship); got != want {
		t.Fatalf("EdgeID = %q, want %q", got, want)
	}
	// State never changes identity; every other identity field does.
	stateMoved := relationship
	stateMoved.State = "resolved"
	if EdgeID(stateMoved) != want {
		t.Fatal("edge ID changed across a state transition")
	}
	for name, mutate := range map[string]func(*Relationship){
		"from":  func(r *Relationship) { r.From = "other" },
		"to":    func(r *Relationship) { r.To = "other" },
		"type":  func(r *Relationship) { r.Type = "reads" },
		"scope": func(r *Relationship) { r.Scope = "test" },
	} {
		t.Run(name, func(t *testing.T) {
			moved := relationship
			mutate(&moved)
			if EdgeID(moved) == want {
				t.Fatal("edge ID ignored an identity field")
			}
		})
	}
	// Attributes and evidence never affect identity.
	rich := relationship
	rich.Attributes = map[string]string{"constraint": "1.x"}
	rich.Evidence = []Evidence{{Source: "go.mod", Confidence: "high", Kind: "source-manifest"}}
	if EdgeID(rich) != want {
		t.Fatal("edge ID depends on attributes or evidence")
	}
	if !strings.HasPrefix(want, "superec:edge:") || len(want) != len("superec:edge:")+64 {
		t.Fatalf("edge ID shape = %q", want)
	}
}

// The shipped edge-identity fixture must stay self-consistent: the edge ID
// embedded in the finding's attributes recomputes from the cited edge.
func TestEdgeIdentityFixtureIsSelfConsistent(t *testing.T) {
	document, err := ReadFile("conformance/valid/edge-identity.superec")
	if err != nil {
		t.Fatal(err)
	}
	if len(document.Findings) != 1 || len(document.Relationships) != 1 {
		t.Fatalf("fixture shape changed: %d findings, %d relationships", len(document.Findings), len(document.Relationships))
	}
	finding := document.Findings[0]
	edge := document.Relationships[0]
	if finding.Attributes["edge"] != EdgeID(edge) {
		t.Fatalf("fixture edge ID %q does not recompute to %q", finding.Attributes["edge"], EdgeID(edge))
	}
	// The builder sorts subjects; the interim citation requires both
	// endpoints present regardless of order.
	subjects := map[string]bool{}
	for _, subject := range finding.Subjects {
		subjects[subject] = true
	}
	if len(subjects) != 2 || !subjects[edge.From] || !subjects[edge.To] {
		t.Fatalf("interim citation must list both endpoints: %#v", finding.Subjects)
	}
}
