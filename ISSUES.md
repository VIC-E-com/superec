# Submitting SUPER issues

Issues are public project records. A clear issue helps contributors reproduce a
problem, compare alternatives, and make a fair decision without exposing private
information.

## Before submitting

1. Search open and closed issues for the same behavior or proposal.
2. Confirm the request concerns SUPER rather than a private product integration.
3. Reduce examples to the smallest synthetic input that demonstrates the need.
4. Remove credentials, customer data, private repository content, personal
   paths, internal hostnames, and access tokens.
5. Choose the correct form at
   [New issue](https://github.com/VIC-E-com/super/issues/new/choose).

Do not open a public issue for a suspected vulnerability. Use
[GitHub private vulnerability reporting](https://github.com/VIC-E-com/super/security/advisories/new)
and follow [SECURITY.md](SECURITY.md).

## Choose an issue type

### Bug report

Use a bug report for behavior that is incorrect, inconsistent, unsafe, or
different across supported platforms.

Include:

- SUPER SDK, CLI, and specification version or commit;
- operating system, architecture, Go version, and invocation method;
- exact reproduction steps;
- minimal synthetic input;
- expected and actual behavior;
- stable error code or sanitized output; and
- compatibility or security impact.

An executable minimal reproduction is ideal. A screenshot without text,
environment, and input is normally insufficient.

### Feature request

Use a feature request for a new user-facing capability or ecosystem integration.

Describe:

- the concrete problem and affected users;
- evidence that the workflow occurs in real systems;
- the smallest useful outcome;
- existing standards or tools that might already solve it;
- alternatives considered; and
- compatibility, determinism, security, resource-bound, and AI trust effects.

Start with the problem. A preferred API shape alone is not a use case.

### Normative change proposal

Use the normative-change form for schema, semantic, validation,
canonicalization, capability, extension, integrity, conformance, or AI trust
changes.

The proposal must classify the change, describe independent reader and writer
impact, compare existing standards, plan migration and conformance evidence, and
state any actually known essential patent concern. No patent search is required.

If triage supports further design, copy
[`docs/decisions/0000-template.md`](docs/decisions/0000-template.md) into a
numbered design record. Opening an issue does not reserve a design or guarantee
acceptance.

### Contribution workflow question

Read [CONTRIBUTING.md](CONTRIBUTING.md) first. If a rule or required step remains
unclear, open an issue that names the section and the exact ambiguity. General
usage and support boundaries are in [SUPPORT.md](SUPPORT.md).

## AI-assisted issue reports

AI may help organize a report, but the submitter must verify every claim, link,
and reproduction step. Do not submit speculative bulk reports or unverified
scanner output. Disclose material AI assistance when it affects technical
analysis or provenance.

## What happens after submission

A maintainer will aim to triage the issue under [REVIEW_POLICY.md](REVIEW_POLICY.md).
Triage may request evidence, connect duplicates, classify the change, recommend
a design record, or explain why the issue is outside scope.

An issue may close when it is resolved, duplicated, not reproducible, outside
scope, unsafe to discuss publicly, or inactive after notice. Closure must include
a reason. New evidence can support reopening or a new focused issue.

Technical or procedural disagreements may use the appeal process in
[REVIEW_POLICY.md](REVIEW_POLICY.md). Conduct concerns must use the private
process in [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md).
