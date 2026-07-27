# Governance

SUPEREC is stewarded by VIC-E.com during the draft phase with the goal of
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

## Intellectual property and neutrality

- Repository code, specifications, schemas, fixtures, and documentation are
  distributed under Apache-2.0 unless a file states otherwise.
- Contributions require the [Developer Certificate of Origin](DCO) sign-off
  described in [CONTRIBUTING.md](CONTRIBUTING.md).
- Apache-2.0 Section 3 provides the operative patent terms for Contributions.
- [PATENT-POLICY.md](PATENT-POLICY.md) records VIC-E.com's adopted
  royalty-free specification implementation grant for SUPEREC 0.1.0.
- Project names, logos, and certification claims are governed separately by
  [TRADEMARKS.md](TRADEMARKS.md).
- Technical conformance cannot depend on trademark permission, paid services,
  membership, or use of the reference SDK.

Governance maintains the patent position, trademark stewardship, and
conflict-of-interest process as public project records. A transition toward
neutral multi-stakeholder stewardship must preserve grants already made.

## Conformance and certification

[CONFORMANCE.md](CONFORMANCE.md) defines versioned implementation roles,
evidence, self-tested claims, and the minimum requirements for any future
certification program.

During 0.x, the project accepts evidence-backed self-tested claims but does not
authorize `SUPEREC Certified` or an official certification badge. A future
program must use public criteria, reproducible tests, conflict-free review,
reasoned decisions, and an independent appeal process.

## Conflicts of interest

Decision-makers must disclose a material financial, employment, patent,
certification, or competitive interest in a proposal. A conflicted participant
may provide technical evidence but should not be the sole approver or decide an
appeal concerning that interest.

Governance decisions must identify material conflicts and the safeguards used.
Private customer information and privileged legal advice must not be published
to satisfy this transparency requirement.

## Participation and project roles

Anyone may contribute through the public process in
[CONTRIBUTING.md](CONTRIBUTING.md). Contributor access and technical review must
not depend on employment, membership fees, sponsorship, customer status, or use
of VIC-E products.

[MAINTAINERS.md](MAINTAINERS.md) defines contributor, reviewer, maintainer, and
steward roles plus published eligibility, nomination, inactivity, suspension,
removal, and restoration rules. Repository permissions must follow least
privilege and do not create authority to bypass this governance.

## Review decisions and appeals

[REVIEW_POLICY.md](REVIEW_POLICY.md) defines the public acceptance criteria,
review priority, response targets, recusals, reasoned closure, and technical or
procedural appeal process. A maintainer decision must identify its technical or
policy basis. No unpublished commercial or product requirement may determine a
normative outcome.

Conduct reports and conduct appeals follow the private, anti-retaliation process
in [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md). Security disclosures follow
[SECURITY.md](SECURITY.md).
