package superec

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
)

var semanticVersionPattern = regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+(?:-[0-9A-Za-z.-]+)?$`)

// MigrationStep is one explicit, testable specification transformation.
// Apply must validate the source-version document according to that version's
// rules and return a newly integrity-sealed target-version document.
type MigrationStep struct {
	From  string
	To    string
	Apply func([]byte) ([]byte, error)
}

type MigrationPlan struct {
	From  string   `json:"from"`
	To    string   `json:"to"`
	Steps []string `json:"steps"`
}

type MigrationReport struct {
	Plan         MigrationPlan `json:"plan"`
	Changed      bool          `json:"changed"`
	SourceDigest string        `json:"sourceDigest,omitempty"`
	TargetDigest string        `json:"targetDigest"`
}

type MigrationRegistry struct {
	steps map[string]MigrationStep
}

func NewMigrationRegistry(steps ...MigrationStep) (*MigrationRegistry, error) {
	registry := &MigrationRegistry{steps: map[string]MigrationStep{}}
	for _, step := range steps {
		if !semanticVersionPattern.MatchString(step.From) || !semanticVersionPattern.MatchString(step.To) ||
			step.From == step.To || step.Apply == nil {
			return nil, errors.New("migration steps require distinct semantic versions and an Apply function")
		}
		if _, exists := registry.steps[step.From]; exists {
			return nil, fmt.Errorf("multiple migrations begin at %s", step.From)
		}
		registry.steps[step.From] = step
	}
	return registry, nil
}

func (registry *MigrationRegistry) Plan(from, to string) (MigrationPlan, error) {
	plan := MigrationPlan{From: from, To: to, Steps: []string{}}
	if !semanticVersionPattern.MatchString(from) || !semanticVersionPattern.MatchString(to) {
		return plan, errors.New("migration endpoints must be semantic versions")
	}
	if from == to {
		return plan, nil
	}
	if registry == nil {
		return plan, errors.New("migration registry is unavailable")
	}
	current := from
	visited := map[string]bool{}
	for current != to {
		if visited[current] {
			return plan, fmt.Errorf("migration cycle detected at %s", current)
		}
		visited[current] = true
		step, exists := registry.steps[current]
		if !exists {
			return plan, fmt.Errorf("no migration path from %s to %s", from, to)
		}
		plan.Steps = append(plan.Steps, step.From+" -> "+step.To)
		current = step.To
		if len(plan.Steps) > 100 {
			return plan, errors.New("migration path exceeds 100 steps")
		}
	}
	return plan, nil
}

func (registry *MigrationRegistry) Migrate(data []byte, target string) ([]byte, MigrationReport, error) {
	source, err := ReadSpecVersion(data)
	if err != nil {
		return nil, MigrationReport{}, err
	}
	plan, err := registry.Plan(source, target)
	if err != nil {
		return nil, MigrationReport{Plan: plan}, err
	}
	report := MigrationReport{Plan: plan}
	currentData := append([]byte(nil), data...)
	if source == SpecVersion {
		sourceDocument, parseError := Parse(currentData)
		if parseError != nil {
			return nil, report, parseError
		}
		report.SourceDigest = sourceDocument.Integrity.Digest
	}
	current := source
	for _, ignored := range plan.Steps {
		_ = ignored
		step := registry.steps[current]
		currentData, err = step.Apply(currentData)
		if err != nil {
			return nil, report, fmt.Errorf("migrate %s to %s: %w", step.From, step.To, err)
		}
		current = step.To
		report.Changed = true
	}
	if target != SpecVersion {
		return nil, report, fmt.Errorf("this SDK can only validate migration target %s", SpecVersion)
	}
	document, err := Parse(currentData)
	if err != nil {
		return nil, report, fmt.Errorf("validate migrated %s document: %w", target, err)
	}
	report.TargetDigest = document.Integrity.Digest
	return currentData, report, nil
}

func ReadSpecVersion(data []byte) (string, error) {
	if len(data) == 0 || len(data) > MaxDocumentBytes {
		return "", validationError(CodeSize, "", "document is empty or exceeds the safe size limit", nil)
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	var envelope struct {
		Format      string `json:"format"`
		SpecVersion string `json:"specVersion"`
	}
	if err := decoder.Decode(&envelope); err != nil {
		return "", validationError(CodeJSON, "", "read migration envelope", err)
	}
	if err := rejectDuplicateMembers(data); err != nil {
		return "", err
	}
	if envelope.Format != Format {
		return "", validationError(CodeEnvelope, "format", fmt.Sprintf("must be %q", Format), nil)
	}
	if !semanticVersionPattern.MatchString(envelope.SpecVersion) {
		return "", validationError(CodeVersion, "specVersion", "must be semantic versioning", nil)
	}
	return envelope.SpecVersion, nil
}

func DefaultMigrationRegistry() *MigrationRegistry {
	registry, _ := NewMigrationRegistry()
	return registry
}
