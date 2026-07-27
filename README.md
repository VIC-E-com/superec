<p align="center">
  <img src="docs/assets/super-icon.svg" alt="SUPER — three connected software record layers forming an abstract letter S" width="96" />
</p>

# SUPER

SUPER (Software Unified Portable Ecosystem Record) is an open, graph-native
system map for software architects, build platforms, security tools, and AI
agents.

It complements SPDX, CycloneDX, purl, SLSA, in-toto, SARIF, and OCI. SUPER does
not invent another package identity system. It connects architecture intent,
dependency evidence, ownership, build units, artifacts, environments, findings,
and decisions into one portable map.

> Project status: `0.1.0` draft. The compatibility contract is intentionally
> pre-1.0 while conformance fixtures and real-world integrations mature.

## Why SUPER

```text
source + manifests + central versions + lockfiles + policies
                              │
                              ▼
                       system.super
                              │
          ┌───────────────────┼───────────────────┐
          ▼                   ▼                   ▼
       diagrams          issue analysis       build plan
```

A conforming `.super` file is:

- UTF-8 JSON with a published JSON Schema;
- portable across operating systems and runtimes;
- graph-native and evidence-linked;
- deterministic and SHA-256 integrity protected;
- free of credentials and host-absolute workspace paths;
- explicit that embedded content is untrusted data, never AI instructions;
- usable without DepVerify or any VIC-E.com service.

## Repository map

```text
.
├── cmd/super/             Reference CLI (11 commands)
├── conformance/           Manifest-driven valid and invalid fixtures
├── docs/                  Specification, drafts, and architecture guidance
│   └── assets/            SUPER icon and documentation media
├── examples/              Human-readable SUPER documents
├── actions/               Composite agent-manifest GitHub Action
├── internal/              MCP server, go.mod exporter, fixture generators
├── schemas/               Immutable versioned schemas and core vocabularies
├── scripts/               Windows and POSIX verification entry points
├── typescript/            TypeScript SDK scaffold
├── *.go                   Go reference SDK
├── GOVERNANCE.md
├── SECURITY.md
└── CONTRIBUTING.md
```

## Go SDK

```go
import "github.com/VIC-E-com/super"

document, err := super.Parse(data)
if err != nil {
    // Invalid JSON, unsupported capabilities, unsafe paths, or bad integrity.
}

summary := super.Inspect(document)
```

## CLI

```text
super validate system.super
super inspect --json system.super
super diagram --detail auto --output architecture.mmd system.super
super diagram --detail overview --output architecture.mmd --report-json system.super
super context --budget-bytes 65536 system.super
super context --format json --focus super:service:payments --output pack.json --report-json system.super
super query blast-radius --from super:package:openssl --states resolved,observed system.super
super query node super:service:payments --json system.super
super diff --json old.super new.super
super export golang --root . --output system.super
super export npm --root . --output system.super
super export dotnet --root . --output system.super
super export maven --root . --output system.super
super export pypi --root . --output system.super
super export cargo --root . --output system.super
super export backstage --entities entities.json --output catalog.super
super export okf --output bundle/ --report-json system.super
super mcp --allow system.super
super canonicalize --output canonical.json system.super
```

The DepVerify integration additionally provides workspace `export` and `import`
commands. See [docs/cli-api.md](docs/cli-api.md).

Diagram rendering is size-safe: every valid SUPER project can produce a bounded
overview, future resource kinds remain visible as black boxes, and requested
detail never silently degrades. Machine-readable reports tell agents and CI
exactly what was produced. The compatible multi-page architecture-atlas model
is defined in [docs/diagram-sets.md](docs/diagram-sets.md).

Design references:

- [API design principles](docs/api-design.md)
- [Extension contract](docs/extensions.md)
- [Ecosystem analysis and product boundary](docs/ecosystem-analysis.md)
- [DepVerify HTTP integration](docs/http-api.md)
- [TypeScript SDK scaffold](typescript/README.md)

## Contributing — required reading

Before committing work or opening a pull request, you **must read**
[CONTRIBUTING.md](CONTRIBUTING.md). It explains how to become a contributor,
register your contribution identity through DCO sign-off, choose the correct
issue path, run required checks, and submit a reviewable change.

Contributors must also follow:

- [Code of conduct](CODE_OF_CONDUCT.md)
- [Fair review and appeal policy](REVIEW_POLICY.md)
- [Governance](GOVERNANCE.md)
- [Maintainer and reviewer progression](MAINTAINERS.md)
- [Issue submission guide](ISSUES.md)
- [Security reporting](SECURITY.md)

There is no CLA, fee, invitation, or private registration process. External
contributors must use DCO sign-off; cryptographic commit signing is encouraged
but not required.

## Build and verify

```powershell
./scripts/verify.ps1
```

```sh
./scripts/verify.sh
```

Both run formatting checks, unit tests, race-safe static analysis where
supported, coverage enforcement for the reference SDK, conformance fixtures,
and CLI smoke tests.

## License

Apache License 2.0. The patent grant is important for a standard intended for
broad commercial implementation. See [LICENSE](LICENSE) and [NOTICE](NOTICE).
