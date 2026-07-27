package superec

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"path"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

var supportedCapabilities = map[string]bool{
	CoreCapability: true, WorkspaceCapability: true, GraphCapability: true,
	BuildCapability: true, AIAssuranceCapability: true,
}

func Parse(data []byte) (*Document, error) {
	return parseWithDigest(data, Digest)
}

func parseWithDigest(data []byte, digest func(*Document) (string, error)) (*Document, error) {
	if len(data) == 0 {
		return nil, validationError(CodeJSON, "", "document is empty", nil)
	}
	if len(data) > MaxDocumentBytes {
		return nil, validationError(CodeSize, "", fmt.Sprintf("document exceeds %d-byte limit", MaxDocumentBytes), nil)
	}
	if !utf8.Valid(data) {
		return nil, validationError(CodeEncoding, "", "document is not valid UTF-8", nil)
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	var document Document
	if err := decoder.Decode(&document); err != nil {
		return nil, validationError(CodeJSON, "", "decode SUPEREC document", err)
	}
	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		if err == nil {
			err = errMultipleJSONValues
		}
		return nil, validationError(CodeJSON, "", "trailing JSON data", err)
	}
	if err := rejectDuplicateMembers(data); err != nil {
		return nil, err
	}
	if err := Validate(&document); err != nil {
		return nil, err
	}
	calculated, err := digest(&document)
	if err != nil {
		return nil, err
	}
	if !strings.EqualFold(document.Integrity.Digest, calculated) {
		return nil, validationError(CodeIntegrity, "integrity.digest", "digest mismatch; document changed or is corrupted", nil)
	}
	return &document, nil
}

func Validate(document *Document) error {
	if document == nil {
		return validationError(CodeEnvelope, "", "document is required", nil)
	}
	if document.Format != Format {
		return validationError(CodeEnvelope, "format", fmt.Sprintf("must be %q", Format), nil)
	}
	if document.SpecVersion != SpecVersion {
		return validationError(CodeVersion, "specVersion", fmt.Sprintf("%q is unsupported; expected %s", document.SpecVersion, SpecVersion), nil)
	}
	if document.Profile != WorkspaceProfile {
		return validationError(CodeEnvelope, "profile", fmt.Sprintf("%q is unsupported", document.Profile), nil)
	}
	if err := validateCapabilities(document.Capabilities); err != nil {
		return err
	}
	if document.Semantics.Purpose != DocumentPurpose ||
		document.Semantics.ContentTrust != ContentTrustRule ||
		document.Semantics.ExecutionRule != ExecutionRule {
		return validationError(CodeTrust, "semantics", "required AI and execution trust semantics are missing or changed", nil)
	}
	if _, err := time.Parse(time.RFC3339, document.Metadata.CreatedAt); err != nil {
		return validationError(CodeEnvelope, "metadata.createdAt", "must be RFC 3339", err)
	}
	if err := validateText("metadata.generator.name", document.Metadata.Generator.Name, 256); err != nil {
		return err
	}
	if err := validateText("metadata.generator.version", document.Metadata.Generator.Version, 256); err != nil {
		return err
	}
	if err := validateExtensions("metadata.generator.extensions", document.Metadata.Generator.Extensions); err != nil {
		return err
	}
	if err := validateExtensions("metadata.extensions", document.Metadata.Extensions); err != nil {
		return err
	}
	if document.Workspace == nil {
		return validationError(CodeWorkspace, "workspace", "is required for the workspace profile", nil)
	}
	if err := validateWorkspace(document.Workspace); err != nil {
		return err
	}
	if len(document.Resources) > MaxResources {
		return validationError(CodeSize, "resources", fmt.Sprintf("exceeds %d-item limit", MaxResources), nil)
	}
	if len(document.Relationships) > MaxRelationships {
		return validationError(CodeSize, "relationships", fmt.Sprintf("exceeds %d-item limit", MaxRelationships), nil)
	}
	if len(document.Findings) > MaxFindings {
		return validationError(CodeSize, "findings", fmt.Sprintf("exceeds %d-item limit", MaxFindings), nil)
	}
	resourceIDs := make(map[string]bool, len(document.Resources))
	for index, resource := range document.Resources {
		if err := validateResource(index, resource); err != nil {
			return err
		}
		if resourceIDs[resource.ID] {
			return validationError(CodeGraph, fmt.Sprintf("resources[%d].id", index), "duplicate resource ID", nil)
		}
		resourceIDs[resource.ID] = true
	}
	for index, relationship := range document.Relationships {
		if err := validateRelationship(index, relationship, resourceIDs); err != nil {
			return err
		}
	}
	findingIDs := map[string]bool{}
	for index, finding := range document.Findings {
		if err := validateFinding(index, finding, resourceIDs); err != nil {
			return err
		}
		if findingIDs[finding.ID] {
			return validationError(CodeGraph, fmt.Sprintf("findings[%d].id", index), "duplicate finding ID", nil)
		}
		findingIDs[finding.ID] = true
	}
	if err := validateExtensions("extensions", document.Extensions); err != nil {
		return err
	}
	return validateIntegrity(document.Integrity)
}

