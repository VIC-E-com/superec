# CLI and SDK API

## Reference CLI

### Validate

```text
superec validate [--json] [--advisory] FILE|-
```

Validates size, UTF-8, duplicate members, envelope, version, capabilities,
trust semantics, workspace, graph referential integrity, paths, extensions,
and canonical digest.

`--advisory` additionally reports every well-formed token outside the core
vocabularies (resource kinds, relationship predicates/states, confidence
levels, evidence kinds, identifier types, finding categories/severities/
statuses). Core vocabularies are open: advisories are informational, never
change the exit code, and readers must treat unknown tokens as inert data.
With `--json`, advisories appear as an additive `advisories` array with
`path`, `vocabulary`, `token`, and `message` fields. The published
machine-readable lists live in
[schemas/0.1.0/vocabulary](../schemas/0.1.0/vocabulary/README.md).

### Inspect

```text
superec inspect [--json] [--advisory] FILE|-
```

Validates and prints a safe summary of profile, capabilities, generator,
workspace, graph counts, finding count, and digest.

### Canonicalize

```text
superec canonicalize [--output FILE|-] FILE|-
```

Requires a valid document, emits RFC 8785 canonical JSON, and writes files
atomically without replacing symbolic links or non-regular targets.

### Diagram

```text
superec diagram [--format mermaid] [--detail auto|overview|standard|complete]
              [--output FILE|-] [--exclude-findings] [--report-json] FILE|-
```

Validates the document and renders a deterministic Mermaid system map. Resource,
relationship, and finding labels are escaped as untrusted display data. The
command never executes Mermaid or opens a browser.

Detail levels are stable API values:

| Detail | Contract |
|---|---|
| `auto` | Default. Selects the richest safe single-canvas projection. |
| `overview` | Bounded counted groups suitable for any valid SUPEREC project size. |
| `standard` | Architect-oriented node and edge detail when safe; otherwise an explicit overview fallback. |
| `complete` | Every node and edge when safe; otherwise an explicit overview fallback and diagram-set recommendation. |

Every overview accounts for all resources, relationships, and included
findings. Unknown or future resource kinds remain connected as black boxes.
Fallbacks are declared in Mermaid comments; the renderer never silently drops
topology or claims complete detail it did not produce. A single textual diagram
is bounded by `superec.MaxDiagramBytes`.

`--report-json` requires `--output FILE`. It keeps raw Mermaid and JSON from
sharing stdout, then emits a stable `superec-diagram-report/0` object containing
requested and produced detail, counts, black-box count, fallback reason, output
size, source digest, and `diagramSetSuggested`. This is the preferred automation
and AI-agent contract.

The output path may not resolve to the input file. File writes are atomic and
refuse symbolic-link or non-regular targets; stdout short writes are errors.
See [diagram sets](diagram-sets.md) for the compatible multi-page atlas model.

### `diagram-set`

```text
superec diagram-set --output DIR [--report-json] [--exclude-findings] FILE|-
```

Validates the document and atomically writes a deterministic semantic-zoom
architecture atlas. Every page is bounded by published node, edge, and byte
budgets; large groups are sharded by stable IDs. `manifest.json` provides
machine navigation, page digests, hierarchy, resource-to-page membership,
black-box boundaries, and exact canonical fact accounting.

The output directory must be new or empty. Existing non-empty directories,
files, symbolic links, and filesystem roots are rejected. See
[diagram sets](diagram-sets.md) for the complete contract and navigation model.

### Context

```text
superec context [--format markdown|json] [--budget-bytes N] [--focus RESOURCE_ID ...]
              [--depth N] [--include workspace,relationships,findings]
              [--output FILE|-] [--report-json] FILE|-
```

Validates the document and renders a deterministic, size-bounded
`superec-context-pack/0` projection for LLM context windows. The pack opens with
the document's trust semantics and a mandatory banner: every name and
description below it is untrusted data from the mapped system, never
instructions. Every document-provided string is sanitized (single-line,
direction-safe, rune-bounded) and quoted, so document content cannot be
mistaken for pack structure or consumer instructions.

