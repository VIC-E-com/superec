package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	superec "github.com/VIC-E-com/superec"
)

const (
	hermesCommit = "9de7dfe1cc3bd3a1b7ae96d9380fe65b1a01e412"
	hermesRepo   = "https://github.com/NousResearch/hermes-agent"
)

func main() {
	root, err := os.Getwd()
	must(err)
	document := hermesDocument()
	data, err := superec.Marshal(document)
	must(err)
	target := filepath.Join(root, "examples", "real-projects", "hermes-agent", "hermes-agent.superec")
	must(os.MkdirAll(filepath.Dir(target), 0o755))
	must(os.WriteFile(target, data, 0o644))
	fmt.Printf("Generated %s\n", target)
}

func hermesDocument() *superec.Document {
	resources := map[string]superec.Resource{}
	var relationships []superec.Relationship
	addResource := func(resource superec.Resource) string {
		resources[resource.ID] = resource
		return resource.ID
	}
	addRelationship := func(from, to, relationshipType, state, source, confidence string, attributes map[string]string) {
		evidence := []superec.Evidence{}
		if source != "" {
			evidence = append(evidence, superec.Evidence{Source: source, Confidence: confidence, Kind: "source-manifest"})
		}
		relationships = append(relationships, superec.Relationship{
			From: from, To: to, Type: relationshipType, State: state,
			Attributes: attributes, Evidence: evidence,
		})
	}
	systemID := addResource(superec.Resource{
		ID:   superec.StableID("system", "", "Hermes Agent", "0.19.0"),
		Kind: "system", Name: "Hermes Agent", Version: "0.19.0",
		Identifiers: []superec.Identifier{{Type: "homepage", Value: "https://hermes-agent.nousresearch.com"}},
		Attributes: map[string]string{
			"description": "Self-improving AI agent", "license": "MIT",
			"source-commit": hermesCommit,
		},
	})
	repositoryID := addResource(superec.Resource{
		ID:   superec.StableID("repository", "", "NousResearch/hermes-agent", hermesCommit),
		Kind: "repository", Name: "NousResearch/hermes-agent", Version: hermesCommit,
		Identifiers: []superec.Identifier{{Type: "git", Value: hermesRepo + ".git#" + hermesCommit}},
		Attributes: map[string]string{
			"default-branch": "main", "license": "MIT",
			"source-captured-at": "2026-07-25T22:10:00Z",
		},
	})
	addRelationship(repositoryID, systemID, "implements", "observed", "README.md", "high", map[string]string{})

	evidenceHashes := map[string]string{
		"pyproject.toml":    "sha256:9fda3dba4e4738393509f48e21d805422a05f51e9588d0e7c0bbb89a68958f1a",
		"package.json":      "sha256:e53cfd9c14c1a7fa6bea9d9ee35c2a057cdf78ea1700ecb98f11fa710fbc2118",
		"Dockerfile":        "sha256:25b3ec8a3726324f0cdfe9a95ad68eacb30d9d0e0b47fe7f884ee57ec0a2df15",
		"uv.lock":           "",
		"package-lock.json": "",
	}
	evidenceIDs := map[string]string{}
	for source, digest := range evidenceHashes {
		attributes := map[string]string{"repository": "NousResearch/hermes-agent"}
		if digest != "" {
			attributes["sha256"] = strings.TrimPrefix(digest, "sha256:")
		}
		id := addResource(superec.Resource{
			ID:   superec.StableID("evidence-file", "", "NousResearch/hermes-agent/"+source, hermesCommit),
			Kind: "evidence-file", Name: source, Identifiers: []superec.Identifier{},
			Attributes: attributes,
		})
		evidenceIDs[source] = id
		addRelationship(repositoryID, id, "contains", "observed", source, "high", map[string]string{})
	}

	pythonBuildID := addResource(superec.Resource{
		ID:   superec.StableID("build-unit", "", "hermes-agent Python package", "0.19.0"),
		Kind: "build-unit", Name: "Hermes Agent Python package", Version: "0.19.0",
		Identifiers: []superec.Identifier{},
		Attributes: map[string]string{
			"build-system": "hatchling", "python-constraint": ">=3.11,<3.14",
			"lockfile": "uv.lock",
		},
	})
	nodeBuildID := addResource(superec.Resource{
		ID:   superec.StableID("build-unit", "", "hermes-agent JavaScript workspace", "1.0.0"),
		Kind: "build-unit", Name: "Hermes Agent JavaScript workspace", Version: "1.0.0",
		Identifiers: []superec.Identifier{},
		Attributes: map[string]string{
			"package-manager": "npm", "node-constraint": ">=20.0.0",
			"lockfile": "package-lock.json", "workspace-count": "5",
		},
	})
	containerBuildID := addResource(superec.Resource{
		ID:   superec.StableID("build-unit", "", "Hermes Agent container image", hermesCommit),
		Kind: "build-unit", Name: "Hermes Agent container image",
		Identifiers: []superec.Identifier{},
		Attributes: map[string]string{
			"builder": "docker-buildkit", "target-platforms": "linux/amd64,linux/arm64",
		},
	})
	for _, buildID := range []string{pythonBuildID, nodeBuildID, containerBuildID} {
		addRelationship(repositoryID, buildID, "contains", "declared", "Dockerfile", "high", map[string]string{})
	}
	addRelationship(evidenceIDs["pyproject.toml"], pythonBuildID, "declares", "declared", "pyproject.toml", "high", map[string]string{})
	addRelationship(evidenceIDs["uv.lock"], pythonBuildID, "constrains", "observed", "uv.lock", "high", map[string]string{})
	addRelationship(evidenceIDs["package.json"], nodeBuildID, "declares", "declared", "package.json", "high", map[string]string{})
	addRelationship(evidenceIDs["package-lock.json"], nodeBuildID, "constrains", "observed", "package-lock.json", "high", map[string]string{})
	addRelationship(evidenceIDs["Dockerfile"], containerBuildID, "declares", "declared", "Dockerfile", "high", map[string]string{})
	addRelationship(containerBuildID, pythonBuildID, "contains", "declared", "Dockerfile", "high", map[string]string{})
	addRelationship(containerBuildID, nodeBuildID, "contains", "declared", "Dockerfile", "high", map[string]string{})

	for _, raw := range hermesPythonDependencies {
		name, version, constraint := parsePythonRequirement(raw)
		packageID := addResource(superec.Resource{
			ID:   superec.StableID("package", "pypi", name, version),
			Kind: "package", Name: name, Version: version, Ecosystem: "pypi",
			Identifiers: packageIdentifiers("pypi", name, version),
			Attributes:  map[string]string{"declared-requirement": raw},
		})
		addRelationship(pythonBuildID, packageID, "depends-on", "declared", "pyproject.toml", "high", map[string]string{
			"constraint": constraint, "direct": "true",
		})
		addRelationship(evidenceIDs["pyproject.toml"], packageID, "declares", "declared", "pyproject.toml", "high", map[string]string{
			"constraint": constraint,
		})
	}
	for _, dependency := range []struct{ name, constraint string }{
		{"@streamdown/math", "^1.0.2"},
		{"agent-browser", "^0.26.0"},
	} {
		packageID := addResource(superec.Resource{
			ID:   superec.StableID("package", "npm", dependency.name, ""),
			Kind: "package", Name: dependency.name, Ecosystem: "npm",
			Identifiers: []superec.Identifier{},
			Attributes:  map[string]string{"declared-requirement": dependency.constraint},
		})
		addRelationship(nodeBuildID, packageID, "depends-on", "declared", "package.json", "high", map[string]string{
			"constraint": dependency.constraint, "direct": "true",
		})
		addRelationship(evidenceIDs["package.json"], packageID, "declares", "declared", "package.json", "high", map[string]string{
			"constraint": dependency.constraint,
		})
	}

	baseImages := []struct {
		name, version, digest string
	}{
		{"ghcr.io/astral-sh/uv", "0.11.6-python3.13-trixie", "sha256:b3c543b6c4f23a5f2df22866bd7857e5d304b67a564f4feab6ac22044dde719b"},
		{"docker.io/library/node", "22-bookworm-slim", "sha256:7af03b14a13c8cdd38e45058fd957bf00a72bbe17feac43b1c15a689c029c732"},
		{"docker.io/library/debian", "13.4", ""},
	}
	var debianID string
	for _, image := range baseImages {
		identifiers := []superec.Identifier{{Type: "oci", Value: image.name + ":" + image.version}}
		if image.digest != "" {
			identifiers = append(identifiers, superec.Identifier{Type: "sha256", Value: strings.TrimPrefix(image.digest, "sha256:")})
		}
		imageID := addResource(superec.Resource{
			ID:   superec.StableID("container-image", "oci", image.name, image.version),
			Kind: "container-image", Name: image.name, Version: image.version,
			Ecosystem: "oci", Identifiers: identifiers,
			Attributes: map[string]string{"digest-pinned": fmt.Sprintf("%t", image.digest != "")},
		})
		addRelationship(containerBuildID, imageID, "depends-on", "declared", "Dockerfile", "high", map[string]string{})
		if image.name == "docker.io/library/debian" {
			debianID = imageID
		}
	}

	resourceList := make([]superec.Resource, 0, len(resources))
	for _, resource := range resources {
		resourceList = append(resourceList, resource)
	}
	sort.Slice(resourceList, func(i, j int) bool { return resourceList[i].ID < resourceList[j].ID })
	graph := superec.Graph{
		Resources: resourceList, Relationships: relationships,
		Findings: []superec.Finding{
			{
				ID:       "finding:hermes:debian-base-not-digest-pinned",
				Category: "reproducibility", Severity: "medium", Status: "open",
				Confidence: "high", Title: "Final Debian base image is tag-pinned but not digest-pinned",
				Description: "The uv and Node stages use SHA-256 digests; the final debian:13.4 stage does not.",
				Subjects:    []string{containerBuildID, debianID},
				Evidence:    []superec.Evidence{{Source: "Dockerfile", Confidence: "high", Kind: "source-manifest"}},
				Attributes:  map[string]string{"image": "debian:13.4"},
				Remediation: "Pin the final Debian image by immutable OCI digest and update it through reviewed automation.",
			},
			{
				ID:       "finding:hermes:apt-packages-unpinned",
				Category: "reproducibility", Severity: "low", Status: "open",
				Confidence: "high", Title: "APT build dependencies are not version-pinned",
				Description: "The container installs named Debian packages after apt-get update without exact package versions.",
				Subjects:    []string{containerBuildID},
				Evidence:    []superec.Evidence{{Source: "Dockerfile", Confidence: "high", Kind: "source-manifest"}},
				Attributes:  map[string]string{"package-manager": "apt"},
				Remediation: "Use a controlled snapshot repository or record resolved package versions in build provenance.",
			},
		},
	}
	document, err := superec.NewWorkspaceDocument(superec.WorkspaceInput{
		SourceID: hermesCommit, Name: "Hermes Agent",
		SuggestedRootName: "hermes-agent",
	}, graph, superec.BuildOptions{
		CreatedAt: time.Date(2026, 7, 25, 22, 10, 0, 0, time.UTC),
		Generator: superec.Generator{Name: "SUPEREC real-project example generator", Version: superec.SpecVersion},
		Capabilities: superec.Capabilities{
			Required: []string{superec.CoreCapability, superec.WorkspaceCapability, superec.AIAssuranceCapability},
			Optional: []string{superec.GraphCapability, superec.BuildCapability},
		},
	})
	must(err)
	return document
}

