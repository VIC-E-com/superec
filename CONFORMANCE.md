# SUPEREC conformance and certification policy

Status: Effective for evidence-backed claims against SUPEREC 0.x drafts

## 1. Purpose

Conformance must be technically meaningful, reproducible, and available to
independent implementations. It must never depend on using the reference SDK,
buying a service, joining an organization, or receiving discretionary approval.

This policy defines:

- what a SUPEREC conformance claim means;
- the evidence required to make one;
- implementation roles and claim scope;
- the distinction between self-tested conformance and certification;
- how future certification decisions must remain objective and appealable.

## 2. Normative authority

For a named SUPEREC version, normative requirements are defined by the versioned
specification, immutable schema, registered profiles and capabilities, and
valid/invalid conformance fixtures released for that version.

When those materials conflict, the conflict is a specification defect. A tool
must not quietly choose whichever interpretation makes its test pass. The
conflict must be reported and resolved through a versioned erratum or release.

The reference Go SDK and CLI are implementations, not independent normative
authority. No implementation becomes conforming merely because it reproduces a
reference implementation defect.

## 3. Conformance is versioned and scoped

There is no unqualified claim of “SUPEREC compliant.” Every claim must state:

- specification version;
- implementation version and immutable build identifier;
- implementation role;
- profile and capability set;
- conformance-suite version or commit digest;
- platform and runtime matrix tested;
- test date;
- result and material limitations.

Example:

> Atlas 2.4 is self-tested as a SUPEREC 0.1.0 draft Reader and Validator for the
> workspace profile and `superec.core/0`, `superec.workspace/0`, and
> `superec.graph/0` capabilities. Tests used conformance revision
> `0123456789abcdef0123456789abcdef01234567` on Linux amd64 and Windows amd64.
> This is an independent implementation and is not SUPEREC Certified.

## 4. Implementation roles

An implementation may claim one or more roles. Passing one role does not imply
another.

### 4.1 Reader

A Reader:

- accepts every valid fixture within its declared profile and capabilities;
- rejects every applicable invalid fixture with a non-success result;
- enforces document, string, collection, nesting, and resource limits;
- rejects ambiguous JSON and invalid UTF-8 as required;
- preserves unknown optional extensions when round-trip behavior is claimed;
- fails closed for unknown required capabilities;
- treats all document content as untrusted data.

### 4.2 Writer

A Writer:

- emits documents valid for the declared specification and profile;
- emits stable identifiers and valid references;
- excludes credentials and forbidden host-local paths;
- declares every required capability;
- produces deterministic output where the specification requires it;
- does not claim integrity it has not correctly calculated.

### 4.3 Validator

A Validator:

- implements all normative validation rules in its declared scope;
- reports failure using stable, machine-readable diagnostics;
- identifies affected subjects and evidence when the model requires them;
- cannot silently repair an invalid input and report it as originally valid;
- applies bounded resource and extension processing.

### 4.4 Canonicalizer

A Canonicalizer:

- produces byte-identical canonical output for every applicable fixture;
- follows the declared canonicalization version and numeric restrictions;
- calculates integrity over exactly the documented scope;
- distinguishes canonicalization failure from validation failure.

### 4.5 Round-trip processor

A Round-trip processor:

- reads and writes all declared core semantics without loss;
- preserves unknown optional extension values exactly as required;
- does not convert unknown data into instructions or executable behavior;
- passes read-write-read semantic-equivalence fixtures.

### 4.6 Migrator

A Migrator:

- identifies source and destination versions;
- applies only published migration rules;
- produces deterministic results where specified;
- reports information loss and manual decisions;
- never claims a migration path for unsupported versions.

### 4.7 Diagram or projection producer

A projection producer:

- renders only information supported by the input record;
- escapes untrusted labels and identifiers;
- distinguishes absent evidence from negative evidence;
- does not present inferred relationships as declared facts;
- identifies the projection type and implementation version.

Projection conformance does not establish Reader, Writer, or Validator
conformance unless those roles are tested separately.

## 5. Required evidence

A public conformance claim must link to a durable result containing at least:

```json
{
  "resultFormat": "superec-conformance-result/0",
  "specificationVersion": "0.1.0",
  "implementation": {
    "name": "Atlas",
    "version": "2.4.0",
    "sourceRevision": "0123456789abcdef0123456789abcdef01234567",
    "artifactDigest": "sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
  },
  "roles": ["reader", "validator"],
  "profile": "workspace",
  "capabilities": ["superec.core/0", "superec.workspace/0"],
  "suiteRevision": "fedcba9876543210fedcba9876543210fedcba98",
  "platforms": ["linux/amd64", "windows/amd64"],
  "executedAt": "2026-07-26T00:00:00Z",
  "passed": true,
  "limitations": []
}
```

This example defines the minimum reporting shape, not a registered SUPEREC
document profile. The versioned result schema is published at
[schemas/0.1.0/conformance-result.schema.json](schemas/0.1.0/conformance-result.schema.json),
and the suite's fixture vectors are listed by
[conformance/manifest.json](conformance/manifest.json) under
[schemas/0.1.0/conformance-manifest.schema.json](schemas/0.1.0/conformance-manifest.schema.json).

Evidence must include:

