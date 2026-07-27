package dotnet

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	superec "github.com/VIC-E-com/superec"
)

func testOptions() Options {
	return Options{
		CreatedAt: time.Date(2026, 7, 27, 16, 0, 0, 0, time.UTC),
		Generator: superec.Generator{Name: "dotnet tests", Version: "0.1.0"},
	}
}

func writeFile(t *testing.T, root, rel, content string) {
	t.Helper()
	full := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(full), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

// fixtureWorkspace builds the canonical central-version workspace: a CPM
// root, property indirection through Directory.Build.props and
// Versions.props, one CPM project with a lock, and one opted-out project.
func fixtureWorkspace(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	writeFile(t, root, "global.json",
		`{"sdk": {"version": "8.0.100", "rollForward": "latestFeature"}}`)
	writeFile(t, root, "Directory.Build.props", `<Project>
  <PropertyGroup><SerilogVersion>4.2.0</SerilogVersion></PropertyGroup>
</Project>`)
	writeFile(t, root, "Versions.props", `<Project>
  <PropertyGroup><EFVersion>8.0.6</EFVersion></PropertyGroup>
</Project>`)
	writeFile(t, root, "Directory.Packages.props", `<Project>
  <PropertyGroup>
    <ManagePackageVersionsCentrally>true</ManagePackageVersionsCentrally>
    <NestedVersion>$(SomewhereElse)</NestedVersion>
  </PropertyGroup>
  <ItemGroup>
    <PackageVersion Include="Newtonsoft.Json" Version="13.0.3" />
    <PackageVersion Include="Serilog" Version="$(SerilogVersion)" />
    <PackageVersion Include="Nested.Pkg" Version="$(NestedVersion)" />
    <PackageVersion Include="EntityFramework.Core" Version="8.0.0" />
  </ItemGroup>
</Project>`)
	writeFile(t, root, "src/App/App.csproj", `<Project Sdk="Microsoft.NET.Sdk">
  <PropertyGroup><TargetFramework>net8.0</TargetFramework></PropertyGroup>
  <Import Project="custom.targets" />
  <ItemGroup>
    <PackageReference Include="Newtonsoft.Json" />
    <PackageReference Include="Serilog" />
    <PackageReference Include="Nested.Pkg" />
    <PackageReference Include="EntityFramework.Core" VersionOverride="$(EFVersion)" />
    <PackageReference Include="Override.Literal" VersionOverride="2.0.0" />
    <PackageReference Include="Missing.Central" />
    <PackageReference Include="Dapper" Version="2.1.35" />
    <PackageReference Include="Expr.Pkg" Version="$(NoSuchProperty)" />
    <PackageReference Include="Not.In.Lock" Version="9.9.9" />
    <PackageReference Include="bad name" Version="1.0.0" />
    <ProjectReference Include="..\Lib\Lib.csproj" />
    <ProjectReference Include="..\..\..\outside\Outside.csproj" />
    <ProjectReference Include="missing\Ghost.csproj" />
  </ItemGroup>
  <ItemGroup Condition="'$(Configuration)' == 'Release'">
    <PackageReference Include="Release.Only" Version="1.0.0" />
  </ItemGroup>
</Project>`)
	writeFile(t, root, "src/App/packages.lock.json", `{
  "version": 1,
  "dependencies": {
    "net8.0": {
      "Newtonsoft.Json": {"type": "Direct", "requested": "[13.0.3, )", "resolved": "13.0.3", "contentHash": "hash-newtonsoft"},
      "Dapper": {"type": "Direct", "requested": "[2.1.35, )", "resolved": "2.1.35", "contentHash": "hash-dapper"},
      "Trans.Pkg": {"type": "Transitive", "resolved": "1.0.0", "contentHash": "hash-trans"},
      "Central.Trans": {"type": "CentralTransitive", "resolved": "2.0.0", "contentHash": "hash-central"},
      "Future.Type": {"type": "Mystery", "resolved": "3.0.0"},
      "App.Lib": {"type": "Project", "resolved": "1.0.0"},
      "bad name!!": {"type": "Transitive", "resolved": "1.0.0"},
      "Empty.Resolved": {"type": "Transitive", "resolved": ""}
    },
    "net9.0": {
      "Newtonsoft.Json": {"type": "Direct", "requested": "[13.0.4, )", "resolved": "13.0.4"}
    }
  }
}`)
	writeFile(t, root, "src/Lib/Lib.csproj", `<Project Sdk="Microsoft.NET.Sdk">
  <PropertyGroup Condition="'$(CI)' == 'true'">
    <ManagePackageVersionsCentrally>false</ManagePackageVersionsCentrally>
    <TargetFrameworks>net8.0;net9.0</TargetFrameworks>
  </PropertyGroup>
  <ItemGroup>
    <PackageReference Include="Polly"><Version>8.4.0</Version></PackageReference>
    <PackageReference Include="NoVersion.NoCpm" />
  </ItemGroup>
</Project>`)
	writeFile(t, root, "bin/Skipped.csproj", `<Project />`)
	writeFile(t, root, "legacy/packages.config", `<packages />`)
	writeFile(t, root, "nuget.config", `<configuration />`)
	writeFile(t, root, "sub/global.json", `{"sdk": {"version": "9.0.0"}}`)
	writeFile(t, root, "notes/readme.txt", "not a project")
	return root
}

func exportFixture(t *testing.T) *superec.Document {
	t.Helper()
	document, err := Export(fixtureWorkspace(t), testOptions())
	if err != nil {
		t.Fatal(err)
	}
	return document
}

func resourceNamed(t *testing.T, document *superec.Document, kind, name string) superec.Resource {
	t.Helper()
	for _, resource := range document.Resources {
		if resource.Kind == kind && resource.Name == name {
			return resource
		}
	}
	t.Fatalf("no %s resource named %q", kind, name)
	return superec.Resource{}
}

func edgeBetween(t *testing.T, document *superec.Document, from, to string) superec.Relationship {
	t.Helper()
	for _, relationship := range document.Relationships {
		if relationship.From == from && relationship.To == to {
			return relationship
		}
	}
	t.Fatalf("no relationship %s -> %s", from, to)
	return superec.Relationship{}
}

func findingByID(t *testing.T, document *superec.Document, id string) superec.Finding {
	t.Helper()
	for _, finding := range document.Findings {
		if finding.ID == id {
			return finding
		}
	}
	t.Fatalf("no finding %q", id)
	return superec.Finding{}
}

func TestExportCentralVersionGovernance(t *testing.T) {
	document := exportFixture(t)
	app := resourceNamed(t, document, "build-unit", "App")
	if app.Attributes["central-package-management"] != "true" ||
		app.Attributes["target-framework"] != "net8.0" ||
		app.Attributes["path"] != "src/App/App.csproj" {
		t.Fatalf("app unit = %#v", app.Attributes)
	}
	lib := resourceNamed(t, document, "build-unit", "Lib")
	if lib.Attributes["central-package-management"] != "false" ||
		lib.Attributes["target-frameworks"] != "net8.0;net9.0" {
		t.Fatalf("lib unit = %#v", lib.Attributes)
	}

	newtonsoft := resourceNamed(t, document, "package", "Newtonsoft.Json")
	edge := edgeBetween(t, document, app.ID, newtonsoft.ID)
	if edge.State != "resolved" || edge.Attributes["constraint"] != "13.0.3" ||
		edge.Attributes["central-policy"] != "Directory.Packages.props" ||
		edge.Attributes["pinned-version"] != "13.0.3" {
		t.Fatalf("central resolved edge = %#v", edge.Attributes)
	}
	kinds := map[string]string{}
	for _, entry := range edge.Evidence {
		kinds[entry.Kind] = entry.Source
	}
	if kinds["central-version"] != "Directory.Packages.props" ||
		kinds["lockfile"] != "src/App/packages.lock.json" ||
		kinds["source-manifest"] != "src/App/App.csproj" {
		t.Fatalf("central evidence = %#v", edge.Evidence)
	}
	if newtonsoft.Attributes["content-hash"] != "hash-newtonsoft" {
		t.Fatalf("content hash = %#v", newtonsoft.Attributes)
	}

	serilog := resourceNamed(t, document, "package", "Serilog")
	serilogEdge := edgeBetween(t, document, app.ID, serilog.ID)
	if serilogEdge.Attributes["constraint"] != "4.2.0" {
		t.Fatalf("property-resolved constraint = %#v", serilogEdge.Attributes)
	}
	central := false
	for _, entry := range serilogEdge.Evidence {
		if entry.Kind == "central-version" && entry.Source == "Directory.Build.props" && entry.Confidence == "medium" {
			central = true
		}
	}
	if !central {
		t.Fatalf("property hop evidence missing: %#v", serilogEdge.Evidence)
	}

	ef := resourceNamed(t, document, "package", "EntityFramework.Core")
	efEdge := edgeBetween(t, document, app.ID, ef.ID)
	if efEdge.Attributes["central-override"] != "true" || efEdge.Attributes["constraint"] != "8.0.6" {
		t.Fatalf("override edge = %#v", efEdge.Attributes)
	}
	overrideSource := false
	for _, entry := range efEdge.Evidence {
		if entry.Kind == "central-version" && entry.Source == "Versions.props" {
			overrideSource = true
		}
	}
	if !overrideSource {
		t.Fatalf("override evidence = %#v", efEdge.Evidence)
	}

	nested := resourceNamed(t, document, "package", "Nested.Pkg")
	nestedEdge := edgeBetween(t, document, app.ID, nested.ID)
	if nestedEdge.Attributes["constraint"] != "$(NestedVersion)" || nestedEdge.Evidence[0].Confidence != "low" {
		t.Fatalf("nested indirection must stay an expression: %#v", nestedEdge)
	}
	missing := resourceNamed(t, document, "package", "Missing.Central")
	missingEdge := edgeBetween(t, document, app.ID, missing.ID)
	if missingEdge.Attributes["central-policy"] != "Directory.Packages.props" ||
		missingEdge.Attributes["constraint"] != "" {
		t.Fatalf("missing central entry edge = %#v", missingEdge.Attributes)
	}

	polly := resourceNamed(t, document, "package", "Polly")
	pollyEdge := edgeBetween(t, document, lib.ID, polly.ID)
	if pollyEdge.State != "declared" || pollyEdge.Attributes["constraint"] != "8.4.0" {
		t.Fatalf("version-child edge = %#v", pollyEdge)
	}

	literal := resourceNamed(t, document, "package", "Override.Literal")
	literalEdge := edgeBetween(t, document, app.ID, literal.ID)
	if literalEdge.Attributes["central-override"] != "true" || literalEdge.Attributes["constraint"] != "2.0.0" {
		t.Fatalf("literal override edge = %#v", literalEdge.Attributes)
	}
	literalCentral := false
	for _, entry := range literalEdge.Evidence {
		if entry.Kind == "central-version" && entry.Source == "Directory.Packages.props" {
			literalCentral = true
		}
	}
	if !literalCentral {
		t.Fatalf("literal override evidence = %#v", literalEdge.Evidence)
	}

	bare := resourceNamed(t, document, "package", "NoVersion.NoCpm")
	bareEdge := edgeBetween(t, document, lib.ID, bare.ID)
	if bareEdge.Attributes["constraint"] != "" || bareEdge.Attributes["central-policy"] != "" ||
		bareEdge.Evidence[0].Confidence != "low" {
		t.Fatalf("bare non-CPM edge = %#v", bareEdge)
	}
}

func TestExportLockStatesProjectEdgesAndToolchain(t *testing.T) {
	document := exportFixture(t)
	app := resourceNamed(t, document, "build-unit", "App")
	lib := resourceNamed(t, document, "build-unit", "Lib")

	toolchain := resourceNamed(t, document, "toolchain", "dotnet-sdk")
	repository := resourceNamed(t, document, "repository", document.Workspace.Root.SuggestedName)
	toolchainEdge := edgeBetween(t, document, repository.ID, toolchain.ID)
	if toolchainEdge.Attributes["constraint"] != "8.0.100" ||
		toolchainEdge.Attributes["roll-forward"] != "latestFeature" {
		t.Fatalf("toolchain edge = %#v", toolchainEdge.Attributes)
	}

	projectEdge := edgeBetween(t, document, app.ID, lib.ID)
	if projectEdge.Type != "depends-on" || projectEdge.Scope != "project" || projectEdge.State != "declared" {
		t.Fatalf("project edge = %#v", projectEdge)
	}
	ghost := resourceNamed(t, document, "build-unit", "Ghost")
	if ghost.Attributes["path"] != "src/App/missing/Ghost.csproj" {
		t.Fatalf("ghost stub = %#v", ghost.Attributes)
	}

	trans := resourceNamed(t, document, "package", "Trans.Pkg")
	transEdge := edgeBetween(t, document, app.ID, trans.ID)
	if transEdge.State != "inherited" || transEdge.Attributes["indirect"] != "true" ||
		transEdge.Attributes["pinned-version"] != "1.0.0" {
		t.Fatalf("transitive edge = %#v", transEdge.Attributes)
	}
	centralTrans := resourceNamed(t, document, "package", "Central.Trans")
	centralEdge := edgeBetween(t, document, app.ID, centralTrans.ID)
	if centralEdge.Attributes["central-transitive"] != "true" {
		t.Fatalf("central transitive edge = %#v", centralEdge.Attributes)
	}
	future := resourceNamed(t, document, "package", "Future.Type")
	if edge := edgeBetween(t, document, app.ID, future.ID); edge.State != "inherited" {
		t.Fatalf("future lock type dropped: %#v", edge)
	}
	for _, resource := range document.Resources {
		if resource.Name == "App.Lib" && resource.Kind == "package" {
			t.Fatal("project-type lock entry became a package")
		}
	}

	releaseOnly := resourceNamed(t, document, "package", "Release.Only")
	conditional := edgeBetween(t, document, app.ID, releaseOnly.ID)
	if conditional.Attributes["conditional"] != "true" {
		t.Fatalf("conditional edge = %#v", conditional.Attributes)
	}
}

func TestExportFindingsAccountForEverything(t *testing.T) {
	document := exportFixture(t)
	unresolved := findingByID(t, document, "finding:dotnet:unresolved-versions")
	if unresolved.Category != "unresolved-version" || unresolved.Attributes["count"] != "5" {
		t.Fatalf("unresolved finding = %#v", unresolved.Attributes)
	}
	for _, expected := range []string{"Nested.Pkg", "Missing.Central", "Expr.Pkg", "project-reference"} {
		if !strings.Contains(unresolved.Attributes["samples"], expected) {
			t.Fatalf("unresolved samples missing %q: %s", expected, unresolved.Attributes["samples"])
		}
	}
	lockCoverage := findingByID(t, document, "finding:dotnet:missing-lock-coverage")
	if !strings.Contains(lockCoverage.Attributes["declared-but-unlocked"], "Not.In.Lock") ||
		lockCoverage.Attributes["projects-without-lock"] != "1" {
		t.Fatalf("lock coverage finding = %#v", lockCoverage.Attributes)
	}
	divergent := findingByID(t, document, "finding:dotnet:framework-divergent-resolutions")
	if !strings.Contains(divergent.Attributes["samples"], "Newtonsoft.Json 13.0.3/13.0.4") {
		t.Fatalf("divergent finding = %#v", divergent.Attributes)
	}
	features := findingByID(t, document, "finding:dotnet:unrepresented-features")
	for _, expected := range []string{
		"conditional-msbuild-content:", "custom-imports:1", "nuget-config",
		"legacy-packages-config:1", "invalid-package-ids:1",
	} {
		if !strings.Contains(features.Attributes["features"], expected) {
			t.Fatalf("features missing %q: %s", expected, features.Attributes["features"])
		}
	}
}

func TestExportIsDeterministic(t *testing.T) {
	root := fixtureWorkspace(t)
	first, err := Export(root, testOptions())
	if err != nil {
		t.Fatal(err)
	}
	firstData, err := superec.Marshal(first)
	if err != nil {
		t.Fatal(err)
	}
	second, err := Export(root, testOptions())
	if err != nil {
		t.Fatal(err)
	}
	secondData, err := superec.Marshal(second)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(firstData, secondData) {
		t.Fatal("export is not deterministic")
	}
	named, err := Export(root, Options{
		Name: "Custom", SuggestedRootName: "custom-root",
		CreatedAt: testOptions().CreatedAt, Generator: testOptions().Generator,
	})
	if err != nil {
		t.Fatal(err)
	}
	if named.Workspace.Name != "Custom" || named.Workspace.Root.SuggestedName != "custom-root" {
		t.Fatalf("workspace = %#v", named.Workspace)
	}
}

func TestExportFailsClosed(t *testing.T) {
	root := fixtureWorkspace(t)
	zeroTime := testOptions()
	zeroTime.CreatedAt = time.Time{}
	if _, err := Export(root, zeroTime); err == nil {
		t.Fatal("zero creation time accepted")
	}
	anonymous := testOptions()
	anonymous.Generator = superec.Generator{}
	if _, err := Export(root, anonymous); err == nil {
		t.Fatal("anonymous generator accepted")
	}
	if _, err := Export(filepath.Join(t.TempDir(), "absent"), testOptions()); err == nil {
		t.Fatal("absent root accepted")
	}
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Export(file, testOptions()); err == nil {
		t.Fatal("non-directory root accepted")
	}
	if _, err := Export(t.TempDir(), testOptions()); err == nil {
		t.Fatal("workspace without projects accepted")
	}

	invalidProject := t.TempDir()
	writeFile(t, invalidProject, "App.csproj", "<Project")
	if _, err := Export(invalidProject, testOptions()); err == nil {
		t.Fatal("invalid project XML accepted")
	}
	oversized := t.TempDir()
	writeFile(t, oversized, "App.csproj", "<Project>"+strings.Repeat(" ", maxFileBytes)+"</Project>")
	if _, err := Export(oversized, testOptions()); err == nil {
		t.Fatal("oversized project accepted")
	}
	invalidProps := t.TempDir()
	writeFile(t, invalidProps, "App.csproj", "<Project />")
	writeFile(t, invalidProps, "Directory.Packages.props", "<Project")
	if _, err := Export(invalidProps, testOptions()); err == nil {
		t.Fatal("invalid props XML accepted")
	}
	invalidGlobal := t.TempDir()
	writeFile(t, invalidGlobal, "App.csproj", "<Project />")
	writeFile(t, invalidGlobal, "global.json", "{")
	if _, err := Export(invalidGlobal, testOptions()); err == nil {
		t.Fatal("invalid global.json accepted")
	}
	oversizedGlobal := t.TempDir()
	writeFile(t, oversizedGlobal, "App.csproj", "<Project />")
	writeFile(t, oversizedGlobal, "global.json", "{"+strings.Repeat(" ", maxFileBytes)+"}")
	if _, err := Export(oversizedGlobal, testOptions()); err == nil {
		t.Fatal("oversized global.json accepted")
	}
	invalidLock := t.TempDir()
	writeFile(t, invalidLock, "App.csproj", "<Project />")
	writeFile(t, invalidLock, "packages.lock.json", "{")
	if _, err := Export(invalidLock, testOptions()); err == nil {
		t.Fatal("invalid lock JSON accepted")
	}
	lockDirectory := t.TempDir()
	writeFile(t, lockDirectory, "App.csproj", "<Project />")
	if err := os.MkdirAll(filepath.Join(lockDirectory, "packages.lock.json"), 0o750); err != nil {
		t.Fatal(err)
	}
	if _, err := Export(lockDirectory, testOptions()); err == nil {
		t.Fatal("unreadable lock accepted")
	}

	versionlessSDK := t.TempDir()
	writeFile(t, versionlessSDK, "App.csproj", "<Project />")
	writeFile(t, versionlessSDK, "global.json", `{"sdk": {}}`)
	document, err := Export(versionlessSDK, testOptions())
	if err != nil {
		t.Fatal(err)
	}
	for _, resource := range document.Resources {
		if resource.Kind == "toolchain" {
			t.Fatal("versionless global.json produced a toolchain")
		}
	}
}

func TestDiscoverBoundsFailClosed(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "a/A.csproj", "<Project />")
	writeFile(t, root, "b/B.csproj", "<Project />")
	if _, err := discoverBounded(root, 2, maxProjects); err == nil {
		t.Fatal("entry limit not enforced")
	}
	if _, err := discoverBounded(root, maxWalkEntries, 1); err == nil {
		t.Fatal("project limit not enforced")
	}
	if _, err := discoverBounded(filepath.Join(root, "absent"), maxWalkEntries, maxProjects); err == nil {
		t.Fatal("walk error not propagated")
	}
}

