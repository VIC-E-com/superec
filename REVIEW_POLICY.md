# Contribution review policy

## Purpose

This policy makes review predictable and fair while protecting SUPEREC’s
interoperability, security, and long-term maintainability. It applies to issues,
design records, pull requests, and project decisions.

## Service targets

Maintainers aim to:

- triage a new issue or pull request within seven calendar days;
- provide a first substantive review within fourteen calendar days after a pull
  request is marked ready; and
- post a status update when a ready contribution has no maintainer response for
  thirty calendar days.

These are targets, not guaranteed service levels. Volunteer availability,
security handling, release work, and proposal complexity can extend them.
Contributors may post one polite status request after the relevant target.

## Queue and priority

Within comparable work, maintainers should review the oldest ready contribution
first. Priority may change for:

1. actively exploited or embargoed security issues;
2. correctness regressions or release blockers;
3. changes that unblock multiple accepted contributions;
4. time-bounded specification or migration windows; and
5. small editorial work that can be resolved without delaying substantive
   review.

Priority must not depend on payment, employer, customer status, nationality,
personal friendship, or whether the contributor uses VIC-E products. A material
priority exception should be explained publicly unless security or privacy
prevents disclosure.

## Published acceptance criteria

A contribution may be accepted when it:

- fits SUPEREC’s documented scope and architecture;
- improves or preserves cross-platform, cross-vendor interoperability;
- is correct, secure, bounded, deterministic where required, and maintainable;
- preserves compatibility or includes the required versioning and migration;
- includes proportionate tests, fixtures, and documentation;
- passes public automated checks;
- has reviewable provenance, Apache-2.0-compatible rights, and DCO sign-offs;
- respects patent, trademark, privacy, and responsible-disclosure policies; and
- does not create an unreasonable permanent maintenance burden.

No unpublished style, product, customer, or commercial requirement may be used
to block a contribution. A genuinely new correctness, security, legal, or
operational concern may be raised during review, but the reviewer must explain
it and apply the resulting rule consistently to comparable future work.

## Review depth

| Change class | Minimum public process |
| --- | --- |
| Editorial | One maintainer review; expedited merge allowed |
| Additive implementation | Tests and one maintainer approval |
| Semantic or normative | Design record, complete contract updates, and approval under `GOVERNANCE.md` |
| Breaking draft change | Design record, migration plan, valid/invalid fixtures, and explicit compatibility rationale |
| Security-sensitive | Private handling when necessary, followed by the maximum safe public record |

The author cannot be the sole approver when another unconflicted maintainer is
available. While the project has only one active maintainer, non-urgent semantic
or breaking maintainer-authored proposals remain open for public comment for at
least seven calendar days before decision. Urgent security or release-integrity
work may bypass that period with a later public rationale when safe.

## Reviewer responsibilities

A reviewer must:

- identify blocking comments clearly and separate them from suggestions;
- connect a block to a published criterion or explain the new concern;
- review the contribution presented, not demand unrelated work;
- avoid repeated redesign after previously requested changes are satisfied;
- recognize substantive evidence and corrections from the contributor;
- disclose material conflicts and recuse when impartial approval is doubtful;
  and
- approve, request specific changes, or explain why the contribution should
  close.

A contributor must respond to blocking feedback, keep the branch reviewable,
and avoid repeatedly pinging individual reviewers.

## Declining and closing work

A maintainer may decline work for scope, correctness, design conflict,
duplication, compatibility, security, provenance, or maintenance reasons. The
closing comment must identify the reason and, where practical, the evidence or
policy involved.

Ready pull requests with no contributor response for 30 calendar days may be
marked dormant. They may close after another 14 calendar days with notice. A
closed contribution can be reopened or resubmitted when the blocking condition
is addressed. Security spam, abuse, or clearly automated noise may close sooner.

## Technical and procedural appeals

Before appealing, ask the reviewer to reconsider on the original issue or pull
request with concrete evidence. If disagreement remains, open a GitHub issue
titled `Governance appeal: <decision>` within 30 calendar days and include:

1. the decision being appealed;
2. the published rule or technical evidence believed to be misapplied;
3. the remedy requested; and
4. any material conflict that should cause recusal.

An unconflicted maintainer who was not the original decision-maker should decide
the appeal. If none is available, the steward will identify an unconflicted
technical reviewer and publish the selection and rationale. The appeal outcome
must be reasoned and linked from the original discussion.

Appeal does not guarantee reversal and does not pause urgent security action.
Good-faith appeal must not reduce access to future review. Conduct matters use
the private process in [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md).
