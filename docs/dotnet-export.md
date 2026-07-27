# .NET export: static semantics

`superec export dotnet --root DIR` maps a .NET workspace onto a sealed SUPEREC
document without executing MSBuild, NuGet, or the dotnet CLI. This document
is normative for the exporter's static approximations, so consumers know
exactly which claims are proven, which are constrained, and which are
explicitly not represented.

## What is read

A bounded directory walk (200k entries, 4096 projects; `bin`, `obj`, `.git`,
`.vs`, `node_modules`, `packages`, and `artifacts` are never entered)
collects `*.csproj`/`*.fsproj`/`*.vbproj`, `Directory.Packages.props`,
`Directory.Build.props`, `Versions.props`, root `global.json`,
`nuget.config`, and legacy `packages.config`. Per-file inputs are bounded
(1 MiB; 8 MiB for `packages.lock.json`). XML parsing performs no DTD or
external-entity processing.

## The claim ladder

Declaration, central policy, property resolution, and lock resolution are
separate claims, each with its own evidence and confidence — the
specification's dependency-provenance model applied statically:

| Claim | Mechanism | Evidence | Confidence |
|---|---|---|---|
| Literal `Version="1.2.3"` | project file | `source-manifest` | high |
| Central version (CPM) | nearest-ancestor `Directory.Packages.props` `PackageVersion`; edge carries `central-policy` | `source-manifest` + `central-version` (the props file) | high |
| `VersionOverride` | project file overriding central policy; edge carries `central-override` | `source-manifest` + `central-version` | high |
| `$(Property)` indirection | one bounded hop through project properties → `Directory.Build.props` → `Versions.props` → governing packages props | `source-manifest` + `central-version` (the file that supplied the value) | medium |
| Nested/unresolvable expression | raw expression preserved as constraint; counted in an `unresolved-version` finding | `source-manifest` | low |
| Lock pin | `packages.lock.json` Direct entry; state `resolved`, `pinned-version`, package `content-hash` | + `lockfile` | high |
| Lock transitive | state `inherited`, `indirect`, `central-transitive` when applicable | `source-manifest` + `lockfile` | high |

This answers the flagship question — *which central `Versions.props` value
governs this project, and what evidence confirms it* — with a citable chain:
edge → `central-policy` attribute → `central-version` evidence naming the
exact props file.

## Static approximations (deliberate)

- **Property resolution is single-hop.** `$(A)` whose value is itself an
  expression stays an expression with low confidence; a static reader must
  not pretend to evaluate MSBuild. Every such case is counted in the
  `unresolved-version` finding with samples.
- **Conditions are represented, not evaluated.** Items under a `Condition`
  are included and marked `conditional: "true"`; condition counts appear in
  the `unsupported-format` finding.
- **CPM activation** is approximated as: a governing
  `Directory.Packages.props` exists in an ancestor directory and the project
  does not set `ManagePackageVersionsCentrally=false`.
- **Multi-framework locks** are flattened deterministically (first sorted
  framework wins per package); packages resolving differently across
  frameworks are reported in a `dependency-conflict` finding, never silently
  collapsed.
- **Not represented, but counted:** custom `Import` targets, `nuget.config`
  source configuration, legacy `packages.config`, invalid package IDs, and
  project references escaping the export root.

## Graph shape

- workspace root → `repository` resource (`ecosystem: nuget`);
  `global.json` → `dotnet-sdk` `toolchain` with a declared constraint edge.
- Each project file → `build-unit` (path, target frameworks, CPM state);
  `repository contains build-unit`; `ProjectReference` → `depends-on` edges
  with scope `project` (unresolved targets become stub build-units).
- Dependencies → `package` resources (`pkg:nuget/...` purls, lock
  `content-hash`), deduplicated case-insensitively per name@version.

## Determinism

Same tree in, same bytes out: projects and lock entries process in sorted
order, creation time comes from options, and re-exports are byte-identical
(enforced by test, like every exporter in this family).