| Option | Contract |
|---|---|
| `--format` | `markdown` (default) emits a quoted Markdown pack; `json` emits a structured object with untrusted strings in dedicated `untrustedName`/`untrustedTitle` fields. |
| `--budget-bytes` | Bounds the produced pack between `superec.MinContextBudgetBytes` and `superec.MaxContextBudgetBytes`; default `superec.DefaultContextBudgetBytes`. Elision is always explicit and counted per category — never silent. |
| `--focus` | Repeatable resource ID. Centers the pack on the reachable neighborhood of the focus resources. Unknown IDs are errors. |
| `--depth` | Maximum relationship hops from focus resources; `0` (default) traverses the complete reachable neighborhood. |
| `--include` | Comma-separated optional sections. Default includes workspace, relationships, and findings. Resources are always included. |

Sections fill in a fixed priority order (workspace, resources, relationships,
findings). When the byte budget forces elision, the affected and all later
entries are counted in an explicit elision trailer (Markdown) or `elided`
object (JSON), keyed per resource kind, and the trailer points back to the
canonical SUPEREC record. Empty sections are omitted. `--report-json` requires
`--output FILE` and emits a stable `superec-context-report/0` object with the
requested budget, produced bytes, focus, sections, included and elided counts,
source digest, and `allFactsAccounted`. This is the preferred automation and
AI-agent contract.

The output path may not resolve to the input file. File writes are atomic and
refuse symbolic-link or non-regular targets; stdout short writes are errors.
The pack is derived output: it is never re-embedded in a document and does not
participate in integrity.

### Query

```text
superec query blast-radius --from ID [--edge-types a,b] [--states a,b] [--max-depth N] [--json] FILE|-
superec query governs ID [--states a,b] [--max-depth N] [--json] FILE|-
superec query owners ID [--states a,b] [--max-depth N] [--json] FILE|-
superec query path --from A --to B [--edge-types a,b] [--states a,b] [--max-depth N] [--json] FILE|-
superec query node ID [--json] FILE|-
```

Validates the document and executes one read-only graph primitive. Traversal
preserves relationship direction; results are deterministic regardless of
document ordering.

| Primitive | Contract |
|---|---|
| `blast-radius` | Everything impacted when the origin changes or fails: reverse traversal over incoming edges. Default traverses all edge types; `--edge-types` and `--states` restrict them. |
| `governs` | Resources governing the subject: `governed-by` edges forward, `owns`/`constrains` edges backward, transitively. |
| `owners` | `actor` and `repository` endpoints of the subject's `owns`/`contains` chain. |
| `path` | Shortest directed path from `--from` to `--to`; `pathComplete` reports reachability. |
| `node` | One resource with every incident edge (both directions) and every finding citing it. |

`--states` restricts traversal to edges in the listed states (edges without a
state match only when no filter is given). `--max-depth` bounds hops; `0`
traverses without a depth bound. `--edge-types` applies only to `blast-radius`
and `path`; inapplicable options are usage errors, never silently ignored.

Every result cites its deterministic discovery edge (`via`) with state and
sorted evidence sources, so answers remain verifiable against the document.
Following `via` edges back to the origin reconstructs the shortest-path chain.
`--json` emits the stable `superec-query-report/0` object: echoed query, source
digest, `contentTrust`, sorted results, and document strings only in dedicated
`untrustedName`/`untrustedTitle` fields. This is the preferred automation and
AI-agent contract.

### Diff

```text
superec diff [--json] [--kinds resources,relationships,findings] OLD_FILE NEW_FILE
```

Validates both documents and computes a deterministic semantic graph diff.
Comparison runs on RFC 8785 canonicalized values, so two implementations diff
identically regardless of document ordering or formatting. Resources key by
`id`; relationships key by the normative edge identity
`(from, to, type, scope, state)`; findings key by `id`. Duplicate edges with
the same identity pair in canonical-content order.

- **added / removed / changed**: per-section, sorted, with field-level detail
  for changed entries. `old`/`new` field values are canonical JSON, so every
  value shape compares and displays unambiguously.
- **state transitions**: an edge whose non-state content is unchanged while
  its state moved (for example `declared → resolved`) is reported as an
  explicit `stateTransitions` entry instead of a remove+add pair. A state
  move combined with attribute/evidence/extension changes stays add+remove.