func TestResolveVersionContract(t *testing.T) {
	chain := []*parsedFile{
		{relPath: "a.props", properties: map[string]string{"Good": "1.2.3", "Nested": "$(Other)"}},
		{relPath: "b.props", properties: map[string]string{"Fallback": "4.5.6"}},
	}
	cases := []struct {
		expression string
		constraint string
		source     string
		confidence string
		resolved   bool
	}{
		{"", "", "", "low", false},
		{"1.0.0", "1.0.0", "", "high", true},
		{"$(Good)", "1.2.3", "a.props", "medium", true},
		{"$(Fallback)", "4.5.6", "b.props", "medium", true},
		{"$(Nested)", "$(Nested)", "", "low", false},
		{"$(Absent)", "$(Absent)", "", "low", false},
		{"$()", "$()", "", "low", false},
		{"$(Good)-suffix", "$(Good)-suffix", "", "low", false},
	}
	for _, testCase := range cases {
		constraint, source, confidence, resolved := resolveVersion(testCase.expression, chain)
		if constraint != testCase.constraint || source != testCase.source ||
			confidence != testCase.confidence || resolved != testCase.resolved {
			t.Fatalf("resolveVersion(%q) = %q %q %q %t", testCase.expression, constraint, source, confidence, resolved)
		}
	}
}

