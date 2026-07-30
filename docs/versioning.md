# Versioning and compatibility

`VERSION`, `version.go`, the schema directory, CLI build metadata, changelog,
specification document, and `typescript/package.json` are checked together by
build scripts on both PowerShell and POSIX surfaces.

## Release builds versus CI builds

The release version changes only by a deliberate release decision. CI and
nightly builds are identified with SemVer build metadata instead:
`superec-0.1.0+ci.42` is precedence-equal to `0.1.0` while remaining unique per
run (`BUILD_METADATA=ci.<run-number>` in CI, `-BuildMetadata` /
`BUILD_METADATA` in the build scripts). Build metadata never changes the
specification version, document `specVersion`, or migration keys.

## Releasing

A release is a deliberate act, driven by a tag, never by a build:

1. Decide the version and update every surface in one commit: `VERSION`,
   `version.go`, `schemas/<version>/`, `docs/specification/<version>.md`,
   `CHANGELOG.md`, and `typescript/package.json`.
2. `scripts/check-version.ps1`/`.sh` must pass (CI enforces it again).
3. Tag and push: `git tag -a v0.1.1 -m "SUPEREC 0.1.1" && git push origin v0.1.1`.
4. The [release workflow](../.github/workflows/release.yml) resolves the tag,
   rejects it when it disagrees with `VERSION`, runs the full POSIX
   verification gate and the TypeScript suite, builds the six-target matrix
   with plain `superec-<version>-<os>-<arch>` names, signs platform-specific
   binaries, rebuilds `SHA256SUMS`, and records GitHub-hosted keyless provenance
   for every final binary before publishing the GitHub Release. Tag suffixes
   (`v0.2.0-rc.1`) publish as prereleases. `workflow_dispatch` offers the same
   flow without a tag.

The published asset names and checksum manifest are exactly what the
agent-manifest action's pinned download mode consumes.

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
