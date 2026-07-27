// Package npm exports an npm workspace's package.json (and package-lock.json
// when present) into a SUPEREC system-map document. It is deliberately minimal
// and static: the exporter reads the two files (never executing npm), keeps
// declared ranges and lock-resolved versions as separate claims, and records
// coverage findings for lock drift and for manifest features it does not
// represent (workspaces, overrides, resolutions, bundled dependencies).
package npm

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	superec "github.com/VIC-E-com/superec"
)

// maxManifestBytes bounds a package.json input; real files are kilobytes.
const maxManifestBytes = 1 << 20

// maxLockBytes bounds a package-lock.json input like documents are bounded.
const maxLockBytes = superec.MaxDocumentBytes

// maxListedPackages bounds package lists inside coverage findings.
const maxListedPackages = 32

// Options controls the exported document's workspace envelope.
type Options struct {
	// Name is the workspace name; empty uses the package name.
	Name string
	// SuggestedRootName is the suggested checkout directory name.
	SuggestedRootName string
	// CreatedAt is the document creation time; required for determinism.
	CreatedAt time.Time
	// Generator identifies the exporter in document metadata.
	Generator superec.Generator
}

// manifest is the tolerated subset of package.json the exporter represents.
type manifest struct {
	Name                 string            `json:"name"`
	Version              string            `json:"version"`
	Engines              map[string]string `json:"engines"`
	Dependencies         map[string]string `json:"dependencies"`
	DevDependencies      map[string]string `json:"devDependencies"`
	PeerDependencies     map[string]string `json:"peerDependencies"`
	OptionalDependencies map[string]string `json:"optionalDependencies"`
	Workspaces           json.RawMessage   `json:"workspaces"`
	Overrides            json.RawMessage   `json:"overrides"`
	Resolutions          json.RawMessage   `json:"resolutions"`
	BundleDependencies   json.RawMessage   `json:"bundleDependencies"`
	BundledDependencies  json.RawMessage   `json:"bundledDependencies"`
}

// lockfile is the tolerated subset of package-lock.json v2/v3.
type lockfile struct {
	LockfileVersion int `json:"lockfileVersion"`
	Packages        map[string]struct {
		Version   string `json:"version"`
		Dev       bool   `json:"dev"`
		Optional  bool   `json:"optional"`
		Integrity string `json:"integrity"`
	} `json:"packages"`
}

// dependencyScope orders the manifest's dependency groups deterministically.
var dependencyScopes = []struct {
	scope string
	pick  func(parsed *manifest) map[string]string
}{
	{"runtime", func(parsed *manifest) map[string]string { return parsed.Dependencies }},
	{"dev", func(parsed *manifest) map[string]string { return parsed.DevDependencies }},
	{"peer", func(parsed *manifest) map[string]string { return parsed.PeerDependencies }},
	{"optional", func(parsed *manifest) map[string]string { return parsed.OptionalDependencies }},
}

