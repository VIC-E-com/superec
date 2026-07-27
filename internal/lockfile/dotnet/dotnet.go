// Package dotnet exports a .NET workspace into a SUPEREC system-map document.
// It is deliberately static: the exporter reads project files, central
// package management props, packages.lock.json, and global.json — never
// executing MSBuild — and keeps declaration, central policy, property
// resolution, and lock resolution as separate claims with their own evidence
// and confidence. Chains it cannot prove statically stay expressions with
// constrained confidence plus coverage findings, exactly as the
// specification's dependency-provenance section requires. Static
// approximations are documented in docs/dotnet-export.md.
package dotnet

import (
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"time"

	superec "github.com/VIC-E-com/superec"
)

const (
	// maxFileBytes bounds project, props, and configuration inputs.
	maxFileBytes = 1 << 20
	// maxLockBytes bounds a packages.lock.json input.
	maxLockBytes = superec.MaxDocumentBytes
	// maxWalkEntries bounds directory traversal before failing closed.
	maxWalkEntries = 200000
	// maxProjects bounds the number of project files one export represents.
	maxProjects = 4096
	// maxListed bounds sample lists inside coverage findings.
	maxListed = 32
)

// skippedDirectories are never traversed: build outputs and tool caches
// contain no declarations and can be arbitrarily large.
var skippedDirectories = map[string]bool{
	"bin": true, "obj": true, ".git": true, ".vs": true,
	"node_modules": true, "packages": true, "artifacts": true,
}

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

// msbuildFile is the tolerated subset of an MSBuild XML file (projects and
// props files share the shape). encoding/xml performs no DTD or external
// entity processing, so hostile documents cannot reach the filesystem.
type msbuildFile struct {
	XMLName        xml.Name `xml:"Project"`
	PropertyGroups []struct {
		Condition  string `xml:"Condition,attr"`
		Properties []struct {
			XMLName xml.Name
			Value   string `xml:",chardata"`
		} `xml:",any"`
	} `xml:"PropertyGroup"`
	ItemGroups []struct {
		Condition         string             `xml:"Condition,attr"`
		PackageReferences []packageReference `xml:"PackageReference"`
		PackageVersions   []packageReference `xml:"PackageVersion"`
		ProjectReferences []struct {
			Include string `xml:"Include,attr"`
		} `xml:"ProjectReference"`
	} `xml:"ItemGroup"`
	Imports []struct {
		Project string `xml:"Project,attr"`
	} `xml:"Import"`
}

type packageReference struct {
	Include         string `xml:"Include,attr"`
	Update          string `xml:"Update,attr"`
	VersionAttr     string `xml:"Version,attr"`
	VersionChild    string `xml:"Version"`
	VersionOverride string `xml:"VersionOverride,attr"`
	Condition       string `xml:"Condition,attr"`
}

func (reference packageReference) name() string {
	if reference.Include != "" {
		return reference.Include
	}
	return reference.Update
}

func (reference packageReference) version() string {
	if reference.VersionAttr != "" {
		return reference.VersionAttr
	}
	return strings.TrimSpace(reference.VersionChild)
}

// parsedFile is one parsed MSBuild file with its extracted facts.
type parsedFile struct {
	relPath         string
	properties      map[string]string
	packageVersions map[string]packageReference
	packageRefs     []packageReference
	projectRefs     []string
	conditional     int
	imports         int
}

// lockFile is the tolerated subset of packages.lock.json.
type lockFile struct {
	Version      int `json:"version"`
	Dependencies map[string]map[string]struct {
		Type        string `json:"type"`
		Requested   string `json:"requested"`
		Resolved    string `json:"resolved"`
		ContentHash string `json:"contentHash"`
	} `json:"dependencies"`
}

// discovery is the bounded, sorted result of walking the workspace.
type discovery struct {
	projects       []string
	packagesProps  map[string]string // directory -> rel path
	buildProps     map[string]string
	versionsProps  map[string]string
	globalJSON     bool
	nugetConfig    bool
	packagesConfig int
}

