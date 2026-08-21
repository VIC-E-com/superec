# Changelog

All notable changes use Keep a Changelog conventions. Versions follow Semantic
Versioning; specification stability is separate from SDK package stability.

## Unreleased

### Fixed

- Corrected the Go SDK integrity implementation to hash the RFC 8785
  canonical document with the top-level `integrity` member removed, as
  required by specification 0.1.0 section 12. Earlier SDK builds accidentally
  hashed a zero-valued `integrity` object. Records produced by those builds
  must be resealed with a corrected writer.

## v0.1.0

### Added

- Azure Artifact Signing for both Windows release architectures through GitHub OIDC, protected-environment approval, immutable action pins, mandatory Authenticode/RFC 3161 verification, and race-free final checksums assembled only after platform signing.

- Initial repository structure, governance, security policy, and Apache-2.0
  licensing.
- SUPEREC `0.1.0` workspace and graph model.
- Deterministic JSON integrity and defensive validation.
- Go reference SDK, CLI, schemas, examples, and conformance suite.
- Uniform reverse-DNS extension points with lossless round-trip rules.
- Deterministic Mermaid `diagram` SDK/CLI projection with escaped labels.
- Size-safe `auto`, `overview`, `standard`, and `complete` diagram detail levels
  with explicit fallback, counted whole-graph summaries, and future-kind black
  boxes.
- Machine-readable `superec-diagram-report/0` SDK/CLI projection metadata for
  automation and AI agents.
- Deterministic `context` SDK/CLI projection: size-bounded
  `superec-context-pack/0` LLM context packs in Markdown or JSON with quoted,
  sanitized untrusted strings, a mandatory untrusted-data banner, focus/depth
  neighborhood selection, optional sections, and explicit per-kind budget
  elision accounting.
- Machine-readable `superec-context-report/0` SDK/CLI projection metadata with
  requested/produced budgets and included/elided counts for automation and AI
  agents.
- Published machine-readable core token vocabularies under
  `schemas/0.1.0/vocabulary/` (resource kinds, relationship predicates and
  states, confidence levels, evidence kinds, identifier types, finding
  categories, severities, and statuses) with SDK lookup helpers and
  `VocabularyAdvisories` advisory reporting; `superec validate --advisory` and
  `superec inspect --advisory` expose them without changing exit codes.
- The Hermes Agent real-project example now uses only core-vocabulary
  predicates (`implements`, `declares`, `constrains`, `contains`,
  `depends-on`) and a single graded confidence scale.
- Read-only `query` SDK/CLI graph primitives — `blast-radius`, `governs`,
  `owners`, `path`, and `node` — with direction-preserving deterministic
  traversal, state/edge-type/depth filters, and evidence-cited results.
- Machine-readable `superec-query-report/0` with echoed query, source digest,
  `untrustedName`/`untrustedTitle` fields, and per-result discovery edges for
  automation and AI agents.
- Deterministic `diff` SDK/CLI semantic graph diff on RFC 8785 canonicalized
  values: resources keyed by ID, relationships by the normative edge identity
  `(from, to, type, scope, state)` with canonical duplicate pairing, findings
  by ID, field-level old/new detail, and explicit state transitions
  (`declared → resolved`) reclassified from remove+add pairs.
- Machine-readable `superec-diff-report/0` with both source digests,
  `identicalDigests`, per-section counts, and a flat stable-token event
  stream for CI gates; exit code stays 0 for every successful diff.
- Read-only `mcp` command: a Model Context Protocol stdio server exposing
  `superec_inspect`, `superec_validate`, `superec_query`, `superec_context`, and
  `superec_diagram_report` over an explicit startup allowlist, with strict
  argument decoding, bounded messages, and a `contentTrust` envelope on
  every tool result so agents get typed, verifiable graph access with no
  SDK integration.
- TypeScript SDK scaffold under `typescript/`: zero-dependency strict parse,
  full 0.1.0 validation with stable error codes, RFC 8785 canonicalization,
  and integrity digest proven byte-identical to the Go SDK by re-verifying
  every shipped document, plus duplicate-member scanning and a CI job.
