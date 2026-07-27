# Versioning and compatibility

`VERSION`, `version.go`, the schema directory, CLI build metadata, changelog,
specification document, and `typescript/package.json` are checked together by
build scripts on both PowerShell and POSIX surfaces.

## Specification

- Versioned schema directories are immutable after release.
- Patch: editorial clarification or validator defect that does not change valid
  document meaning.
- Minor: backward-compatible optional semantics in a stable major.
- Major: incompatible envelope or semantic change.
- During `0.x`, breaking changes increment the minor version and include
  migration notes and fixtures.

## Capabilities

Capability identifiers have an independent semantic major: `name/major`.
Unknown required capabilities fail. Optional capabilities may be ignored.

## SDK and CLI

SDK/CLI releases use the repository version. A release states which
specification versions it reads and writes. Readers should diagnose a newer
unsupported document rather than silently reinterpret it.