- complete unedited test output or a signed machine-readable result;
- immutable source and suite revisions;
- cryptographic digest of tested release artifacts when artifacts are
  distributed;
- test environment and relevant configuration;
- failures, exclusions, retries, and waived cases;
- the exact command needed to reproduce the run;
- identity of the party operating the test.

Selective publication of only passing cases is not a valid complete result.

## 6. Test execution rules

Conformance tests must run against the same artifact distributed to users. A
special test-only implementation path invalidates the claim unless that path is
also the production path.

The test environment must:

1. begin from a documented clean state;
2. use immutable fixtures and expected outputs;
3. disable network access unless a test explicitly requires it;
4. avoid undeclared credentials and host-specific paths;
5. record operating-system, architecture, runtime, and locale;
6. use bounded time and memory;
7. retain failures and diagnostic output;
8. verify artifact digests before execution.

An implementation may run additional tests. Additional tests cannot compensate
for skipping a required applicable fixture.

## 7. Security requirements

An implementation cannot claim conformance if it passes semantic fixtures but
violates normative security requirements. Applicable security tests include:

- allocation and document-size bounds;
- path traversal and absolute-path rejection;
- URL credential rejection;
- duplicate-member and ambiguous-input rejection;
- unsafe overwrite prevention;
- canonicalization and digest-confusion resistance;
- prompt-injection treatment as untrusted data;
- command/configuration-injection containment;
- unknown required-capability failure.

Conformance is not a general security certification. It does not guarantee that
an implementation has no vulnerability.

## 8. Self-tested claims during 0.x

During the draft phase, anyone may publish an evidence-backed self-tested claim
that follows this policy. The claim must use wording such as:

```text
Conformance-tested against the SUPEREC 0.1.0 draft
```

It must not use:

```text
SUPEREC Certified
Official SUPEREC implementation
Approved by SUPEREC
```

The project may list reproducible third-party results in an informational
registry. Listing does not convert self-testing into certification or imply
endorsement.

## 9. Future certification program

No SUPEREC certification program or certification mark is currently active. If
one is launched, it must satisfy all of these requirements:

- criteria and test suites are public and versioned;
- the same technical criteria apply to every applicant;
- independent implementations can test without proprietary services;
- decisions cite machine-readable evidence;
- reviewers disclose conflicts of interest;
- fees, if any, cover administration and do not buy a passing result;
- failed applicants receive actionable reasons;
- an appeal is decided by reviewers not responsible for the original decision;
- certification expires or is tied to an immutable implementation version;
- security incidents and material regressions can suspend a listing;
- an authoritative public registry identifies current status;
- certification terms do not restrict Apache-2.0 conformance testing.

The trademark terms for any future badge are governed by
[TRADEMARKS.md](TRADEMARKS.md).

## 10. Independent implementations

The project actively values independent implementations because they expose
ambiguity and prevent the reference SDK from becoming an accidental
specification.

An implementation is independent when its design and code are maintained
separately enough to provide meaningful interoperability evidence. Reusing the
official schema and conformance fixtures does not defeat independence. Wrapping
the reference SDK without independently exercising semantics generally does.

SUPEREC 1.0 requires the independent readers and writers specified in
[GOVERNANCE.md](GOVERNANCE.md).

## 11. Deviations and partial implementations

Partial support may be valuable but must not be described as complete
conformance. A partial claim must list:

- omitted roles, profiles, and capabilities;
- skipped or failing fixtures;
- unsupported limits or platforms;
- data that is discarded or transformed;
- security requirements not implemented;
- planned or permanent restrictions.

The phrase “SUPEREC-compatible” without this scope is discouraged because it is
not independently testable.

## 12. Errata and conformance-suite defects

A suspected erroneous fixture must be reported with specification citations and
reproduction evidence. Until resolved, implementations must report the case as
disputed rather than silently excluding it.

Corrections that change an expected semantic result require:

- a public decision record;
- specification or errata update;
- versioned fixture change;
- compatibility analysis;
- notice to known implementers.

Published historical results remain associated with the suite revision they
actually used.

## 13. Claim lifecycle

A conformance claim becomes stale when:

- the implementation artifact changes;
- a security fix changes normative behavior;
- the referenced suite is superseded by applicable errata;
- published evidence becomes unavailable;
- a material limitation was omitted;
- a claimed dependency or execution environment is no longer reproducible.

Maintainers must correct or withdraw stale claims promptly. The project may
mark registry entries as disputed, outdated, suspended, or withdrawn while
preserving an audit trail.

## 14. Appeals and disputes

During 0.x, disputes are handled as public governance decisions unless they
contain security-sensitive information. A decision must identify the normative
text, fixtures, evidence, conflicts of interest, and reasoning.

A future certification appeal process must provide:

1. written notice of the disputed decision;
2. a reasonable response period;
3. review by an independent decision-maker;
4. a reasoned written outcome;
5. protection of legitimately confidential evidence;
6. public disclosure of the technical rule applied.

## 15. No warranty or endorsement

Conformance demonstrates results against a defined suite and scope. It does not
warrant performance, security, legal compliance, fitness, support quality, or
interoperability outside the declared version and profile.

The Apache-2.0 warranty and liability disclaimers remain applicable to project
materials. Implementers are responsible for claims they make about their own
products.
