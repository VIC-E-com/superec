# Draft: Edge identity and typed constraints

Status: **Draft for SUPEREC 0.2.0** (2026-07-26). Nothing in this document
changes SUPEREC 0.1.0. Section 4 defines a 0.1.0-compatible interim form so
writers can cite edges today.

## 1. Problem

Findings, reports, and external systems need to cite a relationship. SUPEREC
0.1.0 gives relationships no identifier, so a finding that is *about* an edge
must either invent a fake resource or cite both endpoints and hope the reader
infers which relationship is meant. Separately, dependency constraints travel
as free-text attributes, so two writers encode the same pin differently.

## 2. Edge identity

The citable identifier of a relationship is:

```text
superec:edge:<lowercase-hex sha256>
```

computed over the NUL-joined tuple `(from, to, type, scope)`:

```text
sha256( from + U+0000 + to + U+0000 + type + U+0000 + scope )
```

Design rules:

- **State is not part of edge identity.** An edge keeps its ID across
  `declared → resolved` and every other state transition, so citations stay
  valid as the graph matures.
- The ID is derivable by any implementation from the edge alone — no registry,
  no ordering, no attributes.
- The **diff identity** is the 5-tuple `(from, to, type, scope, state)` (see
  `docs/cli-api.md`, `superec diff`). Citation and diffing answer different
  questions: a citation must survive a state move; a diff must detect one.
- `superec:edge:` IDs are not resources. They never appear in `resources` and
  never satisfy `from`/`to` references.

## 3. Typed constraint object

Dependency-bearing predicates (`depends-on`, `resolves-to`, `constrains`)
SHOULD carry the constraint as typed attributes instead of free text:

| Attribute | Content |
|---|---|
| `constraint` | The declared constraint expression in the ecosystem's grammar (for example `^1.2.3`, `>=3.11,<3.14`, `[1.0,2.0)`). |
| `resolution` | How the version was established: `declared`, `central`, `override`, `lock`, or `inferred`. |
| `pinned-version` | The exact resolved version when one is established by lock or central evidence. |

Rules:

- `resolution` values form an open vocabulary; writers SHOULD use the listed
  tokens so gates stay configurable.
- Evidence citation rules are unchanged: every constraint claim cites the
  repository-relative file that proves it, with `source-manifest`,
  `central-version`, or `lockfile` evidence kinds.
- Attributes remain advisory data; no validation rule depends on them.

## 4. Findings citing edges

**0.2.0 form (draft):** `finding.subjects` MAY contain `superec:edge:` IDs
alongside resource IDs. Validation resolves them against the document's
relationships.

**0.1.0-compatible interim form:** a finding cites an edge by:

1. placing the edge's endpoints in `subjects` (both `from` and `to`), and
2. placing the edge ID in `attributes["edge"]`.

Consumers reading either form can reconstruct the citation deterministically.
The shipped fixture `conformance/valid/edge-identity.superec` demonstrates the
interim form and is verified self-consistent by the conformance suite (the
embedded ID recomputes from the edge).

## 5. Identifier grammars

Identifier `type` values from the core vocabulary carry these grammars:

| Type | Grammar |
|---|---|
| `purl` | Package URL: `pkg:<type>/<namespace>/<name>@<version>` |
| `oci` | `<registry>/<repository>:<tag>` (digest-pinned form preferred) |
| `sha256` | 64 lowercase hexadecimal characters |
| `git` | `<clone URL>#<40-hex commit>` |
| `homepage` | HTTP(S) URL |

A future verification object (attestation of how an identifier was
established) is deferred until a second writer needs it; today identifier
confidence rides on the relationship evidence that cites the identifier's
source file.