func validateCapabilities(capabilities Capabilities) error {
	seen := map[string]bool{}
	for index, capability := range capabilities.Required {
		if seen[capability] {
			return validationError(CodeCapability, fmt.Sprintf("capabilities.required[%d]", index), "duplicate capability", nil)
		}
		seen[capability] = true
		if !supportedCapabilities[capability] {
			return validationError(CodeCapability, fmt.Sprintf("capabilities.required[%d]", index), fmt.Sprintf("%q is unsupported", capability), nil)
		}
	}
	for _, required := range []string{CoreCapability, WorkspaceCapability, AIAssuranceCapability} {
		if !seen[required] {
			return validationError(CodeCapability, "capabilities.required", fmt.Sprintf("missing %q", required), nil)
		}
	}
	for index, capability := range capabilities.Optional {
		if seen[capability] {
			return validationError(CodeCapability, fmt.Sprintf("capabilities.optional[%d]", index), "capability is duplicated across required/optional", nil)
		}
		seen[capability] = true
		if err := validateCapabilityName(capability); err != nil {
			return validationError(CodeCapability, fmt.Sprintf("capabilities.optional[%d]", index), err.Error(), nil)
		}
	}
	return nil
}

func validateCapabilityName(value string) error {
	name, major, ok := strings.Cut(value, "/")
	if !ok || name == "" || major == "" {
		return errors.New("must use name/major form")
	}
	if err := validateTokenValue(name); err != nil {
		return err
	}
	for _, current := range major {
		if current < '0' || current > '9' {
			return errors.New("capability major must be numeric")
		}
	}
	return nil
}

func validateWorkspace(workspace *Workspace) error {
	if workspace.SourceID != "" {
		if err := validateText("workspace.sourceId", workspace.SourceID, 256); err != nil {
			return err
		}
	}
	if err := validateText("workspace.name", workspace.Name, 80); err != nil {
		return err
	}
	if workspace.Root.Mode != RootModeRebind {
		return validationError(CodeWorkspace, "workspace.root.mode", fmt.Sprintf("must be %q", RootModeRebind), nil)
	}
	if workspace.Root.SuggestedName != "" {
		if err := validateText("workspace.root.suggestedName", workspace.Root.SuggestedName, 255); err != nil {
			return err
		}
		if strings.ContainsAny(workspace.Root.SuggestedName, `/\:`) || workspace.Root.SuggestedName == "." || workspace.Root.SuggestedName == ".." {
			return validationError(CodePath, "workspace.root.suggestedName", "must be a directory name, not a path", nil)
		}
	}
	if err := validateExtensions("workspace.root.extensions", workspace.Root.Extensions); err != nil {
		return err
	}
	if workspace.CreatedAt != "" {
		if _, err := time.Parse(time.RFC3339, workspace.CreatedAt); err != nil {
			return validationError(CodeWorkspace, "workspace.createdAt", "must be RFC 3339", err)
		}
	}
	if workspace.UpdatedAt != "" {
		if _, err := time.Parse(time.RFC3339, workspace.UpdatedAt); err != nil {
			return validationError(CodeWorkspace, "workspace.updatedAt", "must be RFC 3339", err)
		}
	}
	if err := validateExtensions("workspace.extensions", workspace.Extensions); err != nil {
		return err
	}
	return validateConfiguration(workspace.Configuration)
}

