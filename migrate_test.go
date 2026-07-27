package superec

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

func TestMigrationRegistryPlansNoOpAndExplicitChains(t *testing.T) {
	current, err := Marshal(testDocument(t))
	if err != nil {
		t.Fatal(err)
	}
	registry := DefaultMigrationRegistry()
	output, report, err := registry.Migrate(current, SpecVersion)
	if err != nil {
		t.Fatal(err)
	}
	if report.Changed || report.TargetDigest == "" || !bytes.Equal(output, current) {
		t.Fatalf("no-op report=%#v", report)
	}

	stepCalls := 0
	chained, err := NewMigrationRegistry(
		MigrationStep{From: "0.0.1", To: "0.0.2", Apply: func(data []byte) ([]byte, error) {
			stepCalls++
			return data, nil
		}},
		MigrationStep{From: "0.0.2", To: SpecVersion, Apply: func([]byte) ([]byte, error) {
			stepCalls++
			return current, nil
		}},
	)
	if err != nil {
		t.Fatal(err)
	}
	old := bytes.Replace(current, []byte(`"specVersion": "0.1.0"`), []byte(`"specVersion": "0.0.1"`), 1)
	output, report, err = chained.Migrate(old, SpecVersion)
	if err != nil {
		t.Fatal(err)
	}
	if !report.Changed || len(report.Plan.Steps) != 2 || stepCalls != 2 || !bytes.Equal(output, current) {
		t.Fatalf("chain output/report = %s %#v calls=%d", output, report, stepCalls)
	}
}

func TestMigrationRegistryRejectsInvalidAmbiguousMissingAndUnsafePaths(t *testing.T) {
	identity := func(data []byte) ([]byte, error) { return data, nil }
	for name, steps := range map[string][]MigrationStep{
		"same":    {{From: "0.1.0", To: "0.1.0", Apply: identity}},
		"invalid": {{From: "one", To: "0.1.0", Apply: identity}},
		"nil":     {{From: "0.0.1", To: "0.1.0"}},
		"ambiguous": {
			{From: "0.0.1", To: "0.0.2", Apply: identity},
			{From: "0.0.1", To: "0.1.0", Apply: identity},
		},
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := NewMigrationRegistry(steps...); err == nil {
				t.Fatal("invalid registry accepted")
			}
		})
	}
	registry := DefaultMigrationRegistry()
	if _, err := registry.Plan("invalid", SpecVersion); err == nil {
		t.Fatal("invalid endpoint accepted")
	}
	if _, err := registry.Plan("0.0.1", SpecVersion); err == nil {
		t.Fatal("missing path accepted")
	}
	if _, err := (*MigrationRegistry)(nil).Plan("0.0.1", SpecVersion); err == nil {
		t.Fatal("nil registry accepted")
	}
	cycle, err := NewMigrationRegistry(
		MigrationStep{From: "0.0.1", To: "0.0.2", Apply: identity},
		MigrationStep{From: "0.0.2", To: "0.0.1", Apply: identity},
	)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := cycle.Plan("0.0.1", SpecVersion); err == nil || !strings.Contains(err.Error(), "cycle") {
		t.Fatalf("cycle error = %v", err)
	}
	failing, err := NewMigrationRegistry(MigrationStep{
		From: "0.0.1", To: SpecVersion, Apply: func([]byte) ([]byte, error) { return nil, errors.New("failed") },
	})
	if err != nil {
		t.Fatal(err)
	}
	old := []byte(`{"format":"SUPEREC","specVersion":"0.0.1"}`)
	if _, _, err := failing.Migrate(old, SpecVersion); err == nil || !strings.Contains(err.Error(), "failed") {
		t.Fatalf("apply error = %v", err)
	}
	for _, data := range [][]byte{nil, []byte(`{"format":"OTHER","specVersion":"0.1.0"}`), []byte(`{"format":"SUPEREC","specVersion":"bad"}`)} {
		if _, err := ReadSpecVersion(data); err == nil {
			t.Fatalf("invalid envelope accepted: %s", data)
		}
	}
}
