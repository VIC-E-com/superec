// Package pypi exports a Python workspace's pip requirements into a SUPEREC
// system-map document. It is deliberately static: the exporter reads
// requirements.txt (and requirements.in when present as the declared
// source, treating requirements.txt as its compiled pin set), never
// executing pip, and records coverage findings for includes, editables,
// URL requirements, and files it does not parse (pyproject.toml).
package pypi

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	superec "github.com/VIC-E-com/superec"
)

// maxFileBytes bounds a requirements input; real files are kilobytes.
const maxFileBytes = 1 << 20

// maxListed bounds sample lists inside coverage findings.
const maxListed = 32

// Options controls the exported document's workspace envelope.
type Options struct {
	// Name is the workspace name; empty uses the root directory name.
	Name string
	// SuggestedRootName is the suggested checkout directory name.
	SuggestedRootName string
	// CreatedAt is the document creation time; required for determinism.
	CreatedAt time.Time
	// Generator identifies the exporter in document metadata.
	Generator superec.Generator
}

// requirement is one parsed requirement line.
type requirement struct {
	name      string // original spelling
	normal    string // PEP 503 normalized name
	spec      string // raw specifier list, for example ">=1.2,<2"
	exact     string // version when the spec is a single == pin
	marker    bool   // an environment marker was present
	hashes    int    // --hash options attached to the line
	directURL bool   // name @ url form
}

// fileStats counts requirement-file content the graph does not carry.
type fileStats struct {
	includes  int // -r and -c references
	editables int // -e installs
	options   int // other dash options (index URLs, find-links, ...)
	urls      int // bare URL lines without a requirement name
	invalid   int
}

