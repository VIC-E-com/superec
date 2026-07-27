// Package golang exports a Go module's go.mod into a SUPEREC system-map
// document. It is deliberately minimal and static: the exporter reads
// go.mod (never executes Go tooling), treats every requirement version as
// MVS-resolved, cites go.mod/go.sum as evidence, and records a coverage
// finding for directives it does not represent (replace, exclude, retract).
package golang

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

// maxGoModBytes bounds a go.mod input; real files are kilobytes.
const maxGoModBytes = 1 << 20

// Requirement is one go.mod require entry.
type Requirement struct {
	Path     string
	Version  string
	Indirect bool
}

// Module is the parsed subset of go.mod the exporter represents.
type Module struct {
	Path       string
	GoVersion  string
	Toolchain  string
	Requires   []Requirement
	HasReplace bool
	HasExclude bool
	HasRetract bool
}

// Options controls the exported document's workspace envelope.
type Options struct {
	// Name is the workspace name; empty uses the module path.
	Name string
	// SuggestedRootName is the suggested checkout directory name.
	SuggestedRootName string
	// CreatedAt is the document creation time; required for determinism.
	CreatedAt time.Time
	// Generator identifies the exporter in document metadata.
	Generator superec.Generator
}

// ParseGoMod parses go.mod content with line-accurate errors. Unknown
// directives are rejected: silently skipping directives would hide claims.
func ParseGoMod(data string) (*Module, error) {
	if len(data) > maxGoModBytes {
		return nil, fmt.Errorf("go.mod exceeds %d-byte limit", maxGoModBytes)
	}
	module := &Module{}
	lines := strings.Split(data, "\n")
	inBlock := false
	for index, raw := range lines {
		lineNumber := index + 1
		line := strings.TrimSpace(raw)
		if inBlock {
			if line == ")" {
				inBlock = false
				continue
			}
			if err := module.parseRequire(line, lineNumber); err != nil {
				return nil, err
			}
			continue
		}
		if line == "" || strings.HasPrefix(line, "//") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		switch fields[0] {
		case "module":
			if len(fields) != 2 {
				return nil, fmt.Errorf("go.mod:%d: module directive takes exactly one path", lineNumber)
			}
			if err := validateModulePath(fields[1]); err != nil {
				return nil, fmt.Errorf("go.mod:%d: %v", lineNumber, err)
			}
			module.Path = fields[1]
		case "go":
			if len(fields) != 2 {
				return nil, fmt.Errorf("go.mod:%d: go directive takes exactly one version", lineNumber)
			}
			if !isGoVersion(fields[1]) {
				return nil, fmt.Errorf("go.mod:%d: invalid go version %q", lineNumber, fields[1])
			}
			module.GoVersion = fields[1]
		case "toolchain":
			if len(fields) != 2 || !strings.HasPrefix(fields[1], "go") {
				return nil, fmt.Errorf("go.mod:%d: invalid toolchain directive", lineNumber)
			}
			module.Toolchain = strings.TrimPrefix(fields[1], "go")
		case "require":
			if len(fields) == 2 && fields[1] == "(" {
				inBlock = true
				continue
			}
			if len(fields) != 3 {
				return nil, fmt.Errorf("go.mod:%d: single-line require takes path and version", lineNumber)
			}
			if err := module.addRequirement(fields[1], fields[2], false, lineNumber); err != nil {
				return nil, err
			}
		case "replace":
			module.HasReplace = true
		case "exclude":
			module.HasExclude = true
		case "retract":
			module.HasRetract = true
		case "godebug":
			// Toolchain behavior switches; no graph claim.
		default:
			return nil, fmt.Errorf("go.mod:%d: unsupported directive %q", lineNumber, fields[0])
		}
	}
	if inBlock {
		return nil, errors.New("go.mod: unterminated require block")
	}
	if module.Path == "" {
		return nil, errors.New("go.mod: module directive is required")
	}
	if module.GoVersion == "" {
		return nil, errors.New("go.mod: go directive is required")
	}
	sort.Slice(module.Requires, func(i, j int) bool { return module.Requires[i].Path < module.Requires[j].Path })
	return module, nil
}

func (module *Module) parseRequire(line string, lineNumber int) error {
	if line == "" || strings.HasPrefix(line, "//") {
		return nil
	}
	indirect := false
	content := line
	if comment := strings.Index(content, "//"); comment >= 0 {
		if strings.TrimSpace(content[comment+2:]) == "indirect" {
			indirect = true
		}
		content = content[:comment]
	}
	fields := strings.Fields(content)
	if len(fields) == 0 {
		return nil
	}
	if len(fields) != 2 {
		return fmt.Errorf("go.mod:%d: require entry takes path and version", lineNumber)
	}
	return module.addRequirement(fields[0], fields[1], indirect, lineNumber)
}

func (module *Module) addRequirement(path, version string, indirect bool, lineNumber int) error {
	if err := validateModulePath(path); err != nil {
		return fmt.Errorf("go.mod:%d: %v", lineNumber, err)
	}
	if !isModuleVersion(version) {
		return fmt.Errorf("go.mod:%d: invalid module version %q", lineNumber, version)
	}
	module.Requires = append(module.Requires, Requirement{Path: path, Version: version, Indirect: indirect})
	return nil
}