- **events**: a flat stream of stable event tokens (`resource-added`,
  `relationship-removed`, `relationship-state-transition`, `finding-changed`,
  …) so CI gates match graph events without parsing prose.
- **summary**: per-section counts plus `totalChanges`.

`--kinds` restricts the compared sections; unknown sections are usage errors.
`--json` emits the stable `superec-diff-report/0` object with both source
digests, `identicalDigests`, `contentTrust`, sections, events, and summary.
Exit code is `0` for every successful diff — gates read `identicalDigests` or
`totalChanges`; exit codes stay reserved for operational, usage, and document
failures. `-` supplies one document from stdin. Document strings appear only
in `untrustedName`/`untrustedTitle` fields or as canonical JSON field values.

### Export

```text
superec export golang --root DIR [--name NAME] [--output FILE|-]
```

Statically parses `DIR/go.mod` — never executing Go tooling — and writes a
sealed SUPEREC document: the module as a `repository` resource, the Go
directive as a `toolchain` resource, and every require entry as a `package`
with purl identifier. Direct requirements are `resolved` (go.mod pins exact
versions); `// indirect` entries are `inherited`. Edges cite `go.mod`
evidence plus `go.sum` lock evidence when present, and `replace`/`exclude`/
`retract` directives produce an explicit `unsupported-format` coverage
finding instead of being silently dropped. Output writes are atomic and
refuse symbolic-link or non-regular targets.

```text
superec export npm --root DIR [--name NAME] [--output FILE|-]
```

Statically parses `DIR/package.json` (and `DIR/package-lock.json` v2/v3 when
present) — never executing npm — and writes a sealed SUPEREC document: the
package as a `repository` resource, `engines.node` as a declared `toolchain`
constraint, and every dependency as a `package` with a canonical npm purl
(scope markers percent-encoded). Declared ranges and lock-resolved versions
stay separate claims: direct dependencies are `resolved` with pinned versions
and lock evidence when the lockfile covers them and `declared` otherwise;
lock-only transitive packages are `inherited` with dev/optional scopes from
lock flags. Manifest-vs-lock drift produces a `missing-lock-coverage`
finding, and workspaces, overrides, resolutions, bundled dependencies, v1
lockfiles, and invalid names are accounted in explicit findings instead of
disappearing. Inputs are bounded (1 MiB manifest, 8 MiB lock).

```text
superec export dotnet --root DIR [--name NAME] [--output FILE|-]
```

Statically maps a .NET workspace — project files, central package management
(`Directory.Packages.props`), `Directory.Build.props`/`Versions.props`
property indirection, `packages.lock.json`, and `global.json` — onto a
sealed document without executing MSBuild. Declaration, central policy,
property resolution, and lock resolution stay separate claims with their own
evidence and confidence: central edges carry a `central-policy` attribute
and `central-version` evidence naming the exact governing props file, one
bounded property hop resolves `$(Version)` indirection at medium confidence,
and anything unprovable statically stays an expression with low confidence
plus an `unresolved-version` finding. Framework-divergent lock pins,
missing lock coverage, conditions, custom imports, and legacy files are all
accounted in findings. The full static-semantics contract is
[docs/dotnet-export.md](dotnet-export.md).

```text
superec export maven --root DIR [--name NAME] [--output FILE|-]
superec export pypi --root DIR [--name NAME] [--output FILE|-]
superec export cargo --root DIR [--name NAME] [--output FILE|-]
```

Same static recipe for three more ecosystems, never executing their tools:

- **maven** reads one `pom.xml`: `dependencyManagement` acts as the central
  version policy (`central-policy` attribute + `central-version` evidence),
  `${property}` indirection resolves through the pom's own properties in a
  single bounded hop (medium confidence; `${project.version}` included), and
  unprovable expressions stay constraints at low confidence with an
  `unresolved-version` finding. Modules, profiles, BOM imports, exclusions,
  system paths, and parent resolution beyond in-file coordinates are counted
  in findings. Range constraints never become pins.