// Export reads dir/requirements.txt (and dir/requirements.in when present)
// and builds a validated SUPEREC document. It never executes pip and never
// follows include references to other files.
func Export(dir string, options Options) (*superec.Document, error) {
	if options.CreatedAt.IsZero() {
		return nil, errors.New("pypi export: creation time is required")
	}
	if options.Generator.Name == "" || options.Generator.Version == "" {
		return nil, errors.New("pypi export: generator name and version are required")
	}
	info, err := os.Stat(dir)
	if err != nil {
		return nil, fmt.Errorf("pypi export: %w", err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("pypi export: %q is not a directory", dir)
	}
	compiledData, err := boundedRead(filepath.Join(dir, "requirements.txt"), "requirements.txt")
	if err != nil {
		return nil, err
	}
	compiled, compiledStats := parseRequirements(string(compiledData))

	var declared []requirement
	declaredStats := fileStats{}
	hasManifest := false
	manifestData, err := boundedRead(filepath.Join(dir, "requirements.in"), "requirements.in")
	switch {
	case err == nil:
		declared, declaredStats = parseRequirements(string(manifestData))
		hasManifest = true
	case !errors.Is(err, os.ErrNotExist):
		return nil, err
	}

	rootName := strings.TrimSpace(filepath.Base(filepath.Clean(dir)))
	repositoryID := superec.StableID("repository", "", rootName, "")
	resources := []superec.Resource{{
		ID: repositoryID, Kind: "repository", Name: rootName,
		Identifiers: []superec.Identifier{}, Attributes: map[string]string{"ecosystem": "pypi"},
	}}
	relationships := []superec.Relationship{}
	seenPackages := map[string]bool{}

	manifestEvidence := []superec.Evidence{{Source: "requirements.in", Confidence: "high", Kind: "source-manifest"}}
	compiledAsLock := []superec.Evidence{{Source: "requirements.txt", Confidence: "high", Kind: "lockfile"}}
	compiledAsManifest := []superec.Evidence{{Source: "requirements.txt", Confidence: "high", Kind: "source-manifest"}}

	pins := map[string]requirement{}
	for _, entry := range compiled {
		if _, exists := pins[entry.normal]; !exists {
			pins[entry.normal] = entry
		}
	}

	uncompiled := []string{}
	if hasManifest {
		declaredNames := map[string]bool{}
		for _, entry := range sortedRequirements(declared) {
			declaredNames[entry.normal] = true
			attributes := requirementAttributes(entry)
			state := "declared"
			evidence := manifestEvidence
			version := ""
			if pin, compiledPin := pins[entry.normal]; compiledPin && pin.exact != "" {
				state = "resolved"
				version = pin.exact
				attributes["pinned-version"] = pin.exact
				attributes["resolution"] = "lock"
				if pin.hashes > 0 {
					attributes["hashes"] = fmt.Sprintf("%d", pin.hashes)
				}
				evidence = append(append([]superec.Evidence(nil), manifestEvidence...), compiledAsLock...)
			} else {
				uncompiled = appendBounded(uncompiled, entry.name, maxListed)
			}
			packageID := addPackage(&resources, seenPackages, entry, version)
			relationships = append(relationships, superec.Relationship{
				From: repositoryID, To: packageID, Type: "depends-on", State: state,
				Scope: "runtime", Attributes: attributes, Evidence: evidence,
			})
		}
		for _, entry := range sortedRequirements(compiled) {
			if declaredNames[entry.normal] {
				continue
			}
			attributes := requirementAttributes(entry)
			attributes["indirect"] = "true"
			version := entry.exact
			if version != "" {
				attributes["pinned-version"] = version
				attributes["resolution"] = "lock"
			}
			packageID := addPackage(&resources, seenPackages, entry, version)
			relationships = append(relationships, superec.Relationship{
				From: repositoryID, To: packageID, Type: "depends-on", State: "inherited",
				Scope: "runtime", Attributes: attributes, Evidence: compiledAsLock,
			})
		}
	} else {
		for _, entry := range sortedRequirements(compiled) {
			attributes := requirementAttributes(entry)
			version := entry.exact
			packageID := addPackage(&resources, seenPackages, entry, version)
			relationships = append(relationships, superec.Relationship{
				From: repositoryID, To: packageID, Type: "depends-on", State: "declared",
				Scope: "runtime", Attributes: attributes, Evidence: compiledAsManifest,
			})
		}
	}

	findings := []superec.Finding{}
	if len(uncompiled) > 0 {
		findings = append(findings, superec.Finding{
			ID: "finding:pypi:declared-but-uncompiled", Category: "missing-lock-coverage",
			Severity: "medium", Status: "open", Confidence: "high",
			Title: "Declared requirements are missing exact pins in requirements.txt",
			Description: "requirements.in declares requirements that requirements.txt does not pin " +
				"exactly; the declared source and the compiled pin set are out of sync.",
			Subjects: []string{repositoryID},
			Evidence: append(append([]superec.Evidence(nil), manifestEvidence...), compiledAsLock...),
			Attributes: map[string]string{
				"count":    fmt.Sprintf("%d", len(uncompiled)),
				"packages": strings.Join(uncompiled, ","),
			},
			Remediation: "Recompile requirements.txt (pip-compile) and commit the result.",
		})
	}
	features := []string{}
	stats := fileStats{
		includes:  compiledStats.includes + declaredStats.includes,
		editables: compiledStats.editables + declaredStats.editables,
		options:   compiledStats.options + declaredStats.options,
		urls:      compiledStats.urls + declaredStats.urls,
		invalid:   compiledStats.invalid + declaredStats.invalid,
	}
	for _, feature := range []struct {
		count int
		label string
	}{
		{stats.includes, "includes"},
		{stats.editables, "editable-installs"},
		{stats.urls, "url-requirements"},
		{stats.options, "pip-options"},
		{stats.invalid, "invalid-lines"},
	} {
		if feature.count > 0 {
			features = append(features, fmt.Sprintf("%s:%d", feature.label, feature.count))
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "pyproject.toml")); err == nil {
		features = append(features, "pyproject-toml")
	}
	if len(features) > 0 {
		findings = append(findings, superec.Finding{
			ID: "finding:pypi:unrepresented-features", Category: "unsupported-format",
			Severity: "info", Status: "open", Confidence: "high",
			Title: "Requirement-file content is not represented in this export",
			Description: "The exporter is static and reads the two requirement files only: " +
				"includes, editable installs, URL requirements, pip options, unparseable " +
				"lines, and pyproject.toml are counted here instead of disappearing.",
			Subjects:    []string{repositoryID},
			Evidence:    compiledAsManifest,
			Attributes:  map[string]string{"features": strings.Join(features, ",")},
			Remediation: "Review the listed content and export its semantics with a build-aware tool.",
		})
	}

	name := options.Name
	if name == "" {
		name = rootName
	}
	suggested := options.SuggestedRootName
	if suggested == "" {
		suggested = rootName
	}
	return superec.NewWorkspaceDocument(superec.WorkspaceInput{
		Name: name, SuggestedRootName: suggested,
	}, superec.Graph{
		Resources: resources, Relationships: relationships, Findings: findings,
	}, superec.BuildOptions{
		CreatedAt: options.CreatedAt,
		Generator: options.Generator,
	})
}

func requirementAttributes(entry requirement) map[string]string {
	attributes := map[string]string{}
	if entry.spec != "" {
		attributes["constraint"] = entry.spec
	}
	if entry.marker {
		attributes["conditional"] = "true"
	}
	if entry.hashes > 0 {
		attributes["hashes"] = fmt.Sprintf("%d", entry.hashes)
	}
	if entry.directURL {
		attributes["direct-reference"] = "true"
	}
	return attributes
}

func sortedRequirements(entries []requirement) []requirement {
	sorted := append([]requirement(nil), entries...)
	sort.SliceStable(sorted, func(i, j int) bool { return sorted[i].normal < sorted[j].normal })
	deduped := sorted[:0]
	seen := map[string]bool{}
	for _, entry := range sorted {
		if seen[entry.normal] {
			continue
		}
		seen[entry.normal] = true
		deduped = append(deduped, entry)
	}
	return deduped
}

func addPackage(resources *[]superec.Resource, seen map[string]bool, entry requirement, version string) string {
	packageID := superec.StableID("package", "pypi", entry.normal, version)
	key := entry.normal + "@" + version
	if !seen[key] {
		seen[key] = true
		purl := "pkg:pypi/" + entry.normal
		if version != "" {
			purl += "@" + version
		}
		resource := superec.Resource{
			ID: packageID, Kind: "package", Name: entry.name, Ecosystem: "pypi",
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

// parseRequirements parses the pip requirements format: comments,
// backslash continuations, dash options, environment markers, per-line
// --hash options, direct references, and PEP 508 names with specifiers.
func parseRequirements(content string) ([]requirement, fileStats) {
	entries := []requirement{}
	stats := fileStats{}
	lines := strings.Split(content, "\n")
	for index := 0; index < len(lines); index++ {
		line := strings.TrimSpace(lines[index])
		for strings.HasSuffix(line, "\\") && index+1 < len(lines) {
			index++
			line = strings.TrimSpace(strings.TrimSuffix(line, "\\")) + " " + strings.TrimSpace(lines[index])
		}
		if cut := strings.Index(line, " #"); cut >= 0 {
			line = strings.TrimSpace(line[:cut])
		}
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "-") {
			switch {
			case strings.HasPrefix(line, "-r") || strings.HasPrefix(line, "-c") ||
				strings.HasPrefix(line, "--requirement") || strings.HasPrefix(line, "--constraint"):
				stats.includes++
			case strings.HasPrefix(line, "-e") || strings.HasPrefix(line, "--editable"):
				stats.editables++
			default:
				stats.options++
			}
			continue
		}
		if strings.Contains(line, "://") && !strings.Contains(line, "@") {
			stats.urls++
			continue
		}
		entry, ok := parseRequirementLine(line)
		if !ok {
			stats.invalid++
			continue
		}
		entries = append(entries, entry)
	}
	return entries, stats
}

func parseRequirementLine(line string) (requirement, bool) {
	entry := requirement{}
	if cut := strings.Index(line, ";"); cut >= 0 {
		entry.marker = true
		line = strings.TrimSpace(line[:cut])
	}
	fields := strings.Fields(line)
	if len(fields) == 0 {
		return entry, false
	}
	rest := []string{}
	specifier := fields[0]
	for _, field := range fields[1:] {
		if strings.HasPrefix(field, "--hash=") {
			entry.hashes++
			continue
		}
		rest = append(rest, field)
	}
	if len(rest) >= 2 && rest[0] == "@" {
		entry.directURL = true
	} else if len(rest) > 0 {
		return entry, false
	}
	name := specifier
	for cut, character := range specifier {
		if strings.ContainsRune("=<>!~", character) {
			name = specifier[:cut]
			entry.spec = specifier[cut:]
			break
		}
	}
	if bracket := strings.Index(name, "["); bracket >= 0 {
		if !strings.HasSuffix(name, "]") {
			return entry, false
		}
		name = name[:bracket]
	}
	if !isProjectName(name) {
		return entry, false
	}
	entry.name = name
	entry.normal = normalizeName(name)
	if strings.HasPrefix(entry.spec, "==") && !strings.ContainsAny(entry.spec, ",*") {
		version := strings.TrimSpace(strings.TrimPrefix(entry.spec, "=="))
		if version != "" && !strings.HasPrefix(version, "=") {
			entry.exact = version
		}
	}
	return entry, true
}

// normalizeName applies PEP 503: lowercase with runs of dots, hyphens, and
// underscores collapsed to single hyphens.
func normalizeName(name string) string {
	var output strings.Builder
	output.Grow(len(name))
	pendingDash := false
	for _, character := range strings.ToLower(name) {
		if character == '-' || character == '_' || character == '.' {
			pendingDash = true
			continue
		}
		if pendingDash && output.Len() > 0 {
			output.WriteByte('-')
		}
		pendingDash = false
		output.WriteRune(character)
	}
	return output.String()
}

// isProjectName accepts PEP 508 project names.
func isProjectName(name string) bool {
	if name == "" || len(name) > 200 {
		return false
	}
	for index, current := range name {
		alphanumeric := (current >= 'a' && current <= 'z') || (current >= 'A' && current <= 'Z') ||
			(current >= '0' && current <= '9')
		if alphanumeric {
			continue
		}
		interior := index > 0 && index < len(name)-1
		if interior && (current == '-' || current == '_' || current == '.') {
			continue
		}
		return false
	}
	return true
}

func appendBounded(list []string, addition string, limit int) []string {
	if len(list) >= limit {
		return list
	}
	return append(list, addition)
}

func boundedRead(path, label string) ([]byte, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, fmt.Errorf("pypi export: read %s: %w", label, err)
	}
	if info.Size() > maxFileBytes {
		return nil, fmt.Errorf("pypi export: %s exceeds %d-byte limit", label, maxFileBytes)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("pypi export: read %s: %w", label, err)
	}
	return data, nil
}