- Manifest-driven conformance suite: 49 versioned valid/invalid fixtures
  covering the normative validation MUSTs with expected stable diagnostic
  codes and paths, published `conformance-manifest.schema.json` and
  `conformance-result.schema.json` schemas, and deterministic generation via
  `internal/generate-fixtures`.
- `EdgeID`: deterministic citable relationship identifiers
  (`superec:edge:<sha256>` over `(from, to, type, scope)`, stable across state
  transitions) with a 0.2.0 draft specification for edge identity, typed
  constraint attributes, and findings citing edges; the
  `edge-identity.superec` fixture proves the interim citation form.
- `export golang` CLI and `internal/lockfile/golang` package: static go.mod
  export (never executing Go tooling) with resolved/inherited dependency
  states, toolchain and purl identifiers, go.sum lock evidence, and a
  coverage finding for unrepresented directives.
- Composite `actions/agent-manifest` GitHub Action: per-commit sealed map,
  validate/advisory, diagram machine report, optional base-manifest diff and
  opt-in `fail-on-findings`/`fail-on-diff` gates, with pinned-download and
  build-from-checkout CLI modes and a dogfooding CI job.
- Registered `superec.ai/claim` and `superec.ai/provenance` extension conventions
  with payload schemas and a validated fixture.
- Deterministic `export okf` SDK/CLI projection: Open Knowledge Format v0.2
  bundles (one markdown concept per resource and finding, per-kind and root
  `index.md`, reserved `log.md`) with evidence-derived `sources`,
  metadata-derived `generated`, supersession-derived `status`, a verifiable
  `superec_source` block on every concept, quoted/sanitized untrusted strings
  with bracket-neutralized link text, bounded source lists with explicit
  elision counts, and a strict never-emit-`verified` honesty rule; the CLI
  writes atomically into a new or empty directory only.
- Machine-readable `superec-okf-report/0` with concept/index/file/byte counts,
  evidence-elision accounting, source digest, and producer actor.
- Registered `superec.ai/stewardship` extension convention: caution-only,
  monotonic action-sensitivity annotations for AI agents (inert tokens only —
  imperative prose is unrepresentable by schema; consumers can never gain
  authority from any value), with payload schema and validated fixture.
- `superec export maven`, `superec export pypi`, and `superec export cargo`:
  three more static ecosystem exporters on the shared recipe — Maven
  `dependencyManagement` as central policy with single-hop `${property}`
  resolution and range-aware constraint handling; pip `requirements.in` +
  `requirements.txt` as declared source and compiled pin set with PEP 503
  matching, marker/hash accounting, and drift findings; Cargo manifest and
  lock through a bounded TOML-subset parser with rename/git/path handling,
  checksum content hashes, and deliberate non-guessing when a lock holds
  several versions of one crate. Each package carries 100% statement
  coverage, deterministic output, and explicit coverage findings; the CLI
  export runner is now shared across all six workspace exporters.
- `superec export dotnet`: static .NET workspace exporter implementing the
  specification's central-version provenance model — nearest-ancestor
  `Directory.Packages.props` governance with `central-policy` attributes and
  `central-version` evidence, `VersionOverride` handling, single-hop
  `$(Property)` resolution through `Directory.Build.props`/`Versions.props`
  at medium confidence, unresolvable expressions preserved at low confidence
  with an `unresolved-version` finding, `packages.lock.json` pins and
  transitive/central-transitive edges, `global.json` toolchain constraints,
  framework-divergent pin detection, and explicit accounting for conditions,
  imports, `nuget.config`, and legacy `packages.config`; bounded walk and
  inputs, deterministic output, 100% package statement coverage.
- `superec export npm`: static package.json + package-lock.json (v2/v3)
  exporter — declared ranges and lock-resolved pins as separate claims,
  dev/peer/optional scopes, transitive lock packages as `inherited` edges,
  canonical npm purls with percent-encoded scopes, lock integrity strings as
  attributes, a `missing-lock-coverage` drift finding when manifest and lock
  disagree, and explicit findings for workspaces, overrides, resolutions,
  bundled dependencies, v1 lockfiles, and invalid names.
