// Package maven exports a Maven project's pom.xml into a SUPEREC system-map
// document. It is deliberately static: the exporter reads one pom.xml (never
// executing Maven), treats dependencyManagement as the central version
// policy, resolves ${property} indirection through the pom's own properties
// in a single bounded hop, and records coverage findings for everything it
// does not represent (modules, profiles, BOM imports, parent resolution
// beyond the coordinates present in the file).
package maven

import (
	"encoding/xml"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	superec "github.com/VIC-E-com/superec"
)

// maxPomBytes bounds a pom.xml input; real files are kilobytes.
const maxPomBytes = 1 << 20

// maxListed bounds sample lists inside coverage findings.
const maxListed = 32

// Options controls the exported document's workspace envelope.
type Options struct {
	// Name is the workspace name; empty uses groupId:artifactId.
	Name string
	// SuggestedRootName is the suggested checkout directory name.
	SuggestedRootName string
	// CreatedAt is the document creation time; required for determinism.
	CreatedAt time.Time
	// Generator identifies the exporter in document metadata.
	Generator superec.Generator
}

// pomXML is the tolerated subset of a pom.xml. encoding/xml performs no DTD
// or external entity processing, so hostile documents stay inert.
type pomXML struct {
	XMLName    xml.Name `xml:"project"`
	GroupID    string   `xml:"groupId"`
	ArtifactID string   `xml:"artifactId"`
	Version    string   `xml:"version"`
	Parent     struct {
		GroupID    string `xml:"groupId"`
		ArtifactID string `xml:"artifactId"`
		Version    string `xml:"version"`
	} `xml:"parent"`
	Properties struct {
		Entries []struct {
			XMLName xml.Name
			Value   string `xml:",chardata"`
		} `xml:",any"`
	} `xml:"properties"`
	Dependencies         []pomDependency `xml:"dependencies>dependency"`
	DependencyManagement []pomDependency `xml:"dependencyManagement>dependencies>dependency"`
	Modules              []string        `xml:"modules>module"`
	Profiles             []struct {
		ID string `xml:"id"`
	} `xml:"profiles>profile"`
}

type pomDependency struct {
	GroupID    string `xml:"groupId"`
	ArtifactID string `xml:"artifactId"`
	Version    string `xml:"version"`
	Scope      string `xml:"scope"`
	Optional   string `xml:"optional"`
	SystemPath string `xml:"systemPath"`
	Exclusions []struct {
		ArtifactID string `xml:"artifactId"`
	} `xml:"exclusions>exclusion"`
}

func (dependency pomDependency) key() string {
	return strings.ToLower(strings.TrimSpace(dependency.GroupID) + ":" + strings.TrimSpace(dependency.ArtifactID))
}