// globalJSON is the tolerated subset of global.json.
type globalJSON struct {
	SDK struct {
		Version     string `json:"version"`
		RollForward string `json:"rollForward"`
	} `json:"sdk"`
}

// Export reads a .NET workspace rooted at dir and builds a validated SUPEREC
// document. It never executes MSBuild, NuGet, or the dotnet CLI.
func Export(dir string, options Options) (*superec.Document, error) {
	if options.CreatedAt.IsZero() {
		return nil, errors.New("dotnet export: creation time is required")
	}
	if options.Generator.Name == "" || options.Generator.Version == "" {
		return nil, errors.New("dotnet export: generator name and version are required")
	}
	info, err := os.Stat(dir)
	if err != nil {
		return nil, fmt.Errorf("dotnet export: %w", err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("dotnet export: %q is not a directory", dir)
	}
	found, err := discover(dir)
	if err != nil {
		return nil, err
	}
	builder := newBuilder(dir, found)
	if err := builder.run(); err != nil {
		return nil, err
	}
	rootName := workspaceName(dir)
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
		Resources:     builder.resources,
		Relationships: builder.relationships,
		Findings:      builder.findings(),
	}, superec.BuildOptions{
		CreatedAt: options.CreatedAt,
		Generator: options.Generator,
	})
}

// workspaceName derives a stable display name from the export root.
func workspaceName(dir string) string {
	rootName := strings.TrimSpace(filepath.Base(filepath.Clean(dir)))
	if rootName == "" || rootName == "." || rootName == string(filepath.Separator) {
		return "dotnet-workspace"
	}
	return rootName
}

func discover(root string) (*discovery, error) {
	return discoverBounded(root, maxWalkEntries, maxProjects)
}

