# Backstage catalog mapping profile

`superec export backstage --entities FILE` maps a Backstage Software Catalog
entities dump (the JSON returned by the catalog's entities API, either a bare
array or an `{"items": []}` wrapper) onto a sealed SUPEREC document. The
exporter is static and offline: it never contacts a Backstage instance, and
it accounts for everything it does not represent instead of dropping it.

This profile is normative for the exporter so two implementations map the
same catalog identically.

## Direction and intent

Catalog content enters the graph as **claims** (`state: "declared"`), never
as verified reality. The point of the import is reconciliation: once build
reality arrives from manifest/lockfile exporters (`resolved`/`observed`
edges), `superec diff` and findings can surface where the catalog disagrees
with what is actually built — the drift the catalog itself has no mechanism
to represent.

## Kinds

| Backstage kind | SUPEREC kind |
|---|---|
| Component | `spec.type` when it is a valid token (`service`, `library`, `website`, …), else `component` |
| Resource | `spec.type` when it is a valid token (`database`, `queue`, …), else `resource` |
| API | `api` |
| System | `system` |
| Domain | `portfolio` |
| Group, User | `actor` |
| Location, Template, anything else | skipped and counted in the coverage finding |

Entities with a missing kind or an unusable name (empty, or containing
spaces, `/`, or `:`) are counted as `malformed`. Duplicate canonical refs
keep the first occurrence and count the rest.

## Identity

- Canonical entity ref: `kind:namespace/name`, lowercased, namespace
  `default` when absent — carried as the `backstage` typed identifier on
  every resource.
- Resource ID: `StableID(<mapped kind>, "backstage", <canonical ref>, "")` —
  deterministic and collision-free across imports.
- Display name: `metadata.title` when present, else `metadata.name`.

## Relations

Materialized `relations[]` entries are used when present; otherwise the same
relations are derived from spec fields (`owner`, `system`, `domain`,
`subcomponentOf`, `memberOf`, `dependsOn`, `providesApis`, `consumesApis`).
Only forward relation types produce edges; inverse types (`ownerOf`,
`hasPart`, `dependencyOf`, `apiProvidedBy`, `apiConsumedBy`, `hasMember`,
`parentOf`) are the same edge seen from the other end and are dropped to
avoid duplicates.

| Backstage relation | SUPEREC edge |
|---|---|
| `ownedBy` | owner `owns` entity |
| `partOf`, `childOf` | parent `contains` entity |
| `memberOf` | group `contains` user |
| `dependsOn` | entity `depends-on` target |
| `providesApi` | entity `implements` api |
| `consumesApi` | entity `calls` api |
| anything else | counted in the coverage finding |

Every edge carries `state: "declared"` and the attribute
`backstage.io:relation` naming the original relation type.

## Evidence versus URLs (resolved question)

SUPEREC evidence sources are repository-relative portable paths by
specification; catalog locations are URLs. The profile therefore never
fabricates evidence: imported edges carry **no** evidence entries, and the
provenance lives in token-keyed resource attributes instead —
`backstage.io:managed-by-location` (verbatim annotation),
`backstage.io:kind`, `backstage.io:namespace`, `backstage.io:type`,
`backstage.io:lifecycle`, plus `description` from `metadata.description`
(which also feeds the OKF export's `description` frontmatter).

## Unresolved references

A relation target absent from the input becomes a stub resource (mapped kind
from the ref's kind, `backstage.io:unresolved: "true"`): the catalog asserted
the target exists, and recording that assertion honestly beats dropping the
edge. Stubs are counted.

## Coverage finding

One `unsupported-format` finding (severity `info`) accounts for everything
not represented: `skipped-kinds`, `unknown-relations`, `unresolved-refs`,
`duplicate-entities`, `invalid-refs` (with bounded samples). No catalog
content disappears silently.

## Bounds and determinism

Input is bounded (8 MiB, ≤100000 entities); the same input bytes and options
produce byte-identical sealed documents (creation time comes from options,
resources sort by canonical ref, edges by endpoint/predicate).
