# SUPEREC design records

Design records make normative decisions reviewable across organizations and
over time. Create one for semantic, breaking, trust, canonicalization, schema,
conformance, or major API changes.

## Process

1. Copy [`0000-template.md`](0000-template.md) to the next available four-digit
   number and a short lower-case name.
2. Open it as `Proposed` with the related issue and pull request.
3. Record the problem, constraints, alternatives, interoperability evidence,
   security effects, compatibility, migration, and conformance plan.
4. Resolve blocking review under `GOVERNANCE.md` and `REVIEW_POLICY.md`.
5. A maintainer changes status to `Accepted`, `Rejected`, or `Superseded` and
   records the decision date and rationale.

Do not rewrite an accepted record to hide an earlier decision. Create a new
record that supersedes it.

## Status values

- `Proposed`: open for evidence and review.
- `Accepted`: approved for implementation.
- `Rejected`: considered and declined with reasons.
- `Superseded`: replaced by a linked later record.
- `Withdrawn`: withdrawn by its author before decision.
