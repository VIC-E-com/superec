# Extension contract

SUPEREC is strict at its core and extensible at explicit boundaries. This avoids
the two common failure modes of long-lived formats: readers silently accepting
misspelled core fields, or writers being unable to carry domain-specific data.

## Naming

An extension key has the form:

```text
reverse-dns-owner/semantic-name
```

Examples:

```text
com.google.cloud/build-provenance
org.apache.maven/resolution
com.example.architecture/criticality
```

The owner has two or more lowercase DNS labels. The name is a lowercase
semantic token of 1–128 bytes. Owners control the meaning and compatibility of
their keys.

The `superec.*` owner space is reserved for the SUPEREC project. Implementations
MUST NOT mint private keys in that space.

## Placement

`extensions` is available on domain objects where independent systems commonly
need to attach facts:

- document, metadata, and generator;
- workspace, root, configuration, aliases, nested checkouts, ownership
  overrides, CI connections, and CI mappings;
- resources and identifiers;
- relationships, evidence, and findings.

Capabilities, trust semantics, and integrity are deliberately closed. Their
meaning must not be altered by an extension.

## Reader and writer rules

A conforming reader:

1. validates extension names, JSON encoding, duplicate members, nesting, and
   size bounds;
2. treats every extension value as untrusted inert data;
3. preserves unknown extension values when reading and writing a document;
4. does not infer execution authority from an extension;
5. may ignore an extension when its owning schema is unavailable.

A conforming transforming writer MUST preserve extensions at the object where
they were found unless the caller explicitly requests their removal. Moving an
extension to another object changes its context and is not preservation.

Extension schemas SHOULD be published under an immutable versioned URL and
SHOULD identify the compatible SUPEREC specification and capability versions.

## Registered project extensions

The SUPEREC project registers these keys in its reserved `superec.*` owner space:

| Key | Convention | Payload schema |
|---|---|---|
| `superec.ai/claim` | Advisory AI assertions, separate from the evidence graph: [docs](extensions/superec-ai-claim.md) | [schema](../schemas/0.1.0/extensions/superec.ai.claim.schema.json) |
| `superec.ai/provenance` | Producer disclosure (agent, autonomy, review, containment): [docs](extensions/superec-ai-provenance.md) | [schema](../schemas/0.1.0/extensions/superec.ai.provenance.schema.json) |
| `superec.ai/stewardship` | Caution-only action-sensitivity annotations; monotonic, never permission: [docs](extensions/superec-ai-stewardship.md) | [schema](../schemas/0.1.0/extensions/superec.ai.stewardship.schema.json) |

`conformance/valid/ai-extensions.superec` carries all three payloads and is
validated by the conformance suite.
Secrets and host-specific absolute paths remain forbidden even inside an
extension.

## Extension or capability?

Use an extension when a consumer can safely ignore the data. Use a capability
when correct interpretation of the document requires the behavior.

```text
optional annotation                 → extension
optional independently useful model → optional capability + extensions
required semantic behavior          → required capability
incompatible core meaning           → new specification major
```

An extension must not smuggle required behavior past capability negotiation.
If ignoring it would make a consumer produce an incorrect answer, the writer
must declare the corresponding capability.

## Promotion

A broadly adopted extension can become a SUPEREC capability through the public
governance process. Promotion defines:

- the owning extension key and its published versions;
- a lossless migration;
- collision and precedence rules;
- conformance fixtures from at least two independent implementations;
- the capability major that establishes the stable meaning.

Old readers continue to preserve the extension. New readers understand both
representations during the documented migration window.