func discoverBounded(root string, entryLimit, projectLimit int) (*discovery, error) {
	found := &discovery{
		packagesProps: map[string]string{},
		buildProps:    map[string]string{},
		versionsProps: map[string]string{},
	}
	entries := 0
	err := filepath.WalkDir(root, func(fullPath string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return fmt.Errorf("walk %s: %w", fullPath, walkErr)
		}
		entries++
		if entries > entryLimit {
			return fmt.Errorf("workspace exceeds %d directory entries", entryLimit)
		}
		if entry.IsDir() {
			if fullPath != root && skippedDirectories[strings.ToLower(entry.Name())] {
				return filepath.SkipDir
			}
			return nil
		}
		// Rel cannot fail here: WalkDir only yields descendants of root.
		rel, _ := filepath.Rel(root, fullPath)
		rel = filepath.ToSlash(rel)
		directory := path.Dir(rel)
		if directory == "." {
			directory = ""
		}
		switch strings.ToLower(entry.Name()) {
		case "directory.packages.props":
			found.packagesProps[directory] = rel
		case "directory.build.props":
			found.buildProps[directory] = rel
		case "versions.props":
			found.versionsProps[directory] = rel
		case "global.json":
			if directory == "" {
				found.globalJSON = true
			}
		case "nuget.config":
			found.nugetConfig = true
		case "packages.config":
			found.packagesConfig++
		default:
			lowered := strings.ToLower(entry.Name())
			if strings.HasSuffix(lowered, ".csproj") || strings.HasSuffix(lowered, ".fsproj") ||
				strings.HasSuffix(lowered, ".vbproj") {
				found.projects = append(found.projects, rel)
			}
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("dotnet export: %w", err)
	}
	if len(found.projects) == 0 {
		return nil, errors.New("dotnet export: no project files found under the root")
	}
	if len(found.projects) > projectLimit {
		return nil, fmt.Errorf("dotnet export: project count exceeds %d", projectLimit)
	}
	sort.Strings(found.projects)
	return found, nil
}

// builder accumulates graph facts and coverage accounting for one export.
type builder struct {
	root  string
	found *discovery

	resources     []superec.Resource
	relationships []superec.Relationship

	repositoryID string
	unitIDs      map[string]string // project rel path -> resource ID
	packageIDs   map[string]bool   // package dedupe by lower(name)@version
	parsedProps  map[string]*parsedFile

	conditional    int
	customImports  int
	invalidNames   int
	unresolvedRefs int
	unresolved     []string // "project package expression" samples
	unlocked       []string
	projectsNoLock int
	lockProjects   int
	tfmDivergent   []string
}

func newBuilder(root string, found *discovery) *builder {
	return &builder{
		root:        root,
		found:       found,
		unitIDs:     map[string]string{},
		packageIDs:  map[string]bool{},
		parsedProps: map[string]*parsedFile{},
	}
}

func (state *builder) run() error {
	repositoryName := filepath.Base(filepath.Clean(state.root))
	state.repositoryID = superec.StableID("repository", "", repositoryName, "")
	state.resources = append(state.resources, superec.Resource{
		ID: state.repositoryID, Kind: "repository", Name: repositoryName,
		Identifiers: []superec.Identifier{}, Attributes: map[string]string{"ecosystem": "nuget"},
	})
	// Pre-register every discovered project's unit ID so a ProjectReference
	// processed before its target can never mint a colliding stub resource.
	for _, projectRel := range state.found.projects {
		state.unitIDs[projectRel] = superec.StableID("build-unit", "dotnet", projectRel, "")
	}
	if err := state.addToolchain(); err != nil {
		return err
	}
	for _, group := range []map[string]string{state.found.packagesProps, state.found.buildProps, state.found.versionsProps} {
		paths := make([]string, 0, len(group))
		for _, rel := range group {
			paths = append(paths, rel)
		}
		sort.Strings(paths)
		for _, rel := range paths {
			parsed, err := state.parseMSBuild(rel)
			if err != nil {
				return err
			}
			state.parsedProps[rel] = parsed
		}
	}
	for _, projectRel := range state.found.projects {
		if err := state.addProject(projectRel); err != nil {
			return err
		}
	}
	return nil
}

func (state *builder) addToolchain() error {
	if !state.found.globalJSON {
		return nil
	}
	data, err := boundedRead(filepath.Join(state.root, "global.json"), maxFileBytes, "global.json")
	if err != nil {
		return err
	}
	var parsed globalJSON
	if err := json.Unmarshal(data, &parsed); err != nil {
		return fmt.Errorf("dotnet export: global.json is invalid JSON: %w", err)
	}
	version := strings.TrimSpace(parsed.SDK.Version)
	if version == "" {
		return nil
	}
	toolchainID := superec.StableID("toolchain", "dotnet", "dotnet-sdk", version)
	state.resources = append(state.resources, superec.Resource{
		ID: toolchainID, Kind: "toolchain", Name: "dotnet-sdk", Version: version,
		Ecosystem: "dotnet", Identifiers: []superec.Identifier{}, Attributes: map[string]string{},
	})
	attributes := map[string]string{"constraint": version}
	if parsed.SDK.RollForward != "" {
		attributes["roll-forward"] = parsed.SDK.RollForward
	}
	state.relationships = append(state.relationships, superec.Relationship{
		From: state.repositoryID, To: toolchainID, Type: "depends-on", State: "declared",
		Scope:      "language",
		Attributes: attributes,
		Evidence:   []superec.Evidence{{Source: "global.json", Confidence: "high", Kind: "source-manifest"}},
	})
	return nil
}

func (state *builder) parseMSBuild(rel string) (*parsedFile, error) {
	data, err := boundedRead(filepath.Join(state.root, filepath.FromSlash(rel)), maxFileBytes, rel)
	if err != nil {
		return nil, err
	}
	var parsed msbuildFile
	if err := xml.Unmarshal(data, &parsed); err != nil {
		return nil, fmt.Errorf("dotnet export: %s is invalid XML: %w", rel, err)
	}
	file := &parsedFile{
		relPath:         rel,
		properties:      map[string]string{},
		packageVersions: map[string]packageReference{},
	}
	for _, group := range parsed.PropertyGroups {
		if strings.TrimSpace(group.Condition) != "" {
			file.conditional++
		}
		for _, property := range group.Properties {
			file.properties[property.XMLName.Local] = strings.TrimSpace(property.Value)
		}
	}
	for _, group := range parsed.ItemGroups {
		grouped := strings.TrimSpace(group.Condition) != ""
		if grouped {
			file.conditional++
		}
		for _, item := range group.PackageVersions {
			if name := strings.TrimSpace(item.name()); name != "" {
				file.packageVersions[strings.ToLower(name)] = item
			}
		}
		for _, item := range group.PackageReferences {
			if grouped && item.Condition == "" {
				item.Condition = group.Condition
			}
			file.packageRefs = append(file.packageRefs, item)
		}
		for _, item := range group.ProjectReferences {
			if include := strings.TrimSpace(item.Include); include != "" {
				file.projectRefs = append(file.projectRefs, include)
			}
		}
	}
	file.imports = len(parsed.Imports)
	return file, nil
}

// nearestAncestor returns the rel path of the closest governing file for a
// project directory, walking from the project's directory up to the root.
func nearestAncestor(files map[string]string, projectDirectory string) string {
	directory := projectDirectory
	for {
		if rel, exists := files[directory]; exists {
			return rel
		}
		if directory == "" {
			return ""
		}
		parent := path.Dir(directory)
		if parent == "." || parent == directory {
			parent = ""
		}
		directory = parent
	}
}

// propertyChain lists the parsed files consulted for $(Property) resolution,
// nearest first: the project itself, Directory.Build.props, Versions.props,
// then the governing Directory.Packages.props.
func (state *builder) propertyChain(project *parsedFile, projectDirectory string) []*parsedFile {
	chain := []*parsedFile{project}
	for _, group := range []map[string]string{state.found.buildProps, state.found.versionsProps, state.found.packagesProps} {
		if rel := nearestAncestor(group, projectDirectory); rel != "" {
			if parsed, exists := state.parsedProps[rel]; exists {
				chain = append(chain, parsed)
			}
		}
	}
	return chain
}

// resolveVersion turns a version expression into a claim: the effective
// constraint, the props file that supplied it (when property-resolved), the
// evidence confidence, and whether the chain was statically provable.
// Resolution is single-hop by design — nested indirection is exactly what a
// static reader must not pretend to evaluate.
func resolveVersion(expression string, chain []*parsedFile) (constraint, sourceRel, confidence string, resolved bool) {
	expression = strings.TrimSpace(expression)
	if expression == "" {
		return "", "", "low", false
	}
	if !strings.Contains(expression, "$(") {
		return expression, "", "high", true
	}
	if strings.HasPrefix(expression, "$(") && strings.HasSuffix(expression, ")") {
		property := expression[2 : len(expression)-1]
		if property != "" && !strings.Contains(property, "$(") {
			for _, file := range chain {
				value := strings.TrimSpace(file.properties[property])
				if value == "" {
					continue
				}
				if strings.Contains(value, "$(") {
					return expression, "", "low", false
				}
				return value, file.relPath, "medium", true
			}
		}
	}
	return expression, "", "low", false
}

func (state *builder) addProject(projectRel string) error {
	project, err := state.parseMSBuild(projectRel)
	if err != nil {
		return err
	}
	state.conditional += project.conditional
	state.customImports += project.imports
	projectDirectory := path.Dir(projectRel)
	if projectDirectory == "." {
		projectDirectory = ""
	}
	stem := strings.TrimSuffix(path.Base(projectRel), path.Ext(projectRel))
	unitID := state.unitIDs[projectRel]
	attributes := map[string]string{"path": projectRel}
	if tfm := project.properties["TargetFramework"]; tfm != "" {
		attributes["target-framework"] = tfm
	}
	if tfms := project.properties["TargetFrameworks"]; tfms != "" {
		attributes["target-frameworks"] = tfms
	}
	governingRel := nearestAncestor(state.found.packagesProps, projectDirectory)
	centrallyManaged := governingRel != "" &&
		!strings.EqualFold(project.properties["ManagePackageVersionsCentrally"], "false")
	attributes["central-package-management"] = fmt.Sprintf("%t", centrallyManaged)
	state.resources = append(state.resources, superec.Resource{
		ID: unitID, Kind: "build-unit", Name: stem,
		Identifiers: []superec.Identifier{}, Attributes: attributes,
	})
	projectEvidence := []superec.Evidence{{Source: projectRel, Confidence: "high", Kind: "source-manifest"}}
	state.relationships = append(state.relationships, superec.Relationship{
		From: state.repositoryID, To: unitID, Type: "contains", State: "declared",
		Attributes: map[string]string{}, Evidence: projectEvidence,
	})
	state.addProjectReferences(project, projectRel, projectDirectory, unitID, projectEvidence)

	chain := state.propertyChain(project, projectDirectory)
	var governing *parsedFile
	if centrallyManaged {
		governing = state.parsedProps[governingRel]
	}
	lock, lockRel, err := state.readLock(projectDirectory)
	if err != nil {
		return err
	}
	direct, transitive, divergent := flattenLock(lock)
	state.tfmDivergent = appendBounded(state.tfmDivergent, divergent, maxListed)
	if lock != nil {
		state.lockProjects++
	} else if len(project.packageRefs) > 0 {
		state.projectsNoLock++
	}

	declaredNames := map[string]bool{}
	for _, reference := range project.packageRefs {
		name := strings.TrimSpace(reference.name())
		if !isPackageID(name) {
			state.invalidNames++
			continue
		}
		key := strings.ToLower(name)
		declaredNames[key] = true
		constraint, sourceRel, confidence, resolvedStatically, central :=
			state.resolveReference(reference, governing, governingRel, chain)
		if !resolvedStatically {
			state.unresolvedRefs++
			state.unresolved = appendBounded(state.unresolved,
				[]string{projectRel + " " + name + " " + constraint}, maxListed)
		}
		edgeAttributes := map[string]string{}
		if constraint != "" {
			edgeAttributes["constraint"] = constraint
		}
		for attribute, value := range central {
			edgeAttributes[attribute] = value
		}
		if strings.TrimSpace(reference.Condition) != "" {
			edgeAttributes["conditional"] = "true"
			state.conditional++
		}
		evidence := append([]superec.Evidence(nil), superec.Evidence{
			Source: projectRel, Confidence: confidence, Kind: "source-manifest",
		})
		if sourceRel != "" {
			evidence = append(evidence, superec.Evidence{
				Source: sourceRel, Confidence: confidence, Kind: "central-version",
			})
		}
		version := ""
		edgeState := "declared"
		if entry, locked := direct[key]; locked {
			version = entry.resolved
			edgeState = "resolved"
			edgeAttributes["pinned-version"] = entry.resolved
			edgeAttributes["resolution"] = "lock"
			evidence = append(evidence, superec.Evidence{
				Source: lockRel, Confidence: "high", Kind: "lockfile",
			})
		} else if lock != nil {
			state.unlocked = appendBounded(state.unlocked, []string{projectRel + " " + name}, maxListed)
		}
		packageID := state.addPackage(name, version, direct[key].contentHash)
		state.relationships = append(state.relationships, superec.Relationship{
			From: unitID, To: packageID, Type: "depends-on", State: edgeState,
			Scope:      "runtime",
			Attributes: edgeAttributes,
			Evidence:   evidence,
		})
	}

	transitiveNames := make([]string, 0, len(transitive))
	for key := range transitive {
		if !declaredNames[key] {
			transitiveNames = append(transitiveNames, key)
		}
	}
	sort.Strings(transitiveNames)
	for _, key := range transitiveNames {
		entry := transitive[key]
		attributes := map[string]string{
			"pinned-version": entry.resolved,
			"resolution":     "lock",
			"indirect":       "true",
		}
		if entry.central {
			attributes["central-transitive"] = "true"
		}
		packageID := state.addPackage(entry.name, entry.resolved, entry.contentHash)
		state.relationships = append(state.relationships, superec.Relationship{
			From: unitID, To: packageID, Type: "depends-on", State: "inherited",
			Scope:      "runtime",
			Attributes: attributes,
			Evidence: []superec.Evidence{
				{Source: projectRel, Confidence: "high", Kind: "source-manifest"},
				{Source: lockRel, Confidence: "high", Kind: "lockfile"},
			},
		})
	}
	return nil
}

// resolveReference produces the constraint claim for one PackageReference,
// consulting central package management and the property chain.
func (state *builder) resolveReference(
	reference packageReference, governing *parsedFile, governingRel string, chain []*parsedFile,
) (constraint, sourceRel, confidence string, resolved bool, central map[string]string) {
	central = map[string]string{}
	if override := strings.TrimSpace(reference.VersionOverride); override != "" && governing != nil {
		central["central-policy"] = governingRel
		central["central-override"] = "true"
		constraint, sourceRel, confidence, resolved = resolveVersion(override, chain)
		if sourceRel == "" {
			sourceRel = governingRel
		}
		return constraint, sourceRel, confidence, resolved, central
	}
	if expression := reference.version(); expression != "" {
		constraint, sourceRel, confidence, resolved = resolveVersion(expression, chain)
		return constraint, sourceRel, confidence, resolved, central
	}
	if governing != nil {
		entry, exists := governing.packageVersions[strings.ToLower(strings.TrimSpace(reference.name()))]
		if exists {
			central["central-policy"] = governingRel
			constraint, sourceRel, confidence, resolved = resolveVersion(entry.version(), chain)
			if sourceRel == "" {
				sourceRel = governingRel
			}
			return constraint, sourceRel, confidence, resolved, central
		}
		central["central-policy"] = governingRel
		return "", governingRel, "low", false, central
	}
	return "", "", "low", false, central
}

func (state *builder) addProjectReferences(
	project *parsedFile, projectRel, projectDirectory, unitID string, evidence []superec.Evidence,
) {
	for _, include := range project.projectRefs {
		normalized := path.Clean(path.Join(projectDirectory, filepath.ToSlash(include)))
		if strings.HasPrefix(normalized, "../") || normalized == ".." {
			state.unresolvedRefs++
			state.unresolved = appendBounded(state.unresolved,
				[]string{projectRel + " project-reference " + include}, maxListed)
			continue
		}
		targetID, exists := state.unitIDs[normalized]
		if !exists {
			targetID = superec.StableID("build-unit", "dotnet", normalized, "")
			state.unitIDs[normalized] = targetID
			stem := strings.TrimSuffix(path.Base(normalized), path.Ext(normalized))
			state.resources = append(state.resources, superec.Resource{
				ID: targetID, Kind: "build-unit", Name: stem,
				Identifiers: []superec.Identifier{},
				Attributes:  map[string]string{"path": normalized},
			})
		}
		state.relationships = append(state.relationships, superec.Relationship{
			From: unitID, To: targetID, Type: "depends-on", State: "declared",
			Scope:      "project",
			Attributes: map[string]string{},
			Evidence:   evidence,
		})
	}
}

type lockEntry struct {
	name        string
	resolved    string
	contentHash string
	central     bool
}

func (state *builder) readLock(projectDirectory string) (*lockFile, string, error) {
	lockRel := path.Join(projectDirectory, "packages.lock.json")
	if projectDirectory == "" {
		lockRel = "packages.lock.json"
	}
	fullPath := filepath.Join(state.root, filepath.FromSlash(lockRel))
	data, err := boundedRead(fullPath, maxLockBytes, lockRel)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, "", nil
		}
		return nil, "", err
	}
	var parsed lockFile
	if err := json.Unmarshal(data, &parsed); err != nil {
		return nil, "", fmt.Errorf("dotnet export: %s is invalid JSON: %w", lockRel, err)
	}
	return &parsed, lockRel, nil
}

