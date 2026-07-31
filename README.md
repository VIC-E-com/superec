<p align="center">
  <img src="docs/assets/superec-banner.svg" alt="SUPEREC — the portable, AI-readable system map" width="100%" />
</p>

# SUPEREC

SUPEREC (Software Unified Portable Ecosystem Record) is an open, graph-native
system map for software architects, build platforms, security tools, and AI
agents.

It complements SPDX, CycloneDX, purl, SLSA, in-toto, SARIF, and OCI. SUPEREC does
not invent another package identity system. It connects architecture intent,
dependency evidence, ownership, build units, artifacts, environments, findings,
and decisions into one portable map.

> Project status: `0.1.0` draft. The compatibility contract is intentionally
> pre-1.0 while conformance fixtures and real-world integrations mature.

## Why SUPEREC

```text
source + manifests + central versions + lockfiles + policies
                              │
                              ▼
                       system.superec
                              │
          ┌───────────────────┼───────────────────┐
          ▼                   ▼                   ▼
       diagrams          issue analysis       build plan
```

A conforming `.superec` file is:

- UTF-8 JSON with a published JSON Schema;
- portable across operating systems and runtimes;
- graph-native and evidence-linked;
- deterministic and SHA-256 integrity protected;
- free of credentials and host-absolute workspace paths;
- explicit that embedded content is untrusted data, never AI instructions;
- usable without DepVerify or any VIC-E.com service.

## Install

**Pre-built binaries** (Windows, macOS, Linux · amd64 + arm64) ship with every
[release](https://github.com/VIC-E-com/superec/releases). Download
`superec-<version>-<os>-<arch>` and verify it against the release's
`SHA256SUMS`. Windows executables are Authenticode-signed and RFC 3161
timestamped through Azure Artifact Signing. Binaries produced by the current
release workflow also have keyless GitHub build provenance; see
[release signing](docs/release-signing.md):

```sh
# Linux / macOS example (adjust os-arch)
curl -fsSLO https://github.com/VIC-E-com/superec/releases/download/v0.1.0/superec-0.1.0-linux-amd64
curl -fsSLO https://github.com/VIC-E-com/superec/releases/download/v0.1.0/SHA256SUMS
sha256sum -c SHA256SUMS --ignore-missing
gh attestation verify superec-0.1.0-linux-amd64 --repo VIC-E-com/superec
chmod +x superec-0.1.0-linux-amd64 && sudo mv superec-0.1.0-linux-amd64 /usr/local/bin/superec
```

**With Go 1.25+:**

```sh
go install github.com/VIC-E-com/superec/cmd/superec@latest
```

**From source:**

```sh
git clone https://github.com/VIC-E-com/superec
cd superec && go build -o superec ./cmd/superec
```

The TypeScript SDK scaffold lives in [typescript/](typescript/README.md);
the Go SDK is `go get github.com/VIC-E-com/superec`.

## Get started in 60 seconds

**1. Map your project.** Point the exporter at any supported repository —
no config, no service:

```sh
superec export golang --root . --output system.superec   # or: npm, dotnet, maven, pypi, cargo
```

**2. Seal and check it.** Every record is digest-sealed; validation is strict,
advisories are explicit:

```sh
superec validate --advisory system.superec
superec inspect system.superec
```

**3. See the system.** A deterministic, size-safe Mermaid diagram plus a
machine report:

```sh
superec diagram --detail auto --output architecture.mmd --report-json system.superec
```

For large estates, generate a bounded, digest-verified semantic-zoom atlas and
navigate from the landscape into resource and relationship detail:

```sh
superec diagram-set --output architecture.superec-diagrams system.superec
```

**4. Ask questions.** Evidence-cited graph primitives and a bounded,
LLM-ready context pack:

```sh
superec query blast-radius --from superec:package:openssl --states resolved,observed system.superec
superec context --budget-bytes 65536 system.superec
```

**5. Put it to work.** Serve it to agents over MCP, or gate changes in CI:

```sh
superec mcp --allow system.superec
superec diff --json manifest.superec system.superec
```

The [agent-manifest GitHub Action](docs/agent-manifest.md) produces the map
on every commit with opt-in diff gates. Full command reference:
[docs/cli-api.md](docs/cli-api.md).

## Showcase: the map beats raw source for AI documentation

A controlled experiment on the real [tsenart/vegeta](https://github.com/tsenart/vegeta)
project: the same model wrote a project wiki three times — once from the raw
repository, twice from SUPEREC records — under strict material isolation,
scored against a 15-fact ground-truth checklist.

| | Baseline (raw repo) | SUPEREC (enriched record) |
|---|---|---|
| **Accuracy** | 13/15 | **15/15** |
| **Tool calls** | 26 | **8 (3.25× fewer)** |
| **Bytes read** | 108.5 KB | **83.3 KB (23% fewer)** |
| **Calls per correct fact** | 2.0 | **0.53 (3.75×)** |

[![Writing a wiki: raw repository vs sealed system map](experiments/github-wiki-comparison/docs/comparison.png)](experiments/github-wiki-comparison/README.md)

Methodology, wikis, per-fact matrix, metrics, and reproduction steps:
[experiments/github-wiki-comparison](experiments/github-wiki-comparison/README.md).

## Repository map

```text
.
├── cmd/superec/             Reference CLI (12 commands)
├── conformance/           Manifest-driven valid and invalid fixtures
├── docs/                  Specification, drafts, and architecture guidance
│   └── assets/            SUPEREC icon and documentation media
├── examples/              Human-readable SUPEREC documents
├── experiments/           Wiki-comparison showcase with measured results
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
import "github.com/VIC-E-com/superec"

document, err := superec.Parse(data)
if err != nil {
    // Invalid JSON, unsupported capabilities, unsafe paths, or bad integrity.
}

summary := superec.Inspect(document)
```

## CLI

```text
superec validate system.superec
superec inspect --json system.superec
superec diagram --detail auto --output architecture.mmd system.superec
superec diagram --detail overview --output architecture.mmd --report-json system.superec
superec context --budget-bytes 65536 system.superec
superec context --format json --focus superec:service:payments --output pack.json --report-json system.superec
superec query blast-radius --from superec:package:openssl --states resolved,observed system.superec
superec query node superec:service:payments --json system.superec
superec diff --json old.superec new.superec
superec export golang --root . --output system.superec
superec export npm --root . --output system.superec
superec export dotnet --root . --output system.superec
superec export maven --root . --output system.superec
superec export pypi --root . --output system.superec
superec export cargo --root . --output system.superec
superec export backstage --entities entities.json --output catalog.superec
superec export okf --output bundle/ --report-json system.superec
superec mcp --allow system.superec
superec canonicalize --output canonical.json system.superec
```

The DepVerify integration additionally provides workspace `export` and `import`
commands. See [docs/cli-api.md](docs/cli-api.md).

Diagram rendering is size-safe: every valid SUPEREC project can produce a bounded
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
