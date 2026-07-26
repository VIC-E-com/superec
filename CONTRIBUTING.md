# Contributing

SUPER changes must improve interoperability rather than encode one product's
private behavior.

## Change classes

- Editorial: wording only; no schema or semantic impact.
- Additive: optional field, identifier, relationship, or extension guidance.
- Semantic: changes interpretation, validation, canonicalization, or security.
- Breaking: invalidates a conforming existing producer or consumer.

Semantic and breaking changes require:

1. a written design record under `docs/decisions/`;
2. schema and specification updates in the same change;
3. valid and invalid conformance fixtures;
4. reference SDK tests;
5. compatibility and security analysis;
6. approval under [GOVERNANCE.md](GOVERNANCE.md).

## Quality gates

- Format Go source with `gofmt`.
- Run `go test -race ./...` where the platform supports the race detector.
- Run `go vet ./...`.
- Maintain complete coverage of normative validation and canonicalization
  branches. Generated command wiring is measured separately.
- Never commit credentials, proprietary repository data, or personal paths in
  fixtures.
- Do not add executable behavior to document parsing.

## Developer Certificate of Origin

Every commit contributed to SUPER must include a `Signed-off-by` trailer that
certifies the [Developer Certificate of Origin](DCO). Add it with:

```text
git commit --signoff
```

The trailer must use a real identity and an email address the contributor is
authorized to use:

```text
Signed-off-by: Contributor Name <contributor@example.com>
```

`--signoff` (`-s`) records DCO certification. It is different from cryptographic
commit signing with `-S`; contributors are encouraged to use both when signing
keys are available:

```text
git commit --signoff -S
```

A contributor must not sign off another person's work unless authorized under
the DCO. If an employer owns the work, the contributor is responsible for
confirming authority to submit it. Contributors remain responsible for
reviewing AI-assisted output, provenance, licensing, security, and correctness.

To correct the latest local commit:

```text
git commit --amend --signoff --no-edit
```

Do not add sign-offs mechanically to commits whose provenance you cannot
certify. Pull requests with missing sign-offs must be corrected before merge.

Contributor submissions are licensed under Apache-2.0 as described in
[LICENSE](LICENSE). SUPER currently uses the DCO rather than an additional
contributor license agreement. DCO sign-off does not transfer copyright.

## Patent and intellectual-property disclosures

Apache-2.0 Section 3 governs patent grants for accepted Contributions. No
contributor is required to perform a patent search. A participant in a
normative design decision must disclose an actually known patent claim that the
participant reasonably believes may be essential to the proposal, subject to
lawful employer, privilege, and confidentiality obligations.

Normative design records must include the patent and ecosystem-impact statement
required by [PATENT-POLICY.md](PATENT-POLICY.md). Its royalty-free
specification implementation grant is effective for SUPER 0.1.0.

Contributors must respect [TRADEMARKS.md](TRADEMARKS.md) and must not add third-
party names, logos, certification claims, or confusing branding without the
necessary rights.

## Conformance changes

Changes to normative behavior must update the applicable specification,
schema, valid and invalid fixtures, migration guidance, and conformance
expectations together. Claims and test evidence follow
[CONFORMANCE.md](CONFORMANCE.md). The reference SDK is not an independent
source of normative truth.