// flattenLock merges per-framework lock entries deterministically: the first
// sorted framework wins per package, and packages whose resolved versions
// diverge across frameworks are reported instead of silently collapsed.
func flattenLock(lock *lockFile) (direct, transitive map[string]lockEntry, divergent []string) {
	direct = map[string]lockEntry{}
	transitive = map[string]lockEntry{}
	if lock == nil {
		return direct, transitive, nil
	}
	frameworks := make([]string, 0, len(lock.Dependencies))
	for framework := range lock.Dependencies {
		frameworks = append(frameworks, framework)
	}
	sort.Strings(frameworks)
	seenVersions := map[string]string{}
	for _, framework := range frameworks {
		names := make([]string, 0, len(lock.Dependencies[framework]))
		for name := range lock.Dependencies[framework] {
			names = append(names, name)
		}
		sort.Strings(names)
		for _, name := range names {
			entry := lock.Dependencies[framework][name]
			if !isPackageID(name) || strings.TrimSpace(entry.Resolved) == "" {
				continue
			}
			key := strings.ToLower(name)
			if previous, seen := seenVersions[key]; seen {
				if previous != entry.Resolved {
					divergent = append(divergent, name+" "+previous+"/"+entry.Resolved)
				}
				continue
			}
			seenVersions[key] = entry.Resolved
			flattened := lockEntry{
				name: name, resolved: entry.Resolved,
				contentHash: entry.ContentHash,
				central:     strings.EqualFold(entry.Type, "CentralTransitive"),
			}
			switch strings.ToLower(entry.Type) {
			case "direct":
				direct[key] = flattened
			case "project":
				// Project-type lock entries are project references, already
				// represented through ProjectReference edges.
			default:
				// Transitive, CentralTransitive, and any future type stay
				// represented rather than silently dropped.
				transitive[key] = flattened
			}
		}
	}
	return direct, transitive, divergent
}

