# Governance

SUPER is stewarded by VIC-E.com during the draft phase with the goal of
vendor-neutral governance before a 1.0 specification.

## Principles

- Public schemas and conformance tests define behavior.
- DepVerify is a reference consumer, not a privileged semantic authority.
- Existing ecosystem standards are reused through mappings.
- Required capabilities fail closed.
- Security and cross-platform behavior outrank convenience.
- Implementers receive a documented migration path for breaking drafts.

## Decisions

Normative changes are proposed as design records. A decision records context,
alternatives, interoperability impact, security impact, migration, fixtures,
and implementation evidence. Draft decisions require one maintainer approval;
stabilizing a major version requires review from independent implementers.

## Registries

Core resource kinds, relationship types, identifier types, capabilities, and
profiles are maintained in the specification. Vendor concepts use reverse-DNS
or URI-owned namespaces and cannot redefine core semantics.

## Releases

- `0.x`: draft; breaking changes are allowed with changelog and migration notes.
- release candidate: schema frozen while conformance implementations are tested.
- `1.0`: requires at least two independent readers and two independent writers
  passing the same conformance suite.

