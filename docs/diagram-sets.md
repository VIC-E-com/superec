# Diagram sets

## Purpose

A serious software estate may contain more detail than any single useful
canvas can display. SUPEREC calls the scalable multi-page projection an
**architecture atlas**: one deterministic diagram set derived from one
canonical SUPEREC digest.

The current `diagram` SDK and CLI establish the compatible foundation:

- stable `auto`, `overview`, `standard`, and `complete` detail names;
- a bounded overview that accounts for every graph fact;
- explicit black boxes for unsupported or future resource semantics;
- requested-versus-produced detail and fallback reasons;
- stable `superec-diagram-report/0` machine metadata; and
- `diagramSetSuggested` when one canvas cannot safely carry requested detail.

## Set contract

An atlas writer will produce one directory as an atomic logical set:

```text
architecture.superec-diagrams/
├── manifest.json
├── index.mmd
├── 01-systems.mmd
├── 02-build.mmd
├── 03-dependencies-001.mmd
├── 04-dependencies-002.mmd
└── 05-findings.mmd
```

`manifest.json` identifies the SUPEREC source digest, renderer version,
projection profile, stable page IDs, filenames, counts, page relationships,
black-box boundaries, and digest of every generated page. Agents navigate the
set without scraping labels; humans begin at `index.mmd` and drill down
predictably.

## Partition rules

Pages are deterministic projections, not arbitrary chunks:

1. partition by system and containment boundary where available;
2. place build units, artifacts, and deployment paths near their owning system;
3. shard high-cardinality dependency groups by stable resource-ID order;
4. represent cross-page relationships with typed black-box boundary nodes;
5. include relationship and finding counts so every canonical fact is
   accounted for exactly once in the manifest; and
6. keep every page within published node, edge, label, byte, and render-time
   budgets.

Unknown optional semantics remain inert data. A renderer may label them as a
future-kind black box, preserve graph connectivity, and record the limitation;
it may not guess their meaning.

## Compatibility

The atlas extends, rather than replaces, `RenderDiagram` and `superec diagram`.
Existing single-file commands retain their behavior. The set writer reuses the
same projection planner and report vocabulary, allowing new SDK and CLI
operations without changing `.superec` files or existing integrations.
