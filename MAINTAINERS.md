# SUPEREC roles and maintainers

## Current stewardship

SUPEREC is in its pre-1.0 draft phase.

| Participant | Public role | Responsibility |
| --- | --- | --- |
| Vic | Founding maintainer | Technical review, releases, and repository operations |
| VIC-E.com | Founding steward | Legal stewardship, infrastructure, and transition toward multi-stakeholder governance |

Project decisions remain subject to [GOVERNANCE.md](GOVERNANCE.md), the
[review policy](REVIEW_POLICY.md), and public conformance requirements. Founding
status does not exempt a participant from conflicts, conduct, or review rules.

## Roles

### Contributor

Anyone who participates through an issue, review, design record, fixture,
documentation change, or pull request. An accepted pull request records the
person as a contributor in Git history. There is no separate registration gate.

### Reviewer

A trusted contributor who may triage and provide authoritative reviews in
documented areas. Reviewers do not merge changes or publish releases unless they
also hold maintainer authority.

### Maintainer

A reviewer trusted to merge changes, manage releases, enforce community policy,
and protect repository integrity. Maintainers must use strong account security,
including multi-factor authentication, and least-privilege credentials.

### Steward

The organization responsible for legal and infrastructure continuity during the
draft phase. The steward cannot redefine technical conformance privately.

## Path to reviewer

A contributor is eligible for reviewer nomination after:

- at least three substantive merged contributions;
- at least two constructive reviews of other contributions;
- participation spanning at least sixty days;
- demonstrated understanding of the specification, tests, and relevant security
  boundaries; and
- consistent compliance with the code of conduct.

Documentation, specification, fixtures, interoperability research, and code all
count as substantive work; line count does not.

## Path to maintainer

A reviewer is eligible for maintainer nomination after:

- at least ninety days of dependable reviewer participation;
- at least five substantive contributions or reviews across two project areas;
- demonstrated judgment on compatibility, security, and cross-vendor impact;
- reliable follow-through on review and operational commitments; and
- willingness to disclose conflicts and protect confidential security reports.

Thresholds establish eligibility, not automatic promotion. Project access is a
trust and operational-risk decision.

## Nomination and decision

The candidate or another contributor may open a public issue titled
`Role nomination: <name> for <role>`. The issue must link evidence for the
published criteria and remain open at least fourteen calendar days.

Unconflicted maintainers decide by documented consensus. The decision must state
which criteria were met or remain unmet. Employer, customer status, sponsorship,
and use of VIC-E products are not criteria. A declined candidate may be
renominated after addressing the stated gaps, normally after sixty days.

Until two unconflicted maintainers exist, the founding steward confirms access
changes after the public evaluation. Role decisions may be appealed through
[REVIEW_POLICY.md](REVIEW_POLICY.md).

## Areas of responsibility

Reviewer and maintainer authority may be scoped to areas such as:

- specification and schema;
- conformance fixtures;
- Go SDK and CLI;
- security and trust semantics;
- ecosystem mappings and examples; or
- documentation and community operations.

The role decision must record scope. Access should not exceed what the role
requires.

## Inactivity and return

After six months without project activity, a maintainer will receive a public or
private check-in. If there is no response within thirty days, operational access
may move to emeritus status. This is not disciplinary and preserves attribution.
A returning emeritus maintainer can request restoration after a current review
or contribution demonstrates renewed context and account security.

## Suspension and removal

Access may be temporarily suspended immediately for suspected account
compromise, urgent security risk, or serious conduct concern. Permanent removal
requires a documented reason, an opportunity to respond when safe, recusal of
materially conflicted decision-makers, and a proportionate decision under the
code of conduct. Private details may be withheld for safety or law, but the
project should publish the maximum safe procedural record.
