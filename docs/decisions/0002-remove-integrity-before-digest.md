# Decision 0002: remove integrity before digest computation

- Status: Proposed
- Authors: Victor
- Created: 2026-08-21
- Issue: Not yet filed
- Pull request: Not yet filed
- Supersedes: None

## Problem

SUPEREC specification 0.1.0 section 12 defines the digest scope as the RFC 8785
canonical document with the top-level `integrity` member removed. The Go reference
SDK attempted to implement this by assigning `Integrity{}` to a copied document
before JSON encoding. Go's `encoding/json` does not omit a zero-valued struct under
`omitempty`, so the resulting digest covered an empty `integrity` object instead.

That behavior contradicted the declared `document-without-integrity` scope and made
an independent conforming writer's record fail reference validation.

## Decision

The reference SDK must encode the document, remove the top-level `integrity` member,
then RFC 8785 canonicalize and SHA-256 hash the remaining object. Writers and readers
must use this same specification-defined digest. The schema and specification remain
unchanged because they already state the intended behavior.

## Constraints and invariants

- The document is bounded before digest verification by the existing parser limits.
- Unknown namespaced extensions remain present in the hashed envelope.
- No nested member named `integrity` is removed.
- Member order and indentation do not affect the result.
- Digest verification grants no authorship, trust, or execution authority.

## Alternatives considered

- Keep hashing an empty integrity object: rejected because it contradicts the
  published scope token and prevents independent implementations from interoperating.
- Change the schema field to a pointer so `omitempty` removes it: rejected because it
  changes the public Go data model when deletion from the encoded envelope is direct.
- Accept both digests indefinitely: rejected because the legacy calculation claims a
  scope it does not implement and weakens deterministic conformance.

## Ecosystem interoperability evidence

RFC 8785 canonicalization operates on the exact JSON value being protected. A
TokenSaver Rust implementation that removed `integrity` produced a stable digest that
the pre-fix Go validator rejected. After this correction, both implementations agree
on the SDK and Ponytails records and the reference CLI validates them.

## Compatibility and migration

This is a behavioral defect correction with stored-document impact. Records sealed by
the earlier Go SDK use a different digest and must be resealed by a corrected writer.
The document schema, specification version, capabilities, and graph meaning do not
change. The changelog calls out the migration explicitly.

## Security and AI trust impact

The change restores integrity verification to its declared scope and does not alter
the AI assurance boundary. Document content remains untrusted evidence, never a prompt
or authority grant. Resource bounds and duplicate-member rejection are unchanged.

## Conformance plan

- Add a unit test comparing `Digest` with an independently encoded envelope whose
  top-level integrity member is deleted.
- Prove the result differs from the legacy empty-object calculation.
- Regenerate all sealed valid, invalid, example, and extension fixtures.
- Run the full PowerShell and POSIX verification gates and the Go race suite.
- Validate independent TokenSaver-generated records with the reference CLI.

## Patent rights statement

No actually known patent claim is believed essential to this proposal. No patent
search was performed. The change uses no third-party code or text.

## Decision outcome

Pending maintainer review.