- `superec export backstage`: static, offline Backstage Software Catalog
  importer following a normative mapping profile (docs/backstage-mapping.md)
  — core kinds and forward relations become `declared`-state claims with
  `backstage` typed identifiers and token-keyed provenance attributes,
  unresolved references become counted stubs, and skipped kinds, unknown
  relations, duplicates, and malformed references are accounted in a
  coverage finding instead of disappearing.
- AI-readiness contract (docs/ai-readiness.md): the complete AI plug-in
  surface, predicted AI evolution vectors with their additive absorption
  paths, and the named invariants every future extension must preserve.
- Derived index sidecar contract (`superec-index/0`, docs/superec-index.md):
  deterministic `superec index plan` entry lists with RFC 8785 per-resource
  content hashes, and `superec index verify` freshness checking (source digest,
  entry hashes, payload file digests) that fails closed on staleness while
  keeping vectors out of documents; pure SDK surface `BuildIndexPlan`,
  `ResourceContentHash`, `ParseIndexManifest`, `VerifyIndexManifest`.

### Changed

- Completed the pre-publication SUPEREC identity cleanup across public SDK types,
  MCP tool names, OKF provenance keys, Mermaid class names, documentation, and
  repository attributes. No legacy aliases or compatibility routes are retained.

- The project is named **SUPEREC** (Software Unified Portable Ecosystem
  RECord). The name is a coined, globally unique string chosen so the mark
  can actually be owned: registrable, searchable, and free from collisions with ubiquitous language keywords and framework APIs. Everything inherits it in one pre-publication
  change — format constant `"SUPEREC"`, media type
  `application/vnd.superec+json`, file extension `.superec`, capability
  tokens (`superec.core/0`, …), resource-ID convention (`superec:kind:hex`),
  reserved extension owner space (`superec.*`), report format tokens
  (`superec-*-report/0`), CLI binary `superec`, Go module and package
  `github.com/VIC-E-com/superec`, schemas, fixtures, and examples. Sealed
  documents, conformance fixtures, and examples were regenerated under the
  new identity; this is the only window in which the name could change
  without breaking consumers.
- The Go module path is `github.com/VIC-E-com/superec`: module resolution now
  needs no vendor-operated vanity server, works the moment the repository is
  public, and is protected by GitHub namespace retirement and the Go checksum
  database. Decided before publication because a module path becomes
  unfixable once external consumers import it.
- Every schema `$id` now points at the tag-pinned GitHub location
  (`raw.githubusercontent.com/VIC-E-com/superec/v0.1.0/…`) instead of vendor
  domains, so nothing about the format
  depends on any vendor-operated server; readers never fetch these URLs
  (identifiers, not endpoints), and the pre-publication draft is the only
  window in which this identity can change without breaking consumers.
- Agent-manifest action references now name the canonical repository
  (`VIC-E-com/superec`) instead of a nonexistent organization.
- The media type is the project-anchored vendor-tree name
  `application/vnd.superec+json` (CycloneDX precedent) across the
  specification, HTTP API contract, Go SDK, and TypeScript SDK, so the wire
  format carries no vendor name. A completed, ready-to-submit IANA
  registration template ships in `docs/media-type-registration.md`; a
  standards-tree successor (`application/superec+json`) is planned for the
  standardization phase.
- Version checks now also enforce the specification document title,
  CHANGELOG version mention, and `typescript/package.json` version on both
  PowerShell and POSIX surfaces.
- Migration registry, stable diagnostic codes/paths, and 100% SDK statement
  coverage gate.
- Pinned NousResearch Hermes Agent real-project example.
- DCO-based contribution process, trademark policy, adopted royalty-free
  specification patent grant, and objective conformance safeguards.
- Pull-request checks for provenance, licensing, patent awareness, security,
  tests, and normative contract updates.
- Cross-platform line-ending rules for source, specifications, schemas,
  fixtures, scripts, and documentation.
- Public contributor onboarding, issue forms, conduct rules, objective review
  criteria, conflict recusals, appeals, and evidence-based maintainer progression.

### Fixed

- PowerShell verification now writes SDK coverage to the ignored `coverage/`
  directory instead of a literal tracked `$profile` artifact.
- Diagram output can no longer replace its SUPEREC input, and stdout short writes
  now fail instead of reporting partial output as success.