func TestHelperContracts(t *testing.T) {
	files := map[string]string{"": "root.props", "src": "src.props"}
	for directory, expected := range map[string]string{
		"src/app/deep": "src.props",
		"src":          "src.props",
		"other":        "root.props",
		"":             "root.props",
	} {
		if actual := nearestAncestor(files, directory); actual != expected {
			t.Fatalf("nearestAncestor(%q) = %q, want %q", directory, actual, expected)
		}
	}
	if nearestAncestor(map[string]string{}, "a/b") != "" {
		t.Fatal("empty file map must resolve to nothing")
	}

	direct, transitive, divergent := flattenLock(nil)
	if len(direct)+len(transitive)+len(divergent) != 0 {
		t.Fatal("nil lock must flatten to nothing")
	}

	list := appendBounded(nil, []string{"a", "b"}, 2)
	list = appendBounded(list, []string{"c"}, 2)
	if len(list) != 2 {
		t.Fatalf("appendBounded overflowed: %v", list)
	}

	for name, expected := range map[string]bool{
		"Newtonsoft.Json":        true,
		"left_pad-2":             true,
		"":                       false,
		"bad name":               false,
		"emoji😀":                 false,
		strings.Repeat("a", 101): false,
	} {
		if actual := isPackageID(name); actual != expected {
			t.Fatalf("isPackageID(%q) = %t, want %t", name, actual, expected)
		}
	}

	if workspaceName(".") != "dotnet-workspace" {
		t.Fatalf("workspaceName(.) = %q", workspaceName("."))
	}
	if workspaceName(filepath.Join("x", "y")) != "y" {
		t.Fatalf("workspaceName(x/y) = %q", workspaceName(filepath.Join("x", "y")))
	}

	update := packageReference{Update: "Updated.Pkg", VersionChild: " 1.0.0 "}
	if update.name() != "Updated.Pkg" || update.version() != "1.0.0" {
		t.Fatalf("packageReference accessors = %q %q", update.name(), update.version())
	}
}