// Export reads dir/package.json (and dir/package-lock.json when present as
// lock evidence) and builds a validated SUPEREC document. It never executes
// npm and never follows package content beyond the two files.
func Export(dir string, options Options) (*superec.Document, error) {
	if options.CreatedAt.IsZero() {
		return nil, errors.New("npm export: creation time is required")
	}
	if options.Generator.Name == "" || options.Generator.Version == "" {
		return nil, errors.New("npm export: generator name and version are required")
	}
	info, err := os.Stat(dir)
	if err != nil {
		return nil, fmt.Errorf("npm export: %w", err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("npm export: %q is not a directory", dir)
	}
	parsed, err := readManifest(filepath.Join(dir, "package.json"))
	if err != nil {
		return nil, err
	}
	lock, hasLock, err := readLockfile(filepath.Join(dir, "package-lock.json"))
	if err != nil {
		return nil, err
	}

	packageName := strings.TrimSpace(parsed.Name)
	if packageName == "" {
		packageName = "npm-workspace"
	}
	repositoryID := superec.StableID("repository", "", packageName, "")
	repository := superec.Resource{
		ID: repositoryID, Kind: "repository", Name: packageName,
		Identifiers: []superec.Identifier{}, Attributes: map[string]string{"ecosystem": "npm"},
	}
	if version := strings.TrimSpace(parsed.Version); version != "" {
		repository.Version = version
	}
	resources := []superec.Resource{repository}

	manifestEvidence := []superec.Evidence{{Source: "package.json", Confidence: "high", Kind: "source-manifest"}}
	lockEvidence := append(append([]superec.Evidence(nil), manifestEvidence...),
		superec.Evidence{Source: "package-lock.json", Confidence: "high", Kind: "lockfile"})

	relationships := []superec.Relationship{}
	if node := strings.TrimSpace(parsed.Engines["node"]); node != "" {
		toolchainID := superec.StableID("toolchain", "npm", "node", node)
		resources = append(resources, superec.Resource{
			ID: toolchainID, Kind: "toolchain", Name: "node", Version: node,
			Ecosystem: "npm", Identifiers: []superec.Identifier{}, Attributes: map[string]string{},
		})
		relationships = append(relationships, superec.Relationship{
			From: repositoryID, To: toolchainID, Type: "depends-on", State: "declared",
			Scope:      "language",
			Attributes: map[string]string{"constraint": node},
			Evidence:   manifestEvidence,
		})
	}

	locked := map[string]struct {
		version   string
		dev       bool
		optional  bool
		integrity string
	}{}
	if hasLock {
		keys := make([]string, 0, len(lock.Packages))
		for key := range lock.Packages {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		for _, key := range keys {
			entry := lock.Packages[key]
			name, ok := lockPackageName(key)
			if !ok || strings.TrimSpace(entry.Version) == "" {
				continue
			}
			if _, exists := locked[name]; exists {
				continue
			}
			locked[name] = struct {
				version   string
				dev       bool
				optional  bool
				integrity string
			}{entry.Version, entry.Dev, entry.Optional, entry.Integrity}
		}
	}

	seenPackages := map[string]bool{}
	invalidNames := 0
	unlocked := []string{}
	direct := map[string]bool{}
	for _, group := range dependencyScopes {
		names := make([]string, 0, len(group.pick(parsed)))
		for name := range group.pick(parsed) {
			names = append(names, name)
		}
		sort.Strings(names)
		for _, name := range names {
			constraint := strings.TrimSpace(group.pick(parsed)[name])
			if !isPackageName(name) {
				invalidNames++
				continue
			}
			direct[name] = true
			entry, resolved := locked[name]
			state := "declared"
			version := ""
			attributes := map[string]string{"constraint": constraint}
			evidence := manifestEvidence
			if resolved {
				state = "resolved"
				version = entry.version
				attributes["pinned-version"] = entry.version
				attributes["resolution"] = "lock"
				evidence = lockEvidence
			} else if hasLock {
				unlocked = append(unlocked, name)
			}
			packageID := addPackage(&resources, seenPackages, name, version, entry.integrity)
			relationships = append(relationships, superec.Relationship{
				From: repositoryID, To: packageID, Type: "depends-on", State: state,
				Scope:      group.scope,
				Attributes: attributes,
				Evidence:   evidence,
			})
		}
	}

	transitive := make([]string, 0, len(locked))
	for name := range locked {
		if !direct[name] {
			transitive = append(transitive, name)
		}
	}
	sort.Strings(transitive)
	for _, name := range transitive {
		entry := locked[name]
		scope := "runtime"
		if entry.dev {
			scope = "dev"
		} else if entry.optional {
			scope = "optional"
		}
		packageID := addPackage(&resources, seenPackages, name, entry.version, entry.integrity)
		relationships = append(relationships, superec.Relationship{
			From: repositoryID, To: packageID, Type: "depends-on", State: "inherited",
			Scope: scope,
			Attributes: map[string]string{
				"pinned-version": entry.version,
				"resolution":     "lock",
				"indirect":       "true",
			},
			Evidence: lockEvidence,
		})
	}

	findings := []superec.Finding{}
	if len(unlocked) > 0 {
		listed := unlocked
		if len(listed) > maxListedPackages {
			listed = listed[:maxListedPackages]
		}
		findings = append(findings, superec.Finding{
			ID: "finding:npm:declared-but-unlocked", Category: "missing-lock-coverage",
			Severity: "medium", Status: "open", Confidence: "high",
			Title: "Declared dependencies are missing from package-lock.json",
			Description: "package.json declares dependencies that package-lock.json does not resolve; " +
				"the manifest and lockfile are out of sync.",
			Subjects: []string{repositoryID},
			Evidence: lockEvidence,
			Attributes: map[string]string{
				"count":    fmt.Sprintf("%d", len(unlocked)),
				"packages": strings.Join(listed, ","),
			},
			Remediation: "Run npm install to regenerate package-lock.json and commit the result.",
		})
	}
	if coverage := unrepresentedFeatures(parsed, hasLock, lock); coverage != nil {
		coverage.Subjects = []string{repositoryID}
		coverage.Evidence = manifestEvidence
		findings = append(findings, *coverage)
	}
	if invalidNames > 0 {
		findings = append(findings, superec.Finding{
			ID: "finding:npm:invalid-package-names", Category: "unsupported-format",
			Severity: "info", Status: "open", Confidence: "high",
			Title:       "Dependency entries with invalid package names were not represented",
			Description: "package.json contains dependency names that are not valid npm package names.",
			Subjects:    []string{repositoryID},
			Evidence:    manifestEvidence,
			Attributes:  map[string]string{"count": fmt.Sprintf("%d", invalidNames)},
			Remediation: "Repair the invalid dependency names in package.json.",
		})
	}

	name := options.Name
	if name == "" {
		name = packageName
	}
	rootName := options.SuggestedRootName
	if rootName == "" {
		rootName = packageName[strings.LastIndex(packageName, "/")+1:]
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

func readManifest(path string) (*manifest, error) {
	data, err := boundedRead(path, maxManifestBytes, "package.json")
	if err != nil {
		return nil, err
	}
	var parsed manifest
	if err := json.Unmarshal(data, &parsed); err != nil {
		return nil, fmt.Errorf("npm export: package.json is invalid JSON: %w", err)
	}
	return &parsed, nil
}

func readLockfile(path string) (*lockfile, bool, error) {
	if _, err := os.Stat(path); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, false, nil
		}
		return nil, false, fmt.Errorf("npm export: inspect package-lock.json: %w", err)
	}
	data, err := boundedRead(path, maxLockBytes, "package-lock.json")
	if err != nil {
		return nil, false, err
	}
	var parsed lockfile
	if err := json.Unmarshal(data, &parsed); err != nil {
		return nil, false, fmt.Errorf("npm export: package-lock.json is invalid JSON: %w", err)
	}
	return &parsed, true, nil
}

func boundedRead(path string, limit int, label string) ([]byte, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, fmt.Errorf("npm export: read %s: %w", label, err)
	}
	if info.Size() > int64(limit) {
		return nil, fmt.Errorf("npm export: %s exceeds %d-byte limit", label, limit)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("npm export: read %s: %w", label, err)
	}
	return data, nil
}

// addPackage appends a package resource once per name@version and returns
// its stable ID. Integrity strings from the lock ride as attributes.
func addPackage(resources *[]superec.Resource, seen map[string]bool, name, version, integrity string) string {
	packageID := superec.StableID("package", "npm", name, version)
	key := name + "@" + version
	if !seen[key] {
		seen[key] = true
		attributes := map[string]string{}
		if integrity != "" {
			attributes["integrity"] = integrity
		}
		identifiers := []superec.Identifier{{Type: "purl", Value: packagePURL(name, version)}}
		resource := superec.Resource{
			ID: packageID, Kind: "package", Name: name, Ecosystem: "npm",
			Identifiers: identifiers, Attributes: attributes,
		}
		if version != "" {
			resource.Version = version
		}
		*resources = append(*resources, resource)
	}
	return packageID
}

// packagePURL renders the canonical npm purl; scope markers are
// percent-encoded per the purl specification.
func packagePURL(name, version string) string {
	encoded := strings.ReplaceAll(name, "@", "%40")
	if version == "" {
		return "pkg:npm/" + encoded
	}
	return "pkg:npm/" + encoded + "@" + version
}

// lockPackageName extracts the package name from a lock "packages" key: the
// segment after the last "node_modules/". The root entry ("") and filesystem
// workspace links (no node_modules prefix) carry no package name.
func lockPackageName(key string) (string, bool) {
	marker := "node_modules/"
	index := strings.LastIndex(key, marker)
	if index < 0 {
		return "", false
	}
	name := key[index+len(marker):]
	if !isPackageName(name) {
		return "", false
	}
	return name, true
}

// isPackageName accepts npm package names, including scoped ones. The rules
// are the registry's: bounded length, an optional single @scope/ prefix, and
// URL-safe segment characters with no leading dot or underscore.
func isPackageName(name string) bool {
	if name == "" || len(name) > 214 {
		return false
	}
	if strings.HasPrefix(name, "@") {
		scope, rest, found := strings.Cut(name[1:], "/")
		return found && isNameSegment(scope) && isNameSegment(rest)
	}
	return isNameSegment(name)
}

func isNameSegment(segment string) bool {
	if segment == "" || strings.HasPrefix(segment, ".") || strings.HasPrefix(segment, "_") {
		return false
	}
	for _, current := range segment {
		if (current >= 'a' && current <= 'z') || (current >= 'A' && current <= 'Z') ||
			(current >= '0' && current <= '9') || current == '-' || current == '_' || current == '.' {
			continue
		}
		return false
	}
	return true
}

// unrepresentedFeatures reports manifest and lock features the static
// exporter does not evaluate, so their absence from the graph is explicit.
func unrepresentedFeatures(parsed *manifest, hasLock bool, lock *lockfile) *superec.Finding {
	features := []string{}
	if len(parsed.Workspaces) > 0 {
		features = append(features, "workspaces")
	}
	if len(parsed.Overrides) > 0 {
		features = append(features, "overrides")
	}
	if len(parsed.Resolutions) > 0 {
		features = append(features, "resolutions")
	}
	if len(parsed.BundleDependencies) > 0 || len(parsed.BundledDependencies) > 0 {
		features = append(features, "bundled-dependencies")
	}
	if hasLock && lock.Packages == nil {
		features = append(features, "lockfile-version-1")
	}
	if len(features) == 0 {
		return nil
	}
	return &superec.Finding{
		ID: "finding:npm:unrepresented-features", Category: "unsupported-format",
		Severity: "info", Status: "open", Confidence: "high",
		Title: "package.json features are not represented in this export",
		Description: "The exporter is static and does not evaluate workspaces, overrides, " +
			"resolutions, bundled dependencies, or v1 lockfiles; consumers needing those " +
			"semantics must inspect the files directly.",
		Attributes:  map[string]string{"features": strings.Join(features, ",")},
		Remediation: "Review the listed features and export their semantics with a build-aware tool.",
	}
}
