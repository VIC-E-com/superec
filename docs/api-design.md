# API design principles

The SUPEREC API is optimized for predictable use in enterprise automation,
interactive debugging, and generated code.

## One vocabulary

The same nouns have the same meaning in the file, SDK, CLI, diagnostics, and
documentation:

| Concept | File | Go SDK | CLI |
|---|---|---|---|
| complete map | `Document` | `Document` | input `FILE|-` |
| graph node | `resource` | `Resource` | inspect/diagram output |
| directed edge | `relationship` | `Relationship` | inspect/diagram output |
| diagnosed issue | `finding` | `Finding` | inspect/diagram output |
| supporting fact | `evidence` | `Evidence` | validation paths |
| vendor data | `extensions` | `Extensions` | preserved automatically |

Public names use complete words. Abbreviations are retained only when they are
the domain name (`ID`, `CI`, `JSON`, `SDK`, `URL`).

## Small orthogonal operations

```go
document, err := superec.Parse(data)
document, err := superec.Read(reader)
document, err := superec.ReadFile(filename)
err := superec.Validate(document)
summary := superec.Inspect(document)
data, err := superec.Marshal(document)
digest, err := superec.Digest(document)
diagram, err := superec.RenderDiagram(document, options)
```

Parsing validates integrity and never performs I/O beyond the supplied bytes.
Rendering never mutates the document. File I/O is separate from data
transformation. Builders accept typed inputs and return fully valid documents.

## Debug contract

Every conformance failure is a `ValidationError` with:

- stable `Code` for programmatic branching;
- `Path` identifying the failing field;
- concise `Message` safe for logs and users;
- optional wrapped `Cause` for local diagnosis.

CLI commands use stable exit codes and keep machine output on stdout separate
from diagnostics on stderr. `--json` is deterministic automation output.
Commands accept `-` for pipelines and write files atomically.

## Test contract

The SDK is pure enough to test without services, credentials, clocks, or
network access. Time and generator identity enter through `BuildOptions`.
Conformance fixtures are language-neutral. Deterministic IDs, ordering,
canonicalization, integrity, and diagram output make failures reproducible.

The reference implementation requires 100% statement coverage, but coverage is
only a floor. Tests must include invalid UTF-8, duplicate members, corruption,
unknown required capabilities, unsafe paths, graph errors, extension bounds,
atomic-output safety, migrations, and untrusted labels.

## Compatibility

- Existing JSON names do not change within a specification major.
- Existing public SDK names remain source compatible within a stable SDK major.
- Schemas are immutable after publication.
- New optional facts use extensions.
- New required meaning uses a capability major.
- Document upgrades are explicit, planned, and report every applied step.

Simple names are a compatibility feature. Synonyms and convenience aliases are
not added unless they remove repeated error-prone code across implementations.