func validateModulePath(path string) error {
	if path == "" || strings.ContainsAny(path, " \t\"'") {
		return fmt.Errorf("invalid module path %q", path)
	}
	return nil
}

func isGoVersion(version string) bool {
	parts := strings.Split(version, ".")
	if len(parts) < 2 || len(parts) > 3 {
		return false
	}
	for _, part := range parts {
		if part == "" {
			return false
		}
		for _, digit := range part {
			if digit < '0' || digit > '9' {
				return false
			}
		}
	}
	return true
}

func isModuleVersion(version string) bool {
	return strings.HasPrefix(version, "v") && len(version) > 1 && !strings.ContainsAny(version, " \t\"'")
}

// Export reads dir/go.mod (and dir/go.sum when present as lock evidence) and
// builds a validated SUPEREC document. It never executes Go tooling and never
// follows module content beyond the two files.
func Export(dir string, options Options) (*superec.Document, error) {
	if options.CreatedAt.IsZero() {
		return nil, errors.New("golang export: creation time is required")
	}
	if options.Generator.Name == "" || options.Generator.Version == "" {
		return nil, errors.New("golang export: generator name and version are required")
	}
	info, err := os.Stat(dir)
	if err != nil {
		return nil, fmt.Errorf("golang export: %w", err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("golang export: %q is not a directory", dir)
	}
	goModPath := filepath.Join(dir, "go.mod")
	data, err := os.ReadFile(goModPath)
	if err != nil {
		return nil, fmt.Errorf("golang export: read go.mod: %w", err)
	}
	module, err := ParseGoMod(string(data))
	if err != nil {
		return nil, err
	}

	repositoryID := superec.StableID("repository", "", module.Path, "")
	resources := []superec.Resource{{
		ID: repositoryID, Kind: "repository", Name: module.Path,
		Identifiers: []superec.Identifier{}, Attributes: map[string]string{"module": module.Path},
	}}
	toolchainVersion := module.GoVersion
	if module.Toolchain != "" {
		toolchainVersion = module.Toolchain
	}
	toolchainID := superec.StableID("toolchain", "golang", "go", toolchainVersion)
	resources = append(resources, superec.Resource{
		ID: toolchainID, Kind: "toolchain", Name: "go", Version: toolchainVersion,
		Ecosystem: "golang", Identifiers: []superec.Identifier{}, Attributes: map[string]string{},
	})
	evidence := []superec.Evidence{{Source: "go.mod", Confidence: "high", Kind: "source-manifest"}}
	if _, err := os.Stat(filepath.Join(dir, "go.sum")); err == nil {
		evidence = append(evidence, superec.Evidence{Source: "go.sum", Confidence: "high", Kind: "lockfile"})
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("golang export: inspect go.sum: %w", err)
	}
	relationships := []superec.Relationship{{
		From: repositoryID, To: toolchainID, Type: "depends-on", State: "declared",
		Scope:      "language",
		Attributes: map[string]string{"constraint": module.GoVersion},
		Evidence:   evidence,
	}}
	for _, requirement := range module.Requires {
		packageID := superec.StableID("package", "golang", requirement.Path, requirement.Version)
		resources = append(resources, superec.Resource{
			ID: packageID, Kind: "package", Name: requirement.Path, Version: requirement.Version,
			Ecosystem: "golang",
			Identifiers: []superec.Identifier{{
				Type: "purl", Value: "pkg:golang/" + requirement.Path + "@" + requirement.Version,
			}},
			Attributes: map[string]string{},
		})
		state := "resolved"
		if requirement.Indirect {
			state = "inherited"
		}
		relationships = append(relationships, superec.Relationship{
			From: repositoryID, To: packageID, Type: "depends-on", State: state,
			Scope: "module",
			Attributes: map[string]string{
				"constraint":     requirement.Version,
				"pinned-version": requirement.Version,
				"resolution":     "lock",
				"indirect":       fmt.Sprintf("%t", requirement.Indirect),
			},
			Evidence: evidence,
		})
	}

	findings := []superec.Finding{}
	if module.HasReplace || module.HasExclude || module.HasRetract {
		directives := []string{}
		if module.HasReplace {
			directives = append(directives, "replace")
		}
		if module.HasExclude {
			directives = append(directives, "exclude")
		}
		if module.HasRetract {
			directives = append(directives, "retract")
		}
		findings = append(findings, superec.Finding{
			ID: "finding:golang:unrepresented-directives", Category: "unsupported-format",
			Severity: "info", Status: "open", Confidence: "high",
			Title: "go.mod directives are not represented in this export",
			Description: "The exporter is static and does not evaluate replace, exclude, or retract directives; " +
				"consumers needing rewrite semantics must inspect go.mod directly.",
			Subjects:    []string{repositoryID},
			Evidence:    evidence,
			Attributes:  map[string]string{"directives": strings.Join(directives, ",")},
			Remediation: "Review the listed go.mod directives and export rewrite semantics with a build-aware tool.",
		})
	}

	name := options.Name
	if name == "" {
		name = module.Path
	}
	rootName := options.SuggestedRootName
	if rootName == "" {
		rootName = module.Path[strings.LastIndex(module.Path, "/")+1:]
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
