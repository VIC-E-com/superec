package superec

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
)

// Derived index sidecar contract: embedding or search indexes over a SUPEREC
// document live outside the document (model-dependent vectors would poison
// canonicalization stability), pinned to it by digests. SUPEREC defines only
// the plan, manifest shape, and hashing; embedding models are out of scope.
const (
	// IndexManifestFormat is the stable manifest token external index
	// builders declare in a sidecar manifest.json.
	IndexManifestFormat = "superec-index/0"
	// IndexPlanFormat is the stable machine token for a rendered plan.
	IndexPlanFormat = "superec-index-plan/0"
	// IndexVerifyReportFormat is the stable machine token for verification.
	IndexVerifyReportFormat = "superec-index-verify-report/0"

	// MaxIndexManifestBytes bounds a sidecar manifest like documents are
	// bounded, so verification never allocates from unbounded input.
	MaxIndexManifestBytes = MaxDocumentBytes
	// MaxIndexFiles bounds the manifest's sidecar file list.
	MaxIndexFiles = 4096
)

// IndexPlanEntry keys one resource to the hash an index entry must cite.
type IndexPlanEntry struct {
	ResourceID  string `json:"resourceId"`
	ContentHash string `json:"contentHash"`
}

// IndexPlan is the deterministic substrate an external index builder needs:
// every resource ID with its content hash, pinned to the source digest.
type IndexPlan struct {
	PlanFormat   string           `json:"planFormat"`
	SourceDigest string           `json:"sourceDigest"`
	Entries      []IndexPlanEntry `json:"entries"`
}

// IndexEmbedder identifies the external tool that produced index payloads.
type IndexEmbedder struct {
	Name       string `json:"name"`
	Version    string `json:"version,omitempty"`
	Dimensions int    `json:"dimensions,omitempty"`
}

// IndexManifestEntry cites one resource and where its payload lives.
type IndexManifestEntry struct {
	ResourceID  string `json:"resourceId"`
	ContentHash string `json:"contentHash"`
	File        string `json:"file,omitempty"`
	Offset      int64  `json:"offset,omitempty"`
}

// IndexFileDigest pins one sidecar payload file by content digest.
type IndexFileDigest struct {
	Name   string `json:"name"`
	Digest string `json:"digest"`
}

// IndexManifest is the sidecar manifest.json shape. Unknown extra members
// are tolerated for forward compatibility; verification checks only the
// contract fields.
type IndexManifest struct {
	Index        string               `json:"index"`
	SourceDigest string               `json:"sourceDigest"`
	Embedder     IndexEmbedder        `json:"embedder"`
	Entries      []IndexManifestEntry `json:"entries"`
	Files        []IndexFileDigest    `json:"files"`
}

// IndexVerification reports manifest freshness against a document. Valid is
// true only when the source digest matches and every entry cites a declared
// resource with its current content hash; staleness always fails closed.
type IndexVerification struct {
	ReportFormat        string   `json:"reportFormat"`
	SourceDigestMatches bool     `json:"sourceDigestMatches"`
	FreshEntries        int      `json:"freshEntries"`
	StaleEntries        []string `json:"staleEntries,omitempty"`
	UnknownEntries      []string `json:"unknownEntries,omitempty"`
	UncoveredResources  int      `json:"uncoveredResources"`
	Valid               bool     `json:"valid"`
}

// ResourceContentHash computes the stable per-resource hash cited by index
// entries: SHA-256 over the RFC 8785 canonicalization of the resource's JSON
// object. Cheap staleness detection without re-reading the whole document.
func ResourceContentHash(resource Resource) (string, error) {
	data, err := json.Marshal(resource)
	if err != nil {
		return "", validationError(CodeJSON, "resource", "serialize resource for hashing", err)
	}
	canonical, err := Canonicalize(data)
	if err != nil {
		return "", err
	}
	digest := sha256.Sum256(canonical)
	return "sha256:" + hex.EncodeToString(digest[:]), nil
}

