# Ecosystem analysis and product boundary

No credible universal format should attempt to replace every successful
software standard. SUPEREC's opportunity is the missing joined map between them.

| Existing system | What it does exceptionally well | What SUPEREC should do |
|---|---|---|
| SPDX, CycloneDX | SBOM components, licenses, security metadata | Preserve IDs and relationships; connect them to architecture and evidence |
| purl, CPE, SWID | Component identity | Reuse unchanged |
| npm, NuGet, Maven, Gradle, PyPI, Go, Cargo lock/manifests | Ecosystem-native declaration and resolution | Record claims, provenance, scope, and disagreement without replacing source files |
| Bazel, Buck, Pants, Nx, Gradle, MSBuild | Executable build graphs | Describe provider-neutral build intent and evidence; generate reviewed projections |
| Nix, Guix, dev containers | Reproducible environments | Link environment/toolchain intent and artifacts |
| SLSA, in-toto, DSSE, Sigstore | Provenance and authenticated attestations | Reference and map attestations; do not invent another signature language |
| SARIF, OSV, OpenVEX, CSAF | Findings and vulnerability status | Preserve identifiers and attach results to graph subjects |
| C4, Structurizr, ArchiMate | Architecture viewpoints and diagrams | Generate viewpoints from the evidence-backed graph |
| Backstage catalog | Service ownership and developer portal metadata | Exchange catalog facts and connect them to build/dependency reality |
| OpenAPI, AsyncAPI, protobuf | Interface contracts | Represent contracts as resources and service relationships |
| OpenTelemetry | Runtime topology and observations | Add observed relationships without confusing them with declared intent |
| Terraform, Kubernetes, Helm | Infrastructure/deployment desired state | Connect deployments and environments while leaving execution to native tools |
| Renovate, Dependabot | Dependency update automation | Feed them precise ownership, policy, and conflict context |

## The defensible differentiator

SUPEREC is useful when a question crosses tool boundaries:

- Which central `.NET` `Versions.props` value governs this project, and what
  lock/build/deployment evidence confirms it?
- Which service, owner, artifact, deployment, and policy are affected by a
  vulnerable transitive package?
- What is declared, resolved, built, and observed, and where do they disagree?
- Which build units can run in parallel, and which generator assumptions remain
  unproven?
- Can an architect or AI agent understand the system without executing the
  repository?

Those answers require a typed graph, provenance, state, confidence, findings,
and trust semantics in one portable artifact.

## Adoption test

SUPEREC should not call itself a stable universal standard until:

1. at least two independent SDKs read and write identical conformance fixtures;
2. large polyglot repositories can round-trip without losing owned extensions;
3. exporters cover central versions, lockfiles, build units, and runtime facts;
4. diagram and build projections cite graph/evidence IDs;
5. migration tooling proves multi-version upgrades;
6. neutral governance and a public extension registry exist.

The strongest initial product is a trustworthy interchange format plus an
excellent validator, diagrammer, and SDK. Build generation should follow once
the underlying build-intent capability has real cross-platform examples.
