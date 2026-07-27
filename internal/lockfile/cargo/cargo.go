// Package cargo exports a Rust crate's Cargo.toml (and Cargo.lock when
// present) into a SUPEREC system-map document. It is deliberately static: the
// exporter reads the two files through a bounded TOML-subset parser (never
// executing cargo), keeps declared requirements and lock pins as separate
// claims, refuses to guess when a lock holds several versions of one crate,
// and records coverage findings for workspaces, target-specific tables, and
// non-registry sources.
package cargo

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

// maxManifestBytes bounds a Cargo.toml input; real files are kilobytes.
const maxManifestBytes = 1 << 20

// maxLockBytes bounds a Cargo.lock input like documents are bounded.
const maxLockBytes = superec.MaxDocumentBytes

// maxListed bounds sample lists inside coverage findings.
const maxListed = 32

// Options controls the exported document's workspace envelope.
type Options struct {
	// Name is the workspace name; empty uses the crate name.
	Name string
	// SuggestedRootName is the suggested checkout directory name.
	SuggestedRootName string
	// CreatedAt is the document creation time; required for determinism.
	CreatedAt time.Time
	// Generator identifies the exporter in document metadata.
	Generator superec.Generator
}

// tomlSection is one [section] or [[section]] table with raw string values.
type tomlSection struct {
	name  string
	table map[string]string
}

// dependencySpec is one parsed manifest dependency.
type dependencySpec struct {
	crate      string // effective crate name (package rename honored)
	alias      string // manifest key when renamed, otherwise empty
	constraint string
	source     string // "git" or "path" for non-registry sources
	optional   bool
}

// lockPackage is one [[package]] entry from Cargo.lock.
type lockPackage struct {
	name     string
	version  string
	checksum string
}

