# Diagram sets and architecture atlases

## Purpose

A serious software estate contains more detail than any single useful canvas
can display. SUPEREC calls its scalable multi-page projection an
**architecture atlas**: one deterministic, navigable diagram set derived from
one canonical SUPEREC digest.

```sh
superec diagram-set --output architecture.superec-diagrams system.superec
```

The single-canvas `superec diagram` command remains ideal for small maps and
bounded overviews. `diagram-set` is the lossless navigation surface for large
systems.

## Semantic zoom

The atlas follows a stable drill-down model inspired by proven architecture
viewpoints and map-style semantic zoom:

1. **Level 0 — landscape:** a bounded estate view grouped by resource kind,
   with counted relationship and finding flows;
2. **Level 1 — inventory:** resources partitioned by semantic kind and stable
   resource-ID order;
3. **Level 2 — topology:** exact typed relationships partitioned by
   relationship type, with endpoint context and explicit cross-page
   boundaries; and
4. **findings:** bounded risk pages connected to their affected resources.

Consumers use `resourceIds` in the manifest to implement search, backlinks,
local-graph drill-down, and “where is this resource shown?” without parsing
untrusted Mermaid labels.

## Output contract

The command writes one logical directory atomically. A target may be new or
empty; a non-empty directory is rejected so stale pages cannot survive a
regeneration.

```text
architecture.superec-diagrams/
├── manifest.json
├── index.mmd
├── 01-resources-build-unit-001.mmd
├── 01-resources-package-001.mmd
├── 02-relationships-contains-001.mmd
├── 02-relationships-depends-on-001.mmd
└── 03-findings-001.mmd
```

`manifest.json` uses `superec-diagram-set/0` and records:

- the canonical source digest and SUPEREC specification version;
- renderer and projection-profile identifiers;
- stable page IDs, levels, parents, kinds, filenames, and SHA-256 digests;
- resource IDs shown on every detail page;
- node, edge, byte, fact, and black-box-boundary counts;
- published per-page budgets; and
- `allFactsAccounted`, which is true only when detail-page ownership totals
  exactly match the canonical resource, relationship, and included-finding
  totals.

The overview may repeat counted context and topology pages may repeat endpoint
nodes. Those are visual navigation aids. Each canonical resource,
relationship, and finding is *owned* by exactly one detail page in the
manifest, preventing double-counting by agents.

## Published safety budgets

Every detail page is limited to 160 Mermaid nodes, 240 Mermaid edges, and
262,144 UTF-8 bytes. High-cardinality groups are sharded by stable IDs, so
project size changes the number of pages rather than the reliability of any
page. Clients should load and render only the active page.

If a page violates a renderer budget, SUPEREC replaces it with an explicit
black-box boundary and records the fallback reason. Unsupported or future
resource kinds also remain visible as black boxes. The canonical record and
manifest fact counts remain authoritative; the renderer never silently drops
or guesses semantics.

## Automation

```sh
superec diagram-set --output architecture.superec-diagrams --report-json system.superec
```

`--report-json` returns the output path, source digest, file/page counts,
canonical fact totals, and `allFactsAccounted`. Use `--exclude-findings` when a
distribution must omit finding pages.

Agents should verify a selected page against its manifest digest before
rendering or summarizing it. Humans begin at `index.mmd`; interactive clients
should add search, breadcrumbs, previous/next controls, backlinks, and
resource-local drill-down from the same manifest.
