# OKF export contract

`superec export okf` and `superec.RenderOKF` render a sealed SUPEREC document as a
deterministic [Open Knowledge Format](https://github.com/GoogleCloudPlatform/knowledge-catalog/blob/main/okf/SPEC.md)
(OKF) v0.2 bundle — plain markdown files with YAML frontmatter that any OKF
consumer (visualizers, catalogs, AI agents) can read without a SUPEREC SDK.

The bundle is a projection, not a second record. The sealed SUPEREC document
remains the source of truth; every concept names its source node ID and the
source document digest so any fact in the bundle stays verifiable against the
record. Regenerate the bundle whenever the document changes.

## Bundle layout

```text
index.md                          # bundle root; declares okf_version: "0.2"
log.md                            # reserved history file; one generation entry
resources/<kind-slug>/index.md    # per-kind concept listing
resources/<kind-slug>/<slug>.md   # one concept per resource
findings/index.md
findings/<slug>.md                # one concept per finding
```

`log.md` records the generation event under a bare ISO 8601 date heading
taken from `metadata.createdAt` — never a wall clock — so the file is as
deterministic as every other bundle byte.

- Concepts sort by stable ID before path assignment, so layout is
  deterministic for a given document digest.
- Slugs are lowercase `[a-z0-9-]` segments bounded to 80 bytes; anything
  unrepresentable becomes `-`, an empty slug becomes `concept`, and colliding
  slugs get deterministic `-2`, `-3` suffixes. Paths never contain `..`,
  backslashes, or absolute prefixes.
- Resource concepts live under `resources/` and findings under `findings/`
  so a resource kind can never collide with the findings directory.

## Field mapping

| OKF frontmatter | Source in the SUPEREC document |
|---|---|
| `type` | resource `kind`; findings use `finding` |
| `title` | resource `name` / finding `title` |
| `description` | the resource's `description` attribute or the finding's `description`, bounded to one sanitized line; omitted when absent |
| `tags` | `[kind, ecosystem]` for resources; `[finding, category]` for findings |
| `resource` | first identifier (sorted by type, then value) whose value is short, single-line, quote-free, and URI-shaped (`://` or `pkg:`); omitted otherwise — every identifier still appears in the body table |
| `generated.by` | `metadata.generator` as the OKF actor `<name>/<version>`, or the SDK `ProducedBy` override |
| `generated.at` | `metadata.createdAt` — never a wall clock, so projection stays deterministic |
| `status` | `"deprecated"` only when another resource `supersedes` this one; absent otherwise |
| `sources` | unique evidence paths from incident relationships (resources) or the finding's own evidence, sorted, with deterministic `src-N` IDs |
| `superec_source` | `format` (`SUPEREC/<specVersion>`), node `id`, and the sealed document `digest` |

**`verified` is never emitted.** OKF derives trust tiers from `verified`
entries, and the SUPEREC core model records no human confirmation facts.
Inventing one would launder machine output into OKF's human-reviewed tier;
concepts are honestly `unverified` until a system of record for human review
exists. This rule is enforced by test.

## Body content

Every concept body opens with the same untrusted-data banner as context
packs (`contentTrust`, `executionRule`, source digest) and renders:

- resource concepts: SUPEREC ID, version, ecosystem, an identifier table, an
  attribute table, incident relationships in both directions
  (`this -> type -> [title](/path) [state, confidence] (evidence: src-N)`),
  findings citing the resource, and the evidence-source table;
- finding concepts: category, severity, status, confidence, description,
  remediation, subject links, and the evidence-source table.

Untrusted-content rules match the context-pack projection: every
document-provided string is sanitized (control and directional characters
neutralized, rune-bounded with visible truncation) and quoted; markdown link
text is additionally bracket-neutralized so document content can never
terminate a link early and forge markdown structure. OKF relationship links
are untyped by specification, so the typed predicate, edge state, and
evidence confidence ride in the surrounding text — the prose carries what the
OKF link model cannot.

## Elision is explicit

A concept's `sources` list is bounded (64 entries). Evidence beyond the bound
is counted, never silently dropped: the body notes
`…and N more evidence sources retained in the sealed SUPEREC document`, edge
citations note `+N elided`, and the machine report sums every elision in
`elidedEvidenceSources`.

## Machine report

`--report-json` (CLI) and `OKFResult.Report` (SDK) return a stable
`superec-okf-report/0` object:

```json
{
  "reportFormat": "superec-okf-report/0",
  "okfVersion": "0.2",
  "resourceConcepts": 3,
  "findingConcepts": 1,
  "indexFiles": 3,
  "files": 7,
  "totalBytes": 6141,
  "sourceDigest": "sha256:…",
  "generatedBy": "superec export golang/0.1.0",
  "output": "bundle"
}
```

## Safety and boundaries

- The projection is pure: no I/O, no execution, no URL fetching; the CLI
  writer is separate, writes atomically, refuses symbolic links, and requires
  a new or empty output directory so stale concepts never linger.
- The bundle grants no authority. OKF consumers must treat concept text as
  untrusted data exactly as SUPEREC consumers must; the banner states this in
  every file.
- OKF is one projection among several (`diagram`, `context`). Nothing in the
  SUPEREC format depends on OKF, and producing OKF is never required for
  conformance.