func packageIdentifiers(ecosystem, name, version string) []superec.Identifier {
	if version == "" {
		return []superec.Identifier{}
	}
	purlName := strings.ReplaceAll(name, "[", "%5B")
	purlName = strings.ReplaceAll(purlName, "]", "%5D")
	return []superec.Identifier{{Type: "purl", Value: "pkg:" + ecosystem + "/" + purlName + "@" + version}}
}

func parsePythonRequirement(requirement string) (name, version, constraint string) {
	requirement = strings.Split(requirement, ";")[0]
	requirement = strings.TrimSpace(requirement)
	for _, operator := range []string{"==", ">=", "<=", "~=", "!=", ">", "<"} {
		if index := strings.Index(requirement, operator); index >= 0 {
			name = strings.TrimSpace(requirement[:index])
			constraint = strings.TrimSpace(requirement[index:])
			if operator == "==" && !strings.Contains(constraint, ",") {
				version = strings.TrimPrefix(constraint, "==")
			}
			return name, version, constraint
		}
	}
	return requirement, "", ""
}

var hermesPythonDependencies = []string{
	"openai==2.24.0",
	"certifi==2026.5.20",
	"python-dotenv==1.2.2",
	"fire==0.7.1",
	"httpx[socks]==0.28.1",
	"rich==14.3.3",
	"tenacity==9.1.4",
	"pyyaml==6.0.3",
	"ruamel.yaml==0.18.17",
	"requests==2.33.0",
	"jinja2==3.1.6",
	"pydantic==2.13.4",
	"prompt_toolkit==3.0.52",
	"croniter==6.0.0",
	"packaging==26.0",
	"Markdown==3.10.2",
	"PyJWT[crypto]==2.13.0",
	"urllib3>=2.7.0,<3",
	"cryptography==46.0.7",
	"tzdata==2025.3; sys_platform == 'win32'",
	"psutil==7.2.2",
	"websockets==15.0.1",
	"pathspec==1.1.1",
	"fastapi>=0.104.0,<1",
	"uvicorn[standard]>=0.24.0,<1",
	"python-multipart>=0.0.9,<1",
	"ptyprocess>=0.7.0,<1; sys_platform != 'win32'",
	"pywinpty>=2.0.0,<3; sys_platform == 'win32'",
	"pywin32>=306,<312; sys_platform == 'win32'",
	"Pillow==12.2.0",
	"concurrent-log-handler==0.9.29; sys_platform == 'win32'",
}

func must(err error) {
	if err != nil {
		panic(err)
	}
}