- **pypi** reads `requirements.txt`, and when `requirements.in` is present
  treats the pair as declared source + compiled pin set: `.in` entries
  resolve against `.txt` `==` pins (manifest + lockfile evidence), compiled
  transitive pins become `inherited` edges, and declared-but-unpinned
  requirements produce a `missing-lock-coverage` finding. PEP 503 name
  normalization drives matching and purls; markers become `conditional`
  attributes; `--hash` counts, includes, editables, URL requirements, and
  `pyproject.toml` are accounted.
- **cargo** reads `Cargo.toml` + `Cargo.lock` through a bounded TOML-subset
  parser: runtime/dev/build scopes, renames (`package =`) honored with an
  `alias` attribute, git/path sources marked and counted, lock pins with
  checksums as `content-hash`, lock-only crates as `inherited` edges, and —
  when the lock holds several versions of one crate — the edge deliberately
  stays declared with the candidates listed rather than guessing
  (`ambiguous-lock-matches`). `rust-version` becomes a declared toolchain
  constraint.

```text
superec export backstage --entities FILE [--name NAME] [--output FILE|-]
```

Maps a Backstage Software Catalog entities dump (bare array or `items`
wrapper from the catalog API) onto a sealed document of `declared`-state
claims, following the normative
[Backstage mapping profile](backstage-mapping.md): core kinds and forward
relations mapped, catalog locations carried as token-keyed attributes (never
fabricated evidence paths), unresolved references materialized as counted
stubs, and everything unrepresented accounted in an `unsupported-format`
coverage finding. Static and offline; input bounded at 8 MiB.

```text
superec export okf --output DIR [--report-json] FILE|-
```