func validateConfiguration(configuration Configuration) error {
	if len(configuration.ExcludedRepositories) > 4096 || len(configuration.Aliases) > 4096 ||
		len(configuration.NestedCheckouts) > 4096 || len(configuration.OwnershipOverrides) > 4096 ||
		len(configuration.CIConnections) > 64 {
		return validationError(CodeSize, "workspace.configuration", "collection limit exceeded", nil)
	}
	seenExcluded := map[string]bool{}
	for index, repository := range configuration.ExcludedRepositories {
		field := fmt.Sprintf("workspace.configuration.excludedRepositories[%d]", index)
		if err := validateText(field, repository, 1024); err != nil {
			return err
		}
		if seenExcluded[repository] {
			return validationError(CodeWorkspace, field, "duplicate repository", nil)
		}
		seenExcluded[repository] = true
	}
	for index, alias := range configuration.Aliases {
		if err := validateText(fmt.Sprintf("workspace.configuration.aliases[%d].from", index), alias.From, 1024); err != nil {
			return err
		}
		if err := validateText(fmt.Sprintf("workspace.configuration.aliases[%d].to", index), alias.To, 1024); err != nil {
			return err
		}
		if err := validateExtensions(fmt.Sprintf("workspace.configuration.aliases[%d].extensions", index), alias.Extensions); err != nil {
			return err
		}
	}
	for index, checkout := range configuration.NestedCheckouts {
		if len(checkout.Paths) > 4096 {
			return validationError(CodeSize, fmt.Sprintf("workspace.configuration.nestedCheckouts[%d].paths", index), "collection limit exceeded", nil)
		}
		if err := validateText(fmt.Sprintf("workspace.configuration.nestedCheckouts[%d].repository", index), checkout.Repository, 1024); err != nil {
			return err
		}
		for pathIndex, value := range checkout.Paths {
			if err := ValidatePortablePath(value); err != nil {
				return validationError(CodePath, fmt.Sprintf("workspace.configuration.nestedCheckouts[%d].paths[%d]", index, pathIndex), err.Error(), nil)
			}
		}
		if err := validateExtensions(fmt.Sprintf("workspace.configuration.nestedCheckouts[%d].extensions", index), checkout.Extensions); err != nil {
			return err
		}
	}
	for index, ownership := range configuration.OwnershipOverrides {
		if err := validateText(fmt.Sprintf("workspace.configuration.ownershipOverrides[%d].package", index), ownership.Package, 1024); err != nil {
			return err
		}
		if err := validateText(fmt.Sprintf("workspace.configuration.ownershipOverrides[%d].repository", index), ownership.Repository, 1024); err != nil {
			return err
		}
		if err := validateExtensions(fmt.Sprintf("workspace.configuration.ownershipOverrides[%d].extensions", index), ownership.Extensions); err != nil {
			return err
		}
	}
	for index, connection := range configuration.CIConnections {
		if len(connection.Mappings) > 4096 {
			return validationError(CodeSize, fmt.Sprintf("workspace.configuration.ciConnections[%d].mappings", index), "collection limit exceeded", nil)
		}
		if err := validateToken(fmt.Sprintf("workspace.configuration.ciConnections[%d].provider", index), connection.Provider); err != nil {
			return err
		}
		if err := validateEndpoint(connection.Endpoint); err != nil {
			return validationError(CodeWorkspace, fmt.Sprintf("workspace.configuration.ciConnections[%d].endpoint", index), err.Error(), nil)
		}
		for mappingIndex, mapping := range connection.Mappings {
			if err := validateText(fmt.Sprintf("workspace.configuration.ciConnections[%d].mappings[%d].repository", index, mappingIndex), mapping.Repository, 1024); err != nil {
				return err
			}
			if err := validateText(fmt.Sprintf("workspace.configuration.ciConnections[%d].mappings[%d].target", index, mappingIndex), mapping.Target, 1024); err != nil {
				return err
			}
			if err := validateExtensions(fmt.Sprintf("workspace.configuration.ciConnections[%d].mappings[%d].extensions", index, mappingIndex), mapping.Extensions); err != nil {
				return err
			}
		}
		if err := validateExtensions(
			fmt.Sprintf("workspace.configuration.ciConnections[%d].extensions", index),
			connection.Extensions,
		); err != nil {
			return err
		}
	}
	return validateExtensions("workspace.configuration.extensions", configuration.Extensions)
}

