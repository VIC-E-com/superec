# CLI and SDK API

## Reference CLI

### Validate

```text
super validate [--json] FILE|-
```

Validates size, UTF-8, duplicate members, envelope, version, capabilities,
trust semantics, workspace, graph referential integrity, paths, extensions,
and canonical digest.

### Inspect

```text
super inspect [--json] FILE|-
```

Validates and prints a safe summary of profile, capabilities, generator,
workspace, graph counts, finding count, and digest.

### Canonicalize

```text
super canonicalize [--output FILE|-] FILE|-
```

Requires a valid document, emits RFC 8785 canonical JSON, and writes files
atomically without replacing symbolic links or non-regular targets.

### Diagram

```text
super diagram [--format mermaid] [--output FILE|-] [--exclude-findings] FILE|-
```

Validates the document and renders a deterministic Mermaid system map. Resource,
relationship, and finding labels are escaped as untrusted display data. The
command never executes Mermaid or opens a browser; stdout remains safe for
pipelines and documentation generators.

### Version

```text
super version [--json]
```

Prints CLI and specification versions.

### Exit codes

| Code | Meaning |
|---|---|
| `0` | Success. |
| `1` | Operational/read/write/internal failure. |
| `2` | Invalid command usage. |
| `4` | Invalid or nonconforming SUPER input. |

`-` is stdin for input and stdout for output. Raw output never shares stdout
with status text.

## Go SDK

```go
document, err := super.Parse(data)
document, err := super.Read(reader)
document, err := super.ReadFile(filename)
err := super.Validate(document)
summary := super.Inspect(document)
digest, err := super.Digest(document)
canonical, err := super.Canonicalize(data)
data, err := super.Marshal(document)
diagram, err := super.RenderDiagram(document, super.DiagramOptions{})
```

Builders:

```go
document, err := super.NewWorkspaceDocument(input, graph, options)
graph, err := super.NewDependencyGraph(repository, dependencies)
id := super.StableID(kind, ecosystem, name, version)
```

Validation failures use `*super.ValidationError` with stable `code`, `path`, and
message fields for CLI, API, and AI consumers.

## DepVerify integration

DepVerify adds:

```text
depverify super export --output FILE [--workspace NAME_OR_ID] [--inventory]
depverify super import --input FILE --root DIRECTORY [--name NAME]
depverify super validate FILE [--json]
depverify super inspect FILE [--json]
depverify super diagram [--output FILE|-] [--exclude-findings] FILE|-
```

Its HTTP API exports and imports workspaces and exposes validation. Product
integration must consume the SDK; it may not redefine SUPER semantics. See
`docs/http-api.md` for the complete loopback HTTP contract.
