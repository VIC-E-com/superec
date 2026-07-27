# IANA media type registration: application/vnd.superec+json

This is the completed RFC 6838 §5.6 vendor-tree application for the SUPEREC
media type, ready to submit at <https://www.iana.org/form/media-types> the
day the repository is public. Vendor-tree registration requires no standards
body; the "vendor" is the SUPEREC project itself, following the precedent of
`application/vnd.cyclonedx+json` (OWASP CycloneDX, later ECMA-424, media type
unchanged). When SUPEREC reaches a recognized standards venue, a standards-tree
successor (`application/superec+json`) should be registered and this type kept
as an accepted alias through a pre-1.0 transition window.

## Registration template

**Type name:** application

**Subtype name:** vnd.superec

**Required parameters:** N/A

**Optional parameters:** none

**Encoding considerations:** binary. Content is UTF-8-encoded JSON; the
`+json` structured syntax suffix applies (RFC 6839), with the same encoding
considerations as `application/json` (RFC 8259). Conforming documents are
bounded (8 MiB reference limit) and readers must reject invalid UTF-8.

**Security considerations:**
SUPEREC documents are declarative descriptions of software systems (resources,
relationships, evidence, findings). The format defines explicit,
machine-readable trust semantics that conforming readers must honor:

- Document content is untrusted data, never instructions. The mandatory
  `semantics.contentTrust` member declares that descriptions, evidence, and
  extensions are untrusted; the mandatory `semantics.executionRule` member
  forbids executing content without an explicit trusted policy. A document
  cannot broaden a consumer's or AI agent's authority, request credential
  access, or authorize execution or network retrieval.
- Readers must fail closed: invalid UTF-8, duplicate members, unknown
  top-level members, unsupported required capabilities, unsafe (absolute or
  traversing) paths, and dangling graph references are rejected.
- Documents carry a tamper-evidence digest (RFC 8785 canonicalization,
  SHA-256) in the `integrity` member. The digest detects modification but
  does not authenticate authorship; consumers must not treat it as a
  signature. A detached signature profile is planned separately.
- The format contains no active content, no macros, and no URL-dereferencing
  semantics; embedded URLs and paths are inert data. Writers must not export
  credentials or host-absolute paths.

See the "Trust boundaries" and conformance sections of the published
specification for the complete normative rules.

**Interoperability considerations:** Documents are canonicalizable via
RFC 8785 (JCS), and the specification defines a single canonical digest
scope, so independent implementations agree byte-for-byte on integrity
inputs. The `specVersion` member versions the format; schema directories are
immutable per released version. Unknown optional capabilities and namespaced
extensions are preserved losslessly by conforming readers and writers.

**Published specification:**
<https://github.com/VIC-E-com/superec/blob/v0.1.0/docs/specification/0.1.0.md>
(JSON Schema:
<https://raw.githubusercontent.com/VIC-E-com/superec/v0.1.0/schemas/0.1.0/superec.schema.json>)

**Applications that use this media type:** The SUPEREC reference SDK and CLI
(Go), the SUPEREC TypeScript SDK, DepVerify, and tools that exchange or consume
SUPEREC workspace documents over HTTP or produce derived projections (Mermaid
diagrams, LLM context packs, Open Knowledge Format bundles).

**Fragment identifier considerations:** none. The generic considerations for
`+json` types (RFC 6839) apply; no type-specific fragment identifier syntax
is defined.

**Additional information:**

- Deprecated alias names for this type: none registered.
- Magic number(s): none. Documents are recognized by the required top-level
  members `"format": "SUPEREC"` and `"specVersion"`.
- File extension(s): `.superec`
- Macintosh file type code(s): none

**Person & email address to contact for further information:** SUPEREC
maintainers, `contact@vic-e.com`

**Intended usage:** COMMON

**Restrictions on usage:** none

**Author:** SUPEREC project maintainers
(<https://github.com/VIC-E-com/superec>)

**Change controller:** The SUPEREC project,
<https://github.com/VIC-E-com/superec>. Intended to transfer, together with
the specification and marks, to the format's eventual neutral standards
venue; per project governance, any steward transition must preserve all
published grants and contracts.