func validateResource(index int, resource Resource) error {
	prefix := fmt.Sprintf("resources[%d]", index)
	if err := validateText(prefix+".id", resource.ID, 256); err != nil {
		return err
	}
	if err := validateToken(prefix+".kind", resource.Kind); err != nil {
		return err
	}
	if err := validateText(prefix+".name", resource.Name, 4096); err != nil {
		return err
	}
	if resource.Version != "" {
		if err := validateText(prefix+".version", resource.Version, 4096); err != nil {
			return err
		}
	}
	if resource.Ecosystem != "" {
		if err := validateText(prefix+".ecosystem", resource.Ecosystem, 256); err != nil {
			return err
		}
	}
	if len(resource.Identifiers) > 4096 {
		return validationError(CodeSize, prefix+".identifiers", "collection limit exceeded", nil)
	}
	for identifierIndex, identifier := range resource.Identifiers {
		if err := validateToken(fmt.Sprintf("%s.identifiers[%d].type", prefix, identifierIndex), identifier.Type); err != nil {
			return err
		}
		if err := validateText(fmt.Sprintf("%s.identifiers[%d].value", prefix, identifierIndex), identifier.Value, 8192); err != nil {
			return err
		}
		if err := validateExtensions(fmt.Sprintf("%s.identifiers[%d].extensions", prefix, identifierIndex), identifier.Extensions); err != nil {
			return err
		}
	}
	if err := validateAttributes(prefix+".attributes", resource.Attributes); err != nil {
		return err
	}
	return validateExtensions(prefix+".extensions", resource.Extensions)
}

func validateRelationship(index int, relationship Relationship, resources map[string]bool) error {
	prefix := fmt.Sprintf("relationships[%d]", index)
	if !resources[relationship.From] {
		return validationError(CodeGraph, prefix+".from", "does not identify a declared resource", nil)
	}
	if !resources[relationship.To] {
		return validationError(CodeGraph, prefix+".to", "does not identify a declared resource", nil)
	}
	if err := validateToken(prefix+".type", relationship.Type); err != nil {
		return err
	}
	if relationship.State != "" {
		if err := validateToken(prefix+".state", relationship.State); err != nil {
			return err
		}
	}
	if relationship.Scope != "" {
		if err := validateText(prefix+".scope", relationship.Scope, 256); err != nil {
			return err
		}
	}
	if len(relationship.Evidence) > 4096 {
		return validationError(CodeSize, prefix+".evidence", "collection limit exceeded", nil)
	}
	if err := validateAttributes(prefix+".attributes", relationship.Attributes); err != nil {
		return err
	}
	if err := validateEvidence(prefix+".evidence", relationship.Evidence); err != nil {
		return err
	}
	return validateExtensions(prefix+".extensions", relationship.Extensions)
}

func validateFinding(index int, finding Finding, resources map[string]bool) error {
	prefix := fmt.Sprintf("findings[%d]", index)
	if err := validateText(prefix+".id", finding.ID, 256); err != nil {
		return err
	}
	for field, value := range map[string]string{
		"category": finding.Category, "severity": finding.Severity,
		"status": finding.Status, "confidence": finding.Confidence,
	} {
		if err := validateToken(prefix+"."+field, value); err != nil {
			return err
		}
	}
	if err := validateText(prefix+".title", finding.Title, 4096); err != nil {
		return err
	}
	if finding.Description != "" {
		if err := validateText(prefix+".description", finding.Description, MaxStringBytes); err != nil {
			return err
		}
	}
	if finding.Remediation != "" {
		if err := validateText(prefix+".remediation", finding.Remediation, MaxStringBytes); err != nil {
			return err
		}
	}
	if len(finding.Subjects) > 4096 || len(finding.Evidence) > 4096 {
		return validationError(CodeSize, prefix, "collection limit exceeded", nil)
	}
	for subjectIndex, subject := range finding.Subjects {
		if !resources[subject] {
			return validationError(CodeGraph, fmt.Sprintf("%s.subjects[%d]", prefix, subjectIndex), "does not identify a declared resource", nil)
		}
	}
	if err := validateEvidence(prefix+".evidence", finding.Evidence); err != nil {
		return err
	}
	if err := validateAttributes(prefix+".attributes", finding.Attributes); err != nil {
		return err
	}
	return validateExtensions(prefix+".extensions", finding.Extensions)
}

func validateEvidence(prefix string, evidence []Evidence) error {
	for index, item := range evidence {
		if err := ValidatePortablePath(item.Source); err != nil {
			return validationError(CodePath, fmt.Sprintf("%s[%d].source", prefix, index), err.Error(), nil)
		}
		if err := validateToken(fmt.Sprintf("%s[%d].confidence", prefix, index), item.Confidence); err != nil {
			return err
		}
		if item.Kind != "" {
			if err := validateToken(fmt.Sprintf("%s[%d].kind", prefix, index), item.Kind); err != nil {
				return err
			}
		}
		if err := validateExtensions(
			fmt.Sprintf("%s[%d].extensions", prefix, index),
			item.Extensions,
		); err != nil {
			return err
		}
	}
	return nil
}

