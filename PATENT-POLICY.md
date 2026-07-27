# SUPEREC patent policy

Status: Adopted

Effective date: July 26, 2026

Promisor: VIC-E.com, a Canadian company and steward of the SUPEREC project

Covered specification: SUPEREC 0.1.0

## 1. Purpose

SUPEREC is intended to support independent, interoperable implementations across
commercial and open-source ecosystems. This policy gives implementers
predictable, royalty-free patent rights for the normative SUPEREC specification
while preserving a defensive response to patent aggression.

This policy complements the Apache License 2.0 that governs repository code,
schemas, fixtures, and documentation. It does not narrow any right already
granted under Apache-2.0 or applicable law.

## 2. Apache-2.0 patent terms

Section 3 of Apache-2.0 provides an express patent license from each Contributor
for patent claims the Contributor can license and that are necessarily
infringed by its Contribution alone or by combination with the Work to which
the Contribution was submitted. That license includes the defensive
termination stated in Apache-2.0.

Apache-2.0 remains the operative copyright and patent license for the Work and
Contributions. The specification implementation grant in this policy also
covers a clean-room implementation of the Covered Specification within its
defined scope.

## 3. Adoption record

VIC-E.com adopts this policy for the normative requirements of SUPEREC 0.1.0,
including the published specification and core schema associated with that
version.

The grant applies only to claims VIC-E.com owns or controls and can license
without payment to an unrelated third party. A later SUPEREC version is covered
only when its release materials expressly identify this policy or a successor
policy as applicable.

## 4. Royalty-free specification implementation grant

Subject to this policy, VIC-E.com grants every person and Legal Entity a
worldwide, perpetual, non-exclusive, no-charge, royalty-free patent license
under its Necessary Claims to make, have made, use, offer to sell, sell, import,
and otherwise transfer a conforming implementation of the Covered
Specification.

This grant:

- applies equally to independent, commercial, proprietary, and open-source
  implementations;
- does not require use of the reference SDK, CLI, hosted services, registry,
  or certification program;
- does not require membership, payment, or a separate implementation agreement;
- is irrevocable for the Covered Specification except under the defensive
  termination in Section 7;
- survives changes in project governance or hosting location.

## 5. Necessary Claims

`Necessary Claims` means patent claims that:

1. are owned or controlled by VIC-E.com during the term of this grant;
2. VIC-E.com has the right to license without payment to an unrelated third
   party; and
3. are necessarily infringed by implementing a mandatory normative requirement
   of the Covered Specification because no technically feasible
   non-infringing implementation of that requirement exists.

Necessary Claims do not include claims infringed only by:

- optional implementation details not required by the Covered Specification;
- enabling technologies or general-purpose infrastructure merely used with
  SUPEREC;
- combinations with hardware, software, data, or services not required by the
  Covered Specification;
- extensions, profiles, or capabilities outside the expressly covered version;
- implementation optimizations or features beyond conformance;
- third-party technology incorporated or referenced under separate terms.

## 6. Conforming implementation

A `conforming implementation` is an implementation of the Covered
Specification that satisfies the applicable mandatory normative requirements
for its declared roles, profiles, and capabilities.

An implementation may be partial when it accurately declares its scope and
conforms to every mandatory requirement within that scope. Patent coverage does
not depend on certification or trademark permission. Technical claims remain
subject to [CONFORMANCE.md](CONFORMANCE.md), and brand use remains subject to
[TRADEMARKS.md](TRADEMARKS.md).

## 7. Defensive termination

If a licensee institutes patent litigation against any person or entity,
including a cross-claim or counterclaim, alleging that the Covered
Specification or a conforming implementation constitutes direct or
contributory patent infringement, the patent licenses granted to that licensee
under this policy terminate as of the date the litigation is filed.

Termination applies only to the asserting licensee and does not reduce rights
granted to other implementers. Rights independently granted under Apache-2.0
remain governed by Apache-2.0, including its own termination language.

## 8. Exclusions