// Export reads dir/pom.xml and builds a validated SUPEREC document. It never
// executes Maven and never follows parent or module references to other
// files.
func Export(dir string, options Options) (*superec.Document, error) {
	if options.CreatedAt.IsZero() {
		return nil, errors.New("maven export: creation time is required")
	}
	if options.Generator.Name == "" || options.Generator.Version == "" {
		return nil, errors.New("maven export: generator name and version are required")
	}
	info, err := os.Stat(dir)
	if err != nil {
		return nil, fmt.Errorf("maven export: %w", err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("maven export: %q is not a directory", dir)
	}
	pomPath := filepath.Join(dir, "pom.xml")
	pomInfo, err := os.Stat(pomPath)
	if err != nil {
		return nil, fmt.Errorf("maven export: read pom.xml: %w", err)
	}
	if pomInfo.Size() > maxPomBytes {
		return nil, fmt.Errorf("maven export: pom.xml exceeds %d-byte limit", maxPomBytes)
	}
	data, err := os.ReadFile(pomPath)
	if err != nil {
		return nil, fmt.Errorf("maven export: read pom.xml: %w", err)
	}
	var pom pomXML
	if err := xml.Unmarshal(data, &pom); err != nil {
		return nil, fmt.Errorf("maven export: pom.xml is invalid XML: %w", err)
	}
	return buildDocument(&pom, options)
}

func buildDocument(pom *pomXML, options Options) (*superec.Document, error) {
	groupID := coalesce(pom.GroupID, pom.Parent.GroupID)
	version := coalesce(pom.Version, pom.Parent.Version)
	artifactID := strings.TrimSpace(pom.ArtifactID)
	if artifactID == "" {
		return nil, errors.New("maven export: pom.xml declares no artifactId")
	}
	if groupID == "" {
		return nil, errors.New("maven export: pom.xml declares no groupId (directly or via parent)")
	}
	properties := map[string]string{}
	for _, entry := range pom.Properties.Entries {
		properties[entry.XMLName.Local] = strings.TrimSpace(entry.Value)
	}
	if version != "" {
		properties["project.version"] = version
	}

	coordinates := groupID + ":" + artifactID
	repositoryID := superec.StableID("repository", "", coordinates, "")
	repository := superec.Resource{
		ID: repositoryID, Kind: "repository", Name: coordinates,
		Identifiers: []superec.Identifier{}, Attributes: map[string]string{"ecosystem": "maven"},
	}
	if version != "" {
		repository.Version = version
	}
	resources := []superec.Resource{repository}
	evidence := []superec.Evidence{{Source: "pom.xml", Confidence: "high", Kind: "source-manifest"}}
	centralEvidence := append(append([]superec.Evidence(nil), evidence...),
		superec.Evidence{Source: "pom.xml", Confidence: "high", Kind: "central-version"})

	management := map[string]pomDependency{}
	bomImports := 0
	for _, entry := range pom.DependencyManagement {
		if strings.EqualFold(strings.TrimSpace(entry.Scope), "import") {
			bomImports++
			continue
		}
		management[entry.key()] = entry
	}

	relationships := []superec.Relationship{}
	seenPackages := map[string]bool{}
	invalid := 0
	exclusions := 0
	systemScoped := 0
	unresolved := []string{}
	sortedDependencies := append([]pomDependency(nil), pom.Dependencies...)
	sort.SliceStable(sortedDependencies, func(i, j int) bool {
		return sortedDependencies[i].key() < sortedDependencies[j].key()
	})
	for _, dependency := range sortedDependencies {
		dependencyGroup := strings.TrimSpace(dependency.GroupID)
		dependencyArtifact := strings.TrimSpace(dependency.ArtifactID)
		if !isCoordinate(dependencyGroup) || !isCoordinate(dependencyArtifact) {
			invalid++
			continue
		}
		exclusions += len(dependency.Exclusions)
		if strings.TrimSpace(dependency.SystemPath) != "" {
			systemScoped++
		}
		attributes := map[string]string{}
		expression := strings.TrimSpace(dependency.Version)
		dependencyEvidence := evidence
		if expression == "" {
			if managed, exists := management[dependency.key()]; exists {
				expression = strings.TrimSpace(managed.Version)
				attributes["central-policy"] = "dependency-management"
				dependencyEvidence = centralEvidence
			}
		}
		constraint, confidence, resolved := resolveExpression(expression, properties)
		if !resolved {
			unresolved = appendBounded(unresolved,
				dependencyGroup+":"+dependencyArtifact+" "+constraint, maxListed)
		}
		if constraint != "" {
			attributes["constraint"] = constraint
		}
		if strings.EqualFold(strings.TrimSpace(dependency.Optional), "true") {
			attributes["optional"] = "true"
		}
		scope := strings.ToLower(strings.TrimSpace(dependency.Scope))
		if scope == "" {
			scope = "compile"
		}
		pinned := ""
		if resolved && constraint != "" && !strings.ContainsAny(constraint, "[](),") {
			pinned = constraint
		}
		packageID := addPackage(&resources, seenPackages, dependencyGroup, dependencyArtifact, pinned)
		edgeEvidence := make([]superec.Evidence, 0, len(dependencyEvidence))
		for _, entry := range dependencyEvidence {
			entry.Confidence = confidence
			edgeEvidence = append(edgeEvidence, entry)
		}
		relationships = append(relationships, superec.Relationship{
			From: repositoryID, To: packageID, Type: "depends-on", State: "declared",
			Scope:      scope,
			Attributes: attributes,
			Evidence:   edgeEvidence,
		})
	}

	findings := []superec.Finding{}
	if len(unresolved) > 0 {
		findings = append(findings, superec.Finding{
			ID: "finding:maven:unresolved-versions", Category: "unresolved-version",
			Severity: "medium", Status: "open", Confidence: "high",
			Title: "Dependency versions could not be resolved statically",
			Description: "Some versions are property expressions or parent-managed values this " +
				"static reader cannot prove without executing Maven; raw expressions are " +
				"preserved as constraints with low-confidence evidence.",
			Subjects:    []string{repositoryID},
			Evidence:    evidence,
			Attributes:  map[string]string{"count": fmt.Sprintf("%d", len(unresolved)), "samples": strings.Join(unresolved, ",")},
			Remediation: "Pin the versions as literals or in dependencyManagement, or accept the constrained confidence.",
		})
	}
	features := []string{}
	if len(pom.Modules) > 0 {
		features = append(features, fmt.Sprintf("modules:%d", len(pom.Modules)))
	}
	if len(pom.Profiles) > 0 {
		features = append(features, fmt.Sprintf("profiles:%d", len(pom.Profiles)))
	}
	if bomImports > 0 {
		features = append(features, fmt.Sprintf("bom-imports:%d", bomImports))
	}
	if exclusions > 0 {
		features = append(features, fmt.Sprintf("exclusions:%d", exclusions))
	}
	if systemScoped > 0 {
		features = append(features, fmt.Sprintf("system-paths:%d", systemScoped))
	}
	if pom.Parent.ArtifactID != "" {
		features = append(features, "parent-pom")
	}
	if invalid > 0 {
		features = append(features, fmt.Sprintf("invalid-coordinates:%d", invalid))
	}
	if len(features) > 0 {
		findings = append(findings, superec.Finding{
			ID: "finding:maven:unrepresented-features", Category: "unsupported-format",
			Severity: "info", Status: "open", Confidence: "high",
			Title: "pom.xml features are not represented in this export",
			Description: "The exporter is static and reads one pom.xml: modules, profiles, BOM " +
				"imports, exclusions, system paths, and parent resolution beyond the " +
				"coordinates present in the file are counted here instead of disappearing.",
			Subjects:    []string{repositoryID},
			Evidence:    evidence,
			Attributes:  map[string]string{"features": strings.Join(features, ",")},
			Remediation: "Export submodules separately and review the listed features with a build-aware tool.",
		})
	}

	name := options.Name
	if name == "" {
		name = coordinates
	}
	rootName := options.SuggestedRootName
	if rootName == "" {
		rootName = artifactID
	}
	return superec.NewWorkspaceDocument(superec.WorkspaceInput{
		Name: name, SuggestedRootName: rootName,
	}, superec.Graph{
		Resources: resources, Relationships: relationships, Findings: findings,
	}, superec.BuildOptions{
		CreatedAt: options.CreatedAt,
		Generator: options.Generator,
	})
}

// resolveExpression resolves a single ${property} hop against the pom's own
// properties. Anything deeper stays an expression with low confidence — a
// static reader must not pretend to evaluate Maven's full property model.
func resolveExpression(expression string, properties map[string]string) (constraint, confidence string, resolved bool) {
	if expression == "" {
		return "", "low", false
	}
	if !strings.Contains(expression, "${") {
		return expression, "high", true
	}
	if strings.HasPrefix(expression, "${") && strings.HasSuffix(expression, "}") {
		property := expression[2 : len(expression)-1]
		if property != "" && !strings.Contains(property, "${") {
			value := strings.TrimSpace(properties[property])
			if value != "" && !strings.Contains(value, "${") {
				return value, "medium", true
			}
		}
	}
	return expression, "low", false
}

func addPackage(resources *[]superec.Resource, seen map[string]bool, groupID, artifactID, version string) string {
	name := groupID + ":" + artifactID
	packageID := superec.StableID("package", "maven", strings.ToLower(name), version)
	key := strings.ToLower(name) + "@" + version
	if !seen[key] {
		seen[key] = true
		purl := "pkg:maven/" + groupID + "/" + artifactID
		if version != "" {
			purl += "@" + version
		}
		resource := superec.Resource{
			ID: packageID, Kind: "package", Name: name, Ecosystem: "maven",
			Identifiers: []superec.Identifier{{Type: "purl", Value: purl}},
			Attributes:  map[string]string{},
		}
		if version != "" {
			resource.Version = version
		}
		*resources = append(*resources, resource)
	}
	return packageID
}

func coalesce(values ...string) string {
	for _, value := range values {
		if trimmed := strings.TrimSpace(value); trimmed != "" {
			return trimmed
		}
	}
	return ""
}

func appendBounded(list []string, addition string, limit int) []string {
	if len(list) >= limit {
		return list
	}
	return append(list, addition)
}

// isCoordinate accepts Maven groupId and artifactId segments.
func isCoordinate(value string) bool {
	if value == "" || len(value) > 200 {
		return false
	}
	for _, current := range value {
		if (current >= 'a' && current <= 'z') || (current >= 'A' && current <= 'Z') ||
			(current >= '0' && current <= '9') || current == '.' || current == '-' || current == '_' {
			continue
		}
		return false
	}
	return true
}