// Export reads dir/Cargo.toml (and dir/Cargo.lock when present as lock
// evidence) and builds a validated SUPEREC document. It never executes cargo
// and never follows package content beyond the two files.
func Export(dir string, options Options) (*superec.Document, error) {
	if options.CreatedAt.IsZero() {
		return nil, errors.New("cargo export: creation time is required")
	}
	if options.Generator.Name == "" || options.Generator.Version == "" {
		return nil, errors.New("cargo export: generator name and version are required")
	}
	info, err := os.Stat(dir)
	if err != nil {
		return nil, fmt.Errorf("cargo export: %w", err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("cargo export: %q is not a directory", dir)
	}
	manifestData, err := boundedRead(filepath.Join(dir, "Cargo.toml"), maxManifestBytes, "Cargo.toml")
	if err != nil {
		return nil, err
	}
	manifestSections := parseTOML(string(manifestData))

	lockData, err := boundedRead(filepath.Join(dir, "Cargo.lock"), maxLockBytes, "Cargo.lock")
	hasLock := err == nil
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	locked := map[string][]lockPackage{}
	if hasLock {
		for _, section := range parseTOML(string(lockData)) {
			if section.name != "package" {
				continue
			}
			name := section.table["name"]
			version := section.table["version"]
			if !isCrateName(name) || version == "" {
				continue
			}
			locked[name] = append(locked[name], lockPackage{
				name: name, version: version, checksum: section.table["checksum"],
			})
		}
		for name := range locked {
			sort.Slice(locked[name], func(i, j int) bool { return locked[name][i].version < locked[name][j].version })
		}
	}

	crateName, crateVersion, edition, rustVersion := "", "", "", ""
	workspace := false
	targetTables := 0
	scopes := map[string][]dependencySpec{}
	complexSpecs := 0
	for _, section := range manifestSections {
		switch {
		case section.name == "package":
			crateName = section.table["name"]
			crateVersion = section.table["version"]
			edition = section.table["edition"]
			rustVersion = section.table["rust-version"]
		case section.name == "workspace":
			workspace = true
		case strings.HasPrefix(section.name, "target."):
			targetTables++
		case section.name == "dependencies" || section.name == "dev-dependencies" ||
			section.name == "build-dependencies":
			specs, complex := parseDependencyTable(section.table)
			complexSpecs += complex
			scopes[scopeToken(section.name)] = append(scopes[scopeToken(section.name)], specs...)
		default:
			scope, crate, isDotted := dottedDependency(section.name)
			if isDotted {
				spec, ok := specFromTable(crate, section.table)
				if !ok {
					complexSpecs++
					continue
				}
				scopes[scope] = append(scopes[scope], spec)
			}
		}
	}
	if crateName == "" {
		if !workspace {
			return nil, errors.New("cargo export: Cargo.toml declares no [package] name")
		}
		crateName = "cargo-workspace"
	}

	repositoryID := superec.StableID("repository", "", crateName, "")
	repository := superec.Resource{
		ID: repositoryID, Kind: "repository", Name: crateName,
		Identifiers: []superec.Identifier{}, Attributes: map[string]string{"ecosystem": "cargo"},
	}
	if crateVersion != "" {
		repository.Version = crateVersion
	}
	if edition != "" {
		repository.Attributes["edition"] = edition
	}
	resources := []superec.Resource{repository}
	manifestEvidence := []superec.Evidence{{Source: "Cargo.toml", Confidence: "high", Kind: "source-manifest"}}
	lockEvidence := append(append([]superec.Evidence(nil), manifestEvidence...),
		superec.Evidence{Source: "Cargo.lock", Confidence: "high", Kind: "lockfile"})

	relationships := []superec.Relationship{}
	if rustVersion != "" {
		toolchainID := superec.StableID("toolchain", "cargo", "rust", rustVersion)
		resources = append(resources, superec.Resource{
			ID: toolchainID, Kind: "toolchain", Name: "rust", Version: rustVersion,
			Ecosystem: "cargo", Identifiers: []superec.Identifier{}, Attributes: map[string]string{},
		})
		relationships = append(relationships, superec.Relationship{
			From: repositoryID, To: toolchainID, Type: "depends-on", State: "declared",
			Scope:      "language",
			Attributes: map[string]string{"constraint": rustVersion},
			Evidence:   manifestEvidence,
		})
	}

	seenPackages := map[string]bool{}
	directNames := map[string]bool{}
	nonRegistry := 0
	unlocked := []string{}
	ambiguous := []string{}
	for _, scope := range []string{"runtime", "dev", "build"} {
		specs := append([]dependencySpec(nil), scopes[scope]...)
		sort.SliceStable(specs, func(i, j int) bool { return specs[i].crate < specs[j].crate })
		for _, spec := range specs {
			directNames[spec.crate] = true
			attributes := map[string]string{}
			if spec.constraint != "" {
				attributes["constraint"] = spec.constraint
			}
			if spec.alias != "" {
				attributes["alias"] = spec.alias
			}
			if spec.optional {
				attributes["optional"] = "true"
			}
			if spec.source != "" {
				attributes["source"] = spec.source
				nonRegistry++
			}
			state := "declared"
			version := ""
			checksum := ""
			evidence := manifestEvidence
			switch entries := locked[spec.crate]; {
			case len(entries) == 1:
				state = "resolved"
				version = entries[0].version
				checksum = entries[0].checksum
				attributes["pinned-version"] = version
				attributes["resolution"] = "lock"
				evidence = lockEvidence
			case len(entries) > 1:
				versions := make([]string, 0, len(entries))
				for _, entry := range entries {
					versions = append(versions, entry.version)
				}
				attributes["lock-versions"] = strings.Join(versions, ",")
				ambiguous = appendBounded(ambiguous, spec.crate, maxListed)
			case hasLock:
				unlocked = appendBounded(unlocked, spec.crate, maxListed)
			}
			packageID := addPackage(&resources, seenPackages, spec.crate, version, checksum)
			relationships = append(relationships, superec.Relationship{
				From: repositoryID, To: packageID, Type: "depends-on", State: state,
				Scope: scope, Attributes: attributes, Evidence: evidence,
			})
		}
	}

	transitive := make([]string, 0, len(locked))
	for name := range locked {
		if name != crateName && !directNames[name] {
			transitive = append(transitive, name)
		}
	}
	sort.Strings(transitive)
	for _, name := range transitive {
		for _, entry := range locked[name] {
			packageID := addPackage(&resources, seenPackages, entry.name, entry.version, entry.checksum)
			relationships = append(relationships, superec.Relationship{
				From: repositoryID, To: packageID, Type: "depends-on", State: "inherited",
				Scope: "runtime",
				Attributes: map[string]string{
					"pinned-version": entry.version,
					"resolution":     "lock",
					"indirect":       "true",
				},
				Evidence: lockEvidence,
			})
		}
	}

	findings := []superec.Finding{}
	if len(unlocked) > 0 || len(ambiguous) > 0 {
		attributes := map[string]string{}
		if len(unlocked) > 0 {
			attributes["declared-but-unlocked"] = strings.Join(unlocked, ",")
		}
		if len(ambiguous) > 0 {
			attributes["ambiguous-lock-matches"] = strings.Join(ambiguous, ",")
		}
		findings = append(findings, superec.Finding{
			ID: "finding:cargo:missing-lock-coverage", Category: "missing-lock-coverage",
			Severity: "info", Status: "open", Confidence: "high",
			Title: "Declared dependencies are not uniquely pinned by Cargo.lock",
			Description: "Some declared crates are missing from Cargo.lock, or the lock holds " +
				"several versions of the same crate; rather than guessing which version a " +
				"requirement resolves to, the edge stays declared with the candidates listed.",
			Subjects:    []string{repositoryID},
			Evidence:    lockEvidence,
			Attributes:  attributes,
			Remediation: "Regenerate Cargo.lock, or accept the declared-only claims.",
		})
	}
	features := []string{}
	if workspace {
		features = append(features, "workspace")
	}
	if targetTables > 0 {
		features = append(features, fmt.Sprintf("target-specific-tables:%d", targetTables))
	}
	if nonRegistry > 0 {
		features = append(features, fmt.Sprintf("non-registry-sources:%d", nonRegistry))
	}
	if complexSpecs > 0 {
		features = append(features, fmt.Sprintf("unparsed-dependency-specs:%d", complexSpecs))
	}
	if len(features) > 0 {
		findings = append(findings, superec.Finding{
			ID: "finding:cargo:unrepresented-features", Category: "unsupported-format",
			Severity: "info", Status: "open", Confidence: "high",
			Title: "Cargo.toml features are not represented in this export",
			Description: "The exporter is static and reads the two files through a bounded TOML " +
				"subset: workspaces, target-specific dependency tables, non-registry sources, " +
				"and unparseable dependency specs are counted here instead of disappearing.",
			Subjects:    []string{repositoryID},
			Evidence:    manifestEvidence,
			Attributes:  map[string]string{"features": strings.Join(features, ",")},
			Remediation: "Export workspace members separately and review the listed features with a build-aware tool.",
		})
	}

	name := options.Name
	if name == "" {
		name = crateName
	}
	suggested := options.SuggestedRootName
	if suggested == "" {
		suggested = crateName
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

func scopeToken(section string) string {
	switch section {
	case "dev-dependencies":
		return "dev"
	case "build-dependencies":
		return "build"
	default:
		return "runtime"
	}
}

// dottedDependency recognizes [dependencies.foo]-style sections and returns
// the scope and crate key.
func dottedDependency(section string) (scope, crate string, ok bool) {
	for _, prefix := range []string{"dependencies.", "dev-dependencies.", "build-dependencies."} {
		if strings.HasPrefix(section, prefix) {
			crate = section[len(prefix):]
			if crate == "" || strings.Contains(crate, ".") {
				return "", "", false
			}
			return scopeToken(strings.TrimSuffix(prefix, ".")), crate, true
		}
	}
	return "", "", false
}

// parseDependencyTable maps one [dependencies] table into specs. Values the
// subset parser cannot interpret are counted, never silently dropped.
func parseDependencyTable(table map[string]string) ([]dependencySpec, int) {
	keys := make([]string, 0, len(table))
	for key := range table {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	specs := make([]dependencySpec, 0, len(keys))
	complex := 0
	for _, key := range keys {
		raw := table[key]
		if strings.HasPrefix(raw, "{") {
			spec, ok := specFromTable(key, parseInlineTable(raw))
			if !ok {
				complex++
				continue
			}
			specs = append(specs, spec)
			continue
		}
		if !isCrateName(key) {
			complex++
			continue
		}
		specs = append(specs, dependencySpec{crate: key, constraint: raw})
	}
	return specs, complex
}

// specFromTable builds a spec from an inline or dotted dependency table.
func specFromTable(key string, table map[string]string) (dependencySpec, bool) {
	spec := dependencySpec{crate: key, constraint: table["version"]}
	if renamed := table["package"]; renamed != "" {
		spec.alias = key
		spec.crate = renamed
	}
	if !isCrateName(spec.crate) {
		return dependencySpec{}, false
	}
	if table["optional"] == "true" {
		spec.optional = true
	}
	if _, exists := table["git"]; exists {
		spec.source = "git"
	} else if _, exists := table["path"]; exists {
		spec.source = "path"
	}
	return spec, true
}

// parseTOML parses the bounded TOML subset the two Cargo files use: table
// headers, array-of-table headers, and single-line key/value pairs with
// quoted strings, inline tables, and bracketed arrays (consumed across
// lines). It is a claims reader, not a TOML validator.
func parseTOML(content string) []tomlSection {
	sections := []tomlSection{}
	current := &tomlSection{name: "", table: map[string]string{}}
	sections = append(sections, *current)
	currentIndex := 0
	lines := strings.Split(content, "\n")
	for index := 0; index < len(lines); index++ {
		line := strings.TrimSpace(lines[index])
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "[[") && strings.HasSuffix(line, "]]") {
			sections = append(sections, tomlSection{
				name: strings.TrimSpace(line[2 : len(line)-2]), table: map[string]string{},
			})
			currentIndex = len(sections) - 1
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			sections = append(sections, tomlSection{
				name: strings.Trim(strings.TrimSpace(line[1:len(line)-1]), `"'`), table: map[string]string{},
			})
			currentIndex = len(sections) - 1
			continue
		}
		key, value, found := strings.Cut(line, "=")
		if !found {
			continue
		}
		key = strings.Trim(strings.TrimSpace(key), `"'`)
		value = strings.TrimSpace(value)
		for strings.HasPrefix(value, "[") && !strings.HasSuffix(value, "]") && index+1 < len(lines) {
			index++
			value += " " + strings.TrimSpace(lines[index])
		}
		if key == "" {
			continue
		}
		sections[currentIndex].table[key] = unquote(value)
	}
	return sections
}

// parseInlineTable splits { key = value, ... } at depth zero.
func parseInlineTable(raw string) map[string]string {
	table := map[string]string{}
	raw = strings.TrimSpace(raw)
	raw = strings.TrimPrefix(raw, "{")
	raw = strings.TrimSuffix(raw, "}")
	depth := 0
	quoted := false
	fieldStart := 0
	fields := []string{}
	for index, character := range raw {
		switch character {
		case '"':
			quoted = !quoted
		case '{', '[':
			if !quoted {
				depth++
			}
		case '}', ']':
			if !quoted {
				depth--
			}
		case ',':
			if !quoted && depth == 0 {
				fields = append(fields, raw[fieldStart:index])
				fieldStart = index + 1
			}
		}
	}
	fields = append(fields, raw[fieldStart:])
	for _, field := range fields {
		key, value, found := strings.Cut(field, "=")
		if !found {
			continue
		}
		table[strings.TrimSpace(key)] = unquote(strings.TrimSpace(value))
	}
	return table
}

func unquote(value string) string {
	if len(value) >= 2 && strings.HasPrefix(value, `"`) && strings.HasSuffix(value, `"`) {
		return value[1 : len(value)-1]
	}
	return value
}

func addPackage(resources *[]superec.Resource, seen map[string]bool, name, version, checksum string) string {
	packageID := superec.StableID("package", "cargo", name, version)
	key := name + "@" + version
	if !seen[key] {
		seen[key] = true
		attributes := map[string]string{}
		if checksum != "" {
			attributes["content-hash"] = checksum
		}
		purl := "pkg:cargo/" + name
		if version != "" {
			purl += "@" + version
		}
		resource := superec.Resource{
			ID: packageID, Kind: "package", Name: name, Ecosystem: "cargo",
			Identifiers: []superec.Identifier{{Type: "purl", Value: purl}},
			Attributes:  attributes,
		}
		if version != "" {
			resource.Version = version
		}
		*resources = append(*resources, resource)
	}
	return packageID
}

func appendBounded(list []string, addition string, limit int) []string {
	if len(list) >= limit {
		return list
	}
	return append(list, addition)
}

func boundedRead(path string, limit int, label string) ([]byte, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, fmt.Errorf("cargo export: read %s: %w", label, err)
	}
	if info.Size() > int64(limit) {
		return nil, fmt.Errorf("cargo export: %s exceeds %d-byte limit", label, limit)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("cargo export: read %s: %w", label, err)
	}
	return data, nil
}

// isCrateName accepts crates.io package names.
func isCrateName(name string) bool {
	if name == "" || len(name) > 64 {
		return false
	}
	for _, current := range name {
		if (current >= 'a' && current <= 'z') || (current >= 'A' && current <= 'Z') ||
			(current >= '0' && current <= '9') || current == '-' || current == '_' {
			continue
		}
		return false
	}
	return true
}
