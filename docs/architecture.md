# Architecture

## System-map first

SUPEREC stores the authoritative graph. Diagrams, tables, build DAGs, blast-radius
views, ownership maps, and AI summaries are projections. Presentation state
cannot redefine edge direction or dependency semantics.

The map supports multiple architectural altitudes:

```text
portfolio
  └─ system
      └─ service
          └─ repository
              ├─ build-unit
              │   └─ produces → artifact
              └─ depends-on → package
```

Evidence files connect declarations to resources, and findings connect risks to
affected nodes. This allows an architect to zoom without changing source data.

## Standards synthesis

| Standard | SUPEREC reuse |
|---|---|
| SPDX / CycloneDX | Components, SBOM relationships, licenses and services. |
| purl / CPE / SWID | External software identity. |
| SLSA / in-toto | Build provenance and attestations. |
| DSSE / Sigstore | Future authenticated envelope/signature profile. |
| SARIF | Analysis-result and location mapping. |
| OpenVEX / CSAF / OSV | Vulnerability identity and status. |
| OCI | Future content-addressed federation/distribution. |
| OpenTelemetry | Future runtime observation mapping. |
| JSON Schema / RFC 8785 | Validation and deterministic integrity. |

SUPEREC does not attempt to improve package coordinates or vulnerability IDs.
Its differentiator is joining these facts with architecture and build intent.

## Trust boundaries

Parsing is pure and non-executing. Build descriptions are inert plans. URLs are
identifiers, not fetch directives. Secret references are names, not values.
Agents receive authority from their caller and trusted policy, never a SUPEREC
file. These rules are machine-visible in every conforming envelope.

## Federation and scale

Interactive workspace documents are bounded for mobile and offline use.
Enterprise graph stores can partition by stable external identifiers, digest
documents, and retain external maps. A future federation profile can use OCI or
content-addressed objects while keeping resource and relationship semantics.

## Projection boundary

Diagrams and generated build files are deterministic projections, never the
authority. `superec diagram` proves this boundary by rendering portable Mermaid
from the graph while escaping every document-provided label. Future build
generators must likewise cite input resource and evidence IDs, emit reviewable
output, and require a separate trusted action to execute it.