// BuildIndexPlan validates document and returns the deterministic entry list
// an external index builder embeds and cites.
func BuildIndexPlan(document *Document) (*IndexPlan, error) {
	if err := Validate(document); err != nil {
		return nil, err
	}
	plan := &IndexPlan{
		PlanFormat:   IndexPlanFormat,
		SourceDigest: document.Integrity.Digest,
		Entries:      make([]IndexPlanEntry, 0, len(document.Resources)),
	}
	for _, resource := range document.Resources {
		// Hashing cannot fail for validated resources: extension values are
		// bounded interoperable integers and strings (validateExtensionValue),
		// so serialization and canonicalization always succeed.
		hash, _ := ResourceContentHash(resource)
		plan.Entries = append(plan.Entries, IndexPlanEntry{ResourceID: resource.ID, ContentHash: hash})
	}
	sort.Slice(plan.Entries, func(i, j int) bool { return plan.Entries[i].ResourceID < plan.Entries[j].ResourceID })
	return plan, nil
}

// ParseIndexManifest parses and bounds a sidecar manifest without touching
// any payload file. Unknown members are preserved-by-ignoring so additive
// manifest evolution never breaks existing verifiers.
func ParseIndexManifest(data []byte) (*IndexManifest, error) {
	if len(data) == 0 {
		return nil, validationError(CodeEnvelope, "manifest", "is required", nil)
	}
	if len(data) > MaxIndexManifestBytes {
		return nil, validationError(CodeSize, "manifest", fmt.Sprintf("exceeds %d bytes", MaxIndexManifestBytes), nil)
	}
	var manifest IndexManifest
	decoder := json.NewDecoder(bytes.NewReader(data))
	if err := decoder.Decode(&manifest); err != nil {
		return nil, validationError(CodeJSON, "manifest", "is invalid JSON", err)
	}
	if manifest.Index != IndexManifestFormat {
		return nil, validationError(
			CodeEnvelope,
			"manifest.index",
			fmt.Sprintf("must be %q", IndexManifestFormat),
			nil,
		)
	}
	if manifest.SourceDigest == "" {
		return nil, validationError(CodeEnvelope, "manifest.sourceDigest", "is required", nil)
	}
	if len(manifest.Entries) > MaxResources {
		return nil, validationError(CodeSize, "manifest.entries", "collection limit exceeded", nil)
	}
	if len(manifest.Files) > MaxIndexFiles {
		return nil, validationError(CodeSize, "manifest.files", "collection limit exceeded", nil)
	}
	for index, entry := range manifest.Entries {
		if entry.ResourceID == "" || entry.ContentHash == "" {
			return nil, validationError(
				CodeEnvelope,
				fmt.Sprintf("manifest.entries[%d]", index),
				"resourceId and contentHash are required",
				nil,
			)
		}
	}
	return &manifest, nil
}

// VerifyIndexManifest checks a sidecar manifest against a document. A digest
// mismatch or any stale or unknown entry makes the index invalid — consumers
// MUST discard invalid indexes rather than serve results from them.
func VerifyIndexManifest(document *Document, manifestData []byte) (*IndexVerification, error) {
	plan, err := BuildIndexPlan(document)
	if err != nil {
		return nil, err
	}
	manifest, err := ParseIndexManifest(manifestData)
	if err != nil {
		return nil, err
	}
	current := make(map[string]string, len(plan.Entries))
	for _, entry := range plan.Entries {
		current[entry.ResourceID] = entry.ContentHash
	}
	verification := &IndexVerification{
		ReportFormat:        IndexVerifyReportFormat,
		SourceDigestMatches: manifest.SourceDigest == plan.SourceDigest,
	}
	covered := make(map[string]bool, len(manifest.Entries))
	for _, entry := range manifest.Entries {
		hash, declared := current[entry.ResourceID]
		switch {
		case !declared:
			verification.UnknownEntries = append(verification.UnknownEntries, entry.ResourceID)
		case hash != entry.ContentHash:
			verification.StaleEntries = append(verification.StaleEntries, entry.ResourceID)
		default:
			verification.FreshEntries++
			covered[entry.ResourceID] = true
		}
	}
	sort.Strings(verification.StaleEntries)
	sort.Strings(verification.UnknownEntries)
	verification.UncoveredResources = len(plan.Entries) - len(covered)
	verification.Valid = verification.SourceDigestMatches &&
		len(verification.StaleEntries) == 0 && len(verification.UnknownEntries) == 0
	return verification, nil
}