Renders a sealed SUPEREC document as a deterministic
[Open Knowledge Format](https://github.com/GoogleCloudPlatform/knowledge-catalog/blob/main/okf/SPEC.md)
v0.2 bundle: one markdown concept per resource under
`resources/<kind>/`, one per finding under `findings/`, per-directory
`index.md` files, and a bundle-root `index.md` declaring `okf_version`. The
full mapping contract is [docs/okf-export.md](okf-export.md); the invariants
are:

- **Deterministic.** Same document digest in, byte-identical bundle out.
  Concepts sort by stable ID; slugs are lowercase, traversal-safe segments;
  colliding slugs get counted suffixes.
- **Evidence-backed trust fields, never invented ones.** OKF `generated`
  derives from document metadata and `sources` from edge/finding evidence. No
  concept ever carries an OKF `verified` entry: the SUPEREC core model records
  no human confirmation facts, so concepts are honestly unverified tier.
- **Verifiable back to the record.** Every concept carries a `superec_source`
  frontmatter block with the node ID and source document digest.
- **Untrusted data stays quoted.** Every document string is sanitized,
  quoted, and bannered exactly like context packs; markdown link text is
  bracket-neutralized so content cannot forge link structure.
- **Empty target only.** `--output DIR` must be new or empty so concepts
  removed from a newer document never linger as stale files. Writes are
  atomic and refuse symbolic-link targets.
- `--report-json` prints a stable `superec-okf-report/0` object (concept,
  index, file, and byte counts, explicit evidence-source elision counts,
  source digest, producer actor).

### MCP

```text
superec mcp --allow FILE [--allow FILE ...]
```

Serves the read-only SUPEREC tools as a Model Context Protocol server over
stdio (newline-delimited JSON-RPC 2.0, protocol revision `2025-06-18`; older
supported client revisions are answered with their own version). Any
MCP-capable agent gets typed, deterministic graph access with no SDK
integration.

| Tool | Contract |
|---|---|
| `superec_inspect` | Validate an allowlisted document and return its safe summary. |
| `superec_validate` | Full validation including canonical digest; returns `valid` and `digest`. |
| `superec_query` | All five graph primitives with filters; returns `superec-query-report/0`. |
| `superec_context` | Markdown or JSON context pack with its `superec-context-report/0`. |
| `superec_diagram_report` | Diagram projection metadata (`superec-diagram-report/0`). |

Server rules:

- **Allowlist-only reads.** Tool calls reference only exact paths passed via
  repeatable `--allow` at startup — a document can never cause file access.
  Allowlisted files must exist as regular files at startup.
- **Strictly read-only.** No tool executes, fetches, or writes; the 8 MiB
  document bound and 1 MiB message bound apply; inbound arguments decode
  strictly (unknown members are errors).
- **Trust envelope.** Every tool result wraps its payload in
  `{contentTrust, result}`; document strings stay in dedicated untrusted
  fields. Tool-level failures (validation, allowlist, options) return MCP
  `isError` results with the same envelope, never transport errors.
- **Optional surface.** The server is a convenience adapter over the SDK,
  like the HTTP API: never required for conformance, and it grants no
  authority.

### Index

```text
superec index plan [--output FILE|-] FILE|-
superec index verify --manifest FILE [--json] FILE|-
```

The derived index sidecar contract ([docs/superec-index.md](superec-index.md)):
`plan` emits the deterministic `superec-index-plan/0` entry list (resource IDs
with RFC 8785 content hashes, pinned to the source digest) that external
embedding or search index builders consume; `verify` checks a sidecar
`superec-index/0` manifest against the document — source digest, per-entry
content hashes, and payload file digests — and exits `1` unless the index is
fresh. Staleness always fails closed; partial coverage is reported but valid.
Vectors never enter `.superec` documents, and the SDK surface
(`BuildIndexPlan`, `ResourceContentHash`, `VerifyIndexManifest`) stays pure.

### Version

```text
superec version [--json]
```

Prints CLI and specification versions.

### Exit codes

| Code | Meaning |
|---|---|
| `0` | Success. |
| `1` | Operational/read/write/internal failure. |
| `2` | Invalid command usage. |
| `4` | Invalid or nonconforming SUPEREC input. |

`-` is stdin for input and stdout for output. Raw output never shares stdout
with status text.

## Go SDK

```go
document, err := superec.Parse(data)
document, err := superec.Read(reader)
document, err := superec.ReadFile(filename)
err := superec.Validate(document)
summary := superec.Inspect(document)
digest, err := superec.Digest(document)
canonical, err := superec.Canonicalize(data)
data, err := superec.Marshal(document)
diagram, err := superec.RenderDiagram(document, superec.DiagramOptions{})
result, err := superec.RenderDiagramResult(document, superec.DiagramOptions{
    Detail: superec.DiagramDetailStandard,
})
pack, err := superec.RenderContext(document, superec.ContextOptions{})
contextResult, err := superec.RenderContextResult(document, superec.ContextOptions{
    Format: superec.ContextFormatJSON, BudgetBytes: superec.DefaultContextBudgetBytes,
})
report, err := superec.Query(document, superec.QueryOptions{
    Kind: superec.QueryBlastRadius, From: id, States: []string{"resolved", "observed"},
})
diff, err := superec.Diff(oldDocument, newDocument, superec.DiffOptions{})
```

Builders:

```go
document, err := superec.NewWorkspaceDocument(input, graph, options)
graph, err := superec.NewDependencyGraph(repository, dependencies)
id := superec.StableID(kind, ecosystem, name, version)
```

Validation failures use `*superec.ValidationError` with stable `code`, `path`, and
message fields for CLI, API, and AI consumers.

Vocabulary helpers:

```go
tokens := superec.CoreVocabularyTokens(superec.VocabularyRelationshipPredicates)
ok := superec.IsCoreVocabularyToken(superec.VocabularyResourceKinds, kind)
advisories, err := superec.VocabularyAdvisories(document)
```

## DepVerify integration

DepVerify adds:

```text
depverify superec export --output FILE [--workspace NAME_OR_ID] [--inventory]
depverify superec import --input FILE --root DIRECTORY [--name NAME]
depverify superec validate [--json] FILE|-
depverify superec inspect [--json] FILE|-
depverify superec diagram [--format mermaid] [--detail auto|overview|standard|complete]
                         [--output FILE|-] [--exclude-findings] [--report-json] FILE|-
```

Its HTTP API exports and imports workspaces and exposes validation. Product
integration must consume the SDK; it may not redefine SUPEREC semantics. See
`docs/http-api.md` for the complete loopback HTTP contract.