func validateAttributes(prefix string, attributes map[string]string) error {
	if len(attributes) > 4096 {
		return validationError(CodeSize, prefix, "attribute limit exceeded", nil)
	}
	for key, value := range attributes {
		if err := validateToken(prefix+"."+key, key); err != nil {
			return err
		}
		if len(value) > MaxStringBytes || containsControl(value) || !utf8.ValidString(value) {
			return validationError(CodeEnvelope, prefix+"."+key, "attribute value is invalid", nil)
		}
	}
	return nil
}

func validateExtensions(prefix string, extensions Extensions) error {
	for namespace, raw := range extensions {
		if err := validateExtensionName(namespace); err != nil {
			return validationError(CodeEnvelope, prefix+"."+namespace, err.Error(), nil)
		}
		if len(raw) > MaxStringBytes {
			return validationError(CodeSize, prefix+"."+namespace, "extension exceeds size limit", nil)
		}
		var value any
		decoder := json.NewDecoder(bytes.NewReader(raw))
		decoder.UseNumber()
		if err := decoder.Decode(&value); err != nil {
			return validationError(CodeJSON, prefix+"."+namespace, "extension is invalid JSON", err)
		}
		var extra any
		if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
			return validationError(CodeJSON, prefix+"."+namespace, "extension contains trailing JSON data", err)
		}
		if err := rejectDuplicateMembers(raw); err != nil {
			return validationError(CodeJSON, prefix+"."+namespace, "extension is invalid JSON", err)
		}
		if err := validateExtensionValue(value, 0); err != nil {
			return validationError(CodeSize, prefix+"."+namespace, err.Error(), nil)
		}
	}
	return nil
}

func validateExtensionName(value string) error {
	owner, name, ok := strings.Cut(value, "/")
	if !ok || owner == "" || name == "" || strings.Contains(name, "/") {
		return errors.New("extension key must use reverse-dns/name form")
	}
	labels := strings.Split(owner, ".")
	if len(labels) < 2 {
		return errors.New("extension owner must be a reverse-DNS namespace")
	}
	for _, label := range labels {
		if err := validateDNSLabel(label); err != nil {
			return err
		}
	}
	if err := validateTokenValue(name); err != nil {
		return fmt.Errorf("extension name %w", err)
	}
	return nil
}

func validateDNSLabel(value string) error {
	if value == "" || len(value) > 63 || value[0] == '-' || value[len(value)-1] == '-' {
		return errors.New("extension owner contains an invalid DNS label")
	}
	for _, current := range value {
		if (current >= 'a' && current <= 'z') || (current >= '0' && current <= '9') || current == '-' {
			continue
		}
		return errors.New("extension owner must contain lowercase DNS labels")
	}
	return nil
}

func validateExtensionValue(value any, depth int) error {
	if depth > 32 {
		return errors.New("extension nesting exceeds 32 levels")
	}
	switch value := value.(type) {
	case nil, bool:
		return nil
	case json.Number:
		integer, err := strconv.ParseInt(value.String(), 10, 64)
		if err != nil || integer < -(1<<53-1) || integer > 1<<53-1 {
			return errors.New("extension number must be an interoperable integer; use a string")
		}
	case string:
		if len(value) > MaxStringBytes || !utf8.ValidString(value) {
			return errors.New("extension string exceeds safe limits")
		}
	case []any:
		if len(value) > 100000 {
			return errors.New("extension array exceeds safe limit")
		}
		for _, item := range value {
			if err := validateExtensionValue(item, depth+1); err != nil {
				return err
			}
		}
	case map[string]any:
		if len(value) > 100000 {
			return errors.New("extension object exceeds safe limit")
		}
		for key, item := range value {
			if len(key) > 4096 || !utf8.ValidString(key) {
				return errors.New("extension member name exceeds safe limits")
			}
			if err := validateExtensionValue(item, depth+1); err != nil {
				return err
			}
		}
	default:
		return fmt.Errorf("extension contains unsupported value %T", value)
	}
	return nil
}

