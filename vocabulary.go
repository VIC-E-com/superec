package superec

import (
	"fmt"
	"sort"
)

// VocabularyName identifies a published core token vocabulary. The published
// machine-readable lists live in schemas/<version>/vocabulary/ and are kept
// identical to this registry by test.
type VocabularyName string

const (
	VocabularyResourceKinds          VocabularyName = "resource-kinds"
	VocabularyRelationshipPredicates VocabularyName = "relationship-predicates"
	VocabularyRelationshipStates     VocabularyName = "relationship-states"
	VocabularyConfidenceLevels       VocabularyName = "confidence-levels"
	VocabularyEvidenceKinds          VocabularyName = "evidence-kinds"
	VocabularyIdentifierTypes        VocabularyName = "identifier-types"
	VocabularyFindingCategories      VocabularyName = "finding-categories"
	VocabularyFindingSeverities      VocabularyName = "finding-severities"
	VocabularyFindingStatuses        VocabularyName = "finding-statuses"
)

// coreVocabularies holds the sorted core tokens for every open vocabulary.
// Vocabularies are open: documents using other well-formed tokens remain
// valid, and membership never changes validation outcomes.
var coreVocabularies = map[VocabularyName][]string{
	VocabularyResourceKinds: {
		"actor", "api", "artifact", "build-unit", "container-image", "database",
		"decision", "deployment", "environment", "evidence-file", "finding",
		"package", "policy", "portfolio", "queue", "repository", "service",
		"system", "toolchain",
	},
	VocabularyRelationshipPredicates: {
		"affects", "builds", "calls", "constrains", "contains", "declares",
		"depends-on", "deploys", "governed-by", "implements", "imports",
		"mitigates", "owns", "produces", "publishes", "reads", "resolves-to",
		"runs-on", "supersedes", "tests", "writes",
	},
	VocabularyRelationshipStates: {
		"declared", "desired", "inferred", "inherited", "observed", "overridden",
		"resolved",
	},
	VocabularyConfidenceLevels: {"high", "low", "medium"},
	VocabularyEvidenceKinds: {
		"build-log", "central-version", "deployment", "lockfile",
		"runtime-observation", "source-manifest", "static-inference",
	},
	VocabularyIdentifierTypes: {"git", "homepage", "oci", "purl", "sha256"},
	VocabularyFindingCategories: {
		"boundary-violation", "dependency-conflict", "desired-observed-drift",
		"duplicate-ownership", "graph-cycle", "missing-lock-coverage",
		"reproducibility", "stale-build", "unresolved-version",
		"unsupported-format", "vulnerable-component",
	},
	VocabularyFindingSeverities: {"critical", "high", "info", "low", "medium"},
	VocabularyFindingStatuses:   {"open", "resolved", "superseded"},
}

// CoreVocabularyTokens returns a sorted copy of the core tokens for name, or
// nil when name is not a known vocabulary.
func CoreVocabularyTokens(name VocabularyName) []string {
	tokens, ok := coreVocabularies[name]
	if !ok {
		return nil
	}
	return append([]string(nil), tokens...)
}

// IsCoreVocabularyToken reports whether token belongs to the named core
// vocabulary. Unknown vocabularies contain no tokens.
func IsCoreVocabularyToken(name VocabularyName, token string) bool {
	tokens, ok := coreVocabularies[name]
	if !ok {
		return false
	}
	index := sort.SearchStrings(tokens, token)
	return index < len(tokens) && tokens[index] == token
}

// VocabularyAdvisory reports one well-formed token outside the corresponding
// core vocabulary. Advisories are informational: they never change validation
// outcomes, and readers must treat unknown tokens as inert data.
type VocabularyAdvisory struct {
	Path       string `json:"path"`
	Vocabulary string `json:"vocabulary"`
	Token      string `json:"token"`
	Message    string `json:"message"`
}

// VocabularyAdvisories validates document and lists every token outside the
// core vocabularies in deterministic document order: resources, then
// relationships, then findings.
func VocabularyAdvisories(document *Document) ([]VocabularyAdvisory, error) {
	if err := Validate(document); err != nil {
		return nil, err
	}
	advisories := []VocabularyAdvisory{}
	for index, resource := range document.Resources {
		prefix := fmt.Sprintf("resources[%d]", index)
		advisories = adviseToken(advisories, prefix+".kind", VocabularyResourceKinds, resource.Kind)
		for identifierIndex, identifier := range resource.Identifiers {
			advisories = adviseToken(
				advisories,
				fmt.Sprintf("%s.identifiers[%d].type", prefix, identifierIndex),
				VocabularyIdentifierTypes,
				identifier.Type,
			)
		}
	}
	for index, relationship := range document.Relationships {
		prefix := fmt.Sprintf("relationships[%d]", index)
		advisories = adviseToken(advisories, prefix+".type", VocabularyRelationshipPredicates, relationship.Type)
		if relationship.State != "" {
			advisories = adviseToken(advisories, prefix+".state", VocabularyRelationshipStates, relationship.State)
		}
		advisories = adviseEvidence(advisories, prefix+".evidence", relationship.Evidence)
	}
	for index, finding := range document.Findings {
		prefix := fmt.Sprintf("findings[%d]", index)
		advisories = adviseToken(advisories, prefix+".category", VocabularyFindingCategories, finding.Category)
		advisories = adviseToken(advisories, prefix+".severity", VocabularyFindingSeverities, finding.Severity)
		advisories = adviseToken(advisories, prefix+".status", VocabularyFindingStatuses, finding.Status)
		advisories = adviseToken(advisories, prefix+".confidence", VocabularyConfidenceLevels, finding.Confidence)
		advisories = adviseEvidence(advisories, prefix+".evidence", finding.Evidence)
	}
	return advisories, nil
}

func adviseEvidence(advisories []VocabularyAdvisory, prefix string, evidence []Evidence) []VocabularyAdvisory {
	for index, item := range evidence {
		field := fmt.Sprintf("%s[%d]", prefix, index)
		advisories = adviseToken(advisories, field+".confidence", VocabularyConfidenceLevels, item.Confidence)
		if item.Kind != "" {
			advisories = adviseToken(advisories, field+".kind", VocabularyEvidenceKinds, item.Kind)
		}
	}
	return advisories
}

func adviseToken(advisories []VocabularyAdvisory, path string, name VocabularyName, token string) []VocabularyAdvisory {
	if IsCoreVocabularyToken(name, token) {
		return advisories
	}
	return append(advisories, VocabularyAdvisory{
		Path:       path,
		Vocabulary: string(name),
		Token:      token,
		Message: fmt.Sprintf(
			"%q is outside the core %s vocabulary; readers treat unknown tokens as inert data",
			token, name,
		),
	})
}