func (state *builder) addPackage(name, version, contentHash string) string {
	packageID := superec.StableID("package", "nuget", strings.ToLower(name), version)
	key := strings.ToLower(name) + "@" + version
	if !state.packageIDs[key] {
		state.packageIDs[key] = true
		attributes := map[string]string{}
		if contentHash != "" {
			attributes["content-hash"] = contentHash
		}
		purl := "pkg:nuget/" + name
		if version != "" {
			purl += "@" + version
		}
		resource := superec.Resource{
			ID: packageID, Kind: "package", Name: name, Ecosystem: "nuget",
			Identifiers: []superec.Identifier{{Type: "purl", Value: purl}},
			Attributes:  attributes,
		}
		if version != "" {
			resource.Version = version
		}
		state.resources = append(state.resources, resource)
	}
	return packageID
}

func (state *builder) findings() []superec.Finding {
	findings := []superec.Finding{}
	if state.unresolvedRefs > 0 {
		findings = append(findings, superec.Finding{
			ID: "finding:dotnet:unresolved-versions", Category: "unresolved-version",
			Severity: "medium", Status: "open", Confidence: "high",
			Title: "Version expressions could not be resolved statically",
			Description: "Some versions are MSBuild expressions or references this static reader " +
				"cannot prove without executing MSBuild; the raw expressions are preserved as " +
				"constraints with low-confidence evidence.",
			Subjects: []string{state.repositoryID},
			Evidence: []superec.Evidence{},
			Attributes: map[string]string{
				"count":   fmt.Sprintf("%d", state.unresolvedRefs),
				"samples": strings.Join(state.unresolved, ","),
			},
			Remediation: "Pin the versions as literals, or accept the constrained confidence.",
		})
	}
	if len(state.unlocked) > 0 || state.projectsNoLock > 0 {
		attributes := map[string]string{}
		if len(state.unlocked) > 0 {
			attributes["declared-but-unlocked"] = strings.Join(state.unlocked, ",")
		}
		if state.projectsNoLock > 0 {
			attributes["projects-without-lock"] = fmt.Sprintf("%d", state.projectsNoLock)
		}
		findings = append(findings, superec.Finding{
			ID: "finding:dotnet:missing-lock-coverage", Category: "missing-lock-coverage",
			Severity: "info", Status: "open", Confidence: "high",
			Title: "Declared dependencies are not fully covered by packages.lock.json",
			Description: "Some projects have no lock file, or declare references their lock file " +
				"does not resolve; declared and resolved claims diverge accordingly.",
			Subjects:    []string{state.repositoryID},
			Evidence:    []superec.Evidence{},
			Attributes:  attributes,
			Remediation: "Enable RestorePackagesWithLockFile and commit regenerated lock files.",
		})
	}
	if len(state.tfmDivergent) > 0 {
		findings = append(findings, superec.Finding{
			ID: "finding:dotnet:framework-divergent-resolutions", Category: "dependency-conflict",
			Severity: "info", Status: "open", Confidence: "high",
			Title: "Packages resolve to different versions across target frameworks",
			Description: "The lock file pins different versions of the same package for different " +
				"target frameworks; the first sorted framework's pin is represented.",
			Subjects:    []string{state.repositoryID},
			Evidence:    []superec.Evidence{},
			Attributes:  map[string]string{"samples": strings.Join(state.tfmDivergent, ",")},
			Remediation: "Review the divergent pins if a single version is intended.",
		})
	}
	features := []string{}
	if state.conditional > 0 {
		features = append(features, fmt.Sprintf("conditional-msbuild-content:%d", state.conditional))
	}
	if state.customImports > 0 {
		features = append(features, fmt.Sprintf("custom-imports:%d", state.customImports))
	}
	if state.found.nugetConfig {
		features = append(features, "nuget-config")
	}
	if state.found.packagesConfig > 0 {
		features = append(features, fmt.Sprintf("legacy-packages-config:%d", state.found.packagesConfig))
	}
	if state.invalidNames > 0 {
		features = append(features, fmt.Sprintf("invalid-package-ids:%d", state.invalidNames))
	}
	if len(features) > 0 {
		findings = append(findings, superec.Finding{
			ID: "finding:dotnet:unrepresented-features", Category: "unsupported-format",
			Severity: "info", Status: "open", Confidence: "high",
			Title: "MSBuild features are not represented in this export",
			Description: "The exporter is static and does not evaluate conditions, custom imports, " +
				"NuGet source configuration, or legacy packages.config; consumers needing those " +
				"semantics must inspect the files directly. Conditional items are represented " +
				"and marked, not evaluated.",
			Subjects:    []string{state.repositoryID},
			Evidence:    []superec.Evidence{},
			Attributes:  map[string]string{"features": strings.Join(features, ",")},
			Remediation: "Review the listed features and export their semantics with a build-aware tool.",
		})
	}
	return findings
}

func appendBounded(list, additions []string, limit int) []string {
	for _, addition := range additions {
		if len(list) >= limit {
			return list
		}
		list = append(list, addition)
	}
	return list
}

func boundedRead(path string, limit int, label string) ([]byte, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, fmt.Errorf("dotnet export: read %s: %w", label, err)
	}
	if info.Size() > int64(limit) {
		return nil, fmt.Errorf("dotnet export: %s exceeds %d-byte limit", label, limit)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("dotnet export: read %s: %w", label, err)
	}
	return data, nil
}

// isPackageID accepts NuGet package IDs: bounded length, segments of
// letters, digits, dots, hyphens, and underscores.
func isPackageID(name string) bool {
	if name == "" || len(name) > 100 {
		return false
	}
	for _, current := range name {
		if (current >= 'a' && current <= 'z') || (current >= 'A' && current <= 'Z') ||
			(current >= '0' && current <= '9') || current == '.' || current == '-' || current == '_' {
			continue
		}
		return false
	}
	return true
}