func validateIntegrity(integrity Integrity) error {
	if integrity.Algorithm != "sha256" || integrity.Canonicalization != Canonicalization || integrity.Scope != IntegrityScope {
		return validationError(CodeIntegrity, "integrity", "unsupported algorithm, canonicalization, or scope", nil)
	}
	if !strings.HasPrefix(integrity.Digest, "sha256:") || len(integrity.Digest) != len("sha256:")+64 {
		return validationError(CodeIntegrity, "integrity.digest", "must be a SHA-256 digest", nil)
	}
	if _, err := hex.DecodeString(strings.TrimPrefix(integrity.Digest, "sha256:")); err != nil {
		return validationError(CodeIntegrity, "integrity.digest", "must contain hexadecimal SHA-256 bytes", err)
	}
	return nil
}

func ValidatePortablePath(value string) error {
	if value == "" || strings.HasPrefix(value, "/") || strings.HasPrefix(value, `\`) ||
		strings.Contains(value, `\`) || (len(value) >= 2 && value[1] == ':') {
		return errors.New("must be a repository-relative forward-slash path")
	}
	clean := path.Clean(value)
	if clean == "." || clean == ".." || strings.HasPrefix(clean, "../") || clean != value {
		return errors.New("must be normalized and remain within its repository")
	}
	return nil
}

func validateEndpoint(value string) error {
	if value == "" {
		return nil
	}
	parsed, err := url.Parse(value)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" || parsed.User != nil {
		return errors.New("must be an HTTP(S) URL without embedded credentials")
	}
	return nil
}

func validateText(field, value string, limit int) error {
	if strings.TrimSpace(value) == "" {
		return validationError(CodeEnvelope, field, "is required", nil)
	}
	if len(value) > limit || len(value) > MaxStringBytes {
		return validationError(CodeSize, field, "exceeds safe length", nil)
	}
	if !utf8.ValidString(value) || containsControl(value) {
		return validationError(CodeEncoding, field, "contains invalid text", nil)
	}
	return nil
}

func validateToken(field, value string) error {
	if err := validateTokenValue(value); err != nil {
		return validationError(CodeEnvelope, field, err.Error(), nil)
	}
	return nil
}

func validateTokenValue(value string) error {
	if value == "" || len(value) > 128 {
		return errors.New("must contain 1 to 128 bytes")
	}
	for index, current := range value {
		if (current >= 'a' && current <= 'z') || (current >= '0' && current <= '9') ||
			(index > 0 && (current == '-' || current == '.' || current == ':')) {
			continue
		}
		return errors.New("must be a lowercase semantic token")
	}
	return nil
}

func containsControl(value string) bool {
	for _, current := range value {
		if unicode.IsControl(current) {
			return true
		}
	}
	return false
}

func rejectDuplicateMembers(data []byte) error {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	if err := walkJSONValue(decoder, "$", 0); err != nil {
		return err
	}
	if token, err := decoder.Token(); err == nil {
		return validationError(CodeJSON, "$", fmt.Sprintf("unexpected trailing token %v", token), nil)
	} else if !errors.Is(err, io.EOF) {
		return validationError(CodeJSON, "$", "invalid trailing JSON", err)
	}
	return nil
}

func walkJSONValue(decoder *json.Decoder, location string, depth int) error {
	if depth > 64 {
		return validationError(CodeSize, location, "JSON nesting exceeds 64 levels", nil)
	}
	token, err := decoder.Token()
	if err != nil {
		return validationError(CodeJSON, location, "read JSON token", err)
	}
	delimiter, isDelimiter := token.(json.Delim)
	if !isDelimiter {
		return nil
	}
	switch delimiter {
	case '{':
		seen := map[string]bool{}
		for decoder.More() {
			keyToken, err := decoder.Token()
			if err != nil {
				return validationError(CodeJSON, location, "read object member", err)
			}
			key := keyToken.(string)
			if seen[key] {
				return validationError(CodeJSON, location+"."+key, "duplicate JSON member", nil)
			}
			seen[key] = true
			if err := walkJSONValue(decoder, location+"."+key, depth+1); err != nil {
				return err
			}
		}
		if _, err := decoder.Token(); err != nil {
			return validationError(CodeJSON, location, "close JSON object", err)
		}
	case '[':
		index := 0
		for decoder.More() {
			if err := walkJSONValue(decoder, fmt.Sprintf("%s[%d]", location, index), depth+1); err != nil {
				return err
			}
			index++
		}
		if _, err := decoder.Token(); err != nil {
			return validationError(CodeJSON, location, "close JSON array", err)
		}
	}
	return nil
}

func SortedCapabilityCopy(values []string) []string {
	copyValues := append([]string(nil), values...)
	sort.Strings(copyValues)
	return copyValues
}