This policy does not grant:

- copyright rights beyond the applicable repository license;
- trademark, service-mark, certification-mark, trade-name, or logo rights;
- rights to implementation code owned by another party;
- rights under third-party patents;
- rights to optional technology not required by the Covered Specification;
- an endorsement, certification, warranty, indemnity, or representation of
  fitness.

The project marks and compatibility statements are governed by
[TRADEMARKS.md](TRADEMARKS.md).

## 9. Contributor patent terms

Contributions accepted into the repository are governed by Apache-2.0,
including its patent license and defensive termination. DCO sign-off confirms
the contributor's right to submit a Contribution; it does not replace the
Apache-2.0 patent grant or transfer copyright.

Contributors must not attach additional patent restrictions to a Contribution
unless those terms are approved through public governance and confirmed as
compatible with Apache-2.0.

## 10. Patent disclosure expectations

No contributor is required to conduct a patent search. A participant in a
normative design decision must disclose any patent claim actually known to that
participant that the participant reasonably believes may be essential to the
proposal, subject to lawful employer, privilege, and confidentiality
obligations.

A public disclosure should:

- identify the specification proposal or requirement;
- identify the patent or published application when legally permitted;
- state the participant's relationship to the patent owner;
- avoid publishing privileged advice or confidential employer information;
- be corrected if it becomes materially inaccurate.

Non-confidential disclosures may be filed in the
[SUPEREC issue tracker](https://github.com/VIC-E-com/superec/issues). For
confidential coordination, email `contact@vic-e.com` and request a secure
follow-up channel.

Failure to disclose may be considered in governance and participation
decisions, but this policy does not by itself determine patent validity,
enforceability, ownership, or legal estoppel.

## 11. Normative change review

Every proposal that adds or changes normative behavior must include a patent
and ecosystem-impact section in its design record. The proposer must state one
of:

- no actually known essential patent concern;
- a known concern with a link to its disclosure;
- specialized review is required before adoption.

This reports actual knowledge and is not a representation that a patent search
was performed.

When technically reasonable alternatives exist, the project prefers designs
with clear royalty-free implementation rights, broad prior art, multiple
independent implementations, and no single-vendor dependency.

## 12. Third-party specifications and extensions

SUPEREC reuses identifiers and evidence from other standards. Reference to SPDX,
CycloneDX, purl, SLSA, in-toto, SARIF, OCI, or another technology does not
change that technology's license or patent terms.

An extension owner is responsible for publishing its own copyright, patent,
trademark, and conformance terms. Registration of an extension namespace does
not represent that the SUPEREC project reviewed or licensed its patents.

## 13. No representation of non-infringement

This policy covers only claims VIC-E.com is authorized to license. It does not
represent that:

- no third-party patent applies;
- every implementation is non-infringing;
- a patent search has been conducted;
- conformance testing is a legal-clearance opinion;
- the Covered Specification is suitable for a particular purpose.

Implementers remain responsible for their own legal and technical review.

## 14. Versioning and permanence

This grant covers SUPEREC 0.1.0. Coverage of that version does not automatically
cover a later optional extension or specification version.

Once a specification version is covered, a later policy change will not
retroactively narrow the patent rights granted for an existing conforming
implementation. Clarifications may improve precision but cannot reduce the
substance of the grant already made.

The repository preserves this policy and its history so implementers can
identify the terms applicable to each version.

## 15. Governance and neutrality

No participant receives additional conformance, registry, certification, or
governance rights in exchange for a patent license. Decision-makers disclose a
material patent or financial conflict and do not act as the sole approver or
appeal authority for that matter.

Patent commitments, exclusions, and public disclosures are maintained in
stable, reviewable project records.

## 16. Interpretation

This policy states the SUPEREC project's patent terms; it is not a
patent-clearance opinion for an implementation. If a provision is found
unenforceable, the remaining provisions continue to operate to the maximum
extent permitted by applicable law.

Headings are for readability and do not limit the scope of a provision.
