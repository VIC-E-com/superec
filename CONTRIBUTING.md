# Contributing to SUPEREC

Thank you for helping make software architecture and dependency information
more portable. SUPEREC welcomes contributions from individuals and organizations,
including implementers of competing products. Review is based on published
technical and community criteria, not employer, geography, project membership,
commercial relationship, or use of VIC-E software.

This document is the practical entry point. It works with the project’s
[governance](GOVERNANCE.md), [review policy](REVIEW_POLICY.md),
[code of conduct](CODE_OF_CONDUCT.md), and [DCO](DCO).

## Become a contributor

There is no application, membership fee, CLA, invitation, or separate
registration form. To register your contribution identity and participate:

1. Create a GitHub account with an email address you are authorized to use.
2. Read this guide and the [code of conduct](CODE_OF_CONDUCT.md).
3. Comment on an existing issue or open the appropriate issue form when the
   change affects behavior, compatibility, or project direction. Follow
   [ISSUES.md](ISSUES.md) for evidence and privacy requirements.
4. Fork `VIC-E-com/superec`, create a focused branch, and make the change.
5. Certify every commit with `git commit --signoff` using your real contribution
   identity.
6. Open a pull request and complete its checklist.

Opening an issue or pull request records your GitHub participation. Once a pull
request is accepted, you are a SUPEREC contributor and will appear in Git history.
No maintainer can privately grant or deny “contributor” status outside this
published process.

Start here:

```text
https://github.com/VIC-E-com/superec/issues/new/choose
https://github.com/VIC-E-com/superec/fork
```

## Choose the right path

| Contribution | Start with | Design record |
| --- | --- | --- |
| Typo or editorial clarification | Pull request | Not required |
| Bug with unchanged public semantics | Bug report, then pull request | Usually not required |
| Example or ecosystem mapping | Issue or pull request | Required only if semantics change |
| Additive SDK or CLI capability | Feature request | May be requested during triage |
| Schema, canonicalization, validation, or trust change | Normative-change proposal | Required |
| Breaking or security-sensitive semantic change | Normative proposal or private security report | Required unless disclosure would create risk |

Small, obvious editorial changes do not need advance permission. For larger
work, wait for scope agreement before investing substantial effort. Triage is
not a promise to merge; it prevents avoidable surprise.

## Development workflow

### 1. Fork and branch

```sh
git clone https://github.com/YOUR-ACCOUNT/superec.git
cd superec
git remote add upstream https://github.com/VIC-E-com/superec.git
git switch -c feat/clear-purpose
```

Keep the branch focused on one reviewable outcome. Do not mix formatting,
generated output, or unrelated refactoring into a behavioral change.

### 2. Work test-first

Add or update a failing test or conformance fixture before changing behavior.
Normative behavior requires both valid and invalid evidence where applicable.

SUPEREC’s public quality gates are:

- Go source formatted with `gofmt`;
- `go vet ./...` succeeds;
- unit, CLI, and conformance tests succeed;
- the enforced reference SDK coverage threshold is maintained;
- schemas, specifications, fixtures, examples, and migrations remain aligned;
- generated artifacts are reproducible and not committed unless the repository
  explicitly tracks them; and
- credentials, proprietary data, personal paths, and unsafe executable behavior
  are absent.

Run the same verification used by continuous integration:

```powershell
./scripts/verify.ps1
```

```sh
./scripts/verify.sh
```

Where supported, also run:

```sh
go test -race ./...
```

If a platform-specific check cannot run, state the reason and the environment
actually tested in the pull request. CI remains authoritative.

### 3. Update the complete contract

Normative changes must update all affected layers in the same pull request:

1. design record under `docs/decisions/`;
2. normative specification;
3. immutable versioned schema or a newly versioned schema;
4. valid and invalid conformance fixtures;
5. reference SDK and CLI behavior;
6. compatibility, security, and migration guidance; and
7. examples or ecosystem mappings affected by the change.

Use the [decision template](docs/decisions/0000-template.md). The reference SDK
is evidence of the specification; it is not an independent source of normative
truth.

### 4. Sign off every commit

Every contributed commit must include this trailer:

```text
Signed-off-by: Contributor Name <contributor@example.com>
```

Create it with:

```sh
git commit --signoff
```

The sign-off certifies the [Developer Certificate of Origin](DCO). It is not a
copyright assignment. SUPEREC uses the DCO instead of a contributor license
agreement.

Cryptographic commit signing with `-S` is encouraged but is not required for an
external contribution:

```sh
git commit --signoff -S
```

To repair your latest local commit:

```sh
git commit --amend --signoff --no-edit
```

Do not sign off work whose provenance or submission rights you cannot certify.
If your employer owns the work, you are responsible for confirming authority to
submit it.

### 5. Open the pull request

A reviewable pull request must:

- state the problem and durable result;
- link its issue or normative proposal when one is required;
- describe compatibility, migration, security, and resource-bound effects;
- list exact verification commands and environments;
- disclose material AI assistance and confirm human review;
- include no unrelated changes; and
- satisfy the pull-request checklist or explain why an item is not applicable.

Draft pull requests are welcome for early technical feedback. Mark the pull
request ready only when its required tests and documentation are complete.

## AI-assisted contributions

AI-assisted work is welcome under the same standards as human-authored work. The
human contributor must:

- understand and review every submitted line;
- verify correctness, security, provenance, and license compatibility;
- avoid sending confidential information or credentials to an AI service;
- disclose material assistance in the pull request; and
- personally make the DCO certification.

An AI system cannot hold contribution rights, accept responsibility, or sign the
DCO. Generated volume never substitutes for a focused design or reproducible
evidence.

## Patent, trademark, and provenance responsibilities

Repository code, specifications, schemas, fixtures, and documentation are
licensed under Apache-2.0 unless a file states otherwise. Apache-2.0 Section 3
governs patent grants for accepted contributions.

No contributor is required to perform a patent search. A participant in a
normative design decision must disclose any actually known patent claim they
reasonably believe may be essential to the proposal, subject to lawful employer,
privilege, and confidentiality obligations. State when you know of none without
claiming that a search was performed. See [PATENT-POLICY.md](PATENT-POLICY.md).

Do not submit third-party code, text, data, names, logos, or certification claims
without the necessary rights. Follow [TRADEMARKS.md](TRADEMARKS.md).

## How review works

The [review policy](REVIEW_POLICY.md) defines triage targets, prioritization,
published acceptance criteria, conflict recusals, closing inactive work, and
appeals. In summary:

- reviewers must connect requested changes to a published criterion;
- maintainers must provide a reason when declining or closing a contribution;
- affiliation with VIC-E.com or any competitor is not an acceptance criterion;
- contributors receive a reasonable opportunity to revise; and
- disputed procedural or technical decisions may be appealed without
  retaliation.

Meeting every checklist item does not guarantee acceptance: two correct changes
may conflict, exceed the project’s scope, or impose unsustainable maintenance.
The decision must still be reasoned and consistent with the published rules.

## Become a reviewer or maintainer

Contributors can earn additional responsibility through demonstrated technical
judgment, constructive reviews, dependable participation, and community trust.
There is no employment, sponsorship, or payment requirement. Eligibility,
nomination, decision, inactivity, removal, and restoration rules are published
in [MAINTAINERS.md](MAINTAINERS.md).

## Security and conduct

Do not report vulnerabilities in a public issue. Follow [SECURITY.md](SECURITY.md).
Participation is governed by [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md). Good-faith
technical disagreement is welcome; harassment, retaliation, and manipulation of
the review process are not.

For usage questions and support boundaries, see [SUPPORT.md](SUPPORT.md).
